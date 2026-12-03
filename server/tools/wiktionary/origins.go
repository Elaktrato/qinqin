package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lexicon"
	"qinqin/internal/origins"
)

// The origins pack this tool generates, and the extract it reads.
const (
	originsPackID  = "han-origins-wiktionary"
	originsName    = "Wiktionary character origins"
	originsExtract = "Chinese"
	// originsSection is the Wiktionary section the records come from and
	// link to (origins.PageURL).
	originsSection = "Chinese"
)

// Why an entry gives no record.
const (
	skipOtherLanguage = "other-language"
	skipNotCharacter  = "not-a-character"
	skipNoEtymology   = "no-etymology"
	skipNoGlyph       = "no-glyph-origin"
	skipTooLong       = "text-too-long"
	skipInvalid       = "invalid"
)

// glyphTemplates are the Wiktionary templates that write a glyph origin.
var glyphTemplates = []string{"Han compound", "liushu", "Han simp"}

// kindPhrases open a glyph-origin paragraph, in match order (the longer
// "Ideogrammic compound" before "Ideogram").
var kindPhrases = []struct{ phrase, kind string }{
	{"Pictogram", "pictogram"},
	{"Ideogrammic compound", "ideogrammic-compound"},
	{"Ideogram", "ideogram"},
	{"Phono-semantic compound", "phono-semantic-compound"},
	{"Phonetic loan", "phonetic-loan"},
	{"Derivative cognate", "derivative-cognate"},
	{"Simplified from", "simplified"},
	{"Simplified form of", "simplified"},
}

// liushuCodes are the category codes of {{liushu|…}} and {{Han compound|ls=…}}.
var liushuCodes = map[string]string{
	"pic": "pictogram",
	"ind": "ideogram",
	"ic":  "ideogrammic-compound",
	"psc": "phono-semantic-compound",
}

// extraction is the outcome for one extract entry.
type extraction struct {
	rec               origins.Record
	skip              string
	truncated         bool
	droppedComponents bool
	// templates are the entry's etymology template names, for the report
	// of a character entry whose glyph origin was not recognised.
	templates []string
}

var spaceRun = regexp.MustCompile(`\s+`)

// cleanText removes control and bidi formatting characters and collapses
// whitespace runs to one space.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(spaceRun.ReplaceAllString(s, " "))
}

// extractOrigin turns one entry of the extract into a record
// (docs/contracts/origins/README.md, "From a kaikki.org extract").
func extractOrigin(e kEntry, section string) extraction {
	if e.LangCode != section {
		return extraction{skip: skipOtherLanguage}
	}
	if !lexicon.IsHan(e.Word) {
		return extraction{skip: skipNotCharacter}
	}
	var paragraphs []string
	for _, p := range strings.Split(e.EtymologyText, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			paragraphs = append(paragraphs, p)
		}
	}
	if len(paragraphs) == 0 {
		return extraction{skip: skipNoEtymology}
	}

	// The glyph paragraph: the one holding a glyph template's expansion,
	// else the first one opening with a kind phrase.
	para, kind := -1, ""
	var used []kTemplate
	for _, t := range e.EtymologyTemplates {
		exp := strings.TrimSpace(t.Expansion)
		if !slices.Contains(glyphTemplates, t.Name) || exp == "" {
			continue
		}
		for i, p := range paragraphs {
			if strings.Contains(p, exp) && (para == -1 || para == i) {
				para = i
				used = append(used, t)
				break
			}
		}
	}
	if para == -1 {
		for i, p := range paragraphs {
			if phraseKind(p) != "" {
				para = i
				break
			}
		}
	}
	if para == -1 {
		x := extraction{skip: skipNoGlyph}
		for _, t := range e.EtymologyTemplates {
			x.templates = append(x.templates, t.Name)
		}
		return x
	}
	text := paragraphs[para]

	// The kind: the opening phrase, else a template's category code.
	kind = phraseKind(text)
	if kind == "" {
		for _, t := range used {
			switch t.Name {
			case "liushu":
				kind = liushuCodes[t.Args["1"]]
			case "Han compound":
				kind = liushuCodes[t.Args["ls"]]
			case "Han simp":
				kind = "simplified"
			}
			if kind != "" {
				break
			}
		}
	}
	if kind == "" {
		kind = "other"
	}

	x := extraction{}
	comps, ok := components(used, text, kind)
	if !ok {
		x.droppedComponents = true
		comps = nil
	}

	text = cleanText(text)
	if len(text) > origins.MaxTextBytes {
		cut := cutText(text, origins.MaxTextBytes)
		if cut == "" {
			return extraction{skip: skipTooLong}
		}
		text, x.truncated = cut, true
	}
	x.rec = origins.Record{Char: e.Word, Kind: kind, Components: comps, Text: text}
	if err := x.rec.Validate(); err != nil {
		return extraction{skip: skipInvalid}
	}
	return x
}

func phraseKind(p string) string {
	for _, k := range kindPhrases {
		if strings.HasPrefix(p, k.phrase) {
			return k.kind
		}
	}
	return ""
}

// cutText cuts s after its last sentence end (". " or "。") within max
// bytes; "" when there is none.
func cutText(s string, max int) string {
	head := s[:max]
	for !utf8.ValidString(head) {
		head = head[:len(head)-1]
	}
	best := -1
	if i := strings.LastIndex(head, ". "); i >= 0 {
		best = i + 1
	}
	if i := strings.LastIndex(head, "。"); i >= 0 && i+len("。") > best {
		best = i + len("。")
	}
	if best <= 0 {
		return ""
	}
	return strings.TrimSpace(head[:best])
}

// components builds the breakdown: from a Han compound template's
// arguments (roles from c<n>, glosses from t<n>), from a Han simp
// template's first argument, else from the paragraph text; roles the
// template leaves open are taken from the text ("semantic X", "phonetic
// X"). ok is false when a part is not one component code point or there
// are too many: then there is no breakdown.
func components(used []kTemplate, text, kind string) (out []origins.Component, ok bool) {
	roles := textRoles(text)
	for _, t := range used {
		switch t.Name {
		case "Han compound":
			for n := 1; ; n++ {
				c, has := t.Args[strconv.Itoa(n)]
				if !has {
					break
				}
				role := map[string]string{"s": "semantic", "p": "phonetic"}[t.Args["c"+strconv.Itoa(n)]]
				if role == "" {
					role = roles[strings.TrimSpace(c)]
				}
				out = append(out, component(c, role, t.Args["t"+strconv.Itoa(n)]))
			}
		case "Han simp":
			if c := t.Args["1"]; c != "" {
				out = append(out, component(c, "", ""))
			}
		}
		if out != nil {
			break
		}
	}
	if out == nil {
		out = textComponents(text, kind)
	}
	if len(out) > origins.MaxComponents {
		return nil, false
	}
	for _, c := range out {
		if !origins.IsComponent(c.Char) {
			return nil, false
		}
	}
	return out, true
}

func component(char, role, gloss string) origins.Component {
	if role == "" {
		role = "part"
	}
	gloss = cleanText(gloss)
	if len(gloss) > origins.MaxGlossBytes {
		gloss = ""
	}
	return origins.Component{Char: strings.TrimSpace(char), Role: role, Gloss: gloss}
}

var roleWord = regexp.MustCompile(`\b(semantic|phonetic) (\S)`)

// textRoles maps each component the text calls "semantic X" or
// "phonetic X" to that role.
func textRoles(text string) map[string]string {
	out := map[string]string{}
	for _, m := range roleWord.FindAllStringSubmatch(text, -1) {
		if _, seen := out[m[2]]; !seen {
			out[m[2]] = m[1]
		}
	}
	return out
}

var quotedGloss = regexp.MustCompile(`^\(“([^”]*)”\)`)

// textComponents reads the parts from a compound's text, "Kind (…): [semantic|
// phonetic] X (“gloss”) + Y …", or the source of a simplified form,
// "Simplified from X…".
func textComponents(text, kind string) []origins.Component {
	switch kind {
	case "simplified":
		for _, k := range kindPhrases {
			if k.kind == "simplified" && strings.HasPrefix(text, k.phrase) {
				rest := strings.TrimSpace(strings.TrimPrefix(text, k.phrase))
				r, _ := utf8.DecodeRuneInString(rest)
				if r == utf8.RuneError {
					return nil
				}
				return []origins.Component{component(string(r), "", "")}
			}
		}
		return nil
	case "ideogrammic-compound", "phono-semantic-compound":
	default:
		return nil
	}
	_, body, found := strings.Cut(text, ":")
	if !found {
		return nil
	}
	if i := strings.Index(body, " – "); i >= 0 {
		body = body[:i]
	}
	body = strings.TrimSuffix(strings.TrimSpace(body), ".")
	var out []origins.Component
	for _, part := range strings.Split(body, " + ") {
		part = strings.TrimSpace(part)
		role := ""
		for _, w := range []string{"semantic", "phonetic"} {
			if strings.HasPrefix(part, w+" ") {
				role, part = w, strings.TrimSpace(part[len(w)+1:])
			}
		}
		char, rest, _ := strings.Cut(part, " ")
		gloss := ""
		if m := quotedGloss.FindStringSubmatch(strings.TrimSpace(rest)); m != nil {
			gloss = m[1]
		}
		out = append(out, component(char, role, gloss))
	}
	return out
}
