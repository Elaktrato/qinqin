package main

import (
	"archive/tar"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// OpenCorpora's dictionary as pymorphy3-dicts-ru compiled it (#822).
// opencorpora.org stopped serving dict.opcorpora.xml in 2026; PyPI keeps the
// package pymorphy3-dicts-ru, OpenCorpora's dictionary (revision 417150)
// compiled on 2022-01-08 for the pymorphy3 analyser. Its README says the
// package's Python code is MIT and its data CC BY-SA 3.0. The forms command
// reads the package's source archive (.tar.gz) as it is: words.dawg (every
// form with its paradigm and the form's place in it), paradigms.array,
// suffixes.json, gramtab-opencorpora-int.json (the tags in OpenCorpora's
// grammeme names) and meta.json (the dictionary's version and revision).
//
// pymorphy joined OpenCorpora's linked lemmas into one paradigm when it
// compiled the dictionary, with more link types than ocLinkTypes (masculine
// and feminine surnames, aspect partners, a substantive's genders). Each
// form's tag still carries its own lemma's grammemes, and a joined lemma's
// forms follow each other, so readPymorphy splits a paradigm back into its
// lemmas where those grammemes change and files a lemma under another only as
// ocLinkTypes does (pymorphyRoots).

// pymorphyPyPI is the package's page.
const pymorphyPyPI = "https://pypi.org/project/pymorphy3-dicts-ru/"

// isPymorphy reports whether --opencorpora names pymorphy3-dicts-ru's source
// archive rather than OpenCorpora's own export.
func isPymorphy(file string) bool { return strings.HasSuffix(file, ".tar.gz") }

// pymorphyStatement is the sentences of the package's README that state the
// code's licence and the data's.
var pymorphyStatement = regexp.MustCompile(`(?is)(license\s+for\s+python\s+code[^\n]*\n)?the\s+data\s+is\s+licensed\s+under\s+([^\n]*\n?){1,3}`)

// pmPackage is what readPymorphy needs from the package's archive.
type pmPackage struct {
	readme                      string
	meta                        map[string]json.RawMessage
	words, paradigms            []byte
	suffixes, gramtab, prefixes []string
	offsets                     []int // each paradigm's place in paradigms, read once
}

// pmFiles are the archive's files the reader needs, by their last path parts.
var pmFiles = []string{"README.rst", "data/meta.json", "data/words.dawg", "data/paradigms.array", "data/suffixes.json",
	"data/gramtab-opencorpora-int.json"}

// readPymorphyPackage reads the package's source archive at path.
func readPymorphyPackage(file string) (*pmPackage, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	tr := tar.NewReader(zr)
	got := map[string][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		for _, want := range pmFiles {
			// README.rst at the archive's top folder; the data in the package's folder.
			name := path.Clean(h.Name)
			top := want == "README.rst" && strings.Count(name, "/") == 1 && path.Base(name) == want
			data := want != "README.rst" && strings.HasSuffix(name, "_dicts_ru/"+want)
			if top || data {
				b, err := io.ReadAll(io.LimitReader(tr, 64<<20))
				if err != nil {
					return nil, fmt.Errorf("%s: %s: %w", file, h.Name, err)
				}
				got[want] = b
			}
		}
	}
	for _, want := range pmFiles {
		if got[want] == nil {
			return nil, fmt.Errorf("%s holds no %s: not pymorphy3-dicts-ru's source archive", file, want)
		}
	}
	p := &pmPackage{readme: string(got["README.rst"]), words: got["data/words.dawg"], paradigms: got["data/paradigms.array"]}
	var meta [][2]json.RawMessage
	if err := json.Unmarshal(got["data/meta.json"], &meta); err != nil {
		return nil, fmt.Errorf("%s: meta.json: %w", file, err)
	}
	p.meta = map[string]json.RawMessage{}
	for _, kv := range meta {
		var k string
		if json.Unmarshal(kv[0], &k) == nil {
			p.meta[k] = kv[1]
		}
	}
	if err := json.Unmarshal(got["data/suffixes.json"], &p.suffixes); err != nil {
		return nil, fmt.Errorf("%s: suffixes.json: %w", file, err)
	}
	if err := json.Unmarshal(got["data/gramtab-opencorpora-int.json"], &p.gramtab); err != nil {
		return nil, fmt.Errorf("%s: gramtab-opencorpora-int.json: %w", file, err)
	}
	var opts struct {
		Prefixes []string `json:"paradigm_prefixes"`
	}
	if err := json.Unmarshal(p.meta["compile_options"], &opts); err != nil || len(opts.Prefixes) == 0 {
		return nil, fmt.Errorf("%s: meta.json has no compile_options.paradigm_prefixes", file)
	}
	p.prefixes = opts.Prefixes
	if s := p.metaString("source"); s != "opencorpora.org" {
		return nil, fmt.Errorf("%s: the dictionary's source is %q, not opencorpora.org", file, s)
	}
	return p, nil
}

// metaString is meta.json's value for key as text (a string or a number).
func (p *pmPackage) metaString(key string) string {
	var s string
	if json.Unmarshal(p.meta[key], &s) == nil {
		return s
	}
	return strings.TrimSpace(string(p.meta[key]))
}

// readPymorphyStatement is the README's licence statement for the data and
// whether it is CC BY-SA 3.0 (a link to the licence, or its name with the
// version).
func readPymorphyStatement(p *pmPackage) (string, bool) {
	m := pymorphyStatement.FindString(p.readme)
	if m == "" {
		return excerpt(strings.Join(strings.Fields(p.readme), " "), 0, 0), false
	}
	text := strings.Join(strings.Fields(m), " ")
	ok := statementName.MatchString(text)
	for _, u := range regexp.MustCompile(`https?://[^\s<>`+"`"+`]+`).FindAllString(m, -1) {
		ok = ok || linksBySA3(`href="`+u+`"`)
	}
	return strings.TrimSpace(strings.ReplaceAll(text, `"`, `'`)), ok
}

// pmForm is one form of a paradigm: the word, its lemma's grammemes and its own.
type pmForm struct {
	text        string
	lemma, form string // the tag's two halves
}

// paradigm is the forms of paradigm id with the stem of a word at index idx.
func (p *pmPackage) paradigm(id, idx int, word string) ([]pmForm, error) {
	para, err := p.paradigmIDs(id)
	if err != nil {
		return nil, err
	}
	n := len(para) / 3
	if idx >= n {
		return nil, fmt.Errorf("paradigm %d has %d forms, not %d", id, n, idx+1)
	}
	at := func(list []string, i int, what string) (string, error) {
		if i >= len(list) {
			return "", fmt.Errorf("paradigm %d: %s %d of %d", id, what, i, len(list))
		}
		return list[i], nil
	}
	pre, err := at(p.prefixes, int(para[2*n+idx]), "prefix")
	if err != nil {
		return nil, err
	}
	suf, err := at(p.suffixes, int(para[idx]), "suffix")
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(word, pre) || !strings.HasSuffix(word[len(pre):], suf) {
		return nil, fmt.Errorf("paradigm %d: %q is not %q + stem + %q", id, word, pre, suf)
	}
	stem := word[len(pre) : len(word)-len(suf)]
	forms := make([]pmForm, n)
	for i := range n {
		pre, err := at(p.prefixes, int(para[2*n+i]), "prefix")
		if err != nil {
			return nil, err
		}
		suf, err := at(p.suffixes, int(para[i]), "suffix")
		if err != nil {
			return nil, err
		}
		tag, err := at(p.gramtab, int(para[n+i]), "tag")
		if err != nil {
			return nil, err
		}
		lemma, form, _ := strings.Cut(tag, " ")
		forms[i] = pmForm{text: pre + stem + suf, lemma: lemma, form: form}
	}
	return forms, nil
}

// paradigmIDs is paradigms.array's paradigm id: a count, then per paradigm
// its length and that many numbers (suffix ids, tag ids, prefix ids), all
// little-endian uint16.
func (p *pmPackage) paradigmIDs(id int) ([]uint16, error) {
	b := p.paradigms
	if len(b) < 2 {
		return nil, errors.New("paradigms.array is empty")
	}
	count := int(binary.LittleEndian.Uint16(b))
	if id >= count {
		return nil, fmt.Errorf("paradigm %d of %d", id, count)
	}
	if p.offsets == nil {
		off, at := make([]int, count), 2
		for i := range count {
			if at+2 > len(b) {
				return nil, errors.New("paradigms.array is cut short")
			}
			off[i] = at
			at += 2 + 2*int(binary.LittleEndian.Uint16(b[at:]))
		}
		if at > len(b) {
			return nil, errors.New("paradigms.array is cut short")
		}
		p.offsets = off
	}
	at := p.offsets[id]
	n := int(binary.LittleEndian.Uint16(b[at:]))
	ids := make([]uint16, n)
	for i := range ids {
		ids[i] = binary.LittleEndian.Uint16(b[at+2+2*i:])
	}
	if n%3 != 0 || n == 0 {
		return nil, fmt.Errorf("paradigm %d has %d numbers, not three per form", id, n)
	}
	return ids, nil
}

// pmLemma is one of the lemmas a paradigm joins: its forms and what the
// first pass of readOpenCorpora keeps of a lemma.
type pmLemma struct {
	ocLemma
	grammemes []string // the lemma's, after its part of speech
	forms     []pmForm
}

// pymorphyLemmas splits a paradigm's forms into the lemmas pymorphy joined:
// a new lemma starts where the lemma grammemes change.
func pymorphyLemmas(forms []pmForm) []pmLemma {
	var out []pmLemma
	for _, f := range forms {
		if len(out) > 0 && out[len(out)-1].forms[0].lemma == f.lemma {
			out[len(out)-1].forms = append(out[len(out)-1].forms, f)
			continue
		}
		l := pmLemma{ocLemma: ocLemma{text: f.text}, forms: []pmForm{f}}
		for _, g := range strings.Split(f.lemma, ",") {
			switch {
			case l.pos == "" && ocPOS[g]:
				l.pos = g
			default:
				l.grammemes = append(l.grammemes, g)
			}
			l.name = l.name || slices.Contains(ocNames, g)
			l.apro = l.apro || g == "Apro"
		}
		out = append(out, l)
	}
	return out
}

// pymorphyRoots is the index of the lemma each lemma's forms are filed under,
// as readOpenCorpora files them through ocLinkTypes: a finite verb form,
// participle or gerund under the infinitive of its aspect (else the first
// infinitive), a short form, comparative or superlative under the first full
// adjective that is not a superlative; every other lemma under itself.
func pymorphyRoots(lemmas []pmLemma) []int {
	roots := make([]int, len(lemmas))
	aspect := func(l pmLemma) string {
		for _, g := range l.grammemes {
			if g == "perf" || g == "impf" {
				return g
			}
		}
		return ""
	}
	supr := func(l pmLemma) bool { return slices.Contains(l.grammemes, "Supr") }
	for i, l := range lemmas {
		roots[i] = i
		switch {
		case l.pos == "VERB" || l.pos == "PRTF" || l.pos == "PRTS" || l.pos == "GRND":
			first := -1
			for j, r := range lemmas {
				if r.pos != "INFN" {
					continue
				}
				if first < 0 {
					first = j
				}
				if aspect(r) == aspect(l) {
					first = j
					break
				}
			}
			if first >= 0 {
				roots[i] = first
			}
		case l.pos == "ADJS" || l.pos == "COMP" || (l.pos == "ADJF" && supr(l)):
			if j := slices.IndexFunc(lemmas, func(r pmLemma) bool { return r.pos == "ADJF" && !supr(r) }); j >= 0 {
				roots[i] = j
			}
		}
	}
	return roots
}

// readPymorphy reads the package p and calls emit with every form row, the
// forms of each paradigm in words.dawg's order of its first form.
func readPymorphy(p *pmPackage, res *ocResult, emit func(formRow)) error {
	res.version, res.revision = p.metaString("source_version"), p.metaString("source_revision")
	if res.revision == "" {
		return errors.New("meta.json has no source_revision")
	}
	if n, err := fmt.Sscan(p.metaString("source_links_count"), &res.links); n != 1 || err != nil {
		res.links = 0
	}
	d, err := readDAWG(p.words)
	if err != nil {
		return fmt.Errorf("words.dawg: %w", err)
	}
	return d.each(func(key []byte) error {
		word, value, ok := strings.Cut(string(key), "\x01")
		if !ok {
			return fmt.Errorf("words.dawg: key %q has no value", key)
		}
		rec, err := base64.StdEncoding.DecodeString(value)
		if err != nil || len(rec) != 4 {
			return fmt.Errorf("words.dawg: %q's value %q is not a paradigm and an index", word, value)
		}
		id, idx := int(binary.BigEndian.Uint16(rec)), int(binary.BigEndian.Uint16(rec[2:]))
		if idx != 0 {
			return nil // a paradigm is read once, from its first form
		}
		forms, err := p.paradigm(id, idx, word)
		if err != nil {
			return fmt.Errorf("%q: %w", word, err)
		}
		lemmas := pymorphyLemmas(forms)
		roots := pymorphyRoots(lemmas)
		for i, l := range lemmas {
			res.lemmas++
			if roots[i] != i {
				res.linked++
			}
			target := lemmas[roots[i]].ocLemma
			targetPOS, skip := ourPOS(target)
			if skip {
				res.skip("a verb form without its infinitive, or no part of speech", target.text)
				continue
			}
			if checkFormWord(ocCase(target.text, target)) != nil {
				res.skip("a lemma that is not one word of letters", target.text)
				continue
			}
			for _, f := range l.forms {
				var tags []string
				if f.form != "" {
					tags = strings.Split(f.form, ",")
				}
				ocEmit(res, f.text, target, targetPOS, l.pos, tags, emit)
			}
		}
		return nil
	})
}
