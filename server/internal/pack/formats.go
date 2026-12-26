package pack

// Pack formats: how a pack's data files are encoded.
const (
	FormatJSON      = "json"
	FormatCedict    = "cedict"
	FormatUnihan    = "unihan"
	FormatJMdict    = "jmdict"
	FormatKanjidic2 = "kanjidic2"
	// FormatYomitan is a Yomitan term and kanji dictionary (a zip or its
	// files: index.json and the banks), a local dictionary
	// (docs/contracts/yomitan/).
	FormatYomitan = "yomitan"
	// FormatGlossesJSON is a meanings dictionary for another pack's words
	// (#373, #710): glosses.json, lines {word, reading, key, glosses or
	// senses} it adds to the word entry another dictionary made, as one
	// short sense (glosses; docs/contracts/senses/, "Short senses") or as
	// several senses (senses), in the manifest's glossLanguage; it never
	// makes an entry.
	FormatGlossesJSON = "glosses-json"

	// Frequency pack formats: a Yomitan dictionary (zip or directory of
	// term_meta_bank files) and a term,reading,rank CSV.
	FormatYomitanFreq = "yomitan-freq"
	FormatFreqCSV     = "freq-csv"

	// FormatAudioIndex is an audio pack: index.tsv plus clip files.
	FormatAudioIndex = "audio-index"
	// FormatComponentsTSV is a components pack: components.tsv plus an
	// optional parts.tsv (see internal/components).
	FormatComponentsTSV = "components-tsv"
	// FormatStrokesJSONLGz is a strokes pack: strokes.jsonl.gz with one
	// {"char", "data"} line per character (see internal/strokes).
	FormatStrokesJSONLGz = "hanzi-writer-jsonl-gz"
	// FormatThemesJSON is a theme pack: themes.json (docs/contracts/themes/).
	FormatThemesJSON = "themes-json"
	// FormatFontSlices is a font pack: faces.json plus slices/<sha256>.woff2
	// (docs/contracts/fonts/).
	FormatFontSlices = "font-slices"
	// FormatImagesSVG is an images pack: pictures.tsv, map.tsv and
	// pictures/<concept>.svg (docs/contracts/images/).
	FormatImagesSVG = "images-svg"
	// FormatRulesJSON is a lemma-rules pack: rules.json, one lemmatizer rule
	// table (docs/contracts/lemma/).
	FormatRulesJSON = "rules-json"
	// FormatCourseJSON is a course pack: course.json, one course's skeleton
	// (docs/contracts/courses/).
	FormatCourseJSON = "course-json"
	// FormatOriginsJSONL is an origins pack: origins.jsonl, one character
	// origin record per line (docs/contracts/origins/).
	FormatOriginsJSONL = "origins-jsonl"
	// FormatGlyphFormsSVG is a glyph-forms pack: forms.tsv and
	// forms/<hex>-<script>.svg (docs/contracts/glyph-forms/).
	FormatGlyphFormsSVG = "glyph-forms-svg"
	// FormatPitchTSV is a pitch-accent pack: pitch.tsv or pitch.tsv.gz,
	// term, reading and accents per line (docs/contracts/pitch/).
	FormatPitchTSV = "pitch-tsv"
	// FormatKokoroONNX is a speech pack: a Kokoro ONNX model, its two voices
	// and its tokenizer (and for Japanese the naist-jdic dictionary), each
	// named with its role in the manifest's files (docs/contracts/speech/,
	// manifest.json).
	FormatKokoroONNX = "kokoro-onnx-1"
	// FormatPiperONNX is a speech pack of one Piper voice: a VITS ONNX
	// model, its config (.onnx.json: the espeak-ng voice and the phoneme
	// ids) and its model card, the model file naming the voice it speaks
	// (docs/contracts/speech/manifest.json).
	FormatPiperONNX = "piper-onnx-1"
	// FormatFormsTSV is a form index pack: forms.tsv or forms.tsv.gz, form,
	// lemma, part of speech, grammemes and an optional stressed form per line
	// (docs/contracts/lemma/README.md, "Form index packs").
	FormatFormsTSV = "forms-tsv"
	// FormatDecksJSON is a deck pack: decks.json, the decks of one language
	// with their titles and words (docs/contracts/deck-packs/).
	FormatDecksJSON = "decks-json"
	// FormatExamJSON is an exam pack: exam.json, the questions of one level
	// and the paper they follow (docs/contracts/exam-packs/).
	FormatExamJSON = "exam-json"
	// FormatFamiliesTSV is a word family pack: families.tsv or
	// families.tsv.gz, a word and the word it is made from per line
	// (docs/contracts/families/).
	FormatFamiliesTSV = "families-tsv"
	// FormatPhrasebookJSON is a phrasebook pack: phrasebook.json, the
	// phrases of one language by situation (docs/contracts/phrasebooks/).
	FormatPhrasebookJSON = "phrasebook-json"
	// FormatSayingsJSONL is a saying pack: sayings.jsonl or
	// sayings.jsonl.gz, one saying or idiom per line with its meanings
	// (docs/contracts/sayings/).
	FormatSayingsJSONL = "sayings-jsonl"
	// FormatCollocationsTSV is a collocation pack: collocations.tsv or
	// collocations.tsv.gz, a word, a phrase of it and the phrase's partner
	// per line (docs/contracts/collocations/).
	FormatCollocationsTSV = "collocations-tsv"
)

// Formats is every valid manifest format, in the order the validation
// message lists them.
var Formats = []string{
	FormatJSON, FormatCedict, FormatUnihan, FormatJMdict, FormatKanjidic2, FormatYomitan, FormatGlossesJSON,
	FormatYomitanFreq, FormatFreqCSV,
	FormatAudioIndex, FormatComponentsTSV, FormatStrokesJSONLGz, FormatThemesJSON, FormatFontSlices, FormatRulesJSON, FormatImagesSVG, FormatCourseJSON, FormatOriginsJSONL, FormatGlyphFormsSVG, FormatPitchTSV, FormatKokoroONNX, FormatPiperONNX, FormatFormsTSV, FormatDecksJSON, FormatExamJSON, FormatFamiliesTSV, FormatPhrasebookJSON, FormatSayingsJSONL, FormatCollocationsTSV,
}
