package main

import (
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/families"
	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one entry of a kaikki.org extract of English
// Wiktionary that the links come from.
type kEntry struct {
	Word     string `json:"word"`
	LangCode string `json:"lang_code"`
	Pos      string `json:"pos"`
	Senses   []struct {
		Glosses []string `json:"glosses"`
		Tags    []string `json:"tags"`
		FormOf  []struct {
			Word string `json:"word"`
		} `json:"form_of"`
	} `json:"senses"`
	EtymologyTemplates []struct {
		Name string            `json:"name"`
		Args map[string]string `json:"args"`
	} `json:"etymology_templates"`
	Derived []struct {
		Word string `json:"word"`
	} `json:"derived"`
}

// How a link was found (the report counts them).
const (
	viaEtymology = "etymology"  // the word's etymology names its parts ({{af}}, {{compound}} …)
	viaDerivedOf = "derived-of" // a meaning says "agent noun of", "female equivalent of" …
	viaDerived   = "derived"    // the other word's "Derived terms" list names it
)

// affixTemplates are the etymology templates that split a word into the
// words and affixes it is made of, an affix written with its hyphen; the
// first part is argument 2.
var affixTemplates = map[string]bool{
	"af": true, "affix": true, "compound": true, "com": true, "surf": true, "surface analysis": true, "univerbation": true,
}

// baseParts are the parts of the templates that write their affixes
// without a hyphen, by position, that are words: {{suffix|de|weit|e}} the
// first (weit), {{prefix|de|ver|stehen}} the last (stehen), {{confix|…}}
// those between its first and last.
func baseParts(name string, args map[string]string) []string {
	parts := numberedArgs(args, 2)
	switch name {
	case "suffix", "suf":
		return parts[:min(1, len(parts))]
	case "prefix", "pre":
		if len(parts) > 0 {
			return parts[len(parts)-1:]
		}
	case "confix", "con":
		if len(parts) > 2 {
			return parts[1 : len(parts)-1]
		}
	}
	return nil
}

// etyKinds are the derivation kinds of the newer {{ety|lang|:kind|…}}
// template whose arguments from 3 on are the parts.
var etyKinds = map[string]bool{":af": true, ":surf": true, ":com": true, ":compound": true, ":deverbal": true, ":bf": true}

// sameLanguageTemplates name one source word of the same language as
// argument 3 when argument 2 is the word's own language ({{deverbal|de|de|fahren}}).
var sameLanguageTemplates = map[string]bool{"deverbal": true, "back-formation": true, "bf": true}

// derivedOf are the glosses that make a meaning a derivation of the word it
// names (form_of), not an inflected form: "agent noun of fahren".
var derivedOf = []string{
	"agent noun of", "female equivalent of", "male equivalent of", "verbal noun of", "diminutive of",
	"endearing diminutive of", "endearing form of", "augmentative of", "pejorative of", "abstract noun of",
	"nominalization of",
}

// skippedPos are the parts of speech whose entries are no family words:
// names, phrases, affixes, letters and symbols.
var skippedPos = []string{
	"name", "phrase", "prep_phrase", "proverb", "contraction", "character", "symbol", "punct", "affix", "prefix",
	"suffix", "infix", "interfix", "circumfix", "soft-redirect", "romanization", "abbrev",
}

// closedPos are function-word parts of speech: a word that is only these
// (über, ab, er, не) is no root, so ab- verbs join their verb's family,
// not a family of ab.
var closedPos = []string{"prep", "postp", "circumpos", "pron", "article", "det", "conj", "particle"}

// contentPos are the parts of speech that keep a word a possible root even
// when it is also a function word.
var contentPos = []string{"noun", "verb", "adj", "num"}

// word is what the build keeps of the extract's entries of one spelling.
type word struct {
	pos   []string
	lemma bool // some entry is a dictionary word, not only an inflected form
}

// link is one link with how it was found.
type link struct {
	families.Link
	via string
}

// extraction is the outcome of reading an extract.
type extraction struct {
	words    map[string]*word
	links    []link
	lines    int
	entries  int // entries of the language
	badLines []string
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// clean is a word as the extract writes a part: the inline modifiers
// (<t:…>, <id:…>) and stress marks (Russian ́ and ̀) dropped, NFC.
func clean(s string) string {
	s = tagRe.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\u0301' || r == '\u0300' {
			return -1
		}
		return r
	}, norm.NFD.String(s))
	return packkit.CleanText(norm.NFC.String(s))
}

// isPart: a cleaned template argument names a word (not an affix like
// "-er" or "ab-", not a word of another language "la:…", not a phrase).
func isPart(p string) bool {
	if p == "" || strings.HasPrefix(p, "-") || strings.HasSuffix(p, "-") || strings.ContainsAny(p, " :") {
		return false
	}
	return strings.IndexFunc(p, unicode.IsLetter) >= 0
}

// numberedArgs are the template's arguments numbered from `from` on, in
// order.
func numberedArgs(args map[string]string, from int) []string {
	var keys []int
	for k := range args {
		if n, err := strconv.Atoi(k); err == nil && n >= from {
			keys = append(keys, n)
		}
	}
	slices.Sort(keys)
	out := make([]string, len(keys))
	for i, n := range keys {
		out[i] = args[strconv.Itoa(n)]
	}
	return out
}

// isDerivedOf: the gloss names a derivation, not an inflected form.
func isDerivedOf(gloss string) bool {
	g := strings.ToLower(gloss)
	for _, d := range derivedOf {
		if strings.HasPrefix(g, d) {
			return true
		}
	}
	return false
}

// read reads the extract's entries of language and collects every link.
func read(r io.Reader, language string) (*extraction, error) {
	ex := &extraction{words: map[string]*word{}}
	add := func(child, parent, via string) {
		child, parent = clean(child), clean(parent)
		if !isPart(child) || !isPart(parent) || child == parent {
			return
		}
		ex.links = append(ex.links, link{families.Link{Word: child, From: parent}, via})
	}
	n, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			packkit.KeepBadLine(&ex.badLines, b, n, err)
			return nil
		}
		if e.LangCode != language {
			return nil
		}
		ex.entries++
		w := clean(e.Word)
		if !isPart(w) || slices.Contains(skippedPos, e.Pos) {
			return nil
		}
		info := ex.words[w]
		if info == nil {
			info = &word{}
			ex.words[w] = info
		}
		if !slices.Contains(info.pos, e.Pos) {
			info.pos = append(info.pos, e.Pos)
		}
		for _, s := range e.Senses {
			gloss := ""
			if len(s.Glosses) > 0 {
				gloss = s.Glosses[0]
			}
			if !slices.Contains(s.Tags, "form-of") {
				info.lemma = true
				continue
			}
			if isDerivedOf(gloss) {
				info.lemma = true
				for _, f := range s.FormOf {
					add(w, f.Word, viaDerivedOf)
				}
			}
		}
		if len(e.Senses) == 0 {
			info.lemma = true
		}
		for _, t := range e.EtymologyTemplates {
			if t.Args["1"] != language {
				continue
			}
			var parts []string
			switch {
			case t.Name == "ety" && etyKinds[t.Args["2"]]:
				parts = numberedArgs(t.Args, 3)
			case affixTemplates[t.Name]:
				parts = numberedArgs(t.Args, 2)
			case t.Name == "suffix" || t.Name == "suf" || t.Name == "prefix" || t.Name == "pre" || t.Name == "confix" || t.Name == "con":
				parts = baseParts(t.Name, t.Args)
			case sameLanguageTemplates[t.Name] && t.Args["2"] == language:
				parts = []string{t.Args["3"]}
			case slices.Contains(derivedOf, t.Name):
				parts = []string{t.Args["2"]}
			}
			for _, p := range parts {
				add(w, p, viaEtymology)
			}
		}
		for _, d := range e.Derived {
			add(d.Word, w, viaDerived)
		}
		return nil
	})
	ex.lines = n
	return ex, err
}

// keepParent: a word may be a root or a middle link: it is a dictionary
// word of the extract and not only a function word.
func (ex *extraction) keepParent(parent string) bool {
	w := ex.words[parent]
	if w == nil || !w.lemma {
		return false
	}
	closed := false
	for _, p := range w.pos {
		if slices.Contains(contentPos, p) {
			return true
		}
		if slices.Contains(closedPos, p) {
			closed = true
		}
	}
	return !closed
}

// separable: the link is a particle verb to its particle (zurückfahren
// from zurück, an adverb): the verb belongs to fahren, not to zurück.
func (ex *extraction) separable(l families.Link) bool {
	child, parent := ex.words[l.Word], ex.words[l.From]
	if child == nil || parent == nil || !slices.Contains(child.pos, "verb") {
		return false
	}
	if slices.ContainsFunc(parent.pos, func(p string) bool { return slices.Contains(contentPos, p) }) {
		return false
	}
	return strings.HasPrefix(strings.ToLower(l.Word), strings.ToLower(l.From))
}

// dropReasons counts why links were left out (the report).
type dropReasons map[string]int

// kept is the links the pack lists: both words dictionary words of the
// extract, the parent no single letter, no function word and no particle of its verb, each
// link once, sorted by word then parent.
func (ex *extraction) kept() ([]families.Link, map[string]int, dropReasons) {
	drops := dropReasons{}
	vias := map[string]int{}
	seen := map[families.Link]bool{}
	var out []families.Link
	for _, l := range ex.links {
		if seen[l.Link] {
			continue
		}
		switch child := ex.words[l.Word]; {
		case child == nil || !child.lemma:
			drops["word not in the dictionary"]++
		case ex.words[l.From] == nil || !ex.words[l.From].lemma:
			drops["source not in the dictionary"]++
		case utf8.RuneCountInString(l.From) < 2:
			// a letter's name (Italian a in attraverso, abbastanza) is no root
			drops["source is a single letter"]++
		case !ex.keepParent(l.From):
			drops["source is a function word"]++
		case ex.separable(l.Link):
			drops["verb to its particle"]++
		default:
			seen[l.Link] = true
			vias[l.via]++
			out = append(out, l.Link)
			continue
		}
		seen[l.Link] = true
	}
	slices.SortFunc(out, func(a, b families.Link) int {
		if c := strings.Compare(a.Word, b.Word); c != 0 {
			return c
		}
		return strings.Compare(a.From, b.From)
	})
	return out, vias, drops
}
