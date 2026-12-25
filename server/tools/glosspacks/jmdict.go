package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// jmdictLang is one gloss language the jmdict command builds a pack of.
type jmdictLang struct {
	code    string // JMdict's xml:lang (ISO 639-2/B)
	name    string // the language in English, for the pack's name and texts
	example string // how the pack is named
}

var jmdictLangs = map[string]jmdictLang{
	"es": {code: "spa", name: "Spanish", example: "Japanese–Spanish"},
	"de": {code: "ger", name: "German", example: "Japanese–German"},
}

const (
	edrdgURL        = "https://www.edrdg.org/"
	edrdgLicenceURL = "https://www.edrdg.org/edrdg/licence.html"
	jmdictURL       = "http://ftp.edrdg.org/pub/Nihongo/JMdict.gz"
)

// jmdictCreated finds the creation date JMdict writes before its entries.
var jmdictCreated = regexp.MustCompile(`<!-- JMdict created: ([0-9]{4}-[0-9]{2}-[0-9]{2}) -->`)

// jmdictStats counts what a filter kept and left out.
type jmdictStats struct {
	created              string
	entries, entriesKept int
	senses, sensesKept   int
	glossesKept          int
	posWritten           int // kept senses given the entry's parts of speech
	ukFirst, ukLast      int // entries given a uk-only first or last sense
}

// buildJMdict writes the jmdict-<lang> pack of the JMdict file src into dir.
func buildJMdict(src, lang, dir string, out io.Writer) error {
	l, ok := jmdictLangs[lang]
	if !ok {
		return fmt.Errorf("jmdict: --lang %q: want es or de", lang)
	}
	in, err := openSource(src, false)
	if err != nil {
		return err
	}
	defer in.Close()
	gz := newGzipWriter()
	st, err := filterJMdict(in, gz, l.code)
	if err != nil {
		return fmt.Errorf("jmdict: %s: %w", src, err)
	}
	if st.entriesKept == 0 {
		return fmt.Errorf("jmdict: %s: no entry has a %s gloss (is it the multilingual JMdict.gz, not JMdict_e?)", src, l.name)
	}
	data, err := gz.bytes()
	if err != nil {
		return err
	}
	report := jmdictReport(l, st)
	m := packkit.Manifest{
		ID:            "jmdict-" + lang,
		Name:          "JMdict (" + l.name + " meanings)",
		Version:       st.created,
		Type:          "dictionary",
		Language:      "ja",
		GlossLanguage: lang,
		License:       "CC BY-SA 4.0",
		Attribution:   "Electronic Dictionary Research and Development Group (EDRDG), JMdict (" + l.name + " meanings)",
		Notice: "An adaptation of JMdict by the [EDRDG](" + edrdgURL + ") ([licence](" + edrdgLicenceURL + ")): only the " +
			l.name + " meanings are kept, and the words without one are left out.",
		Format: "jmdict",
	}
	if err := writePack(dir, packFiles{
		manifest: m, license: packkit.CCBySA4, attribution: jmdictAttribution(l, st), report: report,
		dataName: "jmdict.xml.gz", data: data,
	}); err != nil {
		return err
	}
	_, err = io.WriteString(out, report)
	return err
}

func jmdictAttribution(l jmdictLang, st jmdictStats) string {
	return fmt.Sprintf(`# JMdict (%[1]s meanings)

%[2]s dictionary, adapted from JMdict, © Electronic Dictionary Research and Development Group (EDRDG), licensed under CC BY-SA 4.0.

Upstream: %[3]s (the multilingual JMdict, %[4]s, created %[5]s)

Licence: %[6]s

Changed: only the %[1]s meanings kept. The glosses in every other language are removed, with the senses left
without a gloss, and the entries without a %[1]s gloss are left out. So that each entry imports as it does from the
full file, a kept sense with no part of speech stated before it gets the entry's parts of speech written out, and an
entry whose "usually written in kana" tag (uk) stood only on removed senses keeps it on a sense with that tag alone
(first when it stood on the first sense, else last). Everything else of each entry (forms, readings, priorities, tags, cross-references)
and the declarations at the top of the file are unchanged. Built by server/tools/glosspacks.

See LICENSE in this directory for the full licence text.
`, l.name, l.example, edrdgURL, jmdictURL, st.created, edrdgLicenceURL)
}

func jmdictReport(l jmdictLang, st jmdictStats) string {
	return fmt.Sprintf(`# JMdict (%s meanings): build report

- JMdict created: %s
- Entries: %d read, %d kept (with a %s gloss)
- Senses: %d read, %d kept, %d glosses kept
- Kept senses given the entry's parts of speech: %d
- Entries given a uk-only first sense (their first sense's uk): %d
- Entries given a uk-only last sense (their word's uk): %d
`, l.name, st.created, st.entries, st.entriesKept, l.name, st.senses, st.sensesKept, st.glossesKept, st.posWritten, st.ukFirst, st.ukLast)
}

// tape records the bytes an xml.Decoder reads, so the filter can copy the
// raw text of what it keeps (entity references such as &n; included,
// which the decoder does not resolve). buf holds the input from offset
// base on.
type tape struct {
	r    *bufio.Reader
	buf  []byte
	base int64
}

func (t *tape) ReadByte() (byte, error) {
	b, err := t.r.ReadByte()
	if err == nil {
		t.buf = append(t.buf, b)
	}
	return b, err
}

func (t *tape) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	t.buf = append(t.buf, p[:n]...)
	return n, err
}

func (t *tape) slice(from, to int64) []byte { return t.buf[from-t.base : to-t.base] }

// forget drops the recorded bytes before offset at.
func (t *tape) forget(at int64) {
	n := copy(t.buf, t.buf[at-t.base:])
	t.buf = t.buf[:n]
	t.base = at
}

// jSense is one <sense> of the entry being read.
type jSense struct {
	start, end int64
	pos        []posEl // its own <pos> elements
	insertAt   int64   // where a <pos> goes: before its first child that follows <pos> in the DTD
	kept       int     // glosses in the language
	drop       []span  // glosses in other languages
	uk         bool
}

type span struct{ from, to int64 }

// posEl is one <pos> element: its entity reference ("&n;") and its raw text.
type posEl struct {
	name string
	raw  []byte
}

// afterPos are the children of <sense> the DTD orders after <pos>.
var afterPos = []string{"xref", "ant", "field", "misc", "s_inf", "lsource", "dial", "gloss", "example"}

// filterJMdict copies the JMdict document from r to w, keeping only the
// non-blank glosses whose xml:lang is code, the senses that keep one and
// the entries that keep a sense (a blank gloss is removed like one in
// another language: the importer skips it, and a sense with no other gloss
// gives its <pos> to no other sense). The text before the first entry (the declaration,
// the DTD with its entities, the creation comment) and after the last is
// copied as it is, and so is every kept element.
//
// For a non-English pack the importer (jmdictLexiconEntry in
// internal/dict) reads three things from senses this filter removes: a
// kept sense with no <pos> and no kept sense stating one before it gets
// the union of the parts of speech of every sense of the entry; the
// word's uk comes from every sense; and the first kept sense gets "uk"
// when the entry's first sense has it. So that the filtered file imports
// exactly as the full one does:
//   - the first such pos-less kept sense gets the entry's parts of speech
//     written out, when the kept senses alone would give another union
//     (the kept senses after it inherit them, as they get the union in
//     the full file);
//   - an entry whose removed first sense has uk, and whose first kept
//     sense does not, gets a first sense holding <misc>&uk;</misc> alone
//     (no gloss: the importer skips it but reads its tag);
//   - else an entry whose uk stood only on removed senses gets such a
//     sense last.
//
// A kept sense never inherits from a removed one, so its own <pos> or the
// one of the kept sense before it is left as it is.
func filterJMdict(r io.Reader, w io.Writer, code string) (jmdictStats, error) {
	t := &tape{r: bufio.NewReaderSize(r, 1<<16)}
	d := xml.NewDecoder(t)
	d.Strict = false // JMdict's entities are declared in a DTD the decoder does not read
	var (
		st                 jmdictStats
		depth              int
		started            bool  // the first entry was seen
		prevEnd            int64 // where the text after the last entry starts
		entryStart         int64
		senses             []*jSense
		cur                *jSense
		child              string // the sense child being read
		childStart         int64
		glossLang, miscTxt string
		posTxt, glossTxt   string
	)
	for {
		start := d.InputOffset()
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return st, err
		}
		end := d.InputOffset()
		switch x := tok.(type) {
		case xml.StartElement:
			depth++
			switch {
			case depth == 2 && x.Name.Local == "entry":
				if !started {
					started = true
					header := t.slice(0, start)
					m := jmdictCreated.FindSubmatch(header)
					if m == nil {
						return st, errors.New("no <!-- JMdict created: YYYY-MM-DD --> comment before the first entry")
					}
					st.created = string(m[1])
					if _, err := w.Write(header); err != nil {
						return st, err
					}
					prevEnd = start
				}
				entryStart, senses = start, nil
			case depth == 3 && x.Name.Local == "sense":
				cur = &jSense{start: start, insertAt: -1}
				senses = append(senses, cur)
			case depth == 4 && cur != nil:
				child, childStart, miscTxt, glossLang, posTxt, glossTxt = x.Name.Local, start, "", "", "", ""
				if cur.insertAt < 0 && slices.Contains(afterPos, child) {
					cur.insertAt = lineStart(t, start)
				}
				for _, a := range x.Attr {
					if a.Name.Local == "lang" {
						glossLang = a.Value
					}
				}
			}
		case xml.CharData:
			switch {
			case depth == 4 && child == "misc":
				miscTxt += string(x)
			case depth == 4 && child == "pos":
				posTxt += string(x)
			case depth == 4 && child == "gloss":
				glossTxt += string(x)
			}
		case xml.EndElement:
			switch {
			case depth == 4 && cur != nil:
				switch child {
				case "pos":
					cur.pos = append(cur.pos, posEl{name: strings.TrimSpace(posTxt), raw: bytes.Clone(t.slice(childStart, end))})
				case "misc":
					cur.uk = cur.uk || strings.TrimSpace(miscTxt) == "&uk;"
				case "gloss":
					// Like the importer's glossIn: a blank gloss is no gloss,
					// so it neither keeps its sense nor stays in the pack.
					if strings.TrimSpace(glossTxt) != "" && (glossLang == code || (glossLang == "" && code == "eng")) {
						cur.kept++
					} else {
						cur.drop = append(cur.drop, span{childStart, end})
					}
				}
				child = ""
			case depth == 3 && cur != nil:
				cur.end = end
				if cur.insertAt < 0 {
					cur.insertAt = lineStart(t, start)
				}
				cur = nil
			case depth == 2 && started:
				if err := writeEntry(w, t, &st, prevEnd, entryStart, start, end, senses); err != nil {
					return st, err
				}
				prevEnd = end
				t.forget(end)
			}
			depth--
		}
	}
	if !started {
		return st, errors.New("no <entry> in the file")
	}
	if depth != 0 {
		return st, errors.New("the document ends inside an element")
	}
	_, err := w.Write(t.slice(prevEnd, t.base+int64(len(t.buf))))
	return st, err
}

// edit is one change to an entry's raw text: the bytes [from, to) are
// replaced by text.
type edit struct {
	from, to int64
	text     []byte
}

// writeEntry writes the entry [entryStart, entryEnd) (its end tag starting
// at endTag) with its edits, preceded by the text since the last entry,
// when it keeps a sense.
func writeEntry(w io.Writer, t *tape, st *jmdictStats, prevEnd, entryStart, endTag, entryEnd int64, senses []*jSense) error {
	st.entries++
	st.senses += len(senses)
	var (
		edits             []edit
		allPos, keptPos   []posEl // the parts of speech of every sense and of the kept ones, first seen first
		stated            bool    // a kept sense states a part of speech
		leading           *jSense // the first kept sense with none stated before or on it
		firstKept         *jSense
		keptUK, droppedUK bool
		kept              int
	)
	for _, s := range senses {
		allPos = addPos(allPos, s.pos)
		if s.kept == 0 {
			droppedUK = droppedUK || s.uk
			sp := wholeLines(t, s.start, s.end)
			edits = append(edits, edit{from: sp.from, to: sp.to})
			continue
		}
		kept++
		st.glossesKept += s.kept
		keptUK = keptUK || s.uk
		if firstKept == nil {
			firstKept = s
		}
		keptPos = addPos(keptPos, s.pos)
		if len(s.pos) > 0 {
			stated = true
		} else if !stated && leading == nil {
			leading = s
		}
		for _, g := range s.drop {
			// Widened here, once the newline after the gloss is read.
			sp := wholeLines(t, g.from, g.to)
			edits = append(edits, edit{from: sp.from, to: sp.to})
		}
	}
	if kept == 0 {
		return nil
	}
	st.entriesKept++
	st.sensesKept += kept
	if leading != nil && !slices.EqualFunc(allPos, keptPos, func(a, b posEl) bool { return a.name == b.name }) {
		var text []byte
		for _, p := range allPos {
			text = append(append(text, p.raw...), '\n')
		}
		edits = append(edits, edit{from: leading.insertAt, to: leading.insertAt, text: text})
		st.posWritten++
	}
	const ukSense = "<sense>\n<misc>&uk;</misc>\n</sense>\n"
	switch first := senses[0]; {
	case first.kept == 0 && first.uk && !firstKept.uk:
		at := lineStart(t, first.start)
		edits = append(edits, edit{from: at, to: at, text: []byte(ukSense)})
		st.ukFirst++
	case droppedUK && !keptUK:
		at := lineStart(t, endTag)
		edits = append(edits, edit{from: at, to: at, text: []byte(ukSense)})
		st.ukLast++
	}
	// Insertions before removals at the same offset: a <pos> goes in
	// front of a removed gloss that starts its line.
	slices.SortStableFunc(edits, func(a, b edit) int {
		if c := cmp.Compare(a.from, b.from); c != 0 {
			return c
		}
		return cmp.Compare(a.to-a.from, b.to-b.from)
	})
	if _, err := w.Write(t.slice(prevEnd, entryStart)); err != nil {
		return err
	}
	at := entryStart
	for _, e := range edits {
		if _, err := w.Write(t.slice(at, e.from)); err != nil {
			return err
		}
		if _, err := w.Write(e.text); err != nil {
			return err
		}
		at = e.to
	}
	_, err := w.Write(t.slice(at, entryEnd))
	return err
}

// addPos adds to list the parts of speech of ps it does not hold yet.
func addPos(list, ps []posEl) []posEl {
	for _, p := range ps {
		if !slices.ContainsFunc(list, func(q posEl) bool { return q.name == p.name }) {
			list = append(list, p)
		}
	}
	return list
}

// lineStart is the start of the line of offset at when only spaces and
// tabs stand before it on its line, and at otherwise.
func lineStart(t *tape, at int64) int64 {
	if ls, ok := lineStartOK(t, at); ok {
		return ls
	}
	return at
}

func lineStartOK(t *tape, at int64) (int64, bool) {
	i := at
	for i > t.base && (t.buf[i-1-t.base] == ' ' || t.buf[i-1-t.base] == '\t') {
		i--
	}
	if i > t.base && t.buf[i-1-t.base] == '\n' {
		return i, true
	}
	return at, false
}

// wholeLines widens the element [from, to) to its whole line (the
// indentation before it and the newline after it) when it stands alone
// on the line, so that removing it leaves no blank line.
func wholeLines(t *tape, from, to int64) span {
	ls, ok := lineStartOK(t, from)
	if ok && to-t.base < int64(len(t.buf)) && t.buf[to-t.base] == '\n' {
		return span{ls, to + 1}
	}
	return span{from, to}
}
