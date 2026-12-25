package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
)

// How a sentence's words are filed (Russian #720, European Portuguese #744;
// the examples are Russian): each word is looked up
// in the ru-forms index by its folded form (lemmaforms.Key: lower case,
// stress marks stripped, ё as е) and filed under the ru-words entry of its
// lemma, by the entry key. Only a word that leads to one entry is filed:
//
//   - rows whose form keeps the word's ё (or е) as written win over the
//     folded ones (всё is the neuter of весь and the word всё, все only the
//     plural of весь);
//   - of several lemmas, the one written as the word itself wins (мой is the
//     pronoun, not the imperative of мыть; три the number); several still
//     (стали: сталь and стать) is ambiguous and not filed;
//   - a lemma with no ru-words entry of its part of speech (an OpenCorpora
//     lemma) is not filed, nor one with several (за́мок and замо́к, which
//     unstressed text cannot tell apart);
//   - a name (Том) is not filed under the common word it spells (том).
//
// A wrong example teaches a wrong word; a missing one costs nothing (the
// plan's ruling 8.5 for stress marks, applied to filing).

// entryWord is one words pack entry a sentence can be filed under.
type entryWord struct {
	key, written, stressed, pos string
	variety                     string // pt-words' attr variety: PT, BR, pre1990 or ""
	spelling                    string // pt-words' attr spelling: today's spelling of a variety BR or pre1990 entry
	level                       int    // ko-words' attr level as levelRank: 0 beginner … 3 none
}

// wordIndex is the words packs' entries by written form and part of speech.
type wordIndex struct {
	byLemma   map[string][]entryWord // written + "\t" + pos
	headwords map[string][]formRow   // lower-cased written form → its entries as form rows (lemma, pos)
	nominal   map[string]nominal     // written + "\t" + pos → a noun's or adjective's gender and number (Portuguese)
	packs     []string               // "<id> <version>" of each words pack
	language  string
	joined    map[string]bool // keys of the forms written with a hyphen or an apostrophe (French: joinPieces)
}

// loadWords reads the dictionary.json of each words pack (ru-words, and
// ru-words-wiktionary when built; pt-words).
func loadWords(dirs []string, l *filedLang) (*wordIndex, error) {
	language := l.code
	w := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, nominal: map[string]nominal{}, language: language}
	for _, dir := range dirs {
		var m struct {
			ID, Version, Language, Type string
		}
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != language || m.Type != "dictionary" {
			return nil, fmt.Errorf("%s: not a dictionary pack of language %s", dir, language)
		}
		var f struct {
			Entries []struct {
				Written  string   `json:"written"`
				Key      string   `json:"key"`
				Kind     string   `json:"kind"`
				POS      []string `json:"pos"`
				Readings []struct {
					Type  string `json:"type"`
					Value string `json:"value"`
				} `json:"readings"`
				Attrs struct {
					Variety  string `json:"variety"`
					Grammar  string `json:"grammar"`
					Spelling string `json:"spelling"`
					Level    string `json:"level"`
				} `json:"attrs"`
			} `json:"entries"`
		}
		if err := readJSON(filepath.Join(dir, "dictionary.json"), &f); err != nil {
			return nil, err
		}
		for _, e := range f.Entries {
			if e.Kind != "word" || e.Key == "" || e.Written == "" || len(e.POS) == 0 {
				continue
			}
			rw := entryWord{key: e.Key, written: e.Written, pos: e.POS[0], variety: e.Attrs.Variety, spelling: e.Attrs.Spelling, level: levelRank(e.Attrs.Level)}
			if l.stress {
				rw.stressed = e.Written
				for _, r := range e.Readings {
					if r.Type == "stress" && r.Value != "" {
						rw.stressed = r.Value
						break
					}
				}
			}
			k := rw.written + "\t" + rw.pos
			if n, ok := readNominal(e.Attrs.Grammar); ok {
				if o, seen := w.nominal[k]; seen && o != n {
					n = nominal{uniform: true} // entries that differ: either gender
				}
				w.nominal[k] = n
			}
			if !slices.ContainsFunc(w.byLemma[k], func(o entryWord) bool { return o.key == rw.key }) {
				w.byLemma[k] = append(w.byLemma[k], rw)
			}
			hk := lemmaforms.Key(language, rw.written)
			if hr := (formRow{form: rw.written, lemma: rw.written, pos: rw.pos}); !slices.Contains(w.headwords[hk], hr) {
				w.headwords[hk] = append(w.headwords[hk], hr)
			}
		}
		w.packs = append(w.packs, m.ID+" "+m.Version)
	}
	return w, nil
}

func readJSON(file string, v any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}

// formRow is what the filing needs of a forms.tsv line: its form, lemma,
// part of speech and grammemes (GER marks a Portuguese gerund); steps are
// the lemma rules that lead the form to the lemma (lemmaTable languages).
type formRow struct {
	form, lemma, pos, tags string
	steps                  int
}

// formIndex is the part of the form index the sentences need: the rows of
// every folded form that occurs in them.
type formIndex struct {
	byKey map[string][]formRow
	packs []string // "<id> <version>"
	rows  int      // rows read
}

// loadForms scans each form index pack (forms.tsv.gz or forms.tsv) and
// keeps the rows whose folded form is in need (the whole index has
// millions of rows; the sentences use a small part).
func loadForms(dirs []string, language string, need map[string]bool) (*formIndex, error) {
	f := &formIndex{byKey: map[string][]formRow{}}
	for _, dir := range dirs {
		var m struct{ ID, Version, Language, Type string }
		if err := readJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
			return nil, err
		}
		if m.Language != language || m.Type != lemmaforms.Type {
			return nil, fmt.Errorf("%s: not a %s pack of language %s", dir, lemmaforms.Type, language)
		}
		r, err := openForms(dir)
		if err != nil {
			return nil, err
		}
		_, err = lemmaforms.Scan(language, r, func(row lemmaforms.Row) error {
			f.rows++
			k := lemmaforms.Key(language, row.Form)
			if need[k] {
				fr := formRow{form: row.Form, lemma: row.Lemma, pos: row.POS, tags: strings.Join(row.Tags, ",")}
				if !slices.Contains(f.byKey[k], fr) {
					f.byKey[k] = append(f.byKey[k], fr)
				}
			}
			return nil
		})
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		f.packs = append(f.packs, m.ID+" "+m.Version)
	}
	return f, nil
}

func openForms(dir string) (io.ReadCloser, error) {
	if fh, err := os.Open(filepath.Join(dir, lemmaforms.FileGz)); err == nil {
		gz, err := gzip.NewReader(fh)
		if err != nil {
			fh.Close()
			return nil, fmt.Errorf("%s/%s: %w", dir, lemmaforms.FileGz, err)
		}
		return multiCloser{gz, func() { fh.Close() }}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return os.Open(filepath.Join(dir, lemmaforms.File))
}

// wordToken is one word of a sentence.
type wordToken struct {
	text    string // as written
	key     string // lemmaforms.Key
	initial bool   // the sentence's first word
	capital bool   // written with a capital
	letters bool   // letters of the language's script (and inner hyphens, stress marks) only
	// start: the first word, or a word with a capital after . ! ? … : or
	// an opening quotation mark (a quotation mark or dash may stand
	// between); pause: a punctuation mark stands between the word and the
	// one before it.
	start, pause bool
	// verbForms are, for a word with a hyphen, the verb forms the clitic
	// rules lead it to (chama-se: chama; dar-lhe-ei: darei), set by the
	// build of a language with clitic rules.
	verbForms []string
	// verbFirst: the first piece of a French word joined by hyphens to a
	// pronoun after it (laisse-moi: laisse), a verb when it can be one
	// (joinPieces).
	verbFirst bool
	// pronounPiece: a pronoun after that verb (laisse-moi: moi; dis-le: le,
	// not the article), a pronoun when it can be one.
	pronounPiece bool
	// imperative: that verb before an object pronoun (suis-moi, vis-la), an
	// imperative: rows tagged impr when it has any (suivre's suis, not être's).
	imperative bool
}

// splitWords splits a sentence into its words: runs of letters and
// combining marks, with a hyphen between two letters kept inside
// (по-русски, кто-нибудь).
func splitWords(text string, l *filedLang) []wordToken {
	rs := []rune(text)
	isWord := func(c rune) bool { return unicode.IsLetter(c) || unicode.Is(unicode.Mn, c) }
	var out []wordToken
	boundary, pause := false, false
	for i := 0; i < len(rs); {
		if !isWord(rs[i]) {
			switch rs[i] {
			case '.', '!', '?', '…', ':', '"', '«', '“', '„':
				boundary, pause = true, true
			case ',', ';', '(', ')', '»', '”', '—', '–':
				pause = true
			}
			i++
			continue
		}
		j := i
		for j < len(rs) && (isWord(rs[j]) || (rs[j] == '-' || rs[j] == '\u2011') && j+1 < len(rs) && isWord(rs[j+1]) && j > i) {
			j++
		}
		w := string(rs[i:j])
		if l.contractions {
			if read, end, ok := contraction(rs, i, j); ok {
				w, j = read, end
			}
		}
		if l.elision != nil && j < len(rs) && (rs[j] == '\'' || rs[j] == '’') {
			if j+1 < len(rs) && isWord(rs[j+1]) || l.elision.finals[strings.ToLower(w)] {
				w, j = w+"'", j+1
			}
		}
		t := wordToken{text: w, key: lemmaforms.Key(l.code, w), initial: len(out) == 0, capital: unicode.IsUpper(rs[i]), letters: true, pause: pause}
		t.start = t.initial || boundary && t.capital
		boundary, pause = false, false
		for _, c := range w {
			if unicode.IsLetter(c) && !l.letter(c) {
				t.letters = false
			}
		}
		out = append(out, t)
		i = j
	}
	return out
}

// nameCounts counts, for each folded word, how often it is written with a
// capital inside a sentence (never the first word of a sentence, nor a
// capital after . ! ? … :, where any word has one), to tell names (Том,
// Мэри) from common words.
type nameCounts struct {
	capital, all map[string]int
}

func newNameCounts() *nameCounts {
	return &nameCounts{capital: map[string]int{}, all: map[string]int{}}
}

func (n *nameCounts) add(tokens []wordToken) {
	for _, t := range tokens {
		if t.start {
			continue // the first word, or a capital after . ! ? (Ti odio after Vattene!)
		}
		n.all[t.key]++
		if t.capital {
			n.capital[t.key]++
		}
	}
}

// isName reports a word that is a name. Inside a sentence a capital says
// it (Russian writes only names with one there); the first word of a
// sentence (or a capital after . ! ? … :) is a name when, inside sentences, its form is written with a
// capital at least share of the time, seen there at least minCount times
// (Том читает: Том is Tom wherever else it occurs).
func (n *nameCounts) isName(t wordToken, share float64, minCount int) bool {
	if !t.start {
		return t.capital
	}
	all := n.all[t.key]
	return all >= minCount && float64(n.capital[t.key]) >= share*float64(all)
}

// common reports a word written with a capital in at most share of its
// sightings inside sentences, seen at least minCount times; never when share
// is 0 (commonShare unset).
func (n *nameCounts) common(t wordToken, share float64, minCount int) bool {
	all := n.all[t.key]
	return share > 0 && all >= minCount && float64(n.capital[t.key]) <= share*float64(all)
}

// linkKind is what the filing found for one word of a sentence.
type linkKind int

const (
	linkFiled     linkKind = iota // one entry
	linkName                      // a name: known, not filed
	linkUnknown                   // not in the index
	linkAmbiguous                 // several lemmas
	linkNoWord                    // the lemma has no ru-words entry
	linkHomograph                 // the lemma has several ru-words entries of its part of speech
	linkSkipWord                  // the lemma is one of the rules' skipWords
	linkHeld                      // the lemma is one of the rules' heldWords: filed for the review only
)

// wordLinker files words: the form index, the words and the names.
type wordLinker struct {
	forms *formIndex
	words *wordIndex
	names *nameCounts
	rules *FiledRules
	skip  map[string]bool
	// headwords: a word spelled like a headword is a form of it (pt-forms
	// holds no row for the lemma itself).
	headwords bool
	// context tells a verb form from another word spelled the same
	// (Portuguese; context.go); held are the rules' heldWords.
	context *contextLinker
	held    map[string]bool
	// table ranks the readings of a lemmaTable language (korean_link.go).
	table *lemma.Table
}

// linkRows are the form rows a word may be, after the name and exact-form
// rules; how is linkName or linkUnknown when there are none to file by.
// A word the index does not know is tried as a headword (when the language
// asks) and then through its clitic verb forms (verbForms: verbs only).
func (l *wordLinker) linkRows(t wordToken) ([]formRow, linkKind) {
	if !t.letters {
		return nil, linkUnknown
	}
	rows := l.forms.byKey[t.key]
	if l.headwords {
		rows = append(slices.Clone(rows), l.words.headwords[t.key]...)
	}
	if len(rows) == 0 && len(t.verbForms) > 0 {
		for _, f := range t.verbForms {
			k := lemmaforms.Key(l.words.language, f)
			for _, r := range append(slices.Clone(l.forms.byKey[k]), l.words.headwords[k]...) {
				if r.pos == "verb" && !slices.Contains(rows, r) {
					rows = append(rows, r)
				}
			}
		}
	}
	proper := func(r formRow) bool { return unicode.IsUpper([]rune(r.lemma)[0]) }
	if l.names.isName(t, l.rules.NameShare, l.rules.NameMinCount) {
		// A name is filed only under a proper noun of the dictionary
		// (Москве under Москва), never under the common word it spells,
		// nor under an abbreviation when it is not written in capitals
		// (Meg is not MEG).
		abbreviation := func(r formRow) bool { return allCaps(r.lemma) && !allCaps(t.text) }
		if rows = slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return !proper(r) || abbreviation(r) }); len(rows) == 0 {
			return nil, linkName
		}
	} else if common := slices.DeleteFunc(slices.Clone(rows), proper); len(common) > 0 &&
		(!t.capital || t.start && l.names.common(t, l.rules.CommonShare, l.rules.NameMinCount)) {
		// вера written small is the word, not the name Вера; so is a word
		// that starts a sentence and is nearly always written small inside
		// sentences (commonShare: French Cette, not the town Cette).
		rows = common
	}
	if !allCaps(t.text) {
		// Ti, Se, So at the start of a sentence are ti, se, so, never the
		// abbreviations TI, SE, SO, which only a word in capitals spells.
		if spelled := slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return allCaps(r.lemma) }); len(spelled) > 0 {
			rows = spelled
		}
	}
	if len(rows) == 0 {
		return nil, linkUnknown
	}
	if l.table != nil {
		return rows, linkFiled // ranked in link
	}
	written := strings.ToLower(l.plain(t.text))
	if exact := slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return strings.ToLower(r.form) != written }); len(exact) > 0 {
		rows = exact
	}
	return rows, linkFiled
}

// allCaps reports a word of two letters or more written only in capitals
// (TI, CD-ROM).
func allCaps(s string) bool {
	upper := 0
	for _, r := range s {
		if unicode.IsLower(r) || unicode.IsLetter(r) && !unicode.IsUpper(r) {
			return false // 한국: a script without capitals has none
		}
		if unicode.IsUpper(r) {
			upper++
		}
	}
	return upper > 1
}

// plain is a word as written without its stress or accent marks (Russian
// stress; Lithuanian accents: Vaĩkas is vaikas).
func (l *wordLinker) plain(s string) string {
	return lang.StripReading(l.words.language, lang.StripStress(s))
}

// pair is a lemma and its part of speech, one reading of a word.
type pair struct{ lemma, pos string }

// link files toks[i]: the entry it is filed under (when linkFiled or
// linkHeld) and what was found; for an ambiguous word, its lemmas.
func (l *wordLinker) link(toks []wordToken, i int) (entryWord, linkKind, []string) {
	t := toks[i]
	rows, how := l.linkRows(t)
	if t.imperative {
		if impr := slices.DeleteFunc(slices.Clone(rows), func(r formRow) bool { return !slices.Contains(strings.Split(r.tags, ","), "impr") }); len(impr) > 0 {
			rows = impr
		}
	}
	if how != linkFiled {
		return entryWord{}, how, nil
	}
	written := strings.ToLower(l.plain(t.text))
	pairsOf := func(rows []formRow) []pair {
		var pairs []pair
		for _, r := range rows {
			if p := (pair{r.lemma, r.pos}); !slices.Contains(pairs, p) {
				pairs = append(pairs, p)
			}
		}
		return pairs
	}
	pairs := pairsOf(rows)
	if len(l.rules.RareLemmas) > 0 && len(pairs) > 1 {
		// A rare verb whose forms a common one shares (saurer: saura, saurais)
		// never takes them from it.
		pairs = slices.DeleteFunc(pairs, func(p pair) bool {
			common, rare := l.rules.RareLemmas[p.lemma]
			return rare && slices.ContainsFunc(pairs, func(q pair) bool { return q.lemma == common })
		})
	}
	if toks[i].verbFirst && slices.ContainsFunc(pairs, func(p pair) bool { return p.pos == "verb" }) {
		pairs = slices.DeleteFunc(pairs, func(p pair) bool { return p.pos != "verb" })
	}
	if toks[i].pronounPiece && slices.ContainsFunc(pairs, func(p pair) bool { return p.pos == "pronoun" }) {
		pairs = slices.DeleteFunc(pairs, func(p pair) bool { return p.pos != "pronoun" })
	}
	if l.rules.StandardFirst && len(pairs) > 1 {
		// A regional word or another spelling (French a, the regional elle;
		// connaitre beside connaître) never takes a form a standard word has.
		if std := slices.DeleteFunc(slices.Clone(pairs), l.secondary); len(std) > 0 {
			pairs = std
		}
	}
	ambiguous := func() (entryWord, linkKind, []string) {
		var lemmas []string
		for _, p := range pairs {
			lemmas = append(lemmas, p.lemma+" ("+p.pos+")")
		}
		return entryWord{}, linkAmbiguous, lemmas
	}
	// preferred keeps the readings of the part of speech preferReadings
	// names for the word, when it has some; ok false when it names none.
	preferred := func(pairs []pair) ([]pair, bool) {
		want, named := l.rules.PreferReadings[written]
		if !named {
			return pairs, false
		}
		kept := slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return p.pos != want })
		if len(kept) == 0 {
			return pairs, false
		}
		return kept, true
	}
	verb := func(p pair) bool { return p.pos == "verb" }
	pronoun := func(p pair) bool { return p.pos == "pronoun" }
	switch {
	case l.context != nil && l.context.articleOrPronoun[written] && slices.ContainsFunc(pairs, pronoun):
		// lo, la, los, las: told by the word after them (context.go).
		switch l.nextIsVerb(toks, i) {
		case verbOnly:
			pairs = slices.DeleteFunc(pairs, func(p pair) bool { return !pronoun(p) })
		case verbNever:
			kept := slices.DeleteFunc(slices.Clone(pairs), pronoun)
			if len(kept) == 0 {
				return ambiguous() // a pronoun alone before a word that is no verb
			}
			pairs = kept
		default:
			var ok bool
			if pairs, ok = preferred(pairs); !ok {
				return ambiguous()
			}
		}
	case l.context != nil && slices.ContainsFunc(pairs, verb) && slices.ContainsFunc(pairs, func(p pair) bool { return !verb(p) }):
		// A verb form spelled like another word is told by the word
		// before it, or not filed (context.go), unless preferReadings
		// names the reading to take among those left.
		// Two readings that both fit (o seguro: the noun and the
		// adjective) are not filed either.
		// preferReadings chooses among what the context left: never a
		// reading it ruled out (un dicho: not decir).
		told := pairsOf(l.context.decide(toks, i, rows))
		if len(told) == 0 {
			told = pairs
		}
		if len(told) > 1 {
			var ok bool
			if told, ok = preferred(told); !ok {
				return ambiguous()
			}
		}
		pairs = told
	}
	if pref, ok := l.rules.PreferLemmas[written]; ok && len(pairs) > 1 {
		if chosen := slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return p.lemma != pref }); len(chosen) > 0 {
			pairs = chosen
		}
	}
	if len(pairs) > 1 && l.table != nil {
		pairs = l.rankFirst(rows, pairs)
	} else {
		named := false
		if len(pairs) > 1 {
			pairs, named = preferred(pairs)
		}
		if l.rules.VerbHeadwordFirst && !named && len(pairs) > 1 {
			// An infinitive is the verb's (dire, voir), not a noun or adverb
			// written alike, unless preferReadings says otherwise.
			if inf := slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return p.pos != "verb" || strings.ToLower(p.lemma) != written }); len(inf) > 0 {
				pairs = inf
			}
		}
		if len(pairs) > 1 {
			if same := slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return strings.ToLower(p.lemma) != written }); len(same) > 0 {
				pairs = same
			}
		}
	}
	if len(pairs) > 1 && len(l.rules.PreferPOS) > 0 {
		pairs = preferPOS(pairs, l.rules.PreferPOS, func(p pair) string { return p.pos })
	}
	if len(pairs) > 1 {
		return ambiguous()
	}
	p := pairs[0]
	if l.skip[p.lemma] {
		return entryWord{}, linkSkipWord, nil
	}
	ws := l.words.byLemma[p.lemma+"\t"+p.pos]
	if len(ws) > 1 && l.table != nil {
		ws = basicFirst(ws)
	}
	switch len(ws) {
	case 0:
		return entryWord{}, linkNoWord, []string{p.lemma + " (" + p.pos + ")"}
	case 1:
		if l.held[p.lemma] {
			return ws[0], linkHeld, nil
		}
		return ws[0], linkFiled, nil
	default:
		if l.rules.FirstHomograph {
			if i := slices.IndexFunc(ws, func(w entryWord) bool { return w.key == p.lemma+"|"+p.pos }); i >= 0 {
				if l.held[p.lemma] {
					return ws[i], linkHeld, nil
				}
				return ws[i], linkFiled, nil
			}
		}
		var keys []string
		for _, w := range ws {
			keys = append(keys, w.key)
		}
		return entryWord{}, linkHomograph, keys
	}
}

// nextVerb is what the word after a word can be: only a verb, never a verb,
// either, or unknown (none, past a punctuation mark, or not known).
type nextVerb int

const (
	verbUnknown nextVerb = iota
	verbOnly
	verbNever
	verbEither
)

// nextIsVerb tells whether toks[i+1] can be a verb, by its form rows.
func (l *wordLinker) nextIsVerb(toks []wordToken, i int) nextVerb {
	if i+1 >= len(toks) || toks[i+1].pause {
		return verbUnknown
	}
	rows, how := l.linkRows(toks[i+1])
	if how != linkFiled {
		return verbUnknown
	}
	verbs := 0
	for _, r := range rows {
		if r.pos == "verb" {
			verbs++
		}
	}
	switch verbs {
	case len(rows):
		return verbOnly
	case 0:
		return verbNever
	}
	return verbEither
}

// preferPOS keeps, of several readings, the one whose part of speech comes
// first in order, when no other reading has that part of speech; else it
// returns them all.
func preferPOS[T any](xs []T, order []string, pos func(T) string) []T {
	for _, want := range order {
		var hit []T
		for _, x := range xs {
			if pos(x) == want {
				hit = append(hit, x)
			}
		}
		switch len(hit) {
		case 0:
			continue
		case 1:
			return hit
		default:
			return xs
		}
	}
	return xs
}

// secondary: every entry of the pair is a regional word or another spelling of
// a word (attr variety or spelling), never the standard word (standardFirst).
func (l *wordLinker) secondary(p pair) bool {
	ws := l.words.byLemma[p.lemma+"\t"+p.pos]
	if len(ws) == 0 {
		return false
	}
	for _, w := range ws {
		if w.variety == "" && w.spelling == "" {
			return false
		}
	}
	return true
}
