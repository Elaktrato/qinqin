package main

import (
	"archive/zip"
	"compress/bzip2"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// OpenCorpora's dictionary (dict.opcorpora.xml, CC BY-SA 3.0): lemmas with
// their forms and grammemes, and links that file one lemma's forms under
// another (a verb's finite forms, participles and gerunds under its
// infinitive; an adjective's short forms and comparative under its full
// form). The forms command reads it in two passes, so the five million
// forms are never held in memory: the first reads each lemma's text and
// part of speech and the links, the second writes the forms.

const (
	openCorporaURL       = "https://opencorpora.org"
	openCorporaDownloads = "https://opencorpora.org/?page=downloads"
	bySA3URI             = "https://creativecommons.org/licenses/by-sa/3.0/"
)

// ocResult is what reading OpenCorpora found.
type ocResult struct {
	used                  bool
	via                   string // the pymorphy3-dicts-ru archive read, when it was one
	statement, legalCode  string
	size                  int64
	sha256                string
	version, revision     string
	lemmas, linked, links int
	rows, known           int
	skipped               map[string]int
	skippedExamples       map[string][]string
}

func (r *ocResult) skip(reason, example string) {
	if r.skipped == nil {
		r.skipped, r.skippedExamples = map[string]int{}, map[string][]string{}
	}
	r.skipped[reason]++
	if len(r.skippedExamples[reason]) < 10 {
		r.skippedExamples[reason] = append(r.skippedExamples[reason], example)
	}
}

// ocLinkTypes are the link types whose target's forms are filed under the
// source lemma (the ones pymorphy2 joins into one paradigm).
var ocLinkTypes = map[string]bool{
	"ADJF-ADJS": true, "ADJF-COMP": true, "INFN-VERB": true, "INFN-PRTF": true, "INFN-GRND": true, "PRTF-PRTS": true,
	"ADJF-SUPR_ejsh": true, "ADJF-SUPR_ajsh": true, "ADJF-SUPR_suf": true, "ADJF-SUPR_nai": true, "ADJF-SUPR_slng": true,
}

// ocPOS are OpenCorpora's parts of speech.
var ocPOS = map[string]bool{
	"NOUN": true, "ADJF": true, "ADJS": true, "COMP": true, "VERB": true, "INFN": true, "PRTF": true, "PRTS": true,
	"GRND": true, "NUMR": true, "ADVB": true, "NPRO": true, "PRED": true, "PREP": true, "CONJ": true, "PRCL": true, "INTJ": true,
}

// ocNames are the grammemes of a proper name, written with a capital.
var ocNames = []string{"Name", "Surn", "Patr", "Geox", "Orgn", "Trad"}

// ocLemma is what the first pass keeps of a lemma.
type ocLemma struct {
	text string
	pos  string // OpenCorpora's
	name bool   // a proper name
	apro bool   // a pronoun-adjective (мой, весь)
}

// openOC opens the dictionary: dict.opcorpora.xml as it is, or in a .bz2 or
// a .zip (its one .xml file).
func openOC(path string) (io.ReadCloser, error) {
	switch {
	case strings.HasSuffix(path, ".zip"):
		zr, err := zip.OpenReader(path)
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if strings.HasSuffix(f.Name, ".xml") {
				r, err := f.Open()
				if err != nil {
					zr.Close()
					return nil, err
				}
				return struct {
					io.Reader
					io.Closer
				}{r, zr}, nil
			}
		}
		zr.Close()
		return nil, fmt.Errorf("%s holds no .xml file", path)
	case strings.HasSuffix(path, ".bz2"):
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		return struct {
			io.Reader
			io.Closer
		}{bzip2.NewReader(f), f}, nil
	}
	return os.Open(path)
}

// ocWalk calls fn with every start element of the dictionary and, for an
// element fn asks for (true), its text up to the end element.
func ocWalk(path string, fn func(e xml.StartElement, text func() (string, error)) error) error {
	f, err := openOC(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			text := func() (string, error) {
				var s string
				err := dec.DecodeElement(&s, &se)
				return s, err
			}
			if err := fn(se, text); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
}

func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// readOpenCorpora reads the dictionary at path and calls emit with every
// form row, in file order, filed under its root lemma.
func readOpenCorpora(path string, res *ocResult, emit func(formRow)) error {
	// Pass 1: the dictionary's version, each lemma's text and part of
	// speech, the link types and the links.
	lemmas := map[string]ocLemma{}
	types := map[string]string{}
	var links [][3]string // from, to, type id
	var cur string
	err := ocWalk(path, func(e xml.StartElement, text func() (string, error)) error {
		switch e.Name.Local {
		case "dictionary":
			res.version, res.revision = attr(e, "version"), attr(e, "revision")
		case "lemma":
			cur = attr(e, "id")
		case "l":
			lemmas[cur] = ocLemma{text: attr(e, "t")}
		case "g":
			if l, ok := lemmas[cur]; ok && cur != "" {
				v := attr(e, "v")
				if l.pos == "" && ocPOS[v] {
					l.pos = v
				}
				l.name = l.name || slices.Contains(ocNames, v)
				l.apro = l.apro || v == "Apro"
				lemmas[cur] = l
			}
		case "f":
			cur = "" // the lemma's grammemes are read; a form's are not needed here
		case "type":
			s, err := text()
			if err != nil {
				return err
			}
			types[attr(e, "id")] = strings.TrimSpace(s)
		case "link":
			links = append(links, [3]string{attr(e, "from"), attr(e, "to"), attr(e, "type")})
		}
		return nil
	})
	if err != nil {
		return err
	}
	if res.revision == "" {
		return fmt.Errorf("%s: no <dictionary revision=...>: not OpenCorpora's dictionary", path)
	}
	res.lemmas, res.links = len(lemmas), len(links)
	parent := map[string]string{}
	for _, l := range links {
		if ocLinkTypes[types[l[2]]] && parent[l[1]] == "" && l[0] != l[1] {
			parent[l[1]] = l[0]
		}
	}
	root := func(id string) string {
		for range 8 { // a chain is at most INFN → PRTF → PRTS; a cycle stops here
			p, ok := parent[id]
			if !ok {
				return id
			}
			id = p
		}
		return id
	}

	// Pass 2: every form, filed under its root lemma.
	var (
		lemmaID   string
		lemmaPOS  string
		inForm    bool
		formText  string
		formTags  []string
		target    ocLemma
		targetPOS string
		skipLemma bool
	)
	flush := func() {
		if !inForm || skipLemma {
			inForm = false
			return
		}
		inForm = false
		ocEmit(res, formText, target, targetPOS, lemmaPOS, formTags, emit)
	}
	err = ocWalk(path, func(e xml.StartElement, _ func() (string, error)) error {
		switch e.Name.Local {
		case "lemma":
			flush()
			lemmaID = attr(e, "id")
			l := lemmas[lemmaID]
			lemmaPOS = l.pos
			rid := root(lemmaID)
			if rid != lemmaID {
				res.linked++
			}
			target = lemmas[rid]
			targetPOS, skipLemma = ourPOS(target)
			if skipLemma {
				res.skip("a verb form without its infinitive, or no part of speech", target.text)
			} else if checkFormWord(ocCase(target.text, target)) != nil {
				skipLemma = true
				res.skip("a lemma that is not one word of letters", target.text)
			}
		case "f":
			flush()
			inForm, formText, formTags = true, attr(e, "t"), nil
		case "g":
			if inForm {
				formTags = append(formTags, attr(e, "v"))
			}
		case "links", "link_types":
			flush()
		}
		return nil
	})
	flush()
	return err
}

// ocEmit emits a form of a lemma filed under target: the form as written,
// target's text as its lemma and the lemma's own part of speech before the
// form's grammemes (each once). A form that is not one word of letters is left out.
func ocEmit(res *ocResult, formText string, target ocLemma, targetPOS, lemmaPOS string, formTags []string, emit func(formRow)) {
	form := ocCase(formText, target)
	if err := checkFormWord(form); err != nil {
		res.skip("not one word of letters", formText)
		return
	}
	tags := []string{lemmaPOS}
	for _, g := range formTags {
		if !slices.Contains(tags, g) { // pymorphy has one tag with the part of speech twice (INFN,impf,tran,Infr INFN)
			tags = append(tags, g)
		}
	}
	emit(formRow{form: form, lemma: ocCase(target.text, target), pos: targetPOS, tags: tags})
}

// ourPOS is the ru-words part of speech of a root lemma: NOUN a noun, INFN a
// verb, ADJF an adjective, anything else other — and a pronoun-adjective
// (мой, весь: OpenCorpora's Apro), which OpenRussian files among its other
// words, other too. A root that is a finite verb form, participle or gerund
// (no infinitive linked) or has no part of speech is left out (true).
func ourPOS(l ocLemma) (string, bool) {
	switch l.pos {
	case "NOUN":
		return posNoun, false
	case "INFN":
		return posVerb, false
	case "ADJF", "ADJS", "COMP":
		if l.apro {
			return posOther, false
		}
		return posAdjective, false
	case "VERB", "PRTF", "PRTS", "GRND", "":
		return "", true
	}
	return posOther, false
}

// ocCase is a form or lemma as written: OpenCorpora writes in lower case,
// so the first letter of a proper name's is put in capitals (москвы of
// Москва); a text with a capital already stays as it is.
func ocCase(s string, l ocLemma) string {
	if !l.name || strings.ToLower(s) != s {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// The patterns of a CC BY-SA 3.0 statement: the licence's name with the
// version near it (or a link to it, linksBySA3), and the page's links and
// tags.
var (
	hrefPattern   = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+)["']`)
	statementName = regexp.MustCompile(`(?i)(cc[ -]?by[ -]?sa|attribution[ -]?share[ -]?alike)[^<>]{0,40}3\.0`)
	tagPattern    = regexp.MustCompile(`<[^>]*>`)
)

// linksBySA3 reports whether the page links to the CC BY-SA 3.0 deed or
// legal code: an href whose host is creativecommons.org and whose path is
// /licenses/by-sa/3.0 or below it.
func linksBySA3(page string) bool {
	for _, m := range hrefPattern.FindAllStringSubmatch(page, -1) {
		u, err := url.Parse(html.UnescapeString(m[1]))
		if err != nil {
			continue
		}
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		path := strings.ToLower(u.Path)
		if host == "creativecommons.org" && (path == "/licenses/by-sa/3.0" || strings.HasPrefix(path, "/licenses/by-sa/3.0/")) {
			return true
		}
	}
	return false
}

// readStatement reads OpenCorpora's downloads page as saved at pin time and
// reports whether it states CC BY-SA 3.0, with the text around the
// statement (or the page's start, when there is none) for the credits.
func readStatement(path string) (string, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false, err
	}
	if len(b) > 2<<20 {
		b = b[:2<<20]
	}
	raw := string(b)
	ok := linksBySA3(raw)
	text := strings.Join(strings.Fields(html.UnescapeString(tagPattern.ReplaceAllString(raw, " "))), " ")
	loc := statementName.FindStringIndex(text)
	ok = ok || loc != nil
	if loc == nil {
		loc = []int{0, 0}
		if i := strings.Index(strings.ToLower(text), "лиценз"); i >= 0 {
			loc = []int{i, i}
		}
	}
	return excerpt(text, loc[0], loc[1]), ok, nil
}

// excerpt is text around [start, end), at most 160 bytes on each side, cut at
// whole runes.
func excerpt(text string, start, end int) string {
	from, to := max(0, start-160), min(len(text), end+160)
	for from > 0 && !utf8.RuneStart(text[from]) {
		from--
	}
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to++
	}
	s := text[from:to]
	if from > 0 { // start at a whole word
		if i := strings.IndexByte(s, ' '); i >= 0 {
			s = s[i+1:]
		}
	}
	if to < len(text) {
		if i := strings.LastIndexByte(s, ' '); i >= 0 {
			s = s[:i]
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(s, `"`, `'`))
}
