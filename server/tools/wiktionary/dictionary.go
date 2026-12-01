package main

import (
	"slices"
	"strings"
)

// jsonEntry is one line of a dictionary pack's dictionary.json (format
// "json", server/internal/dict/import.go): the importer merges lines of
// the same written form and kind, each line one sense.
type jsonEntry struct {
	Written  string        `json:"written"`
	Kind     string        `json:"kind"`
	Readings []jsonReading `json:"readings,omitempty"`
	Glosses  []string      `json:"glosses"`
}

type jsonReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Dictionary mapping limits.
const (
	maxIPA         = 3
	maxGlossBytes  = 500
	maxWordBytes   = 200
	readingTypeIPA = "ipa"
)

// lineStats is what one entry lost on the way: inflected forms (the json
// format has no place for them), senses without a usable gloss, and its
// part of speech.
type lineStats struct {
	forms      int
	noGloss    int
	posDropped bool
}

// dictionaryLines maps one extract entry to dictionary.json lines
// (docs/contracts/origins/README.md, "A dictionary from any extract"):
// one line per sense with a gloss; the written form is the headword, kind
// "character" for a character entry, the readings its first IPA
// transcriptions, the gloss Wiktionary's raw gloss (with its labels) when
// given, else the most specific gloss. nil for another language's entry.
func dictionaryLines(e kEntry, language string) ([]jsonEntry, lineStats) {
	st := lineStats{forms: len(e.Forms), posDropped: e.Pos != ""}
	word := strings.TrimSpace(e.Word)
	if e.LangCode != language || word == "" || len(word) > maxWordBytes || strings.ContainsAny(word, "\n\t") {
		return nil, lineStats{}
	}
	kind := "word"
	if e.Pos == "character" {
		kind = "character"
	}
	var readings []jsonReading
	for _, s := range e.Sounds {
		ipa := cleanText(s.IPA)
		if ipa == "" || slices.ContainsFunc(readings, func(r jsonReading) bool { return r.Value == ipa }) {
			continue
		}
		if len(readings) == maxIPA {
			break
		}
		readings = append(readings, jsonReading{Type: readingTypeIPA, Value: ipa})
	}
	var out []jsonEntry
	for _, s := range e.Senses {
		gloss := ""
		if n := len(s.RawGlosses); n > 0 {
			gloss = cleanText(s.RawGlosses[n-1])
		}
		if gloss == "" && len(s.Glosses) > 0 {
			gloss = cleanText(s.Glosses[len(s.Glosses)-1])
		}
		if gloss == "" || len(gloss) > maxGlossBytes || slices.Contains(s.Tags, "no-gloss") {
			st.noGloss++
			continue
		}
		out = append(out, jsonEntry{Written: word, Kind: kind, Readings: readings, Glosses: []string{gloss}})
	}
	return out, st
}
