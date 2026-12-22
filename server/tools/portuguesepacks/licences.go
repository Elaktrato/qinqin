package main

import (
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes.
const (
	idWords     = "pt-words"
	idMeaningEN = "enwiktionary-pt-en"
	idMeaningDE = "dewiktionary-pt-de"

	enWiktURL = "https://en.wiktionary.org"
	deWiktURL = "https://de.wiktionary.org"
	kaikkiURL = "https://kaikki.org"
)

// source is one extract a build read: its URL, size and SHA-256.
type source struct {
	url, sha256 string
	size        int64
}

func (s source) line(what string) string {
	return what + ": " + s.url + " (" + itoa(s.size) + " bytes, sha256 " + s.sha256 + ")"
}

const (
	reviewNote = "The variety labels and spelling links qinqin corrected were reviewed by agents acting as native-speaker teachers of " +
		"European Portuguese, not yet by a person."
	enCredit = "English Wiktionary contributors (" + enWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
	deCredit = "German Wiktionary contributors (" + deWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
)

func wordsManifest(version string, reviewed bool) packkit.Manifest {
	note := ""
	if reviewed {
		note = " " + reviewNote
	}
	return packkit.Manifest{
		ID: idWords, Name: "Portuguese words (Wiktionary)", Version: version, Type: "dictionary",
		Language: "pt", License: "CC BY-SA 4.0", Format: "json",
		Attribution: enCredit + "; " + deCredit,
		Notice: "European Portuguese words with their part of speech, gender, plural and feminine forms, conjugation tables, the IPA of " +
			"Portugal and labels for Brazilian words and spellings and spellings from before 1990, from [English Wiktionary](" + enWiktURL +
			") (and, for words it lacks, [German Wiktionary](" + deWiktURL + ")) via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" +
			packkit.BySA4URI + "). This pack holds no meanings: the meaning packs of one language each (enwiktionary-pt-en, " +
			"dewiktionary-pt-de) add them. qinqin chose the Portugal pronunciations, put the European spelling first and linked the " +
			"other spellings to it; this was done automatically and may contain errors." + note,
	}
}

// meaningManifest: an English pack states no glossLanguage (English is the default; the one-pair rule).
func meaningManifest(id, gloss, language, version string, filled bool) packkit.Manifest {
	credit, url, edition := enCredit, enWiktURL, "English"
	if gloss == "de" {
		credit, url, edition = deCredit, deWiktURL, "German"
	}
	if gloss == "en" {
		gloss = ""
	}
	fill := ""
	if filled {
		// #742: the fill-in from translation tables.
		fill = " Words " + edition + " Wiktionary has no Portuguese entry for take their meanings from the " + language + " word's " +
			"translations: the " + language + " words whose translation table lists them."
	}
	return packkit.Manifest{
		ID: id, Name: "Wiktionary Portuguese–" + language, Version: version, Type: "dictionary",
		Language: "pt", GlossLanguage: gloss, RudeLabels: true, License: "CC BY-SA 4.0", Format: "glosses-json",
		Attribution: credit,
		Notice: "The " + language + " meanings of Portuguese words from [" + edition + " Wiktionary](" + url + ") via [kaikki.org](" + kaikkiURL +
			"), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). They attach to the words of pt-words (install it first); the " +
			"words' IPA, gender and tables come from there. Meanings used in Portugal come first, Brazilian ones last with a " +
			"label; qinqin wrote the one-line meanings of other spellings (\"Brazilian spelling of …\")." + fill + " Nothing else was rewritten.",
	}
}

func attribution(m packkit.Manifest, extra ...string) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/portuguesepacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
