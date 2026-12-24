package main

import (
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes, their ids and their texts.
const (
	idWords     = "ru-words"
	idMeaningEN = "openrussian-en"
	idMeaningDE = "openrussian-de"

	bySA4URI       = "https://creativecommons.org/licenses/by-sa/4.0/"
	openRussianURL = "https://en.openrussian.org"
	exportURL      = "https://github.com/Badestrand/russian-dictionary"
	reviewNote     = "Stress marks the qinqin project corrected were reviewed by agents acting as native-speaker teachers of Russian, not yet by a person."
)

// source names the export a build read: its repository, commit and date.
type source struct {
	commit, exportDate string
}

func (s source) credit() string {
	return "OpenRussian.org (" + openRussianURL + ") and its contributors; the export " + exportURL + " at commit " + short(s.commit) +
		" (" + s.exportDate + ")"
}

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func wordsManifest(version string, src source, reviewed bool) packkit.Manifest {
	note := ""
	if reviewed {
		note = " " + reviewNote
	}
	return packkit.Manifest{
		ID: idWords, Name: "Russian words (OpenRussian)", Version: version, Type: "dictionary",
		Language: "ru", License: "CC BY-SA 4.0", Format: "json",
		Attribution: src.credit(),
		Notice: "Russian words with their stress, part of speech, gender, animacy, aspect and aspect partners, and their declension and " +
			"conjugation tables, from [OpenRussian](" + openRussianURL + ")'s published export ([" + exportURL + "](" + exportURL + "), " +
			src.exportDate + "), shared under [CC BY-SA 4.0](" + bySA4URI + "). This pack holds no meanings: the meaning packs of one " +
			"language each (openrussian-en, openrussian-de) add them. qinqin converted the stress marks to accents and left out forms the " +
			"export marks as rare or that are not Russian letters; the conversion was made automatically and may contain errors." + note,
	}
}

// meaningManifest: an English pack states no glossLanguage (English is the default; the Russian packs' rule l).
func meaningManifest(id, gloss, language, version string, src source) packkit.Manifest {
	if gloss == "en" {
		gloss = ""
	}
	return packkit.Manifest{
		ID: id, Name: "OpenRussian Russian–" + language, Version: version, Type: "dictionary",
		Language: "ru", GlossLanguage: gloss, License: "CC BY-SA 4.0", Format: "glosses-json",
		Attribution: src.credit(),
		Notice: "The " + language + " meanings of Russian words from [OpenRussian](" + openRussianURL + ")'s published export ([" + exportURL +
			"](" + exportURL + "), " + src.exportDate + "), shared under [CC BY-SA 4.0](" + bySA4URI + "). They attach to the words of " +
			"ru-words (install it first); the words' stress and tables come from there. Senses and meanings are split as the export " +
			"separates them; nothing was rewritten.",
	}
}

func bySALicence(applies string) string {
	return "Applies to: " + applies + "\n\nCreative Commons Attribution-ShareAlike 4.0 International, verbatim from\n" +
		"https://creativecommons.org/licenses/by-sa/4.0/legalcode.txt\n\n" + packkit.CCBySA4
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
	b.WriteString("- Built by server/tools/russianpacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
