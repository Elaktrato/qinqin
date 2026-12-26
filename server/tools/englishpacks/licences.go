package main

import (
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The packs this tool writes.
const (
	idWords     = "en-words"
	idMeaningEN = "enwiktionary-en-en"
	idMeaningDE = "dewiktionary-en-de"
	idMeaningHR = "enwiktionary-en-hr"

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
	return what + ": " + s.url + " (" + strconv.FormatInt(s.size, 10) + " bytes, sha256 " + s.sha256 + ")"
}

const (
	enCredit = "English Wiktionary contributors (" + enWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
	deCredit = "German Wiktionary contributors (" + deWiktURL + "), via kaikki.org's wiktextract extract (" + kaikkiURL + ")"
)

func wordsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idWords, Name: "English words (Wiktionary)", Version: version, Type: "dictionary",
		Language: "en", License: "CC BY-SA 4.0", Format: "json",
		Attribution: enCredit,
		Notice: "English words with their part of speech, British IPA (Received Pronunciation) and, where it differs, American IPA (a word " +
			"Wiktionary gives only an American IPA has only that), " +
			"and labels for American words and spellings, from [English Wiktionary](" + enWiktURL + ") via [kaikki.org](" + kaikkiURL +
			"), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "). This pack holds no meanings: the meaning packs of one " +
			"language each (enwiktionary-en-en, dewiktionary-en-de, enwiktionary-en-hr) add them. qinqin teaches British English: " +
			"it made the British spelling the headword where Wiktionary keeps the meanings on the American one (colour, not color), " +
			"marked words used only in North America, and left out the names of people, rare names, old words and old meanings. This was done automatically " +
			"and may contain errors.",
	}
}

// meaningManifest: the English pack states no glossLanguage (English is the default; the one-pair rule).
func meaningManifest(id, gloss, version string) packkit.Manifest {
	m := packkit.Manifest{ID: id, Version: version, Type: "dictionary", Language: "en", RudeLabels: id == idMeaningEN,
		License: "CC BY-SA 4.0", Format: "glosses-json"}
	tail := " They attach to the words of en-words (install it first); the words' IPA and labels come from there. A US spelling " +
		"gets one line naming its British headword, written by qinqin."
	switch gloss {
	case "en":
		m.Name, m.Attribution = "Wiktionary English–English", enCredit
		m.Notice = "English definitions of English words from [English Wiktionary](" + enWiktURL + ") via [kaikki.org](" + kaikkiURL +
			"), shared under [CC BY-SA 4.0](" + packkit.BySA4URI + "), for learners who read English explanations. Old and rare " +
			"meanings are left out, and a British spelling's meanings drop the labels that only say where the American spelling " +
			"is used (\"(US)\"); a definition over 300 characters is shortened to its first sentences or clauses, and a word " +
			"keeps at most 32 meanings; otherwise the text is Wiktionary's, except for the teacher review's fixes listed in the build report." + tail
	case "de":
		m.Name, m.GlossLanguage, m.Attribution = "Wiktionary English–German", "de", enCredit+"; "+deCredit
		m.Notice = "German meanings of English words: from the German lines of the translation tables of [English Wiktionary](" + enWiktURL +
			"), one meaning per table with the English sense it translates in brackets, and for a word with no German line from " +
			"[German Wiktionary](" + deWiktURL + ")'s English entries, both via [kaikki.org](" + kaikkiURL + ") and shared under [CC BY-SA 4.0](" +
			packkit.BySA4URI + "). qinqin put the article in front of German nouns from the lines' gender." + tail
	case "hr":
		m.Name, m.GlossLanguage, m.Attribution = "Wiktionary English–Croatian", "hr", enCredit
		m.Notice = "Croatian meanings of English words from the Croatian and Serbo-Croatian lines of the translation tables of " +
			"[English Wiktionary](" + enWiktURL + ") via [kaikki.org](" + kaikkiURL + "), shared under [CC BY-SA 4.0](" + packkit.BySA4URI +
			"), one meaning per table with the English sense it translates in brackets. qinqin kept only the lines in Latin script " +
			"that are not marked Serbian, Bosnian or ekavian, and took off the tone and length marks Wiktionary writes (kȕća is " +
			"kuća); words the tables give for several of these languages may still be Serbian or Bosnian rather than Croatian." + tail
	}
	return m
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
	b.WriteString("- Built by server/tools/englishpacks (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
