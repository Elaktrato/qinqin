package main

import (
	"regexp"
	"strings"
	"unicode"
)

// French: the French of France is taught; the words and senses of Quebec, Canada, Louisiana, Belgium,
// Switzerland and Africa are kept and labelled.
var french = register(&language{
	Code: "fr", Name: "French", GermanName: "Französisch",
	EnwiktURL: "https://kaikki.org/dictionary/French/",
	DewiktURL: "https://kaikki.org/dewiktionary/Französisch/",

	Taught: "FR", Other: "regional", TaughtName: "France", OtherName: "regional",
	TaughtTags: []string{"France", "Paris", "Alsace", "Lorraine", "Normandy", "Picardy", "Lyon", "Toulouse",
		"Savoie", "Southern-France", "Northern-France", "Brittany", "Provence", "Marseille", "Corsica"},
	// A pronunciation tagged Paris or one region of France is that place's (le: /lø/), not the standard.
	MainTags: []string{"France"},
	OtherTags: []string{"Quebec", "Western-Quebec", "Canada", "Canadian", "Canadian-French", "Acadia", "Acadian", "Louisiana",
		"North-America", "New-England", "Newfoundland", "Ontario", "Montreal", "US", "Belgium", "Wallonia", "Brussels",
		"Switzerland", "Valais", "Fribourg", "Geneva", "Vaud", "Luxembourg", "Africa", "Southern-Africa", "West-Africa",
		"Maghreb", "Morocco", "Algeria", "Tunisia", "Senegal", "Ivory-Coast", "Cameroon", "Congo", "Rwanda", "Burundi",
		"Madagascar", "Mauritius", "Reunion", "Antilles", "Haiti", "Guadeloupe", "Martinique", "French-Guiana", "Guyana",
		"New-Caledonia", "Vietnam", "Lebanon"},
	GeneralOther: []string{"North-America"},
	// "Europe" (France, Belgium and Switzerland together) is no region of either: a sense tagged with it stays common
	// and keeps its label.
	TaughtWords: []string{"frankreich", "france"},
	OtherWords: []string{"kanada", "canada", "québec", "quebec", "louisian", "akadi", "acadi", "belgi", "schweiz", "switzerland",
		"swiss", "luxemb", "afrika", "africa", "maghreb", "marokk", "morocc", "algeri", "tunesi", "tunisia", "senegal",
		"kongo", "congo", "ruanda", "rwanda", "antill", "haiti", "réunion", "reunion", "neukaledon", "new caledonia"},
	EnLabels: map[string]string{"FR": "France", "regional": "outside France"},
	DeLabels: map[string]string{"FR": "Frankreich", "regional": "außerhalb Frankreichs"},
	SpellingNames: map[string]map[string]string{
		"en": {"": "alternative spelling of", "old": "obsolete spelling of", "regional": "regional spelling of",
			"post-1990 spelling": "spelling of the 1990 reform of", "pre-1990 spelling": "spelling from before the 1990 reform of"},
		"de": {"": "andere Schreibung von", "old": "veraltete Schreibung von", "regional": "regionale Schreibung von",
			"post-1990 spelling": "Schreibung der Reform von 1990 von", "pre-1990 spelling": "Schreibung vor der Reform von 1990 von"},
	},

	NounHead:  "fr-noun",
	Masculine: "le", Feminine: "la",
	// eux, elle, elles, moi, toi, soi: "disjunctive form of ils"; lui and leur: "indirect object of il"; j': "clitic
	// form of je" (the elided word the Reader's apostrophe lookup looks up as written).
	PronounForms: regexp.MustCompile(`^(\([^()]*\) )?(disjunctive (form|pronoun) of|(direct|indirect) object (form |pronoun )?of|` +
		`reflexive (form |pronoun )?of|(clitic|elided|prevocalic) form of)`),
	// The spellings of the 1990 reform (ognon, abime, paraitre) and the traditional ones the reform changed: both are
	// correct; the page's headword keeps the meanings.
	SpellingOf:       regexp.MustCompile(`^(?i:post|pre)-1990 spelling of ([^()"“]+?)(?: \(.*\))?[.,;]?$`),
	ContractionParts: map[string][]string{"du": {"de", "le"}, "au": {"à", "le"}, "aux": {"à", "les"}, "des": {"de", "les"}},
	HistoricPast:     true,
	PronounPrefixes:  []string{"me ", "te ", "se ", "nous ", "vous ", "m'", "t'", "s'", "m’", "t’", "s’", "en ", "y ", "la ", "le ", "les ", "l'", "l’"},
	FillOtherColumn:  "regional",
	Elide:            frenchArticle,
})

// frenchArticle is le or la before a word, elided before a vowel or an h (l'arbre, l'heure; an aspirated h, le
// héros, is not told apart: the source gives no mark).
func frenchArticle(article, word string) string {
	r := []rune(strings.ToLower(word))
	if (article == "le" || article == "la") && len(r) > 0 && (strings.ContainsRune("aàâeéèêëiîïoôuùûüyœæh", r[0]) || !unicode.IsLetter(r[0])) {
		return "l'" + word
	}
	return article + " " + word
}
