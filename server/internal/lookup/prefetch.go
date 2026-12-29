package lookup

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
)

// batchKeys is how many values one IN (...) list of this package binds,
// well under SQLite's bound-variable limit.
const batchKeys = 500

// prefetchFreqEntries is how many entries one frequency read of Prefetch
// covers: matching rows to entries grows with entries times rows, so a
// long text is read in slices of this many entries.
const prefetchFreqEntries = 1000

// hintsOf is the ranking hints of a rule table; none without one.
func hintsOf(rules *lemma.Table) lemma.Hints {
	if rules != nil {
		return rules.Hints
	}
	return lemma.Hints{}
}

// windowProbes is the window of runes at offset and its probes, drawing
// their work on budget (the request's; nil: the window's own budgets
// only). False when offset is outside runes or not at a word start. The
// probes Prefetch remembered in c are taken as they are; with remember,
// the probes built are remembered there (Prefetch). Without remember (a
// lookup), remembered probes are taken out of c once used, so a long
// text's probes do not stay alive for the whole request; a window met
// again builds its probes anew, which are the same.
func windowProbes(l Lang, runes []rune, offset int, budget *Budget, c *Cache, remember, piece bool) ([]rune, []probe, bool) {
	// An English clitic starts at its apostrophe ('s, 'll of it's, we'll:
	// pieceBounds) and is read as a word: after a letter of the text, or as a
	// piece of a word (elidedParts, Prefetch); never at an apostrophe that
	// opens a word ('cause).
	clitic := offset >= 0 && offset+1 < len(runes) && contracts(l.Code) && apostrophe(runes[offset]) && wordRune(runes[offset+1]) &&
		(piece && offset == 0 || offset > 0 && wordRune(runes[offset-1]))
	if !clitic && (offset < 0 || offset >= len(runes) || !wordStart(l.Code, runes[offset])) {
		return nil, nil, false
	}
	words := clitic || WordMode(l.Code, runes, offset)
	window := runes[offset:min(offset+MaxWindowRunes, len(runes))]
	if words {
		from := offset
		if clitic {
			from++
		}
		_, end := WordSpan(l.Code, runes, from)
		window = runes[offset:end]
	}
	limit := MaxWindowWork + MaxCompoundWork
	if budget != nil {
		limit = budget.left
	}
	start := words && l.SentenceStart
	if words && !l.StartKnown {
		start = atSentenceStart(runes, offset)
	}
	key := probeKey{string(window), probeLimit(limit), words, start}
	got, ok := probed{}, false
	if c != nil {
		got, ok = c.probes[key]
		if ok && !remember {
			delete(c.probes, key)
		}
	}
	if !ok {
		if words {
			p := lang.ProfileOf(l.Code)
			got.probes, got.work = buildWordProbes(l.Rules, window, limit, !p.Compounds, p.Elision, start)
		} else {
			got.probes, got.work = buildProbes(l.Rules, window, limit)
		}
		if remember && c != nil {
			c.probes[key] = got
		}
	}
	if budget != nil {
		budget.left = max(0, budget.left-got.work)
	}
	return window, got.probes, true
}

// probeKeys is the written forms and the reading plains the probes are
// looked up by, each once, in probe order.
func probeKeys(pack lang.Pack, hints lemma.Hints, probes []probe) (forms, plains []string) {
	seenForm, seenPlain := map[string]bool{}, map[string]bool{}
	for _, p := range probes {
		if !seenForm[p.term] {
			seenForm[p.term] = true
			forms = append(forms, p.term)
		}
		if pl, ok := readingPlain(pack, hints, p.term); ok && !seenPlain[pl] {
			seenPlain[pl] = true
			plains = append(plains, pl)
		}
	}
	return forms, plains
}

// pick keeps each entry's best match among the store hits of the probes:
// longest source text, then shortest chain; on a tie the first one found
// (probes run shortest prefix first, form hits before reading hits)
// stays. order is the entries in the order they were first found.
func pick(l Lang, probes []probe, byForm, byReading map[string][]lexicon.Entry, kinds []string) ([]int64, map[int64]*match) {
	rules, hints := l.Rules, hintsOf(l.Rules)
	best := map[int64]*match{}
	var order []int64
	consider := func(e lexicon.Entry, p probe, reading, at int) {
		if len(kinds) > 0 && !slices.Contains(kinds, e.Kind) || !hasClass(rules, e, p.class) || !posMatches(e, p.pos) {
			return
		}
		cur := best[e.ID]
		if cur == nil {
			order = append(order, e.ID)
		} else if p.length < cur.probe.length || p.length == cur.probe.length && (p.part && !cur.probe.part ||
			p.part == cur.probe.part && len(p.reasons) >= len(cur.probe.reasons)) {
			// The longer match wins, then a match as the word itself over one as
			// a part of it, then the shorter chain.
			return
		}
		best[e.ID] = &match{entry: e, probe: p, reading: reading, order: at}
	}
	for at, p := range probes {
		for _, e := range byForm[p.term] {
			consider(e, p, -1, at)
		}
		pl, ok := readingPlain(l.Pack, hints, p.term)
		if !ok {
			continue
		}
		for _, e := range byReading[pl] {
			consider(e, p, slices.IndexFunc(e.Readings, func(r lexicon.Reading) bool { return r.Plain == pl }), at)
		}
	}
	return order, best
}

// Prefetch reads into l.Cache what the lookups of every position of text
// (LookupIn with offset 0 on text[i:], both entry kinds: what segmentation
// asks) read from the store — the entries of every probe by written form
// and by reading, which of them are retired, their frequencies and the
// names of their dictionaries — in a few batched statements instead of
// several per position. The lookups then find it all in the cache; their
// results are the same as without it, since the cache memoises reads
// only (a key it lacks is still read).
//
// The request budget is not spent: the probes are built on a copy of
// l.Budget, drawn in text order the way lookups of every position, in
// order, draw on it. Without a cache there is nothing to fill.
//
// Frequencies are read as the lookups read them: a failed frequency read
// is logged, not returned, and ranks without frequencies; since Prefetch
// reads those of the whole text up front, such a failure leaves the whole
// text ranked without them, where the lookups alone would have read them
// again position by position.
func (s Service) Prefetch(ctx context.Context, l Lang, text string) error {
	c := l.Cache
	if c == nil {
		return nil
	}
	runes := []rune(text)
	var budget *Budget
	if l.Budget != nil {
		b := *l.Budget
		budget = &b
	}
	hints := hintsOf(l.Rules)
	windows := make([][]probe, len(runes))
	var forms, plains []string
	seenForm, seenPlain := map[string]bool{}, map[string]bool{}
	words, err := s.prefetchForms(ctx, l, runes, budget, c)
	if err != nil {
		return fmt.Errorf("lookup: prefetch: %w", err)
	}
	wins := make([][]rune, len(runes))
	var hopKeys []string
	seenHop := map[string]bool{}
	elision := lang.ProfileOf(l.Code).Elision
	for i := range runes {
		// In word mode only words are prefetched: a compound's parts are
		// read when a word matches nothing whole.
		if WordMode(l.Code, runes, i) && inWord(runes, i-1, elision) {
			continue
		}
		window, probes, ok := windowProbes(l, runes, i, budget, c, true, false)
		if !ok {
			continue
		}
		wins[i], windows[i] = window, probes
		// And the pieces of a word with an apostrophe of a language with
		// elision (elidedParts: l' and uomo of l'uomo), after the text's
		// windows (no word mode offset of the text).
		if elision && WordMode(l.Code, runes, i) {
			for _, piece := range elidedPieces(l.Code, window) {
				pieces := [][]rune{piece}
				// And the full words of an English clitic (cliticResults: not of n't).
				for _, w := range cliticFull(l.Code, piece) {
					pieces = append(pieces, []rune(w))
				}
				for _, p := range pieces {
					if w, ps, ok := windowProbes(l, p, 0, budget, c, true, true); ok {
						wins, windows = append(wins, w), append(windows, ps)
					}
				}
			}
		}
		if _, ok := words[i]; ok {
			hopKeys = append(hopKeys, indexKeys(l.Code, window, probes)[1:]...)
			// The verb forms a Spanish word may be with its pronouns, and the
			// pronouns (encliticProbes, addEnclitics).
			for _, r := range lang.EncliticReadings(l.Code, string(window)) {
				for _, w := range append([]string{r.Stem}, r.Pronouns...) {
					if k := lemmaforms.Key(l.Code, w); !seenHop[k] {
						seenHop[k] = true
						hopKeys = append(hopKeys, k)
					}
				}
			}
		}
	}
	// The keys of the words' deinflections (forms.go hops), in one more read.
	if len(hopKeys) > 0 {
		if _, err := s.formsOf(ctx, l, hopKeys); err != nil {
			return fmt.Errorf("lookup: prefetch: %w", err)
		}
	}
	for i, probes := range windows {
		if probes == nil {
			continue
		}
		if _, ok := words[i]; ok {
			// Without a budget: Prefetch only reads ahead what the lookups
			// may read (the lookups draw form probes on the request's).
			probes = indexProbes(l, wins[i], probes, c.lemmaForms, nil)
		}
		if WordMode(l.Code, runes, i) {
			probes = cliticProbes(l, wins[i], probes, nil)
		}
		windows[i] = probes
		fs, ps := probeKeys(l.Pack, hints, probes)
		for _, f := range fs {
			if !seenForm[f] {
				seenForm[f] = true
				forms = append(forms, f)
			}
		}
		for _, p := range ps {
			if !seenPlain[p] {
				seenPlain[p] = true
				plains = append(plains, p)
			}
		}
	}
	if len(forms) == 0 {
		return nil
	}
	byForm, err := s.byForm(ctx, l, forms)
	if err != nil {
		return fmt.Errorf("lookup: prefetch: %w", err)
	}
	var byReading map[string][]lexicon.Entry
	if len(plains) > 0 {
		if byReading, err = s.byReadingWord(ctx, l, plains); err != nil {
			return fmt.Errorf("lookup: prefetch: %w", err)
		}
	}

	// The entries the lookups keep, once each, in text order.
	var entries []lexicon.Entry
	seen := map[int64]bool{}
	for _, probes := range windows {
		if probes == nil {
			continue
		}
		order, best := pick(l, probes, byForm, byReading, nil)
		for _, id := range order {
			if !seen[id] {
				seen[id] = true
				entries = append(entries, best[id].entry)
			}
		}
	}

	var unknown []int64
	for _, e := range entries {
		if _, known := c.retired[e.ID]; len(e.Senses) == 0 && !known {
			unknown = append(unknown, e.ID)
		}
	}
	retired, err := s.retiredAmong(ctx, unknown)
	if err != nil {
		return fmt.Errorf("lookup: prefetch: %w", err)
	}
	for _, id := range unknown {
		c.retired[id] = retired[id]
	}
	entries = slices.DeleteFunc(entries, func(e lexicon.Entry) bool { return c.retired[e.ID] })

	for start := 0; start < len(entries); start += prefetchFreqEntries {
		s.cachedFrequencies(ctx, l, entries[start:min(start+prefetchFreqEntries, len(entries))])
	}

	var dicts []int64
	for _, e := range entries {
		for _, sn := range e.Senses {
			if _, known := c.names[sn.DictionaryID]; !known && !slices.Contains(dicts, sn.DictionaryID) {
				dicts = append(dicts, sn.DictionaryID)
			}
		}
	}
	if err := s.loadNames(ctx, c.names, dicts); err != nil {
		return fmt.Errorf("lookup: prefetch: %w", err)
	}
	return nil
}

// prefetchForms reads into c the form index's lemmas of every word of runes
// a lookup reads whole (the words Prefetch prefetches), in one batched read,
// and returns their keys by offset; none without a form index. The budget
// is only read: a spent one gives no word.
func (s Service) prefetchForms(ctx context.Context, l Lang, runes []rune, budget *Budget, c *Cache) (map[int]string, error) {
	if !l.Forms || budget != nil && budget.left <= 0 {
		return nil, nil
	}
	words := map[int]string{}
	var keys []string
	for i := range runes {
		if !WordMode(l.Code, runes, i) || inWord(runes, i-1, lang.ProfileOf(l.Code).Elision) || !wordStart(l.Code, runes[i]) {
			continue
		}
		_, end := WordSpan(l.Code, runes, i)
		words[i] = formKey(l.Code, string(runes[i:end]))
		keys = append(keys, words[i])
	}
	if _, err := s.formsOf(ctx, l, keys); err != nil {
		return nil, err
	}
	return words, nil
}

// inList is n bound-variable placeholders.
func inList(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// retiredAmong reports, of entries that have no active sense, which have
// senses at all (tombstoned ones: the words of an uninstalled
// dictionary), batchKeys ids per statement.
func (s Service) retiredAmong(ctx context.Context, ids []int64) (map[int64]bool, error) {
	retired := map[int64]bool{}
	for start := 0; start < len(ids); start += batchKeys {
		chunk := ids[start:min(start+batchKeys, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT entry_id FROM senses WHERE entry_id IN (`+inList(len(chunk))+`)`, args...)
		if err != nil {
			return nil, fmt.Errorf("lookup: retired entries: %w", err)
		}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, fmt.Errorf("lookup: retired entries: %w", err)
			}
			retired[id] = true
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, fmt.Errorf("lookup: retired entries: %w", err)
		}
	}
	return retired, nil
}

// loadNames adds the names of the dictionaries ids to names, batchKeys
// ids per statement; a dictionary without a name is named by its pack id.
func (s Service) loadNames(ctx context.Context, names map[int64]string, ids []int64) error {
	for start := 0; start < len(ids); start += batchKeys {
		chunk := ids[start:min(start+batchKeys, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.DB.QueryContext(ctx, `SELECT id, name, pack_id FROM dictionaries WHERE id IN (`+inList(len(chunk))+`)`, args...)
		if err != nil {
			return fmt.Errorf("lookup: dictionary names: %w", err)
		}
		for rows.Next() {
			var (
				id           int64
				name, packID string
			)
			if err := rows.Scan(&id, &name, &packID); err != nil {
				rows.Close()
				return fmt.Errorf("lookup: dictionary names: %w", err)
			}
			if name == "" {
				name = packID
			}
			names[id] = name
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return fmt.Errorf("lookup: dictionary names: %w", err)
		}
	}
	return nil
}
