package main

import (
	"slices"
	"strings"
)

// Register notes: German Wiktionary labels a meaning that is slang, rude or
// colloquial (a sense's tags and raw tags: "derogatory", "Jugendsprache").
// The build gives the AI each meaning's label as a Croatian note (gaps.tsv),
// and the Wiktionary pack writes the slang and rude ones after each Croatian
// gloss of that meaning ("pička (vulgarno)"). The app shows a note as part
// of the gloss; vulgarno is also read as the vulgar label
// (lexicon/labels.go), so such a gloss folds with the rude ones.

// registerRules map a tag or raw tag (lower case, a raw tag may be several
// labels joined by commas) to its Croatian note, in the order notes are
// written: the register first, then the rude label.
var registerRules = []struct {
	labels []string
	note   string
}{
	{[]string{"colloquial", "casual", "umgangssprachlich", "familiär", "salopp"}, "razgovorno"},
	{[]string{"slang", "jugendsprache", "jugendsprachlich"}, "žargon"},
	{[]string{"humorous", "jocular", "scherzhaft", "ironisch"}, "šaljivo"},
	{[]string{"impolite"}, "nepristojno"},
	{[]string{"vulgar", "vulgär", "derb", "obszön"}, "vulgarno"},
	{[]string{"derogatory", "pejorative", "pejorativ", "abwertend", "abschätzig", "verächtlich", "schimpfwort", "beleidigend"}, "pogrdno"},
}

// hedges before a label in a raw tag make it a sometimes-label ("oft
// abwertend"): its note says so ("često pogrdno"), which no reader counts
// as a rude label.
var hedges = []string{"oft", "meist", "teilweise", "manchmal", "auch", "mitunter"}

// registerNote is the Croatian note of a meaning with these tags and raw
// tags, "" for none: "razgovorno", "žargon, pogrdno", "često pogrdno".
func registerNote(tags, raw []string) string {
	var labels []string
	for _, t := range tags {
		labels = append(labels, strings.ToLower(t))
	}
	for _, r := range raw {
		for _, p := range strings.Split(r, ",") {
			if p = strings.ToLower(strings.TrimSpace(p)); p != "" {
				labels = append(labels, p)
			}
		}
	}
	var notes []string
	for _, rule := range registerRules {
		note := ""
		for _, l := range labels {
			words := strings.Fields(l)
			if len(words) == 0 || !slices.Contains(rule.labels, words[len(words)-1]) {
				continue
			}
			if len(words) > 1 && slices.Contains(hedges, words[len(words)-2]) {
				if note == "" {
					note = "često " + rule.note
				}
				continue
			}
			note = rule.note
		}
		if note != "" {
			notes = append(notes, note)
		}
	}
	return strings.Join(notes, ", ")
}

// withNote writes the note after a gloss in brackets, unless the gloss
// already ends in a bracketed note.
func withNote(gloss, note string) string {
	if note == "" || strings.HasSuffix(gloss, ")") {
		return gloss
	}
	return gloss + " (" + note + ")"
}

// dictionaryNotes are the notes the Wiktionary pack writes after its
// translations: German Wiktionary marks many an everyday word colloquial
// (Auto, Doktor), so only slang and the rude labels go on; the AI gets
// every note with the meanings it translates (gaps.tsv).
var dictionaryNotes = []string{"žargon", "nepristojno", "vulgarno", "pogrdno"}

// dictionaryNote is the part of a note the Wiktionary pack writes.
func dictionaryNote(note string) string {
	var keep []string
	for _, n := range strings.Split(note, ", ") {
		if slices.Contains(dictionaryNotes, n) {
			keep = append(keep, n)
		}
	}
	return strings.Join(keep, ", ")
}

// groupNote is the note of translations given for the meanings keys: the
// note those meanings share (the part the Wiktionary pack writes,
// dictionaryNote), "" when they differ or have none.
func (l *headword) groupNote(keys []string) string {
	note, first := "", true
	for _, k := range keys {
		if k == "" || strings.HasSuffix(k, ":") {
			return "" // translations given for no meaning
		}
		n, found := "", false
		for _, s := range l.senses {
			if s.index == k {
				n, found = dictionaryNote(s.note), true
				break
			}
		}
		if !found {
			return ""
		}
		if first {
			note, first = n, false
		} else if n != note {
			return ""
		}
	}
	return note
}
