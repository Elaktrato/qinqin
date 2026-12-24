package main

import "strings"

// The packs this tool writes, their ids and their texts.
const (
	idDictionary = "dewiktionary-hr"
	idFrequency  = "de-frequency"
	idSentences  = "de-sentences-tatoeba-hr" // the Croatian pair; sentencesID names the others
	idAI         = "de-hr-ai"

	bySA4URI  = "https://creativecommons.org/licenses/by-sa/4.0/"
	by2FRURI  = "https://creativecommons.org/licenses/by/2.0/fr/"
	wiktURL   = "https://de.wiktionary.org"
	kaikkiURL = "https://kaikki.org/dewiktionary/"
	freqURL   = "https://github.com/hermitdave/FrequencyWords"
)

func dictionaryManifest(version string) manifest {
	return manifest{
		ID: idDictionary, Name: "Wiktionary German–Croatian", Version: version, Type: "dictionary",
		Language: "de", GlossLanguage: "hr", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "German Wiktionary contributors (" + wiktURL + "), extracted by wiktextract via kaikki.org (" + kaikkiURL + "); corrections by qinqin contributors",
		Notice: "The Croatian translations that [German Wiktionary](" + wiktURL + ") lists for German words, with the article and plural of nouns " +
			"and the IPA pronunciation, from the [kaikki.org](" + kaikkiURL + ") extract of " + version + ", shared under [CC BY-SA 4.0](" + bySA4URI + "). " +
			"Irregular forms (ging, gegangen, Häuser, besser) have short entries in Croatian that point to the dictionary form; qinqin wrote those from " +
			"Wiktionary's inflection tables, which the word pages also show (declension, conjugation, comparison). For common words (about A1 to B1) " +
			"qinqin's reviewed corrections put the everyday meaning first, add it where Wiktionary lists none (Fuß: stopalo) and write standard " +
			"Croatian for a misspelt or non-standard translation; agents acting as teachers made them, nobody has checked them one by one yet. " +
			"The selection and grouping were made automatically and may contain errors.",
	}
}

func frequencyManifest(version string) manifest {
	return manifest{
		ID: idFrequency, Name: "German word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "de", License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); word forms grouped by German Wiktionary's inflection tables",
		Notice: "How often German words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for German " +
			"(OpenSubtitles 2018, [CC BY-SA 4.0](" + bySA4URI + ")). qinqin added the counts of every form of a word to its dictionary form, " +
			"using German Wiktionary's inflection tables (CC BY-SA 4.0); a form that may belong to several words counts for each.",
	}
}

// sentencesID is the id of the German sentences pack with translations in gloss (hr, en).
func sentencesID(gloss string) string { return "de-sentences-tatoeba-" + gloss }

// sentencesManifest is the manifest of the German sentences pack with translations in gloss, whose English name is
// name; glossLanguage makes the pack come only with that meaning language.
func sentencesManifest(version, gloss, name string) manifest {
	return manifest{
		ID: sentencesID(gloss), Name: "Tatoeba German sentences with " + name + " translations", Version: version, Type: "sentences",
		Language: "de", GlossLanguage: gloss, License: "CC BY 2.0 FR; word filing from German Wiktionary, CC BY-SA 4.0", Format: "json",
		Attribution: "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page",
		Notice: "German example sentences with " + name + " translations from [Tatoeba](https://tatoeba.org), export of " + version +
			", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + by2FRURI + "). Each sentence shows its owner and links to its page. " +
			"qinqin filed the sentences under dictionary words with German Wiktionary's inflection tables ([CC BY-SA 4.0](" + bySA4URI + ")); " +
			"the filing was made automatically and may contain errors.",
	}
}

func aiManifest(version string) manifest {
	return manifest{
		ID: idAI, Name: "AI German–Croatian meanings", Version: version, Type: "dictionary",
		Language: "de", GlossLanguage: "hr", License: "CC BY-SA 4.0", Format: "json",
		Attribution: "Croatian meanings written by an AI model (Claude, Anthropic) for qinqin from German Wiktionary's definitions (" + wiktURL + "); qinqin contributors",
		Notice: "Croatian meanings for frequent German words that [German Wiktionary](" + wiktURL + ") gives no Croatian translation for. " +
			"An AI model (Claude, by Anthropic) wrote them for qinqin, working from Wiktionary's German definitions; nobody has checked them " +
			"one by one, so a meaning can be wrong or too narrow. For common words (about A1 to B1) agents acting as teachers put the " +
			"everyday meaning first and corrected misspelt or non-standard Croatian. Because they were made from Wiktionary's text, they are shared under the same " +
			"licence, [CC BY-SA 4.0](" + bySA4URI + "). The words' article, IPA and inflection tables come from German Wiktionary. " +
			"Report a wrong meaning with the entry's correction button.",
	}
}

func bySALicence(applies string) string {
	return "Applies to: " + applies + "\n\nCreative Commons Attribution-ShareAlike 4.0 International, verbatim from\n" +
		"https://creativecommons.org/licenses/by-sa/4.0/legalcode.txt\n\n" + ccBySA4
}

func sentencesLicence() string {
	return `Applies to: the sentences and translations in this directory (sentences.json),
which come from Tatoeba (https://tatoeba.org), and the filing of the sentences
under dictionary words, which qinqin generated from German Wiktionary.

Sentence text on Tatoeba is licensed under the Creative Commons Attribution
2.0 France licence (CC BY 2.0 FR). As that licence allows (section 4a), this
file gives its Uniform Resource Identifier instead of a copy:

    https://creativecommons.org/licenses/by/2.0/fr/legalcode

The owner of each sentence (as listed by Tatoeba) is on every sentence of
sentences.json ("id" and "by", and "tid" and "tby" for its translation), and
qinqin shows them with the sentence.

The word filing derives from German Wiktionary (https://de.wiktionary.org),
licensed under the Creative Commons Attribution-ShareAlike 4.0 International
licence (CC BY-SA 4.0): ` + bySA4URI + `
The full CC BY-SA 4.0 text ships with the dewiktionary-hr dictionary pack.
`
}

func attribution(m manifest, extra ...string) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/germanpacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
