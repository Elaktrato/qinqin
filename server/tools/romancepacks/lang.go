package main

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// language is what the build knows of one study language: its codes and names, the variety taught and the other
// regions' words, the head template that gives a noun's gender, and the few words its rules name. One file per
// language (lang_fr.go, lang_it.go) registers one; everything else in the tool is the same for all.
type language struct {
	// Code is the language code of the extracts' entries and of the packs (fr).
	Code string
	// Name and GermanName are its English and German names (French, Französisch), for the manifests and reports.
	Name, GermanName string
	// EnwiktURL and DewiktURL are where kaikki.org serves the extracts (for ATTRIBUTION.md).
	EnwiktURL, DewiktURL string

	// Taught is the variety value of a word of the taught variety only (FR), Other of a word of the other regions only
	// (regional); TaughtName and OtherName name them in reports and filled.tsv ("France", "regional").
	Taught, Other         string
	TaughtName, OtherName string
	// TaughtTags are English Wiktionary's region tags of the taught variety; MainTags those of them that stand for the
	// whole of it (a pronunciation tagged with another taught tag, Toulouse, is one region's and is left out).
	TaughtTags, MainTags []string
	// FallbackTags are the TaughtTags whose pronunciation stands in for the standard when a page gives no other one
	// of the taught variety (French: Paris; nom has only "Paris" /nɔ̃/ and "Quebec").
	FallbackTags []string
	// ReflexiveIPA writes a pronominal verb's reflexive pronoun before the IPA of its base verb, for a pronominal page
	// that has no pronunciation of its own (French s'appeler from appeler): headword prefix to IPA prefix.
	ReflexiveIPA map[string]string
	// OtherTags are the region tags of the other varieties.
	OtherTags []string
	// TaughtWords and OtherWords are the words of a German raw label or an English gloss label that name a region of
	// either (lower case, matched as substrings).
	TaughtWords, OtherWords []string
	// GeneralOther are the OtherTags that name the other varieties as a whole, so that a label names no single region
	// for them.
	GeneralOther []string
	// EnLabels and DeLabels are the labels put in front of a meaning of each variety, by variety value.
	EnLabels, DeLabels map[string]string
	// SpellingNames name another spelling in its one-line meaning, per meaning language, by its variety or by the kind
	// its page gave: {"en": {"old": "obsolete spelling of", "post-1990 spelling": "…"}}; "" is the default.
	SpellingNames map[string]map[string]string

	// NounHead is the head template of a noun (fr-noun), whose first argument is its gender.
	NounHead string
	// Masculine and Feminine are the articles the fill shows for a line's gender (le, la).
	Masculine, Feminine string
	// PronounForms is a pronoun or determiner form's sense that makes a word of its own (eux: "disjunctive form of
	// ils"); nil for none.
	PronounForms *regexp.Regexp
	// SpellingOf reads the headword of another spelling's gloss that the source does not link (French "post-1990
	// spelling of oignon"); nil for none.
	SpellingOf *regexp.Regexp
	// ContractionParts are the parts of contractions whose gloss names none.
	ContractionParts map[string][]string
	// PronounPrefixes are the object pronouns a pronominal verb's table writes before its forms ("m'", "nous ", "en "),
	// taken off the cells one after the other.
	PronounPrefixes []string
	// FillOtherColumn is the column of fill-checks-<code>.tsv that lists the meanings to label as the other variety.
	FillOtherColumn string
	// Elide writes an article before a word where they join (French l'arbre); nil writes them with a space.
	Elide func(article, word string) string
	// HistoricPast reports that the past tagged "historic" (French passé simple) is the table's preterite.
	HistoricPast bool
	// FormSpelling writes a table cell as the language writes the word (Italian: without the stress marks English
	// Wiktionary's tables put on a vowel that is not the last, pàrlo is parlo); nil keeps it.
	FormSpelling func(form string) string
}

// Pack ids, from the language code.
func (l *language) idWords() string     { return l.Code + "-words" }
func (l *language) idForms() string     { return l.Code + "-forms" }
func (l *language) idMeaningEN() string { return "enwiktionary-" + l.Code + "-en" }
func (l *language) idMeaningDE() string { return "dewiktionary-" + l.Code + "-de" }

// languages are the languages the tool builds, by code.
var languages = map[string]*language{}

func register(l *language) *language {
	if _, dup := languages[l.Code]; dup {
		panic("romancepacks: language " + l.Code + " registered twice")
	}
	languages[l.Code] = l
	return l
}

func languageCodes() string {
	var cs []string
	for c := range languages {
		cs = append(cs, c)
	}
	sort.Strings(cs)
	return strings.Join(cs, ", ")
}

func languageOf(code string) (*language, error) {
	if l, ok := languages[code]; ok {
		return l, nil
	}
	return nil, fmt.Errorf("--language %q: want one of %s", code, languageCodes())
}

// tagVariety is Taught for tags naming the taught variety or one of its regions only, Other for tags naming the other
// regions only, else "".
func (l *language) tagVariety(tags, raw []string) string {
	t, o := false, false
	for _, x := range tags {
		t = t || slices.Contains(l.TaughtTags, x)
		o = o || slices.Contains(l.OtherTags, x)
	}
	for _, x := range raw {
		lx := strings.ToLower(x)
		t = t || slices.ContainsFunc(l.TaughtWords, func(w string) bool { return strings.Contains(lx, w) })
		o = o || slices.ContainsFunc(l.OtherWords, func(w string) bool { return strings.Contains(lx, w) })
	}
	switch {
	case t && !o:
		return l.Taught
	case o && !t:
		return l.Other
	}
	return ""
}
