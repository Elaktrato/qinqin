package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
)

// cliticVerbForms are the verb forms the clitic rules lead a word with a
// hyphen to (Dá-me: dá; dar-lhe-ei: darei), lower case.
func cliticVerbForms(t *lemma.Table, word string) []string {
	var out []string
	for _, c := range t.Deinflect(strings.ToLower(word)) {
		if t.ClassMatches(c.Class, []string{"verb"}) && !slices.Contains(out, c.Form) {
			out = append(out, c.Form)
		}
	}
	return out
}

// Further filter steps of the filed packs, after filterLanguage's.
const (
	stepFiledCoverage = "words the form index does not know"
	stepFiledNoWord   = "no word that files"
	stepFiledSkip     = "skip list (teacher review)"
	stepFiledHeld     = "a word held for the teacher review (heldWords)"
)

// filedSentence is a sentence that passed the text filters of at
// least one pack, with what the filing found.
type filedSentence struct {
	tokens   []wordToken
	words    []entryWord // the entries it is filed under, in sentence order
	held     []entryWord // the heldWords entries it would be filed under: the whole sentence goes to the review only
	coverage float64
	variety  varietyResult // the variety filter's finding (Portuguese)
}

// filedPack is one pack's result.
type filedPack struct {
	rules    FiledPack
	read     int
	drops    *counter
	filtered int
	groups   []filedGroup
	held     []filedGroup // the groups of the sentences with a held word, under all their words: in the review sample, not in the pack
	bundled  []*candidate // every sentence in some group, by id
}

type filedGroup struct {
	word      entryWord
	sentences []*candidate
}

// filedRun is the whole run: both packs and the filing statistics.
type filedRun struct {
	cfg       filedConfig
	words     *wordIndex
	forms     *formIndex
	packs     []*filedPack
	links     map[linkKind]int     // words by what the filing found
	ambiguous map[string]int       // "word: lemma, lemma" → count
	homograph map[string]int       // keys → count
	noWord    map[string]int       // lemma → count
	unknown   map[string]int       // word → count
	frequency map[string]int       // entry key → sentences filed under it (before the cap and the skip list)
	byKey     map[string]entryWord // every entry filed under
	skips     []skipLine           // the skip list
	skipUsed  map[int]bool         // skip lines that matched a sentence
	sentences map[int64]*filedSentence
	text      map[int64]string // the sentences' text (the variety report)
	tagCounts map[string]int   // tags that may name a variety → sentences of the language with them
	topicTags map[int64]string // sentences with a bare country tag (brazil, portugal): the tag (rules round 4)
}

// buildFiled reads the files, filters, files and writes the language's
// packs and the reports.
func buildFiled(c filedConfig) error {
	if err := c.checkLicencePage(); err != nil {
		return err
	}
	rr := c.lang.section(c.Rules)
	if rr == nil {
		return fmt.Errorf("the rules have no %s section", c.lang.code)
	}
	skips, err := readSkipList(c.Skip, rr)
	if err != nil {
		return err
	}
	var trans []string
	for _, p := range rr.Packs {
		trans = append(trans, p.Translation)
	}
	fmt.Fprintf(c.Log, "reading the Tatoeba files\n")
	ex, err := readExport(c.opener(), []string{rr.Tatoeba}, trans)
	if err != nil {
		return err
	}
	run := &filedRun{
		cfg: c, links: map[linkKind]int{}, ambiguous: map[string]int{}, homograph: map[string]int{}, noWord: map[string]int{},
		unknown: map[string]int{}, frequency: map[string]int{}, byKey: map[string]entryWord{}, skips: skips, skipUsed: map[int]bool{},
		sentences: map[int64]*filedSentence{}, text: map[int64]string{}, tagCounts: map[string]int{}, topicTags: map[int64]string{},
	}
	if run.words, err = loadWords(c.Words, c.lang); err != nil {
		return err
	}
	if c.lang.pieces && c.table == nil {
		if run.words.joined, err = loadJoinedForms(c.Forms, c.lang.code); err != nil {
			return err
		}
	}

	// The text filters of each pack (its translation language).
	lr := LangRules{Tatoeba: rr.Tatoeba, MinRunes: rr.MinRunes, MaxRunes: rr.MaxRunes, DenyWords: rr.DenyWords}
	kept := map[string][]*candidate{}
	for _, p := range rr.Packs {
		rules := c.Rules
		rules.TranslationLanguage = p.Translation
		rules.DropTags = append(slices.Clone(c.Rules.DropTags), rr.DropTags...)
		list, read, drops := filterLanguage(ex, rules, lr)
		kept[p.PackID] = list
		run.packs = append(run.packs, &filedPack{rules: p, read: read, drops: drops, filtered: len(list)})
		for _, cand := range list {
			if run.sentences[cand.s.ID] == nil {
				run.sentences[cand.s.ID] = &filedSentence{tokens: joinPieces(splitWords(cand.s.Text, c.lang), c.lang, run.words)}
				run.text[cand.s.ID] = cand.s.Text
			}
		}
	}

	// Names are told from common words by every sentence of the language read, the
	// filtered-out ones too (more evidence, nothing shown).
	names := newNameCounts()
	need := map[string]bool{}
	for _, s := range ex.sentences {
		if s.Lang != rr.Tatoeba {
			continue
		}
		toks := joinPieces(splitWords(s.Text, c.lang), c.lang, run.words)
		names.add(toks)
		if fs := run.sentences[s.ID]; fs != nil {
			for i, t := range fs.tokens {
				need[t.key] = true
				if c.clitics != nil && strings.ContainsAny(t.text, "-\u2011") {
					fs.tokens[i].verbForms = cliticVerbForms(c.clitics, t.text)
					for _, f := range fs.tokens[i].verbForms {
						need[lemmaforms.Key(c.lang.code, f)] = true
					}
				}
			}
		}
		if c.lang.variety != nil {
			for _, t := range ex.tags[s.ID] {
				if c.lang.variety.varietyTag(t) {
					run.tagCounts[t]++
				}
				if topicTags[normTag(t)] {
					run.topicTags[s.ID] = t
					if run.text[s.ID] == "" {
						run.text[s.ID] = s.Text
					}
				}
			}
		}
	}
	if c.table != nil {
		fmt.Fprintf(c.Log, "leading %d distinct words to their headwords with the lemma rules\n", len(need))
		run.forms = tableForms(c.table, c.tablePack, run.words, need)
	} else {
		fmt.Fprintf(c.Log, "reading the form index for %d distinct words\n", len(need))
		if run.forms, err = loadForms(c.Forms, c.lang.code, need); err != nil {
			return err
		}
	}
	skipWords := map[string]bool{}
	for _, w := range rr.SkipWords {
		skipWords[w] = true
	}
	linker := &wordLinker{forms: run.forms, words: run.words, names: names, rules: rr, skip: skipWords, headwords: c.lang.headwords, held: map[string]bool{}, table: c.table}
	for _, w := range rr.HeldWords {
		linker.held[w] = true
	}
	if rr.Context != nil {
		linker.context = newContextLinker(rr.Context, run.words)
	}
	var vf *varietyFilter
	if c.lang.variety != nil {
		vf = newVarietyFilter(rr.Variety, c.lang.variety, linker)
	}
	for _, id := range sortedIDs(run.sentences) {
		s := run.sentences[id]
		known := 0
		for i, t := range s.tokens {
			w, how, detail := linker.link(s.tokens, i)
			run.links[how]++
			switch how {
			case linkHeld:
				known++
				if !slices.ContainsFunc(s.held, func(o entryWord) bool { return o.key == w.key }) {
					s.held = append(s.held, w)
				}
				run.byKey[w.key] = w
			case linkFiled:
				known++
				if !slices.ContainsFunc(s.words, func(o entryWord) bool { return o.key == w.key }) {
					s.words = append(s.words, w)
				}
				run.byKey[w.key] = w
			case linkName, linkSkipWord:
				known++
			case linkAmbiguous:
				known++
				run.ambiguous[t.key+": "+strings.Join(detail, ", ")]++
			case linkNoWord:
				known++
				run.noWord[detail[0]]++
			case linkHomograph:
				known++
				run.homograph[strings.Join(detail, " ")]++
			case linkUnknown:
				run.unknown[t.key]++
			}
		}
		if len(s.tokens) > 0 {
			s.coverage = float64(known) / float64(len(s.tokens))
		}
		if vf != nil {
			s.variety = vf.check(ex.tags[id], run.text[id], s.tokens)
		}
		// How often a word is met: the sentences filed under it, before
		// the cap and the skip list (ranks the review sample).
		if s.coverage >= rr.MinCoverage && s.variety.mark == "" {
			for _, w := range s.words {
				run.frequency[w.key]++
			}
		}
	}

	// File each pack's sentences under their words, shortest first.
	for _, p := range run.packs {
		run.file(p, kept[p.rules.PackID])
	}
	if err := run.writePacks(); err != nil {
		return err
	}
	return run.writeReports()
}

// file groups a pack's sentences under their words: the coverage rule, the
// skip list, then at most maxPerWord a word, shortest first (then a native
// owner, then the lower id).
func (r *filedRun) file(p *filedPack, list []*candidate) {
	rr := r.cfg.lang.section(r.cfg.Rules)
	steps := []string{stepFiledCoverage}
	if r.cfg.lang.variety != nil {
		steps = append(steps, r.cfg.lang.variety.marks...)
	}
	steps = append(steps, stepFiledNoWord, stepFiledSkip)
	if len(rr.HeldWords) > 0 {
		steps = append(steps, stepFiledHeld)
	}
	for _, step := range steps {
		p.drops.add(step, 0)
	}
	byKey, heldKey := map[string][]*candidate{}, map[string][]*candidate{}
	for _, c := range list {
		s := r.sentences[c.s.ID]
		if s.coverage < rr.MinCoverage || len(s.tokens) == 0 {
			p.drops.add(stepFiledCoverage, 1)
			continue
		}
		if s.variety.mark != "" {
			p.drops.add(s.variety.mark, 1)
			continue
		}
		if len(s.held) > 0 {
			// A held word holds the whole sentence: the review sample lists
			// it under every word, no pack shows it (rules round 3).
			for _, w := range append(slices.Clone(s.held), s.words...) {
				if !r.skipped(c.s.ID, w.key, p.rules.gloss()) {
					heldKey[w.key] = append(heldKey[w.key], c)
				}
			}
			p.drops.add(stepFiledHeld, 1)
			continue
		}
		filed := false
		for _, w := range s.words {
			if r.skipped(c.s.ID, w.key, p.rules.gloss()) {
				continue
			}
			byKey[w.key] = append(byKey[w.key], c)
			filed = true
		}
		if !filed {
			if len(s.words) > 0 {
				p.drops.add(stepFiledSkip, 1)
			} else {
				p.drops.add(stepFiledNoWord, 1)
			}
		}
	}
	p.groups = r.groups(byKey)
	p.held = r.groups(heldKey)
	inPack := map[int64]*candidate{}
	for _, g := range p.groups {
		for _, c := range g.sentences {
			inPack[c.s.ID] = c
		}
	}
	for _, c := range inPack {
		p.bundled = append(p.bundled, c)
	}
	slices.SortFunc(p.bundled, func(a, b *candidate) int { return compareID(a.s.ID, b.s.ID) })
}

// groups are the word groups of byKey: at most maxPerWord sentences a word,
// those with fewer rankLower phrases first (Portuguese: você, em um; rules
// round 4), then shortest first (then a native owner, then the lower id).
func (r *filedRun) groups(byKey map[string][]*candidate) []filedGroup {
	lower := func(c *candidate) int {
		if s := r.sentences[c.s.ID]; s != nil {
			return len(s.variety.lower)
		}
		return 0
	}
	var out []filedGroup
	for _, key := range sortedKeys(byKey) {
		cs := byKey[key]
		slices.SortStableFunc(cs, func(a, b *candidate) int {
			switch {
			case lower(a) != lower(b):
				return lower(a) - lower(b)
			case a.runes != b.runes:
				return a.runes - b.runes
			case a.native != b.native:
				if a.native {
					return -1
				}
				return 1
			case a.s.ID < b.s.ID:
				return -1
			case a.s.ID > b.s.ID:
				return 1
			}
			return 0
		})
		if len(cs) > r.cfg.Rules.MaxPerWord {
			cs = cs[:r.cfg.Rules.MaxPerWord]
		}
		out = append(out, filedGroup{word: r.byKey[key], sentences: cs})
	}
	return out
}

func compareID(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func sortedIDs[V any](m map[int64]V) []int64 {
	ids := make([]int64, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// skipLine is one line of the skip list: a Tatoeba sentence left out
// under one word (its entry key) or every word ("*"), in one pack ("en",
// "de") or both ("*"), with the reason.
type skipLine struct {
	line             int
	id               int64
	key, pack, cause string
}

// skipped reports whether the skip list leaves the sentence out under the
// word in the pack, and records the lines that matched.
func (r *filedRun) skipped(id int64, key, pack string) bool {
	hit := false
	for _, s := range r.skips {
		if s.id == id && (s.key == "*" || s.key == key) && (s.pack == "*" || s.pack == pack) {
			r.skipUsed[s.line] = true
			hit = true
		}
	}
	return hit
}

// readSkipList reads the skip list: "#" lines are comments; every other
// line is id, entry key or "*", pack ("en", "de" … or "*") and the reason,
// tab separated. A missing file is an empty list.
func readSkipList(file string, rr *FiledRules) ([]skipLine, error) {
	f, err := os.Open(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	packs := map[string]bool{"*": true}
	for _, p := range rr.Packs {
		packs[p.gloss()] = true
	}
	var out []skipLine
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return nil, fmt.Errorf("%s line %d: %d columns, want 4 (id, entry key or *, pack or *, reason)", file, n, len(cols))
		}
		id, err := strconv.ParseInt(cols[0], 10, 64)
		switch {
		case err != nil || id <= 0:
			return nil, fmt.Errorf("%s line %d: %q is not a Tatoeba sentence id", file, n, cols[0])
		case strings.TrimSpace(cols[1]) == "":
			return nil, fmt.Errorf("%s line %d: no entry key (write * for every word)", file, n)
		case !packs[cols[2]]:
			return nil, fmt.Errorf("%s line %d: pack %q is not one of the rules' (en, de …) or *", file, n, cols[2])
		case strings.TrimSpace(cols[3]) == "" || utf8.RuneCountInString(cols[3]) > 500:
			return nil, fmt.Errorf("%s line %d: a reason of 1 to 500 characters is required", file, n)
		}
		out = append(out, skipLine{line: n, id: id, key: cols[1], pack: cols[2], cause: cols[3]})
	}
	return out, sc.Err()
}
