package lang

import (
	"slices"
	"strings"
)

// The language profiles (#199, docs/contracts/languages/profiles.json): one
// core definition per language of what it has, read by availability checks
// instead of comparing codes. Reading code (pinyin, kana, deinflection)
// stays in the language packs. The web table is
// apps/web/src/lib/languages/profiles.ts; both are pinned to the fixture.

// Scripts of a profile.
const (
	ScriptHan   = "han"
	ScriptLatin = "latin"
	ScriptOther = "other"
)

// Profile is one language's core definition.
type Profile struct {
	Code     string   `json:"code"` // the primary subtag, "*" for the fallback
	Script   string   `json:"script"`
	Readings []string `json:"readings"`
	// Romanisations are the reading types that are romanisation (#284), each with its own Show switch.
	Romanisations []string `json:"romanisations"`
	Segmentation  string   `json:"segmentation"` // "dictionary" or "spaces"
	Tones         bool     `json:"tones"`
	Strokes       bool     `json:"strokes"`
	Kana          bool     `json:"kana"`
	Variants      bool     `json:"variants"`
	CardKinds     []string `json:"cardKinds"`
	PracticeModes []string `json:"practiceModes"`
	// WritingSystems are the scripts the writing-system trainer teaches (#204, #63): ids of the script data in the web app.
	WritingSystems []string `json:"writingSystems"`
	// Folding is how a typed answer and a search query of the language
	// match besides case (#709): FoldUmlauts, FoldStress, FoldYo.
	Folding []string `json:"folding"`
	// GenderAid is where a noun's gender comes from for the gender aids
	// (colours, the articles drill, the article on a reverse card):
	// GenderArticle (German), GenderGrammar (Russian, #721; Portuguese, #745;
	// Spanish, #207), or "" for none.
	GenderAid string `json:"genderAid"`
	// WordCounts: the Reader reads whole words of the language (dictionary
	// segmentation, a shipped lemmatizer table, or a form index pack:
	// Russian's ru-forms, #728; Spanish's es-forms, #207): word counts, word states, the Words tab and
	// the Reader's upload language.
	WordCounts bool `json:"wordCounts"`
	// Translation: the translation exercises' AI review is written for it.
	Translation bool `json:"translation"`
	// Compounds: in word mode (an alphabet), a word no entry matches whole
	// is read as a compound of dictionary words (Hundehütte, lookup.Parts).
	// False for Portuguese (#735), whose hyphenated words and clitics are
	// read otherwise (Portuguese plan P3), for Spanish (#207), whose
	// compounds are dictionary words and whose clitic forms (dámelo) its form
	// index lists, and for Korean (#209), whose words are a stem with
	// particles and endings (the lemmatiser's, not dictionary pieces).
	Compounds bool `json:"compounds"`
	// GrammarDrills are the Practice drills of the language's grammar that
	// read its own drill data (#722): "genders" (a noun's masculine,
	// feminine or neuter gender), "aspect-pairs" (a verb's aspect partner)
	// and "case-endings" (a noun's case in a short sentence), Russian's;
	// "genders" (by the article o or a), "plurals" (a noun's plural in -ão,
	// -l or -m) and "verb-forms" (a verb's form for a person and tense),
	// Portuguese's (#746); Spanish has the same three (#207: el or la,
	// plurals that change a letter or an accent); Malay has "affixes" (a
	// verb's prefix, meN- with its sound change, di- or ber-, in a sentence)
	// and "classifiers" (a noun's counting word); Korean's are "particles"
	// (이/가, 은/는 or 을/를 in a short frame), "polite-forms" (a verb's
	// polite present or past from its class) and "number-readings" (a
	// number with a counter, native or Sino-Korean), #209; German's are
	// "cases" (der, die, das, den, dem or des in a frame),
	// "adjective-endings", "plurals" (by German plural patterns),
	// "separable-verbs" and "word-order". Empty elsewhere.
	GrammarDrills []string `json:"grammarDrills"`
	// Clitics are the object pronouns a clitic rule can take off a verb
	// joined to it by a hyphen (Portuguese, #741: chama-se, fazê-lo,
	// dar-lhe-ei), each with the part of speech of its dictionary entry: a
	// lookup of such a word lists, after the verb, the pronoun each rule's
	// reason names (lookup cliticProbes); the object pronouns Spanish
	// joins to an infinitive, a gerund or an affirmative imperative
	// without a hyphen (#207: dámelo, levantarse, diciéndole), which a
	// lookup reads off a verb form the form index knows (EncliticReadings,
	// lookup encliticProbes). Empty elsewhere.
	Clitics map[string]string `json:"clitics"`
	// IPA: the language's dictionaries give IPA transcriptions as readings
	// of type ipa that follow the workspace's Show IPA on cards setting
	// (Portuguese, #745; Spanish, #207): never a hint on a card's front, shown after the
	// answer unless the setting says never, and the first one in the lookup
	// popup. German's IPA stays a plain reading.
	IPA bool `json:"ipa"`
	// Hanja (#209, Korean plan K9): the language writes words of Chinese
	// origin in Hangul and keeps their Han characters in the word entry's
	// origin attr: a search of Han characters also finds the words whose
	// origin holds them (學 finds 학교), and a character page lists those
	// words. Korean only.
	Hanja bool `json:"hanja"`
	// SeparableParticles are the particles a separable verb leaves at the
	// end of its clause (German: "Er steht um sieben auf" is aufstehen).
	// A word-mode lookup in a clause that ends in one also finds the verb
	// written with it (lemma/README.md, "Separable verbs"); the client sends
	// the clause around the word. Empty elsewhere.
	SeparableParticles []string `json:"separableParticles"`
	// Elision: the language writes a word cut short before a vowel with an
	// apostrophe and joins it to the next word (Italian l'uomo, dell'acqua,
	// c'è; French l'homme, qu'il, j'ai), or ends a word with one (Italian
	// po', di'). In word mode an apostrophe (' or ’; the modifier letter ʼ
	// is a letter anyway) after a letter is part of the word, and a word no entry matches whole is read as its
	// pieces up to each apostrophe, the apostrophe kept with the piece before
	// it, as the dictionary writes it (l', dell'); a last apostrophe no entry
	// keeps is dropped; a hyphen between letters cuts such a word too, in
	// neither piece (French dit-il: dit and il) (lemma/README.md, "Elided
	// words"). English has it for its contractions, cut the other way and only
	// before its clitics ('s, 'll, 've, 'm, 're, 'd, the apostrophe starting
	// the clitic; n't before the n of a verb that takes it: did + n't), never
	// at a hyphen; a lookup at a clitic's apostrophe answers the clitic.
	Elision bool `json:"elision"`
}

// The foldings of a profile (#709, docs/contracts/languages/stress.json).
const (
	// FoldUmlauts: German ä ö ü ß also typed ae oe ue ss.
	FoldUmlauts = "umlauts"
	// FoldStress: the stress marks (combining acute and grave on a Cyrillic
	// letter) are ignored.
	FoldStress = "stress"
	// FoldYo: ё and е match each other.
	FoldYo = "yo"
	// FoldDiacritics: search ignores accents, the tilde and the cedilla
	// (cafe finds café, #735); a typed answer with only a slip in its marks
	// is right and corrected unless the dictionary has another word that
	// differs from it only in its marks (avô/avó; web typedSpelling.ts).
	// Spanish folds them too (#207), the tilde of ñ included (nino finds niño
	// after the words as typed: ano before año).
	FoldDiacritics = "diacritics"
	// FoldAO1990: a spelling from before the 1990 agreement with a silent c
	// or p before c, ç or t is taken as the current one (acção is ação,
	// óptimo ótimo; CurrentSpellings).
	FoldAO1990 = "ao1990"
	// FoldPre1918: a Russian spelling from before the 1918 reform (ѣ, і, ѳ,
	// ѵ, a final ъ, endings such as -аго and -ыя) is looked up as today's
	// (хлѣбъ is хлеб, новаго нового; OlderSpellings).
	FoldPre1918 = "pre1918"
	// FoldAccents: the Lithuanian accent marks (acute, grave and tilde on a
	// Latin letter, and the dot a source keeps on i under one: vaĩkas,
	// rankà, i̇̃) are ignored, as FoldStress ignores Russian stress (#206,
	// StripAccents).
	FoldAccents = "accents"
	// FoldHangul: Korean search (#209, hangul.json): queries and forms in
	// NFC, a written form also found by its Revised Romanization (saram
	// finds 사람: HangulSearchKey in forms.fold) and by its initial
	// consonants (ㅅㄹ finds 사랑: HangulInitialQuery).
	FoldHangul = "hangul"
)

// ReadingPron is the reading type of the standard pronunciation written in
// Hangul (Korean, #209: 학교 is read [학꾜]); not a romanisation.
const ReadingPron = "pron"

// ReadingStress is the reading type of Russian stress (#709): the word
// itself with U+0301 after its stressed vowel, written in the word, not
// over it. Lithuanian's accented spelling (vaĩkas, #206) is the same type:
// its acute, grave or tilde written in the word (StressMarks).
const ReadingStress = "stress"

// StressReading reports whether the profile's reading is stress (#719): a
// match's reading is then its own stressed spelling, never its lemma's.
func (p Profile) StressReading() bool { return slices.Contains(p.Readings, ReadingStress) }

// GenderArticle: a noun's gender is read from its article reading.
const GenderArticle = "article"

// GenderGrammar: a noun's gender is read from its entry's grammar attr
// (docs/contracts/inflection/grammar.json, ru-words): gender colours and the
// word page's and cards' gender name, no article (#721).
const GenderGrammar = "grammar"

// Folds reports whether the profile folds f.
func (p Profile) Folds(f string) bool { return slices.Contains(p.Folding, f) }

// HasCardKind reports whether a session of the language may hold kind.
func (p Profile) HasCardKind(kind string) bool {
	for _, k := range p.CardKinds {
		if k == kind {
			return true
		}
	}
	return false
}

var (
	allPractice = []string{"decks", "levels", "characterMap"}
	plainKinds  = []string{"vocab", "sentence", "reverse", "cloze", "read", "listening", "dictation", "speaking"}
	noFolding   = []string{}
	noClitics   = map[string]string{}
	noDrills    = []string{}
	noParticles = []string{}
	// deParticles are German's separable verb particles (aufstehen,
	// zurückgeben, kennenlernen), the inseparable prefixes (be-, ver-) left
	// out.
	deParticles = []string{"ab", "an", "auf", "aus", "bei", "beisammen", "dabei", "dagegen", "daher", "dahin", "daneben", "dar", "daran", "darauf", "davon", "dazu", "dazwischen", "durch", "ein", "empor", "entgegen", "entlang", "entzwei", "fehl", "fern", "fest", "fort", "frei", "gegenüber", "heim", "her", "herab", "heran", "herauf", "heraus", "herbei", "herein", "hernieder", "herüber", "herum", "herunter", "hervor", "herzu", "hin", "hinab", "hinauf", "hinaus", "hindurch", "hinein", "hinterher", "hinüber", "hinunter", "hinweg", "hinzu", "hoch", "kaputt", "kennen", "kund", "los", "mit", "nach", "nieder", "offen", "preis", "statt", "teil", "um", "unter", "vor", "voran", "voraus", "vorbei", "vorher", "vorüber", "vorweg", "weg", "weiter", "wieder", "zu", "zurecht", "zurück", "zusammen", "zuvor", "über"}
	// ptClitics are the European Portuguese object pronouns a clitic rule
	// names (o for -lo and -no too), and two of them joined (mo, lho:
	// contractions in the dictionary).
	ptClitics = map[string]string{"me": "pronoun", "te": "pronoun", "se": "pronoun", "nos": "pronoun", "vos": "pronoun", "lhe": "pronoun", "lhes": "pronoun", "o": "pronoun", "a": "pronoun", "os": "pronoun", "as": "pronoun", "mo": "contraction", "ma": "contraction", "mos": "contraction", "mas": "contraction", "to": "contraction", "ta": "contraction", "tos": "contraction", "tas": "contraction", "lho": "contraction", "lha": "contraction", "lhos": "contraction", "lhas": "contraction"}
)

// Profiles are the profiles in the fixture's order; the fallback is last.
var Profiles = []Profile{
	{Code: "zh", Script: ScriptHan, Readings: []string{"pinyin"}, Romanisations: []string{"pinyin", "bopomofo"}, Segmentation: "dictionary", Tones: true, Strokes: true, Variants: true,
		CardKinds: []string{"vocab", "sentence", "writing", "tone", "reverse", "cloze", "read", "listening", "dictation", "speaking"}, PracticeModes: allPractice, WritingSystems: []string{"bopomofo"}, Folding: noFolding, WordCounts: true, Translation: true, Compounds: true, GrammarDrills: noDrills, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "ja", Script: ScriptHan, Readings: []string{"kana"}, Romanisations: []string{"romaji"}, Segmentation: "dictionary", Kana: true,
		CardKinds: []string{"vocab", "sentence", "writing", "reverse", "cloze", "read", "listening", "dictation", "speaking"}, PracticeModes: allPractice, WritingSystems: []string{"hiragana", "katakana"}, Folding: noFolding, WordCounts: true, Translation: true, Compounds: true, GrammarDrills: noDrills, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "es", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldDiacritics}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, GrammarDrills: []string{"genders", "plurals", "verb-forms"}, Clitics: esClitics, IPA: true, SeparableParticles: noParticles},
	{Code: "de", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldUmlauts}, GenderAid: GenderArticle, WordCounts: true, Translation: true, Compounds: true, GrammarDrills: []string{"cases", "adjective-endings", "plurals", "separable-verbs", "word-order"}, Clitics: noClitics, SeparableParticles: deParticles},
	{Code: "ko", Script: ScriptOther, Readings: []string{ReadingPron}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{"hangul"}, Folding: []string{FoldHangul}, WordCounts: true, Translation: true, Hanja: true, GrammarDrills: []string{"particles", "polite-forms", "number-readings"}, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "ru", Script: ScriptOther, Readings: []string{ReadingStress}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{"cyrillic"}, Folding: []string{FoldStress, FoldYo, FoldPre1918}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, Compounds: true, GrammarDrills: []string{"genders", "aspect-pairs", "case-endings"}, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "pt", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldDiacritics, FoldAO1990}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, GrammarDrills: []string{"genders", "plurals", "verb-forms"}, Clitics: ptClitics, IPA: true, SeparableParticles: noParticles},
	{Code: "lt", Script: ScriptLatin, Readings: []string{ReadingStress}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldAccents, FoldDiacritics}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, GrammarDrills: noDrills, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "ms", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: noFolding, WordCounts: true, Translation: true, GrammarDrills: []string{"affixes", "classifiers"}, Clitics: noClitics, SeparableParticles: noParticles},
	{Code: "it", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldDiacritics}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, GrammarDrills: []string{"genders", "plurals", "verb-forms"}, Clitics: noClitics, IPA: true, SeparableParticles: noParticles, Elision: true},
	{Code: "fr", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldDiacritics}, GenderAid: GenderGrammar, WordCounts: true, Translation: true, GrammarDrills: []string{"genders", "plurals", "verb-forms"}, Clitics: noClitics, IPA: true, SeparableParticles: noParticles, Elision: true},
	{Code: "en", Script: ScriptLatin, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: []string{FoldDiacritics}, WordCounts: true, GrammarDrills: noDrills, Clitics: noClitics, IPA: true, SeparableParticles: noParticles, Elision: true},
	{Code: "*", Script: ScriptOther, Readings: []string{}, Romanisations: []string{}, Segmentation: "spaces", CardKinds: plainKinds, PracticeModes: []string{"decks", "levels"}, WritingSystems: []string{}, Folding: noFolding, Compounds: true, GrammarDrills: noDrills, Clitics: noClitics, SeparableParticles: noParticles},
}

// Primary is a language code's primary subtag, trimmed and lower case: zh of
// zh-TW, pt of pt_PT, "" for "". Language checks compare it, so pt-PT, pt and
// PT are one language.
func Primary(code string) string {
	p, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(code)), "-")
	p, _, _ = strings.Cut(p, "_")
	return p
}

// ProfileOf resolves a code by its primary subtag, case-insensitive
// (zh-TW -> zh); any other code gets the fallback.
func ProfileOf(code string) Profile {
	primary := Primary(code)
	for _, p := range Profiles[:len(Profiles)-1] {
		if p.Code == primary {
			return p
		}
	}
	return Profiles[len(Profiles)-1]
}
