package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// kEntry is the part of one wiktextract (English edition) entry the tool
// reads; other fields are ignored. The schema: wiktextract's
// src/wiktextract/extractor/en/type_utils.py (WordData).
type kEntry struct {
	Word               string      `json:"word"`
	Lang               string      `json:"lang"`
	LangCode           string      `json:"lang_code"`
	Pos                string      `json:"pos"`
	EtymologyText      string      `json:"etymology_text"`
	EtymologyTemplates []kTemplate `json:"etymology_templates"`
	Senses             []kSense    `json:"senses"`
	Sounds             []kSound    `json:"sounds"`
	Forms              []struct{}  `json:"forms"`
}

// kTemplate is one template expanded in a section: its name, its
// arguments (only the string ones are kept) and its expansion.
type kTemplate struct {
	Name      string
	Args      map[string]string
	Expansion string
}

func (t *kTemplate) UnmarshalJSON(b []byte) error {
	var raw struct {
		Name      string                     `json:"name"`
		Args      map[string]json.RawMessage `json:"args"`
		Expansion string                     `json:"expansion"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	t.Name, t.Expansion, t.Args = raw.Name, raw.Expansion, map[string]string{}
	for k, v := range raw.Args {
		var s string
		if json.Unmarshal(v, &s) == nil {
			t.Args[k] = s
		}
	}
	return nil
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	RawGlosses []string `json:"raw_glosses"`
	Tags       []string `json:"tags"`
}

type kSound struct {
	IPA string `json:"ipa"`
}

func decodeEntry(line []byte) (kEntry, error) {
	var e kEntry
	err := json.Unmarshal(line, &e)
	return e, err
}

// maxLine is the longest extract line read (a few English entries run to
// megabytes); a longer line stops the run.
const maxLine = 64 << 20

// unreadable is one extract line that did not decode.
type unreadable struct {
	line int
	err  string
}

// eachEntry calls fn for every entry of a JSONL extract. A line that does
// not decode is collected and skipped (the report lists the first ones);
// blank lines are skipped.
func eachEntry(r io.Reader, fn func(kEntry) error) (lines int, bad []unreadable, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), maxLine)
	for sc.Scan() {
		lines++
		b := sc.Bytes()
		if len(b) == 0 {
			continue
		}
		e, derr := decodeEntry(b)
		if derr != nil {
			bad = append(bad, unreadable{lines, derr.Error()})
			continue
		}
		if err := fn(e); err != nil {
			return lines, bad, err
		}
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return lines, bad, fmt.Errorf("line %d is longer than %d bytes", lines+1, maxLine)
		}
		return lines, bad, err
	}
	return lines, bad, nil
}
