package main

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The Wiktionary fill-ins (#717): kaikki.org's extracts of the Russian
// entries of English Wiktionary (kaikki.org/dictionary/Russian/) and of
// German Wiktionary (kaikki.org/dewiktionary/Russisch/), both made by
// wiktextract. Both editions write the fields read here alike (word,
// lang_code, pos, tags, forms with tags, senses with glosses); the German
// one also gives the hyphenation, which carries the stress. Other fields are
// ignored. The schema: wiktextract's src/wiktextract/extractor/en/
// type_utils.py and extractor/de/models.py, as germanpacks/wikt.go reads the
// German one.

// kEntry is one extract line.
type kEntry struct {
	Word         string         `json:"word"`
	LangCode     string         `json:"lang_code"`
	Pos          string         `json:"pos"`
	Tags         []string       `json:"tags"`
	Forms        []kForm        `json:"forms"`
	Senses       []kSense       `json:"senses"`
	Hyphenation  string         `json:"hyphenation"`
	Hyphenations []kHyphenation `json:"hyphenations"`
}

type kForm struct {
	Form   string   `json:"form"`
	Tags   []string `json:"tags"`
	Source string   `json:"source"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	FormOf     []kLink  `json:"form_of"`
	AltOf      []kLink  `json:"alt_of"`
}

type kLink struct {
	Word string `json:"word"`
}

type kHyphenation struct {
	Parts []string `json:"parts"`
}

// Limits of the extract reader: one line (a few English entries run to
// megabytes) and one gloss.
const (
	maxExtractLine = 64 << 20
	maxWordRunes   = 100
)

// The kaikki.org pages the extracts come from (the workflow downloads the
// JSONL they link).
const (
	kaikkiEnURL = "https://kaikki.org/dictionary/Russian/"
	kaikkiDeURL = "https://kaikki.org/dewiktionary/Russisch/"
)

// wLemma is one lemma entry of an extract: a Russian word with at least one
// meaning, its part of speech as ru-words names it, its stressed form, its
// grammar and tables, and its meanings (one gloss per sense, as Wiktionary
// writes it).
type wLemma struct {
	edition string // "en" or "de"
	word    string // the entry's word, cleaned
	pos     string // posNoun, posVerb, posAdjective or posOther
	name    bool   // a proper noun (pos "name")
	surname bool   // a name glossed as a surname (review round 4, D3)
	stress  string // the stressed head (U+0301), or the word when none is given
	variant bool   // two unlabelled canonical stresses joined into one form (D8)
	marked1 bool   // every sense is obsolete, archaic or dialectal (D17)
	dimOnly bool   // its only senses are "diminutive of …" (D14)
	coarse  []bool // per sense: vulgar, obscene, derogatory or offensive (D17); those come last
	g       grammar
	tables  map[string]string
	senses  [][]string
}

// marked: the head carries a stress mark or ё (it says where the stress is).
func (l *wLemma) marked() bool { return marks(l.stress) > 0 || strings.ContainsAny(l.stress, "ёЁ") }

// extract is one Wiktionary extract once read.
type extract struct {
	edition, label, url, path string
	bytes                     int64
	sha256                    string
	lemmas                    []*wLemma
	byFold                    map[string][]*wLemma // fold(plain(stress)) -> lemmas, in extract order
	alts                      map[string]string    // fold(word) of an alternative-form page -> the word it points to
	definitions               map[string]bool      // fold(word) of an entry whose German senses were all descriptions
	st                        extractStats
}

type extractStats struct {
	lines, bad, otherLang                    int
	forms, noMeaning, otherPos, notRussian   int
	otherPosNames                            []string
	names, stressed, grammar, tables, senses int
	glossesLong, definitions, diminutives    int
	coarse                                   int // vulgar, obscene, derogatory or offensive senses (kept, D17)
	byPos                                    map[string]int
	stressSrc                                stressStats
}

// posMap maps wiktextract's parts of speech (the same codes in both
// editions) to ru-words'; name is a noun marked as a name. Others (affixes,
// letters, symbols, abbreviations, proverbs, romanisations) are left out.
var posMap = map[string]string{
	"noun": posNoun, "name": posNoun, "verb": posVerb, "adj": posAdjective,
	"adv": posOther, "pron": posOther, "prep": posOther, "conj": posOther, "particle": posOther,
	"intj": posOther, "num": posOther, "phrase": posOther, "det": posOther, "postp": posOther,
	"contraction": posOther, "adv_phrase": posOther, "prep_phrase": posOther,
}

// readExtract reads one extract (JSONL, gzipped or not): the Russian lemma
// entries, in order. An entry whose every sense is a form of another word
// (an inflected form) is left out, as is one with no meaning left (an
// alternative spelling, a sense without a gloss).
func readExtract(path, edition, label, url string) (*extract, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	var r io.Reader = bufio.NewReaderSize(io.TeeReader(f, h), 1<<20)
	br := r.(*bufio.Reader)
	if head, _ := br.Peek(2); len(head) == 2 && head[0] == 0x1f && head[1] == 0x8b {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		defer gz.Close()
		r = gz
	}
	x := &extract{edition: edition, label: label, url: url, path: path, byFold: map[string][]*wLemma{}, alts: map[string]string{}, definitions: map[string]bool{}}
	x.st.byPos = map[string]int{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), maxExtractLine)
	for sc.Scan() {
		x.st.lines++
		b := sc.Bytes()
		if len(b) == 0 {
			continue
		}
		var e kEntry
		if json.Unmarshal(b, &e) != nil {
			x.st.bad++
			continue
		}
		x.add(e)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, fmt.Errorf("%s: line %d is longer than %d bytes", path, x.st.lines+1, maxExtractLine)
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// The rest of the file, so the hash covers all of it.
	if _, err := io.Copy(io.Discard, br); err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	x.bytes, x.sha256 = info.Size(), hex.EncodeToString(h.Sum(nil))
	return x, nil
}

func (x *extract) add(e kEntry) {
	if e.LangCode != "ru" {
		x.st.otherLang++
		return
	}
	pos, ok := posMap[e.Pos]
	if !ok {
		x.st.otherPos++
		if !slices.Contains(x.st.otherPosNames, e.Pos) && len(x.st.otherPosNames) < 10 {
			x.st.otherPosNames = append(x.st.otherPosNames, e.Pos)
		}
		return
	}
	word, ok := wiktWord(e.Word)
	if !ok {
		x.st.notRussian++
		return
	}
	forms, alts, defs := 0, 0, 0
	altTarget := ""
	var senses, dims [][]string
	dead := map[*[][]string]int{}
	coarse := map[*[][]string][]bool{}
	for _, s := range e.Senses {
		switch {
		case len(s.FormOf) > 0 || slices.Contains(s.Tags, "form-of"):
			forms++
			continue
		case len(s.AltOf) > 0 || slices.Contains(s.Tags, "alt-of") || slices.Contains(s.Tags, "no-gloss"):
			alts++
			if len(s.AltOf) > 0 && altTarget == "" {
				altTarget = s.AltOf[0].Word
			}
			continue
		}
		g := senseGloss(s)
		if g == "" {
			continue
		}
		rough, add := coarseLabels(s, x.edition)
		if x.edition == "en" && len(add) > 0 {
			// English Wiktionary's raw gloss carries its labels; a coarse
			// tag its label does not name goes in front, in a bracket of
			// its own (D17).
			g = "(" + strings.Join(add, ", ") + ") " + g
		}
		if x.edition == "de" {
			if germanDefinition(g) {
				defs++
				x.st.definitions++
				continue
			}
			// German Wiktionary keeps its labels apart from the gloss: quoted
			// in front of it, word for word (D13).
			if labels := append(slices.Clone(s.RawTags), add...); len(labels) > 0 {
				g = "(" + strings.Join(labels, ", ") + ") " + g
			}
		}
		if utf8.RuneCountInString(g) > maxGlossRunes || strings.ContainsFunc(g, unicode.IsControl) {
			x.st.glossesLong++
			continue
		}
		list := &senses
		if isDiminutive(g) {
			list = &dims
		}
		if len(*list) < maxSenses && !slices.ContainsFunc(*list, func(o []string) bool { return o[0] == g }) {
			*list = append(*list, []string{g})
			coarse[list] = append(coarse[list], rough)
			if slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(markedSense, t) }) {
				dead[list]++
			}
		}
	}
	dimOnly := false
	if len(senses) == 0 && len(dims) > 0 {
		senses, dimOnly = dims, true
		coarse[&senses] = coarse[&dims]
	} else {
		x.st.diminutives += len(dims)
	}
	if len(senses) == 0 {
		switch {
		case forms > 0 && alts == 0 && defs == 0:
			x.st.forms++
		case defs > 0:
			x.definitions[fold(word)] = true
			x.st.noMeaning++
		default:
			if altTarget != "" {
				if t, ok := wiktForm(altTarget, &stressStats{}); ok {
					x.alts[fold(word)] = t
				}
			}
			x.st.noMeaning++
		}
		return
	}
	senses, rough := coarseLast(senses, coarse[&senses])
	l := &wLemma{edition: x.edition, word: word, pos: pos, name: e.Pos == "name", senses: senses, coarse: rough, dimOnly: dimOnly}
	l.marked1 = !dimOnly && dead[&senses] == len(senses)
	if l.name {
		for _, s := range senses {
			if g := strings.ToLower(s[0]); strings.Contains(g, "surname") || strings.Contains(g, "nachname") || strings.Contains(g, "familienname") {
				l.surname = true
			}
		}
	}
	l.stress, l.variant = headStress(e, word, &x.st.stressSrc)
	l.g, l.tables = wiktGrammar(e, pos, &x.st.stressSrc)
	x.lemmas = append(x.lemmas, l)
	k := fold(plain(l.stress))
	x.byFold[k] = append(x.byFold[k], l)
	x.st.byPos[pos]++
	x.st.senses += len(senses)
	for _, c := range rough {
		if c && !l.marked1 {
			x.st.coarse++
		}
	}
	if l.name {
		x.st.names++
	}
	if l.marked() {
		x.st.stressed++
	}
	if l.g.Gender != "" || l.g.Aspect != "" {
		x.st.grammar++
	}
	if len(l.tables) > 0 {
		x.st.tables++
	}
}

// markedSense are the labels of a sense no longer in use (D17): a lemma
// whose every sense carries one is not added.
var markedSense = []string{"obsolete", "archaic", "dialectal"}

// coarseSense are the tags labelled in front of a gloss, in the order their
// labels are written. All but slang mark a coarse sense (swear words, slurs,
// vulgar meanings): it stays in the dictionaries, labelled, after a lemma's
// other senses, so none is a word's first meaning when it has another
// (owner, 2026-12-21, #783). Common slang counts as a normal meaning (owner,
// 2026-12-21): labelled, in Wiktionary's order. REVIEW.md, "Vulgar,
// offensive and slang senses".
var coarseSense = []string{"vulgar", "obscene", "derogatory", "pejorative", "offensive", "slur", "slang"}

// coarseLabel is how a coarse tag is labelled: the words of a label that
// already name it (English: in the leading bracket of English Wiktionary's
// raw gloss, where a slur label names offensive; German: German
// Wiktionary's own labels, where vulgär does not name obscene, мат being
// stronger, and diskriminierend names offensive), and the German word put
// in front when none does. A slur is „diskriminierend“, the senses
// contract's slur word, not „beleidigend“, which the app reads as
// derogatory (#799).
type coarseLabel struct {
	en, de []string
	deWord string
}

var coarseTags = map[string]coarseLabel{
	"vulgar":     {[]string{"vulgar"}, []string{"vulgär", "derb", "obszön"}, "vulgär"},
	"obscene":    {[]string{"obscene"}, []string{"obszön"}, "obszön"},
	"derogatory": {[]string{"derogatory", "pejorative"}, []string{"abwertend", "pejorativ"}, "abwertend"},
	"pejorative": {[]string{"derogatory", "pejorative"}, []string{"abwertend", "pejorativ"}, "abwertend"},
	"offensive":  {[]string{"offensive", "slur"}, []string{"beleidigend", "diskriminierend", "rassistisch"}, "beleidigend"},
	"slur":       {[]string{"slur"}, []string{"diskriminierend", "rassistisch"}, "diskriminierend"},
	"slang":      {[]string{"slang"}, []string{"slang"}, "Slang"},
}

// coarseLabels says whether a sense is coarse (a coarse tag other than slang,
// or a label that names one) and which labels go in front of its gloss: the
// tags of coarseSense its own label does not name, as English words (English
// Wiktionary) or German ones (German Wiktionary), each once, in coarseSense's
// order (German: vulgär, obszön, abwertend, beleidigend, diskriminierend, Slang).
func coarseLabels(s kSense, edition string) (bool, []string) {
	var label []string // the sense's own label words, lower case
	if edition == "de" {
		for _, r := range s.RawTags {
			label = append(label, strings.ToLower(strings.TrimSpace(r)))
		}
	} else if l := rawLabel(s); l != "" {
		label = strings.FieldsFunc(strings.ToLower(l), func(r rune) bool { return !unicode.IsLetter(r) })
	}
	named := func(words []string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(label, w) })
	}
	rough := false
	var add []string
	for _, t := range coarseSense {
		c := coarseTags[t]
		words, word := c.en, t
		if edition == "de" {
			words, word = c.de, c.deWord
		}
		if named(words) {
			rough = rough || t != "slang"
			continue
		}
		if !slices.Contains(s.Tags, t) {
			continue
		}
		rough = rough || t != "slang"
		// German: a slur's diskriminierend names offensive, one way only, as
		// in English.
		if edition == "de" && t == "offensive" && slices.Contains(s.Tags, "slur") {
			continue
		}
		// Each word once; in English a tag of the same kind as one already
		// added is named by it (derogatory, pejorative).
		if !slices.Contains(add, word) && (edition == "de" || !slices.ContainsFunc(words, func(w string) bool { return slices.Contains(add, w) })) {
			add = append(add, word)
		}
	}
	return rough, add
}

// rawLabel is the leading bracket English Wiktionary's raw gloss puts in
// front of the gloss ("vulgar" of "(vulgar) ass" for "ass"), or "".
func rawLabel(s kSense) string {
	n := len(s.RawGlosses)
	if n == 0 || len(s.Glosses) == 0 {
		return ""
	}
	raw := strings.Join(strings.Fields(s.RawGlosses[n-1]), " ")
	if !strings.HasPrefix(raw, "(") || raw == strings.Join(strings.Fields(s.Glosses[len(s.Glosses)-1]), " ") {
		return ""
	}
	if i := strings.Index(raw, ")"); i > 0 {
		return raw[1:i]
	}
	return ""
}

// coarseLast moves the coarse senses after the others, each group in
// Wiktionary's order; it returns the senses and, per sense, whether it is
// coarse.
func coarseLast(senses [][]string, coarse []bool) ([][]string, []bool) {
	var plain, rough [][]string
	for i, s := range senses {
		if i < len(coarse) && coarse[i] {
			rough = append(rough, s)
		} else {
			plain = append(plain, s)
		}
	}
	flags := make([]bool, 0, len(senses))
	for range plain {
		flags = append(flags, false)
	}
	for range rough {
		flags = append(flags, true)
	}
	return append(plain, rough...), flags
}

// isDiminutive: a sense that only points to another word ("diminutive of
// табли́ца: …"); it comes last, and goes when the lemma has others (D14).
func isDiminutive(g string) bool {
	g = strings.ToLower(strings.TrimSpace(g))
	if strings.HasPrefix(g, "(") {
		if i := strings.Index(g, ")"); i > 0 {
			g = strings.TrimSpace(g[i+1:]) // after a leading label: "(colloquial) diminutive of …"
		}
	}
	for _, p := range []string{"diminutive of", "augmentative of", "pejorative of", "endearing form of", "affectionate form of", "diminutive-affectionate of", "verkleinerungsform", "diminutiv"} {
		if strings.HasPrefix(g, p) {
			return true
		}
	}
	return false
}

// germanDefinition: a German gloss that describes the word rather than
// translating it (am Tag vor dem heutigen Tag): more than four words once
// brackets and the valency words sich, jemand… and etwas are left aside
// (D12).
func germanDefinition(g string) bool {
	var b strings.Builder
	depth := 0
	for _, r := range g {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}
	n := 0
	for _, w := range strings.FieldsFunc(b.String(), func(r rune) bool { return unicode.IsSpace(r) || r == ',' || r == ';' }) {
		lw := strings.ToLower(strings.Trim(w, ".:!?\"'„“"))
		if lw == "" || lw == "sich" || lw == "etwas" || strings.HasPrefix(lw, "jemand") || lw == "jmd." || lw == "jmdm." || lw == "jmdn." || lw == "etw." {
			continue
		}
		n++
	}
	return n > 4
}

// senseGloss is a sense's gloss as Wiktionary writes it: the last (most
// specific) raw gloss, which keeps a qualifier such as "(colloquial)", else
// the last gloss; spaces collapsed.
func senseGloss(s kSense) string {
	for _, list := range [][]string{s.RawGlosses, s.Glosses} {
		if n := len(list); n > 0 {
			if g := strings.Join(strings.Fields(list[n-1]), " "); g != "" {
				return g
			}
		}
	}
	return ""
}

// wiktWord cleans an entry's word: Russian letters, spaces and hyphens only
// (no stress marks: a page title has none), at most 100 characters.
func wiktWord(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || utf8.RuneCountInString(s) > maxWordRunes {
		return "", false
	}
	letters := 0
	for _, r := range s {
		switch {
		case isRussianLetter(r):
			letters++
		case r == ' ' || r == '-':
		default:
			return "", false
		}
	}
	return s, letters > 0
}

// footnotes are the marks Wiktionary's tables put after a form.
const footnotes = "*¹²³⁴⁵⁶⁷⁸⁹⁰†‡0123456789"

// wiktForm converts one Wiktionary form to the packs' notation: U+0301 after
// the stressed vowel (Wiktionary's own mark, read through the export's
// notation so the same rules apply: none on ё or on a word of one vowel);
// the grave of a secondary stress (U+0300, ѐ, ѝ) goes; footnote marks after
// the form go. ok is false for anything that is then not Russian letters,
// spaces and hyphens.
func wiktForm(s string, st *stressStats) (string, bool) {
	s = strings.TrimRight(strings.TrimSpace(s), footnotes)
	s = strings.NewReplacer("\u0301", "'", "\u0300", "", "ѐ", "е", "ѝ", "и").Replace(s)
	clean, ok := cleanForm(s)
	if !ok || utf8.RuneCountInString(clean) > maxWordRunes {
		return "", false
	}
	return stressed(clean, st), true
}

// variantLabels are the labels that make a canonical form a lesser variant
// (D8): when a lemma also has a canonical form without one, only that one is
// taken.
var variantLabels = []string{"dated", "colloquial", "nonstandard", "proscribed", "obsolete", "archaic", "rare", "uncommon",
	"dialectal", "informal", "poetic", "regional", "obsolescent"}

// headStress is a lemma's stressed form: English Wiktionary's canonical
// forms, else German Wiktionary's hyphenation, else the first form of the
// head's case or person (nominative singular, masculine nominative,
// infinitive) that spells the word; only explicit marks in those forms, never
// the IPA. Two canonical stresses without a label are one form with both
// marks (variant, as the export writes a free variant: тво́ро́г); a labelled
// one gives way to the unlabelled one; two that differ in е and ё leave the
// head unmarked (D8). A form that does not spell the word (letter case aside,
// е for ё) is not taken.
func headStress(e kEntry, word string, st *stressStats) (string, bool) {
	var plainCands, labelled []string
	for _, f := range e.Forms {
		if !slices.Contains(f.Tags, "canonical") {
			continue
		}
		if s, ok := wiktForm(f.Form, st); ok && fold(plain(s)) == fold(word) && !contains(plainCands, s) && !contains(labelled, s) {
			if slices.ContainsFunc(f.Tags, func(t string) bool { return slices.Contains(variantLabels, t) }) {
				labelled = append(labelled, s)
			} else {
				plainCands = append(plainCands, s)
			}
		}
	}
	cands := plainCands
	if len(cands) == 0 {
		cands = labelled
	}
	if len(cands) == 0 {
		h := e.Hyphenation
		if h == "" && len(e.Hyphenations) > 0 {
			h = strings.Join(e.Hyphenations[0].Parts, "")
		}
		h = strings.NewReplacer("·", "", "‧", "", "|", "").Replace(h)
		if s, ok := wiktForm(h, st); ok && fold(plain(s)) == fold(word) {
			cands = append(cands, s)
		}
	}
	if len(cands) == 0 {
		for _, f := range e.Forms {
			t := f.Tags
			head := (slices.Contains(t, "nominative") && (slices.Contains(t, "singular") || slices.Contains(t, "masculine"))) || slices.Contains(t, "infinitive")
			if !head {
				continue
			}
			if s, ok := wiktForm(f.Form, st); ok && fold(plain(s)) == fold(word) {
				cands = append(cands, s)
				break
			}
		}
	}
	switch {
	case len(cands) == 0:
		return word, false
	case len(cands) == 1:
		return cands[0], false
	}
	for _, c := range cands[1:] {
		if !strings.EqualFold(plain(c), plain(cands[0])) {
			return word, false // е and ё differ: one form cannot show both
		}
	}
	return mergeMarks(cands), true
}

// mergeMarks joins the stress marks of forms of one spelling into the first.
func mergeMarks(forms []string) string {
	at := map[int]bool{} // index into the plain form: a mark after that letter
	for _, f := range forms {
		i := -1
		for _, r := range f {
			if r == acute {
				at[i] = true
				continue
			}
			i++
		}
	}
	var b strings.Builder
	i := -1
	for _, r := range forms[0] {
		if r == acute {
			continue
		}
		i++
		b.WriteRune(r)
		if at[i] {
			b.WriteRune(acute)
		}
	}
	return b.String()
}

// extractFiles reads the extracts the build was given (none, either or
// both): English first.
func readExtracts(enPath, dePath string) ([]*extract, error) {
	var out []*extract
	for _, x := range []struct{ path, edition, label, url string }{
		{enPath, "en", "English Wiktionary", kaikkiEnURL},
		{dePath, "de", "German Wiktionary", kaikkiDeURL},
	} {
		if x.path == "" {
			continue
		}
		e, err := readExtract(x.path, x.edition, x.label, x.url)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// inputLine names an extract for ATTRIBUTION.md and REPORT.md.
func (x *extract) inputLine() string {
	return fmt.Sprintf("Input: %s, kaikki.org's extract of %s (%s; %d bytes, sha256 %s)", filepath.Base(x.path), x.label, x.url, x.bytes, x.sha256)
}
