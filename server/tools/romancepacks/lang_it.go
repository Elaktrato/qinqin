package main

import (
	"regexp"
	"strings"
	"unicode"
)

// Italian: Standard Italian is taught; the words and senses of one region (Tuscany, the North, the South, Rome, Naples)
// or of Switzerland are kept and labelled.
var italian = register(&language{
	Code: "it", Name: "Italian", GermanName: "Italienisch",
	EnwiktURL: "https://kaikki.org/dictionary/Italian/",
	DewiktURL: "https://kaikki.org/dewiktionary/Italienisch/",

	Taught: "IT", Other: "regional", TaughtName: "Italy", OtherName: "regional",
	TaughtTags: []string{"Italy", "Standard"},
	MainTags:   []string{"Italy", "Standard"},
	// A region of Italy, or Italian Switzerland: a word or pronunciation of one region only is not the standard's.
	OtherTags: []string{"Tuscany", "Florence", "Northern", "Northern-Italy", "Southern", "Southern-Italy", "Central-Italy",
		"Central-and-Southern-Italy", "Rome", "Naples", "Sicily", "Sardinia", "Venice", "Veneto", "Lombardy", "Milan", "Bologna",
		"Genoa", "Liguria", "Piedmont", "Turin", "Emilia-Romagna", "Apulia", "Calabria", "Campania", "Abruzzo", "Marche",
		"Umbria", "Friuli", "Trentino", "Switzerland", "Ticino", "Canton-Ticino"},
	GeneralOther: []string{"Northern", "Southern"},
	TaughtWords:  []string{"italien", "italy"},
	OtherWords: []string{"toskan", "tuscan", "norditalien", "northern ital", "süditalien", "southern ital", "rom ", "roman dialect",
		"neapel", "napol", "neapolitan", "sizili", "sicil", "sardin", "venez", "venet", "lombard", "mailand", "milan", "bologn",
		"genua", "genoa", "ligur", "piemont", "turin", "schweiz", "switzerland", "swiss", "tessin", "ticino", "regional"},
	EnLabels: map[string]string{"IT": "Italy", "regional": "regional"},
	DeLabels: map[string]string{"IT": "Italien", "regional": "regional"},
	SpellingNames: map[string]map[string]string{
		"en": {"": "alternative spelling of", "old": "obsolete spelling of", "regional": "regional spelling of"},
		"de": {"": "andere Schreibung von", "old": "veraltete Schreibung von", "regional": "regionale Schreibung von"},
	},

	NounHead:  "it-noun",
	Masculine: "il", Feminine: "la",
	// mi, ti, ci, vi: "clitic accusative of io"; me, te: "disjunctive form"; the elided words the Reader's apostrophe
	// lookup looks up as written (l', m', t', s', c', v', n', quest', un'): "apocopic form of lo".
	PronounForms: regexp.MustCompile(`^(\([^()]*\) )?(disjunctive (form|pronoun) of|(clitic )?(accusative|dative|accusative/dative) (form |pronoun )?of|clitic (form|pronoun) of|` +
		`(direct|indirect) object (form |pronoun )?of|reflexive (form |pronoun )?of|(apocopic|elided|prevocalic) form of)`),
	ContractionParts: italianContractions(),
	HistoricPast:     true,
	// A pronominal verb's table: mi lavo, ci laviamo, me ne vado, se ne va, m'arrabbio.
	PronounPrefixes: []string{"mi ", "ti ", "si ", "ci ", "vi ", "me ", "te ", "se ", "ce ", "ve ", "ne ", "m'", "t'", "s'", "c'", "v'"},
	FillOtherColumn: "regional",
	Elide:           italianArticle,
	FormSpelling:    italianSpelling,
})

// italianContractions are the articulated prepositions (preposition + article) whose gloss names their parts without a
// +: "contraction of in il" (nel), "contraction of di l'" (dell').
func italianContractions() map[string][]string {
	out := map[string][]string{}
	// Each preposition's stem and each article's ending: de + l is del, a + gli agli, ne + ll' nell', su + i sui.
	for _, p := range [][2]string{{"di", "de"}, {"a", "a"}, {"da", "da"}, {"in", "ne"}, {"su", "su"}} {
		for _, a := range [][2]string{{"il", "l"}, {"lo", "llo"}, {"l'", "ll'"}, {"la", "lla"}, {"i", "i"}, {"gli", "gli"}, {"le", "lle"}} {
			out[p[1]+a[1]] = []string{p[0], a[0]}
		}
	}
	out["col"], out["coi"], out["pel"], out["pei"] = []string{"con", "il"}, []string{"con", "i"}, []string{"per", "il"}, []string{"per", "i"}
	return out
}

// italianSpelling writes a table cell as Italian writes the word: English Wiktionary's tables mark the stressed vowel
// of every form (pàrlo, parlàre, sóno, fùi), which the language writes only on a last vowel (parlò, sarò, città). The
// marks on any other vowel go, and so does the mark on a word of one vowel (hò, stà, fù are ho, sta, fu), but for the
// few the language writes with one (è, dà, tè, sì: italianAccented). A truncated form loses its mark (dà' is da').
// The typographic apostrophe is written as the typewriter one (bell’ is bell').
func italianSpelling(form string) string {
	form = strings.ReplaceAll(form, "\u2019", "'")
	r := []rune(form)
	keep := len(r) - 1 // the one place a mark may stay: the last letter
	vowels := 0
	for _, c := range r {
		if strings.ContainsRune("aeiouAEIOU", italianPlain(c)) {
			vowels++
		}
	}
	if keep >= 0 && (!unicode.IsLetter(r[keep]) || (vowels == 1 && !italianAccented[strings.ToLower(form)])) {
		keep = -1
	}
	for i, c := range r {
		if i != keep {
			r[i] = italianPlain(c)
		}
	}
	return string(r)
}

// italianPlain is a vowel without its stress mark (any other letter as it is).
func italianPlain(c rune) rune {
	if plain, ok := italianUnstress[c]; ok {
		return plain
	}
	return c
}

// italianAccented are the words of one vowel that Italian writes with an accent, to tell them from another word.
var italianAccented = map[string]bool{"è": true, "dà": true, "tè": true, "sé": true, "né": true, "sì": true, "lì": true,
	"là": true, "ché": true, "fé": true}

// italianUnstress takes the stress mark off a vowel.
var italianUnstress = map[rune]rune{'à': 'a', 'è': 'e', 'é': 'e', 'ì': 'i', 'í': 'i', 'ò': 'o', 'ó': 'o', 'ù': 'u', 'ú': 'u',
	'À': 'A', 'È': 'E', 'É': 'E', 'Ì': 'I', 'Ò': 'O', 'Ó': 'O', 'Ù': 'U'}

// italianArticle is the article the fill shows before a word: l' before a vowel (l'uomo, l'acqua), lo before s and a
// consonant, z, gn, ps, x, y or i and a vowel (lo studente, lo zio), else il or la.
func italianArticle(article, word string) string {
	w := strings.ToLower(word)
	r := []rune(w)
	if len(r) == 0 {
		return article + " " + word
	}
	vowel := func(c rune) bool { return strings.ContainsRune("aàeèéiìoòóuùh", c) }
	if vowel(r[0]) && !(r[0] == 'i' && len(r) > 1 && vowel(r[1]) && r[1] != 'h') {
		return "l'" + word
	}
	if article == "il" {
		switch {
		case r[0] == 's' && len(r) > 1 && !vowel(r[1]), r[0] == 'z', r[0] == 'x', r[0] == 'y',
			strings.HasPrefix(w, "gn"), strings.HasPrefix(w, "ps"), strings.HasPrefix(w, "pn"),
			r[0] == 'i' && len(r) > 1 && vowel(r[1]):
			return "lo " + word
		}
	}
	return article + " " + word
}
