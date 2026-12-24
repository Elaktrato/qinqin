package main

import (
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes, their ids and their texts.
const (
	idWords     = "ko-words"
	idMeaningEN = "krdict-en"
	idMeaningES = "krdict-es"

	licence      = "CC BY-SA 2.0 KR"
	bySA2KRURI   = "https://creativecommons.org/licenses/by-sa/2.0/kr/"
	krdictURL    = "https://krdict.korean.go.kr"
	policyURL    = "https://krdict.korean.go.kr/kor/kboardPolicy/copyRightTermsInfo"
	legalCodeSrc = "https://github.com/creativecommons/cc-legal-tools-data/blob/main/docs/licenses/by-sa/2.0/kr/legalcode.ko.html"
)

// source names the export a build read: the mirror, its commit and the export's date.
type source struct {
	repository, commit, exportDate string
}

func (s source) credit() string {
	return "National Institute of Korean Language (국립국어원), Basic Korean Dictionary (한국어기초사전, " + krdictURL + "); the full XML export of " +
		s.exportDate + " as mirrored at " + s.repository + " (commit " + short(s.commit) + ")"
}

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func wordsManifest(version string, src source) packkit.Manifest {
	return packkit.Manifest{
		ID: idWords, Name: "Korean words (Basic Korean Dictionary)", Version: version, Type: "dictionary",
		Language: "ko", License: licence, Format: "json",
		Attribution: src.credit(),
		Notice: "Korean words with their standard pronunciation, part of speech, learner level, Hanja or loanword origin, " +
			"semantic category, sample conjugated forms, related words and grammar expressions, from the National Institute of " +
			"Korean Language's [Basic Korean Dictionary](" + krdictURL + ") (한국어기초사전, export of " + src.exportDate + "), shared under " +
			"[CC BY-SA 2.0 KR](" + bySA2KRURI + ") ([copyright policy](" + policyURL + ")). This pack holds no meanings: the meaning packs " +
			"of one language each (krdict-en, krdict-es) add them. The dictionary's audio, pictures and video are not open and are " +
			"not included. qinqin converted the export automatically (vowel length marks dropped from the pronunciations, stray " +
			"control characters removed); the conversion may contain errors.",
	}
}

// meaningManifest: an English pack states no glossLanguage (English is the default; the one-pair rule).
func meaningManifest(id, gloss, language, version string, src source) packkit.Manifest {
	if gloss == "en" {
		gloss = ""
	}
	return packkit.Manifest{
		ID: id, Name: "Basic Korean Dictionary Korean–" + language, Version: version, Type: "dictionary",
		Language: "ko", GlossLanguage: gloss, License: licence, Format: "glosses-json",
		Attribution: src.credit(),
		Notice: "The " + language + " equivalents of the Korean words' senses from the National Institute of Korean Language's " +
			"[Basic Korean Dictionary](" + krdictURL + ") (한국어기초사전, export of " + src.exportDate + "), shared under " +
			"[CC BY-SA 2.0 KR](" + bySA2KRURI + "). They attach to the words of ko-words (install it first). Each sense's equivalent " +
			"is split into meanings at its commas and semicolons (the export's HTML entities decoded first). A later sense that gives " +
			"only the headword's romanization, or any sense of only \"no equivalent expression\", is left out when another sense of the word is a " +
			"meaning (a first sense of only the romanization stays and counts as one: 씨름 \"ssireum\"), and so is a sense " +
			"that repeats an earlier one; a few senses are reworded by qinqin's reviewed corrections (overrides.tsv in qinqin's " +
			"server/tools/koreanpacks).",
	}
}

func licenceText(applies string) string {
	return "Applies to: " + applies + "\n\nCreative Commons Korea Attribution-ShareAlike 2.0 (저작자표시-동일조건변경허락 2.0 대한민국), " +
		"https://creativecommons.org/licenses/by-sa/2.0/kr/legalcode\nThe Korean legal code is the only official text; " +
		"this copy was read from " + legalCodeSrc + " and converted to plain text.\n\n" + ccBySA2KR
}

func bySA4Licence(applies string) string {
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
	b.WriteString("- Built by server/tools/koreanpacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
