package main

import (
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes.
const (
	idWords     = "lt-words"
	idMeaningEN = "enwiktionary-lt-en"
	idMeaningDE = "dewiktionary-lt-de"

	enWiktURL = "https://en.wiktionary.org"
	deWiktURL = "https://de.wiktionary.org"
	kaikkiURL = "https://kaikki.org"

	enCredit = "English Wiktionary contributors (" + enWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
	deCredit = "German Wiktionary contributors (" + deWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
)

// source is one extract a build read: its URL, size and SHA-256.
type source struct {
	url, sha256 string
	size        int64
}

func (s source) line(what string) string {
	return what + ": " + s.url + " (" + strconv.FormatInt(s.size, 10) + " bytes, sha256 " + s.sha256 + ")"
}

func wordsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idWords, Name: "Lithuanian words (Wiktionary)", Version: version, Type: "dictionary",
		Language: "lt", License: "CC BY-SA 4.0", Format: "json", Attribution: enCredit + "; " + deCredit,
		Notice: "Lithuanian words with their accent marks (the stressed syllable and its tone: acute, grave or tilde), part of " +
			"speech, gender and their declension and conjugation tables, from [English Wiktionary](" + enWiktURL + ") (and, for " +
			"words it lacks, [German Wiktionary](" + deWiktURL + ")) via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" +
			packkit.BySA4URI + "). This pack holds no meanings: the meaning packs of one language each (enwiktionary-lt-en, " +
			"dewiktionary-lt-de) add them. Names and inflected forms are left out (lt-forms indexes the forms). qinqin read the " +
			"tables and accent marks automatically, without a person checking each; this may contain errors.",
	}
}

// meaningManifest: an English pack states no glossLanguage (English is the default; the one-pair rule).
func meaningManifest(id, gloss, version string) packkit.Manifest {
	credit, url, edition := enCredit, enWiktURL, "English"
	if gloss == "de" {
		credit, url, edition = deCredit, deWiktURL, "German"
	}
	m := packkit.Manifest{
		ID: id, Name: "Wiktionary Lithuanian–" + edition, Version: version, Type: "dictionary", Language: "lt",
		RudeLabels: true, License: "CC BY-SA 4.0", Format: "glosses-json", Attribution: credit,
		Notice: "The " + edition + " meanings [" + edition + " Wiktionary](" + url + ") gives Lithuanian words, via [kaikki.org](" +
			kaikkiURL + "), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). They attach to the words of lt-words (install it " +
			"first). Each sense is Wiktionary's gloss as written, but for a few that qinqin's review fixed (a missing everyday sense, " +
			"a misleading first sense; server/tools/lithuanianpacks/gloss-overrides.tsv in " + projectRepo + "). Vulgar, obscene, derogatory and offensive " +
			"senses come after the others; they and slang senses are labelled in front.",
	}
	if gloss != "en" {
		m.GlossLanguage = gloss
	}
	return m
}

// attribution is a pack's ATTRIBUTION.md.
func attribution(m packkit.Manifest, extra ...string) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/lithuanianpacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
