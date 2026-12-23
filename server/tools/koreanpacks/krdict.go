package main

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The krdict export (한국어기초사전 "사전 전체 내려받기", LMF DTD rev. 16):
// LexicalResource > Lexicon > LexicalEntry, every value an att/val feat.
// Only what the packs use is decoded; examples, media (sound, pictures,
// video: not open, never shipped) and everything else are skipped.

type feat struct {
	Att string `xml:"att,attr"`
	Val string `xml:"val,attr"`
}

type feats []feat

// get is the first value of att, trimmed; all every value.
func (fs feats) get(att string) string {
	for _, f := range fs {
		if f.Att == att {
			return strings.TrimSpace(f.Val)
		}
	}
	return ""
}

func (fs feats) all(att string) []string {
	var out []string
	for _, f := range fs {
		if f.Att == att && strings.TrimSpace(f.Val) != "" {
			out = append(out, strings.TrimSpace(f.Val))
		}
	}
	return out
}

type xFeats struct {
	Feats feats `xml:"feat"`
}

type xWordForm struct {
	Feats feats    `xml:"feat"`
	Reps  []xFeats `xml:"FormRepresentation"`
}

type xSense struct {
	ID          string   `xml:"val,attr"`
	Feats       feats    `xml:"feat"`
	Relations   []xFeats `xml:"SenseRelation"`
	Equivalents []xFeats `xml:"Equivalent"`
}

// xEntry is one LexicalEntry: <LexicalEntry att="id" val="27733">.
type xEntry struct {
	ID        string      `xml:"val,attr"`
	Feats     feats       `xml:"feat"`
	Lemmas    []xFeats    `xml:"Lemma"`
	WordForms []xWordForm `xml:"WordForm"`
	Related   []xFeats    `xml:"RelatedForm"`
	Senses    []xSense    `xml:"Sense"`
}

// Limits of the reader: one file, and the entries of one file.
const (
	maxFileBytes    = 128 << 20
	maxFileEntries  = 200000
	maxEntryWritten = 200
)

// controlStripper drops the C0 control characters other than tab, line
// feed and carriage return (krdict's export holds stray ones, such as
// U+0008 inside Arabic definitions, that a strict XML parser refuses) and
// counts them. Bytewise is safe: no UTF-8 continuation byte is below 0x80.
type controlStripper struct {
	r       io.Reader
	removed int
}

func (c *controlStripper) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	j := 0
	for i := 0; i < n; i++ {
		b := p[i]
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' {
			c.removed++
			continue
		}
		p[j] = b
		j++
	}
	return j, err
}

// readStats counts what the reader saw.
type readStats struct {
	files, entries, controls int
}

// readExport reads every krdict/NNN.xml in dir in name order.
func readExport(dir string) ([]xEntry, readStats, error) {
	var rs readStats
	names, err := filepath.Glob(filepath.Join(dir, "*.xml"))
	if err != nil {
		return nil, rs, err
	}
	slices.Sort(names)
	if len(names) == 0 {
		return nil, rs, fmt.Errorf("%s: no krdict *.xml files", dir)
	}
	var all []xEntry
	for _, n := range names {
		f, err := os.Open(n)
		if err != nil {
			return nil, rs, err
		}
		es, removed, err := readEntries(io.LimitReader(f, maxFileBytes+1))
		f.Close()
		if err != nil {
			return nil, rs, fmt.Errorf("%s: %w", filepath.Base(n), err)
		}
		rs.files++
		rs.entries += len(es)
		rs.controls += removed
		all = append(all, es...)
	}
	return all, rs, nil
}

// readEntries decodes the LexicalEntry elements of one export file. The
// fuzz target's entry point (FuzzReadEntries).
func readEntries(r io.Reader) ([]xEntry, int, error) {
	cs := &controlStripper{r: r}
	counted := &countingReader{r: cs}
	d := xml.NewDecoder(bufio.NewReader(counted))
	d.Strict = true
	var out []xEntry
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, cs.removed, err
		}
		if counted.n > maxFileBytes {
			return nil, cs.removed, fmt.Errorf("more than %d bytes", maxFileBytes)
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "LexicalEntry" {
			continue
		}
		var e xEntry
		if err := d.DecodeElement(&e, &se); err != nil {
			return nil, cs.removed, err
		}
		if len(out) >= maxFileEntries {
			return nil, cs.removed, fmt.Errorf("more than %d entries", maxFileEntries)
		}
		out = append(out, e)
	}
	return out, cs.removed, nil
}

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}
