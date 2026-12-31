package main

import (
	"encoding/json"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/pack"
)

// TestCommittedPackNotices: every committed pack decides whether it
// needs a caveat on the Sources page. The packs whose terms or
// compilation need one carry a valid, non-empty manifest notice; the
// others are listed as needing none, so a new bundled pack fails here
// until someone decides.
func TestCommittedPackNotices(t *testing.T) {
	needNotice := map[string][]string{
		"jiten-frequency": {"[Jiten](https://jiten.moe/frequency-dictionaries)", "CC BY-SA 4.0", "ranks unmodified"},
		"joyo-grades":     {"KANJIDIC2", "Jinmeiyō"},
		"tgh-chars":       {"国发〔2013〕23号", "kTGH"},
		"kanken-kanji":    {"[kanji 2.0.0](https://crates.io/crates/kanji/2.0.0)", "MIT", "unverified", "KANJIDIC2", "not endorsed"},
		"jlpt-kanji":      {"approximate", "[Jonathan Waller's JLPT Resources](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/) (CC BY)", "[OpenJLPT](https://github.com/evanclan/OpenJLPT) (CC BY-SA 4.0)", "KANJIDIC2"},
		"jlpt-words":      {"[Jiten](https://jiten.moe/frequency-dictionaries)", "JMdict", "(https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/)", "[OpenJLPT](https://github.com/evanclan/OpenJLPT)", "CC BY-SA 4.0"},
		"hsk-words":       {"HSK 词汇大纲", "[Legal Notice](https://www.chinesetest.cn/legal-notice)"},
		"hsk-chars":       {"HSK 汉字大纲", "[Legal Notice](https://www.chinesetest.cn/legal-notice)"},
		"zh-grammar":      {"CC BY-SA 4.0", "grammar outline", "not been reviewed by a native speaker"},
		"zh-grammar-de":   {"CC BY-SA 4.0", "AI model", "not by a person", "German-speaking teachers", "estimates", "German", "zh-grammar"},
		"zh-grammar-hr":   {"CC BY-SA 4.0", "AI model", "not by a person", "Croatian-speaking teachers", "estimates", "Croatian", "zh-grammar"},
		"zh-grammar-ja":   {"CC BY-SA 4.0", "AI model", "not by a person", "Japanese-speaking teachers", "estimates", "Japanese", "zh-grammar"},
		"zh-grammar-es":   {"CC BY-SA 4.0", "AI model", "not by a person", "Spanish-speaking teachers", "estimates", "Spanish", "zh-grammar"},
		"zh-grammar-ru":   {"CC BY-SA 4.0", "AI model", "not by a person", "Russian-speaking teachers", "estimates", "Russian", "zh-grammar"},
		"zh-grammar-ko":   {"CC BY-SA 4.0", "AI model", "not by a person", "Korean-speaking teachers", "estimates", "Korean", "zh-grammar"},
		"ja-grammar":      {"CC BY-SA 4.0", "no grammar list", "not been reviewed by a native speaker"},
		"ja-grammar-de":   {"CC BY-SA 4.0", "AI model", "not by a person", "German-speaking teachers", "estimates", "German", "ja-grammar"},
		"ja-grammar-hr":   {"CC BY-SA 4.0", "AI model", "not by a person", "Croatian-speaking teachers", "estimates", "Croatian", "ja-grammar"},
		"ja-grammar-zh":   {"CC BY-SA 4.0", "AI model", "not by a person", "Chinese-speaking teachers", "estimates", "Chinese", "ja-grammar"},
		"ja-grammar-ko":   {"CC BY-SA 4.0", "AI model", "not by a person", "Korean-speaking teachers", "estimates", "Korean", "ja-grammar"},
		"ja-grammar-es":   {"CC BY-SA 4.0", "AI model", "not by a person", "Spanish-speaking teachers", "estimates", "Spanish", "ja-grammar"},
		"ja-grammar-ru":   {"CC BY-SA 4.0", "AI model", "not by a person", "Russian-speaking teachers", "estimates", "Russian", "ja-grammar"},
		"ja-exam-n1":      {"CC BY-SA 4.0", "not connected with them", "none is taken from a JLPT paper", "not been reviewed by a native speaker"},
		"ja-exam-n2":      {"CC BY-SA 4.0", "not connected with them", "none is taken from a JLPT paper", "not been reviewed by a native speaker"},
		"ja-exam-n3":      {"CC BY-SA 4.0", "not connected with them", "none is taken from a JLPT paper", "not been reviewed by a native speaker"},
		"ja-exam-n4":      {"CC BY-SA 4.0", "not connected with them", "none is taken from a JLPT paper", "not been reviewed by a native speaker"},
		"ja-exam-n5":      {"CC BY-SA 4.0", "not connected with them", "none is taken from a JLPT paper", "not been reviewed by a native speaker"},
		"zh-exam-hsk1":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"zh-exam-hsk2":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"zh-exam-hsk3":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"zh-exam-hsk4":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"zh-exam-hsk5":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"zh-exam-hsk6":    {"CC BY-SA 4.0", "not connected with it", "none is taken from an HSK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"de-exam-a1":      {"CC BY-SA 4.0", "not connected with the Goethe-Institut", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"de-exam-a2":      {"CC BY-SA 4.0", "not connected with the Goethe-Institut", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"de-exam-b1":      {"CC BY-SA 4.0", "not connected with the Goethe-Institut", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"de-exam-b2":      {"CC BY-SA 4.0", "not connected with the Goethe-Institut", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"es-exam-a1":      {"CC BY-SA 4.0", "not connected with the Instituto Cervantes", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"es-exam-a2":      {"CC BY-SA 4.0", "not connected with the Instituto Cervantes", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"es-exam-b1":      {"CC BY-SA 4.0", "not connected with the Instituto Cervantes", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"es-exam-b2":      {"CC BY-SA 4.0", "not connected with the Instituto Cervantes", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"fr-exam-a1":      {"CC BY-SA 4.0", "not connected with France Éducation international", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"fr-exam-a2":      {"CC BY-SA 4.0", "not connected with France Éducation international", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"fr-exam-b1":      {"CC BY-SA 4.0", "not connected with France Éducation international", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"fr-exam-b2":      {"CC BY-SA 4.0", "not connected with France Éducation international", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"it-exam-a1":      {"CC BY-SA 4.0", "not connected with the Università per Stranieri di Perugia", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"it-exam-a2":      {"CC BY-SA 4.0", "not connected with the Università per Stranieri di Perugia", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"it-exam-b1":      {"CC BY-SA 4.0", "not connected with the Università per Stranieri di Perugia", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"it-exam-b2":      {"CC BY-SA 4.0", "not connected with the Università per Stranieri di Perugia", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"en-exam-a1":      {"CC BY-SA 4.0", "not connected with Cambridge University Press & Assessment", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"en-exam-a2":      {"CC BY-SA 4.0", "not connected with Cambridge University Press & Assessment", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"en-exam-b1":      {"CC BY-SA 4.0", "not connected with Cambridge University Press & Assessment", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"en-exam-b2":      {"CC BY-SA 4.0", "not connected with Cambridge University Press & Assessment", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ru-exam-a1":      {"CC BY-SA 4.0", "not connected with the TORFL (ТРКИ) testing centres", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ru-exam-a2":      {"CC BY-SA 4.0", "not connected with the TORFL (ТРКИ) testing centres", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ru-exam-b1":      {"CC BY-SA 4.0", "not connected with the TORFL (ТРКИ) testing centres", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ru-exam-b2":      {"CC BY-SA 4.0", "not connected with the TORFL (ТРКИ) testing centres", "none is taken from an exam paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ko-exam-topik1":  {"CC BY-SA 4.0", "not connected with it", "none is taken from a TOPIK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"ko-exam-topik2":  {"CC BY-SA 4.0", "not connected with it", "none is taken from a TOPIK paper", "native-speaker teachers", "not been reviewed by a native speaker"},
		"de-levels":       {"not the official Goethe-Institut levels", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "agents acting as native-speaker teachers", "not yet by a person"},
		"en-levels":       {"not an official CEFR list", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "teachers of English as a foreign language", "not yet by a person"},
		"lt-levels":       {"not official levels", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "agents acting as native-speaker teachers", "not yet by a person"},
		"de-grammar-hr":   {"CC BY-SA 4.0", "AI model", "not been reviewed by a native speaker", "estimates"},
		"de-grammar-en":   {"CC BY-SA 4.0", "AI model", "English-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"ru-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "ТРКИ"},
		"ru-grammar-de":   {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "native German speakers", "not yet by a person", "estimates", "ru-grammar"},
		"ru-decks":        {"CC BY-SA 4.0", "OpenRussian", "agents acting as native-speaker teachers", "native German and English speakers", "not yet by a person"},
		"pt-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "Portugal", "Brazilian", "Camões"},
		"pt-grammar-de":   {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "native German speakers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"pt-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers", "not yet by a person", "estimates", "Portugal", "pt-grammar"},
		"ko-grammar":      {"CC BY-SA 4.0", "AI model", "not yet by a person", "native Korean teachers", "estimates", "해요체", "TOPIK"},
		"ko-grammar-de":   {"CC BY-SA 4.0", "AI model", "not yet by a person", "native Korean teachers", "estimates", "German", "ko-grammar"},
		"ko-grammar-hr":   {"CC BY-SA 4.0", "AI model", "not by a person", "Croatian-speaking teachers", "estimates", "Croatian", "ko-grammar"},
		"ko-grammar-ja":   {"CC BY-SA 4.0", "AI model", "not by a person", "Japanese-speaking teachers", "estimates", "Japanese", "ko-grammar"},
		"ko-grammar-zh":   {"CC BY-SA 4.0", "AI model", "not by a person", "Chinese-speaking teachers", "estimates", "Simplified", "ko-grammar"},
		"ko-grammar-es":   {"CC BY-SA 4.0", "AI model", "not by a person", "Spanish-speaking teachers", "estimates", "Spain", "ko-grammar"},
		"ko-grammar-ms":   {"CC BY-SA 4.0", "AI model", "not by a person", "Malay-speaking teachers", "estimates", "ko-grammar"},
		"ko-grammar-lt":   {"CC BY-SA 4.0", "AI model", "not by a person", "Lithuanian-speaking teachers", "estimates", "ko-grammar"},
		"ko-grammar-pt":   {"CC BY-SA 4.0", "AI model", "not by a person", "European Portuguese-speaking teachers", "estimates", "ko-grammar"},
		"ko-grammar-it":   {"CC BY-SA 4.0", "AI model", "not by a person", "Italian-speaking teachers", "estimates", "ko-grammar"},
		"ko-grammar-fr":   {"CC BY-SA 4.0", "AI model", "not by a person", "French-speaking teachers", "estimates", "ko-grammar"},
		"ko-grammar-ru":   {"CC BY-SA 4.0", "AI model", "not by a person", "Russian-speaking teachers", "estimates", "Russian", "ko-grammar"},
		"es-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "Spain", "Latin American", "Instituto Cervantes"},
		"es-grammar-de":   {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "native German speakers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-pt":   {"CC BY-SA 4.0", "AI model", "Portuguese-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"es-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers", "not yet by a person", "estimates", "Spain", "es-grammar"},
		"ms-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "Indonesian", "Malaysia"},
		"lt-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "Standard Lithuanian"},
		"en-grammar-de":   {"CC BY-SA 4.0", "AI model", "British English", "native German speakers", "not yet by a person", "estimates", "American"},
		"en-grammar-hr":   {"CC BY-SA 4.0", "AI model", "British English", "native Croatian speakers", "not yet by a person", "estimates", "en-grammar-de"},
		"ru-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"lt-grammar-de":   {"CC BY-SA 4.0", "AI model", "German-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"lt-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"lt-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"lt-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"lt-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"lt-grammar-pt":   {"CC BY-SA 4.0", "AI model", "European Portuguese-speaking teachers of Lithuanian", "not yet by a person", "estimates", "lt-grammar"},
		"ms-grammar-de":   {"CC BY-SA 4.0", "AI model", "German-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"ms-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"de-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"de-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"de-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"en-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"en-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"en-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"ru-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ru-grammar-lt":   {"CC BY-SA 4.0", "AI model", "Lithuanian-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ru-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ru-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ru-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ru-grammar-pt":   {"CC BY-SA 4.0", "AI model", "European Portuguese-speaking teachers of Russian", "not yet by a person", "estimates", "ru-grammar"},
		"ms-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"ms-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"ms-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"ms-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"ms-grammar-pt":   {"CC BY-SA 4.0", "AI model", "European Portuguese-speaking teachers of Malay", "not yet by a person", "estimates", "ms-grammar"},
		"en-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"de-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"en-grammar-pt":   {"CC BY-SA 4.0", "AI model", "European Portuguese-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"de-grammar-pt":   {"CC BY-SA 4.0", "AI model", "European Portuguese-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"de-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"en-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"en-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"en-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers of English", "not yet by a person", "estimates", "en-grammar-de"},
		"de-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"de-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers of German", "not yet by a person", "estimates", "de-grammar-hr"},
		"it-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "standard Italian", "regional"},
		"it-grammar-de":   {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "native German speakers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-fr":   {"CC BY-SA 4.0", "AI model", "French-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-pt":   {"CC BY-SA 4.0", "AI model", "Portuguese-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"it-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers", "not yet by a person", "estimates", "standard Italian", "it-grammar"},
		"fr-grammar":      {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "estimates", "France", "Belgian"},
		"fr-grammar-de":   {"CC BY-SA 4.0", "AI model", "agents acting as native-speaker teachers", "native German speakers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-hr":   {"CC BY-SA 4.0", "AI model", "Croatian-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-es":   {"CC BY-SA 4.0", "AI model", "Spanish-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-it":   {"CC BY-SA 4.0", "AI model", "Italian-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-pt":   {"CC BY-SA 4.0", "AI model", "Portuguese-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-ja":   {"CC BY-SA 4.0", "AI model", "Japanese-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-ko":   {"CC BY-SA 4.0", "AI model", "Korean-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-zh":   {"CC BY-SA 4.0", "AI model", "Chinese-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"fr-grammar-ru":   {"CC BY-SA 4.0", "AI model", "Russian-speaking teachers", "not yet by a person", "estimates", "France", "fr-grammar"},
		"pt-decks":        {"CC BY-SA 4.0", "Wiktionary", "agents acting as native-speaker teachers", "native German and English speakers", "not yet by a person"},
		"lt-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI-written", "agents acting as native-speaker teachers", "not yet by a person"},
		"ms-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI-written", "agents acting as native-speaker teachers", "not yet by a person"},
		"en-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI-written", "teachers of British English", "not yet by a person", "American words"},
		"es-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI model", "agents acting as native-speaker teachers", "not yet by a person"},
		"it-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "standard Italian"},
		"fr-decks":        {"CC BY-SA 4.0", "Wiktionary", "AI model", "agents acting as native-speaker teachers", "not yet by a person", "the French of France"},
		"ko-decks":        {"CC BY-SA 4.0", "Basic Korean Dictionary", "CC BY-SA 2.0 KR", "agents acting as native-speaker teachers", "not yet by a person"},
		"ja-sentences-openjlpt": {"[OpenJLPT](https://github.com/evanclan/OpenJLPT)", "[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "CC BY-SA 4.0",
			"0d1d341", "Tatoeba id"},
		"ja-glosses-openjlpt": {"[OpenJLPT](https://github.com/evanclan/OpenJLPT)", "[tanos.co.uk](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/)", "CC BY-SA 4.0",
			"0d1d341", "entry page"},
		"ja-grammar-openjlpt": {"[OpenJLPT](https://github.com/evanclan/OpenJLPT)", "CC BY-SA 4.0", "0d1d341", "no grammar list",
			"not official levels"},
		"zh-course":          {"CC BY-SA 4.0", "no level-list words", "not official levels", "reviewed by agents"},
		"ja-course":          {"CC BY-SA 4.0", "no level-list words", "not official levels", "reviewed by agents"},
		"ja-keigo":           {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"zh-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"es-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"de-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ko-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"pt-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ru-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"lt-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"fr-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"it-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"en-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ms-travel":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"zh-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"es-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"de-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"ko-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"pt-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"ru-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"lt-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"fr-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"it-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"en-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"ms-phrasebook":      {"CC BY-SA 4.0", "phrasebook", "reviewed by agents acting as native-speaker teachers", "check locally"},
		"ja-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-yakuwarigo":      {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-goroawase":       {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-kansai":          {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ja-decks":           {"CC BY-SA 4.0", "JMdict", "agents acting as native-speaker teachers", "not yet by a person"},
		"zh-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"zh-business":        {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"es-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"de-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"de-work":            {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ko-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"pt-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"pt-paperwork":       {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ru-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"lt-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"fr-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"it-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"en-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ms-culture":         {"CC BY-SA 4.0", "specialised course", "looked up in the dictionary", "reviewed by agents acting as native-speaker teachers"},
		"ru-course":          {"CC BY-SA 4.0", "no level-list words", "ru-levels", "not the official ТРКИ", "agents acting as native-speaker teachers", "not yet by a person"},
		"de-course":          {"CC BY-SA 4.0", "no level-list words", "de-levels", "not the official Goethe", "agents acting as Croatian-speaking teachers", "not yet by a person"},
		"pt-course":          {"CC BY-SA 4.0", "no level-list words", "pt-levels", "not the official Camões", "agents acting as native-speaker teachers", "not yet by a person"},
		"es-course":          {"CC BY-SA 4.0", "no level-list words", "es-levels", "not the official Instituto Cervantes", "AI model", "agents acting as native-speaker teachers", "not yet reviewed by a person"},
		"ms-course":          {"CC BY-SA 4.0", "no level-list words", "ms-levels", "not Indonesian", "agents acting as native-speaker teachers", "not yet by a person"},
		"en-course":          {"CC BY-SA 4.0", "no level-list words", "en-levels", "AI model", "teachers of British English", "not yet by a person"},
		"lt-course":          {"CC BY-SA 4.0", "no level-list words", "lt-levels", "no official Lithuanian CEFR word list", "AI model", "agents acting as native-speaker teachers", "not yet by a person"},
		"ko-course":          {"CC BY-SA 4.0", "no level-list words", "ko-levels", "not TOPIK levels", "AI model", "no romanization", "agents acting as native-speaker teachers", "not yet reviewed by a person"},
		"it-course":          {"CC BY-SA 4.0", "no level-list words", "it-levels", "not the official CILS, CELI or PLIDA levels", "AI model", "agents acting as native-speaker teachers", "not yet reviewed by a person"},
		"fr-course":          {"CC BY-SA 4.0", "no level-list words", "fr-levels", "not the official DELF or DALF levels", "AI model", "agents acting as native-speaker teachers", "not yet reviewed by a person"},
		"ja-lemma":           {"CC BY-SA 4.0", "built into the server", "data package"},
		"de-lemma":           {"CC BY-SA 4.0", "Irregular forms"},
		"ko-lemma":           {"CC BY-SA 4.0", "Basic Korean Dictionary", "not yet reviewed"},
		"ko-hanja":           {"[Unihan database](https://www.unicode.org/reports/tr38/)", "Unicode License v3", "kKoreanEducationHanja", "middle school"},
		"ko-hanja-chars":     {"[Unihan database](https://www.unicode.org/reports/tr38/)", "Unicode License v3", "(훈)"},
		"pt-lemma":           {"CC BY-SA 4.0", "pt-forms", "agents acting as native-speaker teachers", "not yet by a person"},
		"kanjivg-components": {"[KanjiVG](https://kanjivg.tagaini.net)", "CC BY-SA 3.0", "d95a976", "same licence"},
		"unidic-pitch":       {"[UniDic](https://clrd.ninjal.ac.jp/unidic/)", "BSD 3-clause", "2.1.2", "Tokyo accent"},
		// The Latin reading fonts (#234): the authors' files unmodified, the RFN kept.
		"atkinson-hyperlegible": {"SIL Open Font License 1.1", "unmodified", "github.com/googlefonts/atkinson-hyperlegible"},
		"opendyslexic":          {"SIL Open Font License 1.1", "unmodified", "github.com/antijingoist/opendyslexic"},
		// The Cyrillic faces (#713): the authors' TTF compressed to WOFF2, nothing else changed.
		"pt-sans":      {"SIL Open Font License 1.1", "compressed to WOFF2", "no renaming", "ofl/ptsans"},
		"pt-serif":     {"SIL Open Font License 1.1", "compressed to WOFF2", "no renaming", "ofl/ptserif"},
		"marck-script": {"SIL Open Font License 1.1", "compressed to WOFF2", "no renaming", "ofl/marckscript"},
		// The IPA face (#739): Noto Sans subset and renamed, a modified version.
		"noto-sans-ipa": {"SIL Open Font License 1.1", "modified version", "qinqin IPA", "ofl/notosans", "IPA readings"},
		// Generated by server/tools/tatoeba; absent until the owner runs it.
		"zh-sentences-tatoeba": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "CC0 1.0", "credits.tsv", "CC-CEDICT", "may contain errors"},
		// Built by server/tools/tatoeba chars from zh-sentences-tatoeba: its notice, plus what this pack adds.
		"zh-sentences-tatoeba-chars": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "CC0 1.0", "credits.tsv", "CC-CEDICT", "may contain errors", "one character"},
		"ja-sentences-tatoeba":       {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "CC0 1.0", "credits.tsv", "JMdict", "may contain errors"},
		// Generated by server/tools/wiktionary; absent until the owner pins the extract and runs it (#202).
		"han-origins-wiktionary": {"[Wiktionary](https://en.wiktionary.org)", "CC BY-SA 4.0", "[kaikki.org](https://kaikki.org/dictionary/)",
			"[wiktextract](https://github.com/tatuylonen/wiktextract)", "page history", "same licence", "may contain errors"},
		// Built by server/tools/glyphforms from Wikimedia Commons (#312): each drawing keeps its own licence and credit.
		"glyph-forms": {"[Ancient Chinese characters project](https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project)",
			"its own licence", "credit", "history", "recoloured"},
		// Generated by scripts/fetch-wiktionary-pitch.sh from the pinned Wikimedia dump; absent until then (#451).
		"wiktionary-pitch": {"[Wiktionary](https://en.wiktionary.org)", "Wiktionary contributors", "CC BY-SA 4.0", "(https://dumps.wikimedia.org/enwiktionary/)",
			"page history", "same licence", "Tokyo accent", "UniDic", "may contain errors"},
		// Built by server/tools/glosspacks: JMdict with only one language's meanings, so the notice says what changed.
		"jmdict-es": {"[EDRDG](https://www.edrdg.org/)", "only the Spanish meanings are kept"},
		"jmdict-de": {"[EDRDG](https://www.edrdg.org/)", "only the German meanings are kept"},
		// Built by server/tools/germanpacks (German for Croatian speakers).
		"dewiktionary-hr":         {"[German Wiktionary](https://de.wiktionary.org)", "CC BY-SA 4.0", "may contain errors"},
		"de-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"de-sentences-tatoeba-hr": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR"},
		"de-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR"},
		"de-hr-ai":                {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"enwiktionary-de-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/German/)", "CC BY-SA 4.0", "may contain errors"},
		// Built by server/tools/collocationpacks: typical partners of a word.
		"zh-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Chinese/)", "CC BY-SA 4.0", "may contain errors"},
		"ja-collocations": {"[JMdict](https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project)", "[licence](https://www.edrdg.org/edrdg/licence.html)", "CC BY-SA 4.0", "may contain errors"},
		"de-collocations": {"[German Wiktionary](https://de.wiktionary.org)", "[dump](https://dumps.wikimedia.org/dewiktionary/)", "CC BY-SA 4.0", "may contain errors"},
		"es-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Spanish/)", "CC BY-SA 4.0", "may contain errors"},
		"pt-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Portuguese/)", "CC BY-SA 4.0", "may contain errors"},
		"fr-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/French/)", "CC BY-SA 4.0", "may contain errors"},
		"it-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Italian/)", "CC BY-SA 4.0", "may contain errors"},
		"ru-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Russian/)", "CC BY-SA 4.0", "may contain errors"},
		"en-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/English/)", "CC BY-SA 4.0", "may contain errors"},
		"lt-collocations": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Lithuanian/)", "CC BY-SA 4.0", "may contain errors"},
		"ko-collocations": {"[Basic Korean Dictionary](https://krdict.korean.go.kr)", "[CC BY-SA 2.0 KR](https://creativecommons.org/licenses/by-sa/2.0/kr/)", "CC BY-SA 4.0", "may contain errors"},
		// Built by server/tools/familypacks from English Wiktionary via kaikki.org: which word is made from which.
		"de-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/German/)", "CC BY-SA 4.0", "may contain errors"},
		"ru-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Russian/)", "CC BY-SA 4.0", "may contain errors"},
		"es-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Spanish/)", "CC BY-SA 4.0", "may contain errors"},
		"pt-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Portuguese/)", "CC BY-SA 4.0", "may contain errors"},
		"fr-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/French/)", "CC BY-SA 4.0", "may contain errors"},
		"it-families": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Italian/)", "CC BY-SA 4.0", "may contain errors"},
		// Built by server/tools/sayingpacks from English Wiktionary via kaikki.org: sayings and idioms.
		"zh-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Chinese/)", "CC BY-SA 4.0", "may contain errors"},
		"ja-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Japanese/)", "CC BY-SA 4.0", "may contain errors"},
		"ko-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Korean/)", "CC BY-SA 4.0", "may contain errors"},
		"de-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/German/)", "CC BY-SA 4.0", "may contain errors"},
		"es-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Spanish/)", "CC BY-SA 4.0", "may contain errors"},
		"pt-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Portuguese/)", "CC BY-SA 4.0", "may contain errors"},
		"ru-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Russian/)", "CC BY-SA 4.0", "may contain errors"},
		"lt-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Lithuanian/)", "CC BY-SA 4.0", "may contain errors"},
		"ms-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Malay/)", "CC BY-SA 4.0", "may contain errors"},
		"en-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/English/)", "CC BY-SA 4.0", "may contain errors"},
		"fr-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/French/)", "CC BY-SA 4.0", "may contain errors"},
		"it-sayings": {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Italian/)", "CC BY-SA 4.0", "may contain errors"},
		// Built by server/tools/russianpacks (#705): OpenRussian's export, Wiktionary via kaikki.org, FrequencyWords, Tatoeba.
		"ru-words":                {"[OpenRussian](https://en.openrussian.org)", "CC BY-SA 4.0", "may contain errors"},
		"ru-words-wiktionary":     {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "may contain errors"},
		"openrussian-en":          {"[OpenRussian](https://en.openrussian.org)", "CC BY-SA 4.0", "agents acting as native-speaker teachers", "not yet by a person"},
		"openrussian-de":          {"[OpenRussian](https://en.openrussian.org)", "CC BY-SA 4.0", "agents acting as native-speaker teachers", "not yet by a person"},
		"enwiktionary-ru-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "labelled"},
		"dewiktionary-ru-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "labelled"},
		"ru-forms":                {"[OpenRussian](https://en.openrussian.org)", "CC BY-SA 4.0"},
		"ru-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"ru-levels":               {"not the official ТРКИ", "[OpenRussian](https://openrussian.org)", "CC BY-SA 4.0", "agents acting as native-speaker teachers", "not yet by a person"},
		"ru-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		"ru-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		// Built by server/tools/portuguesepacks (#732): Wiktionary via kaikki.org, FrequencyWords, Tatoeba.
		"pt-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0"},
		"enwiktionary-pt-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "Brazilian"},
		"dewiktionary-pt-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "Brazilian"},
		"pt-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0"},
		"pt-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"pt-levels":               {"not the official Camões", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0"},
		"pt-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "Brazilian"},
		"pt-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "Brazilian"},
		// Built by server/tools/romancepacks --language fr: English and German Wiktionary via kaikki.org.
		"fr-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "IPA of France"},
		"enwiktionary-fr-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "regional ones last"},
		"dewiktionary-fr-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "regional ones last"},
		"fr-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "contraction"},
		"fr-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form", "avez-vous"},
		"fr-levels":               {"not official CEFR levels", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "France"},
		"fr-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		"fr-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		// Built by server/tools/spanishpacks (#207): Wiktionary via kaikki.org, FrequencyWords, Tatoeba.
		"es-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "IPA of Spain"},
		"enwiktionary-es-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "Latin American"},
		"dewiktionary-es-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "Latin American"},
		"es-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0"},
		"es-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"es-levels":               {"not the official levels of the Instituto Cervantes", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0"},
		"es-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "Latin American"},
		"es-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "Latin American"},
		// Built by server/tools/romancepacks, ptfrequency and tatoeba (romance-packs workflow): standard Italian taught.
		"it-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "IPA of Italy"},
		"enwiktionary-it-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "regional ones last"},
		"dewiktionary-it-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "regional ones last"},
		"it-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "contraction"},
		"it-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"it-levels":               {"not official CEFR levels", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0"},
		"it-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		"it-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		// Built by server/tools/lithuanianpacks (#206): Wiktionary via kaikki.org, AI-written packs kept apart,
		// FrequencyWords, Tatoeba; lt-levels is committed.
		"lt-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "accent marks"},
		"enwiktionary-lt-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "labelled"},
		"dewiktionary-lt-de":      {"[German Wiktionary](https://de.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "labelled"},
		"lt-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0"},
		"lt-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form"},
		"lt-words-ai":             {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"lt-forms-ai":             {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"lt-en-ai":                {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"lt-de-ai":                {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"lt-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		"lt-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv"},
		// Built by server/tools/malaypacks (#210): Wiktionary via kaikki.org, AI meanings, FrequencyWords, Tatoeba; ms-levels is committed.
		"enwiktionary-ms-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Malay/)", "CC BY-SA 4.0"},
		"ms-en-ai":                {"AI model", "CC BY-SA 4.0"},
		"ms-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "CC BY-SA 4.0"},
		"ms-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0"},
		"ms-levels":               {"not an official list", "[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "agents acting as teachers of Malay", "not yet by a person"},
		"ms-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "Indonesian"},
		// Built by server/tools/englishpacks: English and German Wiktionary via kaikki.org (British English taught, US labelled).
		"en-words":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org)", "CC BY-SA 4.0", "Received Pronunciation"},
		"enwiktionary-en-en":      {"[English Wiktionary](https://en.wiktionary.org)", "CC BY-SA 4.0", "Old and rare meanings are left out"},
		"dewiktionary-en-de":      {"[English Wiktionary](https://en.wiktionary.org)", "[German Wiktionary](https://de.wiktionary.org)", "CC BY-SA 4.0"},
		"enwiktionary-en-hr":      {"[English Wiktionary](https://en.wiktionary.org)", "Serbo-Croatian", "CC BY-SA 4.0"},
		"en-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "CC BY-SA 4.0", "went: go"},
		"de-forms":                {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/German/)", "CC BY-SA 4.0", "war: sein"},
		"en-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0", "counts of every form", "color to colour"},
		"en-hr-ai":                {"AI model", "nobody has checked them", "CC BY-SA 4.0"},
		"en-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "British or American"},
		"en-sentences-tatoeba-hr": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR", "credits.tsv", "British or American"},
		"ko-words":                {"[Basic Korean Dictionary](https://krdict.korean.go.kr)", "CC BY-SA 2.0 KR"},
		"krdict-en":               {"[Basic Korean Dictionary](https://krdict.korean.go.kr)", "CC BY-SA 2.0 KR", "ko-words"},
		"krdict-es":               {"[Basic Korean Dictionary](https://krdict.korean.go.kr)", "CC BY-SA 2.0 KR", "ko-words"},
		"ko-levels":               {"[Basic Korean Dictionary](https://krdict.korean.go.kr)", "CC BY-SA 2.0 KR", "not TOPIK levels"},
		"ko-words-wiktionary":     {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Korean/)", "CC BY-SA 4.0"},
		"enwiktionary-ko-en":      {"[English Wiktionary](https://en.wiktionary.org)", "[kaikki.org](https://kaikki.org/dictionary/Korean/)", "CC BY-SA 4.0", "ko-words-wiktionary"},
		"ko-de-ai":                {"AI model", "nobody has checked them", "CC BY-SA 2.0 KR"},
		"ko-frequency":            {"[FrequencyWords](https://github.com/hermitdave/FrequencyWords)", "CC BY-SA 4.0"},
		"ko-sentences-tatoeba-en": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR"},
		"ko-sentences-tatoeba-de": {"[Tatoeba](https://tatoeba.org)", "CC BY 2.0 FR"},
	}
	// handedict, like cedict, is a whole dictionary in the same format (its LICENSE and ATTRIBUTION.md credit it).
	noNotice := []string{"cedict", "handedict", "jmdict", "kanjidic2", "unihan"}

	packs, err := findPacksIn(committedPacks)
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, p := range packs {
		m := p.pack.Manifest
		seen = append(seen, m.ID)
		if err := pack.ValidateNotice(m.Notice); err != nil {
			t.Errorf("%s: %v", m.ID, err)
		}
		wants, needs := needNotice[m.ID]
		switch {
		case needs && m.Notice == "":
			t.Errorf("%s: no notice; its Sources page caveat belongs in the manifest", m.ID)
		case needs:
			for _, want := range wants {
				if !strings.Contains(m.Notice, want) {
					t.Errorf("%s: notice lacks %q", m.ID, want)
				}
			}
		case !slices.Contains(noNotice, m.ID):
			t.Errorf("%s: a new committed pack; decide whether it needs a notice and list it in this test", m.ID)
		}
	}
	// Packs a maintainer tool generates into plugins/data: their notice is
	// required once they exist; whether they must exist follows the tool's
	// pin (TestGeneratedPacksFollowThePin).
	for id := range needNotice {
		if !slices.Contains(seen, id) && !slices.Contains(generatedPacks, id) {
			t.Errorf("%s: expected a committed pack with a notice, not found", id)
		}
	}
}

// generatedPacks are written by maintainer tools from the upstream data
// their pin.json records: the Tatoeba sentence packs by server/tools/tatoeba,
// the character origins by server/tools/wiktionary, the Wiktionary pitch
// accents by scripts/fetch-wiktionary-pitch.sh (from a Wikimedia dump of
// English Wiktionary, pinned in scripts/wiktionary-pitch.pin.json).
// "Its pin.json" below is whichever of these pin files names the pack.
var generatedPacks = []string{"zh-sentences-tatoeba", "ja-sentences-tatoeba", "han-origins-wiktionary", "wiktionary-pitch"}

const (
	tatoebaPin         = "../../tools/tatoeba/pin.json"
	wiktionaryPin      = "../../tools/wiktionary/pin.json"
	wiktionaryPitchPin = "../../../scripts/wiktionary-pitch.pin.json"
)

// pinState is what a pin says of one generated pack: whether its source is
// pinned, and the manifest version the pack must then carry.
type pinState struct {
	pinned  bool
	version string
}

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// tatoebaStates: the export is pinned when every archive hash is
// recorded; both sentence packs then carry the export date.
func tatoebaStates(pinJSON []byte) (map[string]pinState, error) {
	var pin struct {
		ExportDate string `json:"exportDate"`
		Archives   []struct {
			SHA256 string `json:"sha256"`
		} `json:"archives"`
	}
	if err := json.Unmarshal(pinJSON, &pin); err != nil {
		return nil, err
	}
	pinned := len(pin.Archives) > 0
	for _, a := range pin.Archives {
		pinned = pinned && sha256Hex.MatchString(a.SHA256)
	}
	st := pinState{pinned, pin.ExportDate}
	return map[string]pinState{"zh-sentences-tatoeba": st, "ja-sentences-tatoeba": st}, nil
}

// wiktionaryStates: each extract names the packs built from it; it is
// pinned when its hash and extract date are recorded, and its packs then
// carry the extract date.
func wiktionaryStates(pinJSON []byte) (map[string]pinState, error) {
	var pin struct {
		Extracts []struct {
			ExtractDate string   `json:"extractDate"`
			SHA256      string   `json:"sha256"`
			Packs       []string `json:"packs"`
		} `json:"extracts"`
	}
	if err := json.Unmarshal(pinJSON, &pin); err != nil {
		return nil, err
	}
	out := map[string]pinState{}
	for _, e := range pin.Extracts {
		for _, id := range e.Packs {
			out[id] = pinState{sha256Hex.MatchString(e.SHA256) && e.ExtractDate != "", e.ExtractDate}
		}
	}
	return out, nil
}

// wiktionaryPitchStates: the Wikimedia dump is pinned when its hash and
// date are recorded; the packs the pin names then carry the dump date.
func wiktionaryPitchStates(pinJSON []byte) (map[string]pinState, error) {
	var pin struct {
		Dump struct {
			Date   string `json:"date"`
			SHA256 string `json:"sha256"`
		} `json:"dump"`
		Packs []string `json:"packs"`
	}
	if err := json.Unmarshal(pinJSON, &pin); err != nil {
		return nil, err
	}
	out := map[string]pinState{}
	for _, id := range pin.Packs {
		out[id] = pinState{sha256Hex.MatchString(pin.Dump.SHA256) && pin.Dump.Date != "", pin.Dump.Date}
	}
	return out, nil
}

// generatedPackProblems: a pinned source needs its packs at manifest
// version = the pinned date; an unpinned one needs them absent. versions
// maps pack id to version for present packs.
func generatedPackProblems(states map[string]pinState, versions map[string]string) []string {
	ids := make([]string, 0, len(states))
	for id := range states {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []string
	for _, id := range ids {
		st := states[id]
		v, present := versions[id]
		switch {
		case !slices.Contains(generatedPacks, id):
			out = append(out, id+": a pin names it but generatedPacks does not")
		case !st.pinned && present:
			out = append(out, id+": present but its pin.json is not pinned")
		case st.pinned && !present:
			out = append(out, id+": its pin.json pins "+st.version+" but the pack is missing")
		case st.pinned && v != st.version:
			out = append(out, id+": version "+v+" is not the pinned date "+st.version)
		}
	}
	return out
}

func TestGeneratedPacksFollowThePin(t *testing.T) {
	unpinned := []byte(`{"exportDate": "", "archives": [{"sha256": ""}]}`)
	pinned := []byte(`{"exportDate": "2000-01-02", "archives": [{"sha256": "` + strings.Repeat("ab", 32) + `"}]}`)
	both := func(v string) map[string]string {
		return map[string]string{"zh-sentences-tatoeba": v, "ja-sentences-tatoeba": v}
	}
	wUnpinned := []byte(`{"extracts": [{"name": "Chinese", "extractDate": "", "sha256": "", "packs": ["han-origins-wiktionary"]}, {"name": "Spanish", "extractDate": "2000-01-02", "sha256": "` + strings.Repeat("cd", 32) + `"}]}`)
	wPinned := []byte(`{"extracts": [{"name": "Chinese", "extractDate": "2000-01-03", "sha256": "` + strings.Repeat("ab", 32) + `", "packs": ["han-origins-wiktionary"]}]}`)
	wStray := []byte(`{"extracts": [{"name": "Spanish", "extractDate": "2000-01-03", "sha256": "` + strings.Repeat("ab", 32) + `", "packs": ["es-wiktionary"]}]}`)
	origins := func(v string) map[string]string { return map[string]string{"han-origins-wiktionary": v} }
	pUnpinned := []byte(`{"dump": {"date": "", "sha256": "` + strings.Repeat("ef", 32) + `"}, "packs": ["wiktionary-pitch"]}`)
	pPinned := []byte(`{"dump": {"date": "2000-01-04", "sha256": "` + strings.Repeat("ef", 32) + `"}, "packs": ["wiktionary-pitch"]}`)
	pStray := []byte(`{"dump": {"date": "2000-01-04", "sha256": "` + strings.Repeat("ef", 32) + `"}, "packs": ["other-pitch"]}`)
	pitch := func(v string) map[string]string { return map[string]string{"wiktionary-pitch": v} }
	for name, tc := range map[string]struct {
		pin      []byte
		states   func([]byte) (map[string]pinState, error)
		versions map[string]string
		problems int
	}{
		"unpinned, absent":              {unpinned, tatoebaStates, nil, 0},
		"unpinned, present":             {unpinned, tatoebaStates, both("2000-01-02"), 2},
		"pinned, absent":                {pinned, tatoebaStates, nil, 2},
		"pinned, one":                   {pinned, tatoebaStates, map[string]string{"zh-sentences-tatoeba": "2000-01-02"}, 1},
		"pinned, stale":                 {pinned, tatoebaStates, both("1999-12-31"), 2},
		"pinned, up to date":            {pinned, tatoebaStates, both("2000-01-02"), 0},
		"wiktionary unpinned, absent":   {wUnpinned, wiktionaryStates, nil, 0},
		"wiktionary unpinned, present":  {wUnpinned, wiktionaryStates, origins("2000-01-02"), 1},
		"wiktionary pinned, absent":     {wPinned, wiktionaryStates, nil, 1},
		"wiktionary pinned, stale":      {wPinned, wiktionaryStates, origins("2000-01-02"), 1},
		"wiktionary pinned, current":    {wPinned, wiktionaryStates, origins("2000-01-03"), 0},
		"wiktionary, a pack not listed": {wStray, wiktionaryStates, nil, 1},
		"pitch unpinned, absent":        {pUnpinned, wiktionaryPitchStates, nil, 0},
		"pitch unpinned, present":       {pUnpinned, wiktionaryPitchStates, pitch("2000-01-04"), 1},
		"pitch pinned, absent":          {pPinned, wiktionaryPitchStates, nil, 1},
		"pitch pinned, stale":           {pPinned, wiktionaryPitchStates, pitch("2000-01-03"), 1},
		"pitch pinned, current":         {pPinned, wiktionaryPitchStates, pitch("2000-01-04"), 0},
		"pitch, a pack not listed":      {pStray, wiktionaryPitchStates, nil, 1},
	} {
		states, err := tc.states(tc.pin)
		if err != nil {
			t.Fatal(err)
		}
		if got := generatedPackProblems(states, tc.versions); len(got) != tc.problems {
			t.Errorf("%s: %q, want %d problems", name, got, tc.problems)
		}
	}

	// The repository as it stands: every generated pack follows a pin.
	packs, err := findPacksIn(committedPacks)
	if err != nil {
		t.Fatal(err)
	}
	versions := map[string]string{}
	for _, p := range packs {
		if slices.Contains(generatedPacks, p.pack.ID) {
			versions[p.pack.ID] = p.pack.Version
		}
	}
	states := map[string]pinState{}
	for file, read := range map[string]func([]byte) (map[string]pinState, error){
		tatoebaPin: tatoebaStates, wiktionaryPin: wiktionaryStates, wiktionaryPitchPin: wiktionaryPitchStates,
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		st, err := read(data)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		maps.Copy(states, st)
	}
	for _, id := range generatedPacks {
		if _, ok := states[id]; !ok {
			t.Errorf("%s: no pin.json names it", id)
		}
	}
	for _, p := range generatedPackProblems(states, versions) {
		t.Error(p)
	}
}
