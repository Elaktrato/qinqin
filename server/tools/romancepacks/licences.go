package main

import (
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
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
	enCredit = "English Wiktionary contributors (" + enWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
	deCredit = "German Wiktionary contributors (" + deWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
)

func (l *language) wordsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: l.idWords(), Name: l.Name + " words (Wiktionary)", Version: version, Type: "dictionary",
		Language: l.Code, License: "CC BY-SA 4.0", Format: "json",
		Attribution: enCredit + "; " + deCredit,
		Notice: l.Name + " words with their part of speech, gender, plural and feminine forms, conjugation tables, the IPA of " +
			l.TaughtName + " and labels for regional words and for other spellings, from [English Wiktionary](" + enWiktURL +
			") (and, for words it lacks, [German Wiktionary](" + deWiktURL + ")) via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" +
			packkit.BySA4URI + "). This pack holds no meanings: the meaning packs of one language each (" + l.idMeaningEN() + ", " +
			l.idMeaningDE() + ") add them. qinqin chose the pronunciation of " + l.TaughtName + " and linked other spellings to their " +
			"headword; this was done automatically and may contain errors.",
	}
}

// meaningManifest: an English pack states no glossLanguage (English is the default; the one-pair rule).
func (l *language) meaningManifest(id, gloss, language, version string, filled bool) packkit.Manifest {
	credit, url, edition := enCredit, enWiktURL, "English"
	if gloss == "de" {
		credit, url, edition = deCredit, deWiktURL, "German"
	}
	if gloss == "en" {
		gloss = ""
	}
	fill := ""
	if filled {
		fill = " Words " + edition + " Wiktionary has no " + l.Name + " entry for take their meanings from the " + language + " word's " +
			"translations: the " + language + " words whose translation table lists them."
	}
	return packkit.Manifest{
		ID: id, Name: "Wiktionary " + l.Name + "–" + language, Version: version, Type: "dictionary",
		Language: l.Code, GlossLanguage: gloss, RudeLabels: true, License: "CC BY-SA 4.0", Format: "glosses-json",
		Attribution: credit,
		Notice: "The " + language + " meanings of " + l.Name + " words from [" + edition + " Wiktionary](" + url + ") via [kaikki.org](" + kaikkiURL +
			"), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). They attach to the words of " + l.idWords() + " (install it first); the " +
			"words' IPA, gender and tables come from there. Meanings used in " + l.TaughtName + " come first, regional ones last with a " +
			"label; qinqin wrote the one-line meanings of other spellings (\"obsolete spelling of …\")." + fill + " Nothing else was rewritten.",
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
	b.WriteString("- Built by server/tools/romancepacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
