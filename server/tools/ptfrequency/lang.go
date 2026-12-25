package main

import (
	"flag"
	"fmt"

	"qinqin/internal/lang"
	"qinqin/tools/internal/packkit"
)

// language is what the tool knows of the language it ranks: Portuguese (#737, #743) or Spanish (#207, Spanish plan
// S3). The count, the evidence rules and the levels are the same; the packs, the varieties not taught, the files that
// steer the count and the packs' texts are the language's.
type language struct {
	code, name, builder                                   string // pt, Portuguese, portuguesepacks
	wordsPack, formsPack, glossPack, freqPack, levelsPack string
	// other and old are the variety values never taught: a word or spelling of the other country (BR; LatAm) and an
	// older spelling (pre1990; old).
	other, old string
	// otherWords and oldWords name them in the reports ("Brazilian", "spellings from before 1990").
	otherWords, oldWords string
	// personalInfinitive: the verbs' tables lack the personal infinitive, which the count adds (Portuguese).
	personalInfinitive bool
	// respell: a listed form may be a spelling from before the 1990 agreement (lang.CurrentSpellings, Portuguese).
	respell bool
	// apocopesAreWords: a short form before the noun keeps its own count (Spanish muy, gran, primer, algún, mi: words
	// a learner meets as such, with no table that leads to mucho, grande, primero, alguno, mío).
	apocopesAreWords bool
	// finalAccent: a listed form with no word may be a word whose last accent the subtitles write wrongly or not at
	// all (Italian piu, perchè: finalaccent.go).
	finalAccent bool
	// namesUncounted: the words pack keeps names as words (part of speech name: John, Londra), which take no count
	// (Italian).
	namesUncounted bool
	// shortForms: an entry whose every sense calls it a verb with its pronouns joined or a short form of a word
	// counts for that word (Italian farlo, dimmi, far, buon: finalaccent.go shortFormOf).
	shortForms bool
	// hyphenPieces: a hyphenated form that is no word counts for the words of its pieces (French avez-vous,
	// mange-t-il: hyphen.go).
	hyphenPieces bool
	// The default paths of the files that steer the count (from server/); "" for none.
	rules, stoplist, spellings, otherList, listPin, placements, levelKeys string
	freqName, levelsName                                                  string
	freqNotice, levelsNotice                                              string // the packs' notices, before the counts
	// overridesHint and unmappedHint are the report's advice on a word of the other variety's list the words pack does
	// not mark, and on the forms with no word.
	overridesHint, unmappedHint string
	// untaughtWord is a word never taught, in a report line ("a Brazilian word or a spelling from before 1990").
	untaughtWord string
	// notTaught names the words never taught, briefly ("Brazilian or pre-1990").
	notTaught string
}

var portuguese = language{
	code: "pt", name: "Portuguese", builder: "portuguesepacks",
	wordsPack: "pt-words", formsPack: "pt-forms", glossPack: "enwiktionary-pt-en", freqPack: "pt-frequency", levelsPack: "pt-levels",
	other: "BR", old: "pre1990", otherWords: "Brazilian", oldWords: "spellings from before 1990",
	personalInfinitive: true, respell: true,
	rules: "../plugins/data/pt-lemma/rules.json", stoplist: "tools/ptfrequency/stoplist.tsv", spellings: "tools/ptfrequency/spellings.tsv",
	otherList: "tools/ptfrequency/brazilian.tsv", listPin: "tools/ptfrequency/pin.json", placements: "tools/ptfrequency/levels-placements.tsv",
	levelKeys:     "tools/ptfrequency/level-keys.tsv",
	untaughtWord:  "a Brazilian word or a spelling from before 1990",
	notTaught:     "Brazilian or pre-1990",
	overridesHint: "label them in P2's variety overrides",
	unmappedHint:  "pt-forms, P3, will lead many of them to their words; names and noise belong in stoplist.tsv",
	freqName:      "Portuguese word frequency (subtitles)",
	levelsName:    "Portuguese levels, estimated (not official Camões levels)",
	freqNotice: "How often European Portuguese words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
		"Portuguese (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + ")). qinqin added the counts of every form of a word to its " +
		"dictionary form, using the words and tables of the pt-words pack (Wiktionary, CC BY-SA 4.0); a spelling from before the 1990 " +
		"agreement counts for today's spelling, a verb with clitic pronouns for the verb, and a form that may belong to several words " +
		"counts for each. A short list of names, subtitle noise and vulgar words takes no count. Words marked as Brazilian keep their " +
		"rank but never enter the Top decks. The word lists that steer the count were reviewed by agents acting as native-speaker " +
		"teachers of European Portuguese, not yet by a person.",
	levelsNotice: "Estimated A1–B2 word levels for European Portuguese, not the official Camões / CAPLE levels: qinqin's own estimate, " +
		"made without the Camões or QuaREPE lists. The A1 and A2 words, and some B1 and B2 words, were placed by hand, theme by theme " +
		"(numbers, family, food and so on), from a list of words ranked by how often they occur in film and TV subtitles " +
		"([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + "), the pt-frequency pack); the other " +
		"B1 and B2 words are the next most frequent words of that list. Only European Portuguese words in the spelling Portugal uses " +
		"since the 1990 agreement get a level: Brazilian words and older spellings never do. The pack holds %d words, %d of them " +
		"placed by hand. A word can be a level off. The placements were made and reviewed by agents acting as native-speaker teachers " +
		"of European Portuguese, not yet by a person.",
}

var spanish = language{
	code: "es", name: "Spanish", builder: "spanishpacks",
	wordsPack: "es-words", formsPack: "es-forms", glossPack: "enwiktionary-es-en", freqPack: "es-frequency", levelsPack: "es-levels",
	other: "LatAm", old: "old", otherWords: "Latin American", oldWords: "spellings no longer used",
	apocopesAreWords: true,
	stoplist:         "tools/ptfrequency/es/stoplist.tsv", otherList: "tools/ptfrequency/es/latam.tsv", listPin: "tools/ptfrequency/es/pin.json",
	placements:    "tools/ptfrequency/es/levels-placements.tsv",
	levelKeys:     "tools/ptfrequency/es/level-keys.tsv",
	untaughtWord:  "a Latin American word or a spelling no longer used",
	notTaught:     "Latin American or old",
	overridesHint: "label them in the variety of es-words",
	unmappedHint:  "names and noise belong in es/stoplist.tsv",
	freqName:      "Spanish word frequency (subtitles)",
	levelsName:    "Spanish levels (estimated)",
	freqNotice: "How often Spanish words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
		"Spanish (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + "); subtitles from Spain and Latin America together). qinqin added " +
		"the counts of every form of a word to its dictionary form, using the words, tables and form index of the es-words and es-forms " +
		"packs (Wiktionary, CC BY-SA 4.0), so a verb with pronouns joined counts for the verb, and a form that may belong to several " +
		"words counts for each. A short list of names, subtitle noise and vulgar words takes no count. Words marked as Latin American " +
		"keep their rank but never enter the Top decks: the Spanish of Spain is taught. The word lists that steer the count were " +
		"reviewed by agents acting as native-speaker teachers of Spanish, not yet by a person.",
	levelsNotice: "Estimated A1–B2 word levels for the Spanish of Spain, not the official levels of the Instituto Cervantes (its Plan " +
		"curricular) or of the DELE: qinqin's own estimate, made without those lists. The A1 and A2 words, and some B1 and B2 words, " +
		"were placed by hand, theme by theme (numbers, family, food and so on), from a list of words ranked by how often they occur " +
		"in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + "), the " +
		"es-frequency pack); the other B1 and B2 words are the next most frequent words of that list. Only words used in Spain get " +
		"a level: Latin American words and spellings no longer used never do. The pack holds %d words, %d of them placed by hand. A " +
		"word can be a level off. The placements were made and reviewed by agents acting as native-speaker teachers of Spanish, not " +
		"yet by a person.",
}

var italian = language{
	code: "it", name: "Italian", builder: "romancepacks",
	wordsPack: "it-words", formsPack: "it-forms", glossPack: "enwiktionary-it-en", freqPack: "it-frequency", levelsPack: "it-levels",
	other: "regional", old: "old", otherWords: "regional", oldWords: "spellings no longer used",
	finalAccent: true, namesUncounted: true, shortForms: true,
	stoplist: "tools/ptfrequency/it/stoplist.tsv", spellings: "tools/ptfrequency/it/spellings.tsv", listPin: "tools/ptfrequency/it/pin.json",
	placements:    "tools/ptfrequency/it/levels-placements.tsv",
	levelKeys:     "tools/ptfrequency/it/level-keys.tsv",
	untaughtWord:  "a regional word or a spelling no longer used",
	notTaught:     "regional or old",
	overridesHint: "label them in the variety of it-words",
	unmappedHint:  "names and noise belong in it/stoplist.tsv",
	freqName:      "Italian word frequency (subtitles)",
	levelsName:    "Italian levels (estimated)",
	freqNotice: "How often Italian words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
		"Italian (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + ")). qinqin added the counts of every form of a word to its " +
		"dictionary form, using the words, tables and form index of the it-words and it-forms packs (Wiktionary, CC BY-SA 4.0), and a " +
		"form that may belong to several words counts for each. A short list of names, subtitle noise and vulgar words takes no count. " +
		"Words marked as regional keep their rank but never enter the Top decks: standard Italian is taught. The word lists that steer " +
		"the count were reviewed by agents acting as native-speaker teachers of Italian, not yet by a person.",
	levelsNotice: "Estimated A1–B2 word levels for standard Italian, not official CEFR levels (of the CILS, CELI or PLIDA " +
		"certificates): qinqin's own estimate, made without those lists. The A1 and A2 words, and some B1 and B2 words, were placed " +
		"by hand, theme by theme (numbers, family, food and so on), from a list of words ranked by how often they occur in film and TV " +
		"subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + "), the it-frequency " +
		"pack); the other B1 and B2 words are the next most frequent words of that list. Regional words and spellings no longer used " +
		"never get a level. The pack holds %d words, %d of them placed by hand. A word can be a level off. The placements were made and " +
		"reviewed by agents acting as native-speaker teachers of Italian, not yet by a person.",
}

var french = language{
	code: "fr", name: "French", builder: "romancepacks",
	wordsPack: "fr-words", formsPack: "fr-forms", glossPack: "enwiktionary-fr-en", freqPack: "fr-frequency", levelsPack: "fr-levels",
	other: "regional", old: "old", otherWords: "regional", oldWords: "spellings no longer used",
	namesUncounted: true, hyphenPieces: true,
	stoplist: "tools/ptfrequency/fr/stoplist.tsv", spellings: "tools/ptfrequency/fr/spellings.tsv", listPin: "tools/ptfrequency/fr/pin.json",
	placements:    "tools/ptfrequency/fr/levels-placements.tsv",
	levelKeys:     "tools/ptfrequency/fr/level-keys.tsv",
	untaughtWord:  "a regional word or a spelling no longer used",
	notTaught:     "regional or old",
	overridesHint: "label them in the variety of fr-words",
	unmappedHint:  "names and noise belong in fr/stoplist.tsv",
	freqName:      "French word frequency (subtitles)",
	levelsName:    "French levels (estimated)",
	freqNotice: "How often French words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
		"French (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + "); subtitles from France, Quebec and elsewhere together). " +
		"qinqin added the counts of every form of a word to its dictionary form, using the words, tables and form index of the fr-words " +
		"and fr-forms packs (Wiktionary, CC BY-SA 4.0); an elided word (l', qu') counts as its own entry, a word joined by hyphens " +
		"(avez-vous) for the words of its pieces, and a form that may belong to several words counts for each. A short list of names, subtitle noise and vulgar words takes no count. Words marked as " +
		"regional (Quebec, Belgium, Switzerland, Africa) keep their rank but never enter the Top decks: the French of France is taught. " +
		"The word lists that steer the count were reviewed by agents acting as native-speaker teachers of French, not yet by a person.",
	levelsNotice: "Estimated A1–B2 word levels for the French of France, not official CEFR levels (of the DELF or DALF " +
		"certificates): qinqin's own estimate, made without those lists. The A1 and A2 words, and some B1 and B2 words, were placed by hand, theme by theme (numbers, family, food and so on), from a list of words ranked by " +
		"how often they occur in film and TV subtitles ([FrequencyWords](" + freqURL + "), OpenSubtitles 2018, [CC BY-SA 4.0](" +
		packkit.BySA4URI + "), the fr-frequency pack); the other B1 and B2 words are the next most frequent words of that list. " +
		"Regional words and spellings no longer used never get a level. The pack holds %d words, %d of them placed by hand. A word " +
		"can be a level off. The placements were made and reviewed by agents acting as native-speaker teachers of French, not yet by " +
		"a person.",
}

// languages are the languages --language names.
var languages = map[string]language{"pt": portuguese, "es": spanish, "it": italian, "fr": french}

// lg is the language of this run (--language; Portuguese unless named).
var lg = portuguese

// pathFlag is a path flag whose default is the language's: its names (an alias too) and where it is stored.
type pathFlag struct {
	names []string
	p     *string
	def   func(language) string
}

// pickLanguage sets lg from a flag's value and fills every path flag left unset with the language's default.
func pickLanguage(fs *flag.FlagSet, code string, paths []pathFlag) error {
	l, ok := languages[code]
	if !ok {
		return fmt.Errorf("--language %q: want pt, es, it or fr", code)
	}
	lg = l
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	for _, pf := range paths {
		given := false
		for _, n := range pf.names {
			given = given || set[n]
		}
		if !given {
			*pf.p = pf.def(lg)
		}
	}
	return nil
}

// respellings are today's spellings of a listed form written before the 1990 agreement (Portuguese only).
func respellings(form string) []string {
	if !lg.respell {
		return nil
	}
	return lang.CurrentSpellings(lg.code, form)
}

// taughtTag names the taught variety in a report line ("pt-PT", "es-ES").
func taughtTag() string {
	return map[string]string{"pt": "pt-PT", "es": "es-ES", "it": "it-IT", "fr": "fr-FR"}[lg.code]
}
