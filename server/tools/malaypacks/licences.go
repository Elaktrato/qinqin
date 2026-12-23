package main

import (
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes, their ids and their texts.
const (
	idDictionary = "enwiktionary-ms-en"
	idForms      = "ms-forms"
	idFrequency  = "ms-frequency"
	idAI         = "ms-en-ai"

	enWiktURL  = "https://en.wiktionary.org"
	kaikkiURL  = "https://kaikki.org/dictionary/Malay/"
	freqURL    = "https://github.com/hermitdave/FrequencyWords"
	wordnetURL = "https://wn-msa.sourceforge.net/"
	licence    = "CC BY-SA 4.0"
)

func dictionaryManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idDictionary, Name: "Wiktionary Malay–English", Version: version, Type: "dictionary",
		Language: "ms", RudeLabels: true, License: licence, Format: "json",
		Attribution: "English Wiktionary contributors (" + enWiktURL + "), extracted by wiktextract via kaikki.org (" + kaikkiURL + ")",
		Notice: "The English meanings of Malay words from [English Wiktionary](" + enWiktURL + "), with their IPA pronunciation, from the " +
			"[kaikki.org](" + kaikkiURL + ") extract of " + version + ", shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). " +
			"Meanings Wiktionary labels as Indonesian keep the label \"(Indonesia)\" and come after the Malaysian ones; Jawi spellings " +
			"are left out. Words that are only a form or a spelling of another word point to it. The selection was made automatically " +
			"and may contain errors.",
	}
}

func formsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idForms, Name: "Malay word forms", Version: version, Type: "lemma-forms",
		Language: "ms", License: licence, Format: "forms-tsv",
		Attribution: "English Wiktionary contributors (" + enWiktURL + ") via kaikki.org (" + kaikkiURL + "); affix rules by qinqin contributors",
		Notice: "Leads an affixed or doubled Malay word (mengatakan, dimakan, rumahnya, buku-buku) to the word it is built on. " +
			"The forms come from [English Wiktionary](" + enWiktURL + ")'s Malay entries (the forms and form-of pages, via " +
			"[kaikki.org](" + kaikkiURL + ")) and from qinqin's affix rules (meN-, di-, ber-, ter-, peN-, ke-...-an, -kan, -i, -an, " +
			"-nya, -lah, doubling), run over the words of the frequency list and of the example sentences, each led to the nearest " +
			"word the dictionaries have. Shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). A rule can find a wrong root.",
	}
}

func frequencyManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idFrequency, Name: "Malay word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "ms", License: licence, Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); forms grouped by the ms-forms index",
		Notice: "How often Malay words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for Malay " +
			"(OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + ")). qinqin counted each listed word for the dictionary word it is, " +
			"else for the word the ms-forms index leads it to; words that are only Indonesian, names and words no dictionary has take no count.",
	}
}

func aiManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idAI, Name: "AI Malay–English meanings", Version: version, Type: "dictionary",
		Language: "ms", License: licence, Format: "json",
		Attribution: "English meanings written by an AI model (Claude, Anthropic) for qinqin, with English Wiktionary (" + enWiktURL +
			") and Wordnet Bahasa (" + wordnetURL + ") as hints; qinqin contributors",
		Notice: "English meanings for frequent Malay words that [English Wiktionary](" + enWiktURL + ") has no entry for (mostly affixed " +
			"words with a meaning of their own, such as pengawasan or menghabiskan). An AI model (Claude, by Anthropic) wrote them for qinqin, " +
			"given the root word's Wiktionary meaning and the English words [Wordnet Bahasa](" + wordnetURL + ") (MIT licence) links to the word; " +
			"agents acting as Malay teachers reviewed them, but no person has checked them one by one, so a meaning can be wrong or too narrow. " +
			"Because they were made with Wiktionary's text, they are shared under the same licence, [CC BY-SA 4.0](" + packkit.BySA4URI + "). " +
			"Report a wrong meaning with the entry's correction button.",
	}
}

func bySALicence(what string) []byte {
	return []byte(packkit.BySALicence(what))
}

func attribution(m packkit.Manifest, extra ...string) []byte {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/malaypacks (docs/wiki/Data-and-licences.md).\n")
	return []byte(b.String())
}
