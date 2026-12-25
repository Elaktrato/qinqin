package pack

import "slices"

// The manifest types (the "type" of a pack's manifest.json).
const (
	TypeDictionary = "dictionary"
	TypeFrequency  = "frequency"
	TypeLevels     = "levels"
	TypeSentences  = "sentences"
	TypeGrammar    = "grammar"
	TypeAudio      = "audio"
	// TypeComponents is a character components pack: which parts each
	// character contains, for the radical and part lookup.
	TypeComponents = "components"
	// TypeStrokes is a stroke-order data pack: one stroke JSON per
	// character. It serves several languages, so its manifest states
	// languages.
	TypeStrokes = "strokes"
	// TypeLemmaRules is a lemmatizer rule-table pack: one rules.json in the
	// format of docs/contracts/lemma/ for one language (#176).
	TypeLemmaRules = "lemma-rules"
	// TypeImages is a pictures pack (#216): SVG pictures and a word -> picture
	// mapping per language. It serves several languages, so its manifest
	// states languages. It builds no data package: the web app fetches the
	// pictures from the server (docs/contracts/images/).
	TypeImages = "images"
	// TypeCourse is a course pack (#221): one course's skeleton (course.json,
	// docs/contracts/courses/) for one language. It builds no data package:
	// the server fills its units with words and serves the filled course.
	TypeCourse = "course"
	// TypeOrigins is a character origins pack (#230): one record per Han
	// character, how its shape came about (docs/contracts/origins/). It
	// builds no data package: the server serves an entry's origin.
	TypeOrigins = "origins"
	// TypeGlyphForms is a historical character forms pack (#312): drawings
	// of Han characters in oracle bone, bronze, seal and clerical script,
	// each with its own credit and licence (docs/contracts/glyph-forms/).
	// It states no language and builds no data package: the server serves
	// an entry's forms.
	TypeGlyphForms = "glyph-forms"
	// TypePitch is a pitch-accent pack (#182): accents per term and
	// reading (docs/contracts/pitch/). Its data package is pitch.<packId>.
	TypePitch = "pitch"
	// TypeTheme is a colour theme pack; it states no language.
	TypeTheme = "theme"
	// TypeFont is a hanzi/kanji font pack; it states no language.
	TypeFont = "font"
	// TypeSpeech is a speech pack (the natural voice, docs/contracts/speech/):
	// a Kokoro model, two voices, a tokenizer and, for Japanese, the
	// naist-jdic dictionary, or a Piper voice's model and config, which the
	// server's speech engine loads. Its
	// manifest lists every file (Manifest.Files, manifest_speech.go). It builds no
	// data package, and the server fetches it from a pinned recipe; it is
	// never uploaded.
	TypeSpeech = "speech"
	// TypeLemmaForms is a form index pack (#716): every inflected form of a
	// language with its lemma, part of speech and grammemes
	// (docs/contracts/lemma/README.md, "Form index packs"), for languages
	// whose words suffix rules cannot lemmatise (Russian). It builds no data
	// package: the server reads its rows per lookup.
	TypeLemmaForms = "lemma-forms"
	// TypeDecks is a deck pack (#726): ready-made word lists of one language
	// (decks.json, docs/contracts/deck-packs/), shown under Ready-made decks.
	// Unlike a levels pack its words get no level badge and may sit in
	// several decks. It builds no data package: the server resolves a deck's
	// words when it is asked for.
	TypeDecks = "decks"
	// TypeExam is an exam pack (#659): the practice-exam questions of one
	// level of one language and the paper they follow (exam.json,
	// docs/contracts/exam-packs/). It builds no data package: the server
	// draws an exam from it when one is started.
	TypeExam = "exam"
	// TypeFamilies is a word family pack: which word of a language is made
	// from which (families.tsv, docs/contracts/families/). It builds no data
	// package: the server walks the links when an entry's families are asked
	// for.
	TypeFamilies = "families"
	// TypePhrasebook is a phrasebook pack: useful sentences of one study
	// language by situation, with readings and translations
	// (phrasebook.json, docs/contracts/phrasebooks/). It builds no data
	// package: the app reads the whole phrasebook and keeps it offline.
	TypePhrasebook = "phrasebook"

	// TypeSayings is a saying pack: a language's sayings and idioms with
	// their meanings (sayings.jsonl, docs/contracts/sayings/). It builds no
	// data package: the server lists them when they are asked for.
	TypeSayings = "sayings"
	// TypeCollocations is a collocation pack: a word's typical partners in
	// short phrases (collocations.tsv, docs/contracts/collocations/). It
	// builds no data package: the server reads it when an entry's
	// collocations or the collocation drill's words are asked for.
	TypeCollocations = "collocations"
)

// LexiconPackage is the data package type built from the dictionaries: one
// per language, from every live dictionary of it.
const LexiconPackage = "lexicon"

// Languages is how a pack type states its languages: the manifest field
// and the registry column.
type Languages int

const (
	// One: manifest "language", registry column language.
	One Languages = iota + 1
	// Many: manifest "languages", registry column languages (a JSON array).
	Many
	// None: the type teaches no language (themes, fonts).
	None
)

// Descriptor is one pack type: the data every generic loop reads. How a
// type is imported, uninstalled and summarised is its handler in
// internal/packs, one per row of All (docs/architecture/0008-pack-types.md).
type Descriptor struct {
	// Type is the manifest type.
	Type string
	// Registry is the table of the type's packs, one row per pack with at
	// least pack_id, name, version, license, attribution, notice,
	// updated_at, deleted_at and the language column of Languages.
	Registry string
	// Languages is the language shape.
	Languages Languages
	// Uploadable: an administrator may install it by an upload (audio
	// packs are too large and are seeded instead).
	Uploadable bool
	// Package is the data package type built from each live pack of the
	// type ("" none). The dictionary's is LexiconPackage, built per language.
	Package string
	// RequiresLexicon: the package requires lexicon.<language>.
	RequiresLexicon bool
	// OptionalPackage: clients ask before downloading the package.
	OptionalPackage bool
	// Format is the type's own format, if it has one: a pack of the type
	// must use it and no other type may ("" the type uses the shared
	// formats). It must be one of Formats.
	Format string
	// AltFormat is a second format of the type's own ("" none): a speech
	// pack is a Kokoro pack or a Piper voice.
	AltFormat string
	// LocalColumn: the registry has a local column (#299); a local pack
	// (the server's own copy of a user's file) builds no data package.
	LocalColumn bool
}

// owns reports whether format is one of the type's own formats.
func (d Descriptor) owns(format string) bool {
	return d.Format != "" && (format == d.Format || (d.AltFormat != "" && format == d.AltFormat))
}

// LanguageColumn is the registry column of the type's languages: language,
// languages (a JSON array) or, for a type without languages, the empty
// string literal ” (so a generic SELECT still has the column).
func (d Descriptor) LanguageColumn() string {
	switch d.Languages {
	case Many:
		return "languages"
	case None:
		return "''"
	}
	return "language"
}

// All is every pack type, in the order the admin list shows them and seed
// imports them: dictionaries first (the other packs refer to their
// entries), then frequency, levels and sentences, then the types that refer
// to no entries at import time. docs/contracts/packages/pack-types.json is
// the clients' copy (TestTableMatchesTheContract).
var All = []Descriptor{
	{Type: TypeDictionary, Registry: "dictionaries", Languages: One, Uploadable: true, Package: LexiconPackage, LocalColumn: true},
	{Type: TypeFrequency, Registry: "frequency_packs", Languages: One, Uploadable: true, Package: "frequency", LocalColumn: true},
	{Type: TypeLevels, Registry: "schemes", Languages: One, Uploadable: true, Package: "levels", RequiresLexicon: true},
	{Type: TypeSentences, Registry: "sentence_packs", Languages: One, Uploadable: true, Package: "sentences", RequiresLexicon: true},
	{Type: TypeGrammar, Registry: "grammar_packs", Languages: One, Uploadable: true, Package: "grammar"},
	{Type: TypeAudio, Registry: "audio_packs", Languages: One, Uploadable: false, Package: "audio", OptionalPackage: true},
	{Type: TypeComponents, Registry: "component_packs", Languages: One, Uploadable: true, Package: "components"},
	{Type: TypeStrokes, Registry: "stroke_packs", Languages: Many, Uploadable: true, Package: "strokes"},
	{Type: TypeLemmaRules, Registry: "lemma_rule_packs", Languages: One, Uploadable: true, Package: "lemma-rules", Format: FormatRulesJSON},
	{Type: TypeTheme, Registry: "theme_packs", Languages: None, Uploadable: true, Format: FormatThemesJSON},
	{Type: TypeFont, Registry: "font_packs", Languages: None, Uploadable: true, Format: FormatFontSlices},
	{Type: TypeImages, Registry: "image_packs", Languages: Many, Uploadable: true, Package: "images", Format: FormatImagesSVG},
	{Type: TypeCourse, Registry: "course_packs", Languages: One, Uploadable: true, Format: FormatCourseJSON},
	{Type: TypeOrigins, Registry: "origin_packs", Languages: One, Uploadable: true, Format: FormatOriginsJSONL},
	{Type: TypePitch, Registry: "pitch_packs", Languages: One, Uploadable: true, Package: "pitch", Format: FormatPitchTSV},
	{Type: TypeSpeech, Registry: "speech_packs", Languages: One, Uploadable: false, Format: FormatKokoroONNX, AltFormat: FormatPiperONNX},
	{Type: TypeGlyphForms, Registry: "glyph_form_packs", Languages: None, Uploadable: true, Format: FormatGlyphFormsSVG},
	{Type: TypeLemmaForms, Registry: "lemma_form_packs", Languages: One, Uploadable: true, Format: FormatFormsTSV},
	{Type: TypeDecks, Registry: "deck_packs", Languages: One, Uploadable: true, Format: FormatDecksJSON},
	{Type: TypeExam, Registry: "exam_packs", Languages: One, Uploadable: true, Format: FormatExamJSON},
	{Type: TypeFamilies, Registry: "family_packs", Languages: One, Uploadable: true, Format: FormatFamiliesTSV},
	{Type: TypePhrasebook, Registry: "phrasebook_packs", Languages: One, Uploadable: true, Format: FormatPhrasebookJSON},
	{Type: TypeSayings, Registry: "saying_packs", Languages: One, Uploadable: true, Format: FormatSayingsJSONL},
	{Type: TypeCollocations, Registry: "collocation_packs", Languages: One, Uploadable: true, Format: FormatCollocationsTSV},
}

// NotLocal is the condition, after a WHERE, that leaves the type's local
// packs out: " AND local = 0" for a registry with a local column, else "".
func (d Descriptor) NotLocal() string {
	if d.LocalColumn {
		return " AND local = 0"
	}
	return ""
}

// Index is the position of typ in All, -1 for an unknown type.
func Index(typ string) int {
	return slices.IndexFunc(All, func(d Descriptor) bool { return d.Type == typ })
}

// Lookup returns the descriptor of typ.
func Lookup(typ string) (Descriptor, bool) {
	if i := Index(typ); i >= 0 {
		return All[i], true
	}
	return Descriptor{}, false
}

// Types returns every manifest type in table order (a fresh slice).
func Types() []string {
	out := make([]string, len(All))
	for i, d := range All {
		out[i] = d.Type
	}
	return out
}

// Lexicon returns the type whose data package is the per-language lexicon
// (the dictionary).
func Lexicon() Descriptor {
	for _, d := range All {
		if d.Package == LexiconPackage {
			return d
		}
	}
	return Descriptor{}
}
