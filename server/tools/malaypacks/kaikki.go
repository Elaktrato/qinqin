package main

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// The extract: kaikki.org's JSONL of English Wiktionary's Malay entries,
// one line per word and part of speech.
type kEntry struct {
	Word     string   `json:"word"`
	LangCode string   `json:"lang_code"`
	Pos      string   `json:"pos"`
	Senses   []kSense `json:"senses"`
	Sounds   []kSound `json:"sounds"`
	Forms    []struct {
		Form string   `json:"form"`
		Tags []string `json:"tags"`
	} `json:"forms"`
}

type kSound struct {
	IPA string `json:"ipa"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
	FormOf     []kRef   `json:"form_of"`
	AltOf      []kRef   `json:"alt_of"`
}

type kRef struct {
	Word string `json:"word"`
}

const (
	maxWordRunes  = 48
	maxGlossBytes = 600
	maxSenses     = 12
	maxFormGloss  = 300
)

// skipPos are the parts of speech left out: names, letters and symbols.
var skipPos = []string{"name", "character", "symbol", "punct", "romanization"}

// posNames are the parts of speech as the dictionary writes them (the
// vocabulary pt-words uses too).
var posNames = map[string]string{
	"adj": "adjective", "adv": "adverb", "pron": "pronoun", "prep": "preposition", "conj": "conjunction",
	"det": "determiner", "num": "numeral", "intj": "interjection", "prep_phrase": "phrase", "abbrev": "abbreviation",
}

func posName(code string) string {
	if n, ok := posNames[code]; ok {
		return n
	}
	if code == "" {
		return "other"
	}
	return code
}

var (
	// minorTags put a meaning after the everyday ones.
	minorTags = []string{"obsolete", "archaic", "dated", "rare", "historical", "uncommon", "dialectal", "nonstandard", "misspelling"}
	// indonesiaTags are the labels of the Malay of Indonesia (and its
	// regions) that Wiktionary gives a sense: such a sense is not Standard
	// Malay of Malaysia unless it is also labelled for Malaysia (malaysiaTags).
	// oldTags are the labels of a meaning no longer in everyday use: such a
	// meaning is left out of a word that has an everyday one (ayah, a father,
	// is not shown as "(dated) a nursemaid").
	oldTags       = []string{"obsolete", "archaic", "dated"}
	indonesiaTags = []string{"Indonesia", "Riau", "Jakarta", "Medan", "Java"}
	malaysiaTags  = []string{"Malaysia", "Singapore", "Brunei"}
)

// sense is one meaning of a word.
type sense struct {
	pos, gloss  string
	plain       string // the gloss without its heading (glosses)
	formOf      string // the word this meaning is a form or a spelling of
	formTag     string // the form's grammeme (formGrammemes) when it is a form of formOf
	minor, indo bool
	old         bool // obsolete, archaic or dated (oldTags)
}

// word is a Malay headword with its meanings in extract order, its parts
// of speech in first-seen order, and the forms Wiktionary lists for it.
type word struct {
	key    string
	pos    []string
	senses []sense
	ipa    string
	forms  [][3]string // form, grammeme, the part of speech of the entry that lists it
}

// own reports whether the word has a meaning of its own (not only a
// pointer to another word).
func (w *word) own() bool {
	return slices.ContainsFunc(w.senses, func(s sense) bool { return s.formOf == "" })
}

// malaysian reports whether the word has a meaning that is not only
// Indonesian.
func (w *word) malaysian() bool {
	return slices.ContainsFunc(w.senses, func(s sense) bool { return !s.indo })
}

// lexicon is the extract's Malay words by key (lower case for a word that
// Wiktionary writes in lower case).
type lexicon struct {
	words map[string]*word
	order []string
	st    struct{ lines, bad, entries, jawi, skipped, phrases int }
}

// formGrammemes are the form index grammemes of the forms and form-of
// meanings Wiktionary names: a passive (di-), an active (meN-) form and a
// plural (a doubled noun, buku-buku). The labels are the shared ones of
// docs/contracts/lemma/README.md.
func formGrammeme(tags []string) string {
	switch {
	case slices.Contains(tags, "passive"):
		return "pssv"
	case slices.Contains(tags, "active"):
		return "actv"
	case slices.Contains(tags, "plural"):
		return "plur"
	}
	return ""
}

// rumi reports whether s is written in Malay's Latin script (Rumi): Latin
// letters with any marks, inner hyphens, spaces and apostrophes. A Jawi
// spelling is not.
func rumi(s string) bool {
	letter := false
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Latin, r):
			letter = true
		case unicode.Is(unicode.Mn, r), r == '-', r == ' ', r == '\'', r == '’', unicode.IsDigit(r):
		default:
			return false
		}
	}
	return letter
}

// glosses is a sense's meaning as Wiktionary writes it, its labels in front:
// the last raw gloss, else the last gloss. A meaning that is only its
// labels is none. Wiktionary groups some meanings under a heading gloss
// ("What:" over "Used as an interrogative pronoun."; "A bank:" over "An
// institution that offers various financial services."): the heading is
// the translation, so it leads the meaning ("(interrogative) What: used as
// an interrogative pronoun."). The second answer is the meaning without its
// heading ("(interrogative) Used as an interrogative pronoun."):
// sense-first.tsv may name either.
func glosses(s kSense) (string, string) {
	if slices.Contains(s.Tags, "no-gloss") {
		return "", ""
	}
	for _, gs := range [][]string{s.RawGlosses, s.Glosses} {
		if n := len(gs); n > 0 {
			g := strings.TrimSuffix(packkit.CleanText(gs[n-1]), ":")
			if g == "" || len(g) > maxGlossBytes || (strings.HasPrefix(g, "(") && strings.HasSuffix(g, ")") && !strings.Contains(g, ") ")) {
				continue
			}
			plain := g
			if head := heading(gs[:n-1]); head != "" {
				labels, rest := splitLabels(g)
				if !strings.HasPrefix(strings.ToLower(rest), strings.ToLower(head)) {
					if g2 := labels + head + ": " + lowerFirst(rest); len(g2) <= maxGlossBytes {
						g = g2
					}
				}
			}
			return g, plain
		}
	}
	return "", ""
}

// heading is the heading gloss of a grouped meaning: the glosses before the
// last that end in a colon, without their labels and colons, joined.
func heading(gs []string) string {
	var hs []string
	for _, h := range gs {
		h = packkit.CleanText(h)
		if !strings.HasSuffix(h, ":") {
			return ""
		}
		_, h = splitLabels(strings.TrimSpace(strings.TrimSuffix(h, ":")))
		if h != "" {
			hs = append(hs, h)
		}
	}
	return strings.Join(hs, ": ")
}

// splitLabels splits the labels in front of a meaning from it: "(formal)
// A father." is "(formal) " and "A father.".
func splitLabels(g string) (string, string) {
	rest := g
	for strings.HasPrefix(rest, "(") {
		i := strings.Index(rest, ") ")
		if i < 0 {
			break
		}
		rest = rest[i+2:]
	}
	return g[:len(g)-len(rest)], rest
}

// lowerFirst lower-cases the first letter of a meaning that follows a
// heading, unless the word it starts is all capitals (SI, DNA) or a name
// the heading cannot tell.
func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 || !unicode.IsUpper(r) {
		return s
	}
	if n < len(s) {
		if r2, _ := utf8.DecodeRuneInString(s[n:]); unicode.IsUpper(r2) {
			return s
		}
	}
	return string(unicode.ToLower(r)) + s[n:]
}

// malayPhrase reports whether a phrase sense's gloss is a Malay phrase with
// the headword in it rather than an English meaning ("maaf zahir dan
// batin" under maaf): Wiktionary lists the phrase as if it were a meaning.
func malayPhrase(pos, word, g string) bool {
	if pos != "phrase" || strings.ContainsAny(g, ".;:()") {
		return false
	}
	return slices.Contains(strings.Fields(strings.ToLower(g)), strings.ToLower(word))
}

func hasAny(tags, of []string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(of, t) })
}

// readExtract reads the extract into a lexicon.
func readExtract(r io.Reader) (*lexicon, error) {
	lx := &lexicon{words: map[string]*word{}}
	n, err := packkit.EachLine(r, func(line []byte, _ int) error {
		var e kEntry
		if err := json.Unmarshal(line, &e); err != nil {
			lx.st.bad++
			return nil
		}
		lx.add(e)
		return nil
	})
	lx.st.lines = n
	return lx, err
}

func (lx *lexicon) add(e kEntry) {
	e.Word = packkit.CleanText(e.Word)
	if e.LangCode != "ms" || e.Word == "" {
		return
	}
	if !rumi(e.Word) {
		lx.st.jawi++
		return
	}
	if slices.Contains(skipPos, e.Pos) || utf8.RuneCountInString(e.Word) > maxWordRunes {
		lx.st.skipped++
		return
	}
	pos := posName(e.Pos)
	var senses []sense
	for _, s := range e.Senses {
		g, plain := glosses(s)
		if g == "" || malayPhrase(e.Pos, e.Word, g) {
			if g != "" {
				lx.st.phrases++
			}
			continue
		}
		sn := sense{pos: pos, gloss: g, plain: plain, minor: hasAny(s.Tags, minorTags), old: hasAny(s.Tags, oldTags)}
		sn.indo = hasAny(s.Tags, indonesiaTags) && !hasAny(s.Tags, malaysiaTags)
		ref := s.FormOf
		if len(ref) == 0 {
			ref = s.AltOf
		}
		if len(ref) > 0 {
			if to := packkit.CleanText(ref[0].Word); to != "" && to != e.Word && rumi(to) {
				sn.formOf = to
				if len(s.FormOf) > 0 {
					sn.formTag = formGrammeme(s.Tags)
				}
			}
		}
		senses = append(senses, sn)
	}
	if len(senses) == 0 {
		return
	}
	lx.st.entries++
	w := lx.words[e.Word]
	if w == nil {
		w = &word{key: e.Word}
		lx.words[e.Word] = w
		lx.order = append(lx.order, e.Word)
	}
	if !slices.Contains(w.pos, pos) {
		w.pos = append(w.pos, pos)
	}
	w.senses = append(w.senses, senses...)
	if w.ipa == "" {
		w.ipa = pickIPA(e.Sounds)
	}
	for _, f := range e.Forms {
		form := packkit.CleanText(f.Form)
		g := formGrammeme(f.Tags)
		if g == "" || form == "" || form == e.Word || !rumi(form) || hasAny(f.Tags, []string{"Jawi", "canonical"}) {
			continue
		}
		fg := [3]string{form, g, pos}
		if !slices.Contains(w.forms, fg) {
			w.forms = append(w.forms, fg)
		}
	}
}

// headword reports whether k is a word with a meaning of its own.
func (lx *lexicon) headword(k string) bool {
	w := lx.words[k]
	return w != nil && w.own()
}
