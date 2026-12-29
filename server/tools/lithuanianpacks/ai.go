package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/internal/lemmaforms"
	"qinqin/tools/internal/packkit"
)

// The AI-written packs (#206; the coordinator's choice of 2026-12-23: kept apart from Wiktionary's, so they are easy
// to leave out or undo). An AI model (Claude) wrote, for qinqin:
//
//   - ai-gaps.jsonl.gz: for the most frequent subtitle forms no Wiktionary word or form explained (two rounds: 3,000
//     forms, then the 2,000 most frequent of unmatched.tsv that the first round lacked; a third, 12 lines, for
//     frequent forms Wiktionary gives only to a wrong word: tiek, tarsi and keli's case forms; a fourth, 2 lines, for words
//     the 2026-12-29 deck review missed: tiesiai, gegutė), the form's dictionary form,
//     part of speech, gender and its English and German meanings (or a note: a name, a foreign word, an error);
//   - ai-de.jsonl.gz: German meanings for the Wiktionary words with English meanings and no German ones, from their
//     English Wiktionary meanings.
//
// From them build writes:
//
//   - lt-words-ai: the dictionary forms Wiktionary lacks (word, part of speech, gender; no accents, no tables);
//   - lt-forms-ai: the forms that lead to a word (pamiršau: pamiršti), as lt-forms does, without grammemes; with them
//     the derived forms of its verbs (derive.go: prefixed and reflexive verbs conjugated from their verb's table, and
//     negated forms), with grammemes;
//   - lt-en-ai: the English meanings of lt-words-ai's words;
//   - lt-de-ai: the German meanings of lt-words-ai's words and of the lt-words words German Wiktionary gives none.
const (
	idWordsAI     = "lt-words-ai"
	idFormsAI     = "lt-forms-ai"
	idMeaningENAI = "lt-en-ai"
	idMeaningDEAI = "lt-de-ai"

	aiCredit = "written by an AI model (Claude, Anthropic) for qinqin; qinqin contributors"
	aiNotice = "An AI model (Claude, by Anthropic) wrote them for qinqin; nobody has checked them one by one, so a word, a form " +
		"or a meaning can be wrong. Report a wrong one with the entry's correction button."
)

// maxAISenses and maxAIGlosses bound one AI line's meanings.
const (
	maxAISenses  = 6
	maxAIGlosses = 4
)

// gapLine is one line of ai-gaps.jsonl.gz.
type gapLine struct {
	Form   string     `json:"form"`
	Lemma  string     `json:"lemma"`
	Pos    string     `json:"pos"`
	Gender string     `json:"gender"`
	EN     [][]string `json:"en"`
	DE     [][]string `json:"de"`
	Note   string     `json:"note"`
}

// deLine is one line of ai-de.jsonl.gz.
type deLine struct {
	Word   string     `json:"word"`
	Senses [][]string `json:"senses"`
}

// aiWord is a word the AI packs add, or an lt-words word they give German meanings.
type aiWord struct {
	word, pos, key, gender string
	en, de                 [][]string
	fromForm               bool // its meanings came from a line for another form of it
}

// posClass is the kind of a part of speech: the AI and Wiktionary give one word parts of speech of the same kind in
// turn (keli: numeral, pronoun, determiner; kitoks: adjective, pronoun), never of two kinds.
func posClass(pos string) string {
	switch pos {
	case "noun", "adjective", "numeral", "pronoun", "determiner":
		return "nominal"
	case "verb", "interjection":
		return pos
	}
	return "particle" // adverbs, conjunctions, particles, prepositions
}

// byWord is the first AI word of that spelling, nil if none.
func (ap *aiPacks) byWord(word string) *aiWord {
	for _, w := range ap.words {
		if w.word == word {
			return w
		}
	}
	return nil
}

type aiStats struct {
	gapLines, notes, badLemma, wiktLemma, newWords, forms, deWikt, deNew, deEmpty, deNoWord, deHomographs, derived int
	overrides                                                                                                      map[string]int // gloss overrides applied, by language
}

// aiSenses cleans an AI line's meanings: glosses cleaned, empty and over-long ones dropped, at most maxAIGlosses per
// sense and maxAISenses senses.
func aiSenses(in [][]string) [][]string {
	var out [][]string
	for _, s := range in {
		var gs []string
		for _, g := range s {
			if g = packkit.CleanText(g); g != "" && len([]rune(g)) <= maxGlossRunes && len(gs) < maxAIGlosses {
				gs = append(gs, g)
			}
		}
		if len(gs) > 0 && len(out) < maxAISenses {
			out = append(out, gs)
		}
	}
	return out
}

// aiPacks reads the AI's answers against the Wiktionary lexicon.
type aiPacks struct {
	words   []*aiWord          // lt-words-ai, in answer order
	byKey   map[string]*aiWord // word|pos -> word (AI words)
	deWikt  map[string]*aiWord // lt-words key -> German meanings
	deOrder []string
	forms   []formRow
	st      aiStats
	// overrideMissed are the gloss overrides for the AI packs that found no gloss; plus, what their "+" lines did.
	overrideMissed []string
	plus           []plusOutcome
}

func readAI(lx *lexicon, gapsPath, dePath string) (*aiPacks, error) {
	ap := &aiPacks{byKey: map[string]*aiWord{}, deWikt: map[string]*aiWord{}}
	seenForm := map[string]bool{}
	if err := eachJSONLine(gapsPath, func(b []byte) error {
		var g gapLine
		if err := json.Unmarshal(b, &g); err != nil {
			return err
		}
		ap.st.gapLines++
		if g.Note != "" {
			ap.st.notes++
			return nil
		}
		lemma, form, pos := plain(g.Lemma), plain(g.Form), posName(g.Pos)
		if !formWordOK(lemma) || !formWordOK(form) || g.Pos == "" {
			ap.st.badLemma++
			return nil
		}
		// A lemma Wiktionary or an earlier line already has under another part of speech of the same kind is that
		// word (keli: numeral, pronoun, determiner; milijonas: noun, numeral); a verb or an interjection is another
		// word than a noun or a conjunction (stotis "stand up" is no stotis "station"; oo no o "and").
		if lx.find(lemma, pos) == nil {
			if ls := lx.byWord[lemma]; len(ls) > 0 && posClass(ls[0].pos) == posClass(pos) {
				pos = ls[0].pos
			} else if w := ap.byWord(lemma); w != nil && posClass(w.pos) == posClass(pos) {
				pos = w.pos
			}
		}
		target := lemma + "|" + pos
		if w := ap.byKey[target]; w != nil && form == lemma && w.fromForm {
			// The line for the dictionary form itself gives the word's meanings, not a line for another form of it
			// (milijonas: not "million (abbreviation)", from mln.).
			if en, de := aiSenses(g.EN), aiSenses(g.DE); len(en) > 0 || len(de) > 0 {
				w.en, w.de, w.fromForm = en, de, false
			}
		}
		if l := lx.find(lemma, pos); l != nil {
			ap.st.wiktLemma++
			// The line names a word and part of speech; of several homographs (smagus "heavy", smagus "pleasant")
			// its German could be either's, so it goes to none.
			same := 0
			for _, h := range lx.byWord[lemma] {
				if h.pos == pos {
					same++
				}
			}
			switch {
			case same > 1:
				ap.st.deHomographs++
			case len(l.de) == 0:
				ap.addDE(l.key, l.word, l.pos, aiSenses(g.DE))
			}
		} else if ap.byKey[target] == nil {
			en, de := aiSenses(g.EN), aiSenses(g.DE)
			if len(en) == 0 && len(de) == 0 {
				ap.st.badLemma++
				return nil
			}
			w := &aiWord{word: lemma, pos: pos, key: target, en: en, de: de, fromForm: form != lemma}
			if pos == "noun" && (g.Gender == "m" || g.Gender == "f") {
				w.gender = g.Gender
			}
			ap.words = append(ap.words, w)
			ap.byKey[target] = w
			ap.st.newWords++
		}
		if form != lemma && !seenForm[form+"\t"+target] {
			seenForm[form+"\t"+target] = true
			ap.forms = append(ap.forms, formRow{form: form, lemma: lemma, pos: pos})
			ap.st.forms++
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%s: %w", gapsPath, err)
	}
	if err := eachJSONLine(dePath, func(b []byte) error {
		var d deLine
		if err := json.Unmarshal(b, &d); err != nil {
			return err
		}
		senses := aiSenses(d.Senses)
		if len(senses) == 0 {
			ap.st.deEmpty++
			return nil
		}
		// A line names a word, not an entry: it goes to the one entry of that spelling with English and no German
		// meanings; with several (irti "fall apart" and irti "row"), its senses would mix theirs, so it is left out.
		var open []*lemma
		for _, l := range lx.byWord[plain(d.Word)] {
			if len(l.de) == 0 && len(l.en) > 0 {
				open = append(open, l)
			}
		}
		switch len(open) {
		case 0:
			ap.st.deNoWord++
		case 1:
			ap.addDE(open[0].key, open[0].word, open[0].pos, senses)
		default:
			ap.st.deHomographs++
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%s: %w", dePath, err)
	}
	for _, w := range ap.words {
		if len(w.de) > 0 {
			ap.st.deNew++
		}
	}
	return ap, nil
}

// addDE gives an lt-words entry German meanings once (the first answer wins).
func (ap *aiPacks) addDE(key, word, pos string, senses [][]string) {
	if len(senses) == 0 || ap.deWikt[key] != nil {
		return
	}
	ap.deWikt[key] = &aiWord{word: word, pos: pos, key: key, de: senses}
	ap.deOrder = append(ap.deOrder, key)
	ap.st.deWikt++
}

// addDerived adds the derived forms of lt-words-ai's verbs (derive.go), with their grammemes, in place of the AI's
// untagged rows of the same form and verb.
func (ap *aiPacks) addDerived(rows []formRow) {
	derived := map[string]bool{}
	for _, r := range rows {
		if len(r.tags) > 0 && !slices.Equal(r.tags, []string{"neg"}) {
			derived[r.form+"\t"+r.lemma] = true
		}
	}
	ap.forms = slices.DeleteFunc(ap.forms, func(r formRow) bool { return derived[r.form+"\t"+r.lemma] })
	seen := map[string]bool{}
	for _, r := range ap.forms {
		seen[r.line()] = true
	}
	for _, r := range rows {
		if formWordOK(r.form) && formWordOK(r.lemma) && !seen[r.line()] {
			seen[r.line()] = true
			ap.forms = append(ap.forms, r)
			ap.st.derived++
		}
	}
}

func eachJSONLine(path string, fn func([]byte) error) error {
	r, err := packkit.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	_, err = packkit.EachLine(r, func(b []byte, n int) error {
		if err := fn(b); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		return nil
	})
	return err
}

func aiWordsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idWordsAI, Name: "Lithuanian words (AI-written)", Version: version, Type: "dictionary", Language: "lt",
		License: "CC BY-SA 4.0", Format: "json", Attribution: aiCredit,
		Notice: "Frequent Lithuanian words that Wiktionary lacks (na, ei, pamiršti), with their part of speech and a noun's gender, " +
			"found among the most frequent words of film and TV subtitles (FrequencyWords, CC BY-SA 4.0). " + aiNotice + " This pack holds " +
			"no meanings and no accent marks: lt-en-ai and lt-de-ai add the meanings. Shared under [CC BY-SA 4.0](" + packkit.BySA4URI + ").",
	}
}

func aiFormsManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idFormsAI, Name: "Lithuanian word forms (AI-written)", Version: version, Type: lemmaforms.Type, Language: "lt",
		License: "CC BY-SA 4.0", Format: lemmaforms.Format, Attribution: aiCredit,
		Notice: "Frequent Lithuanian word forms that Wiktionary's tables do not hold, each with its dictionary form (pamiršau: " +
			"pamiršti; tikiuosi: tikėtis), without grammemes; and the forms of lt-words-ai's prefixed and reflexive verbs that " +
			"qinqin derived, with their grammemes, from the tables of their verbs on English Wiktionary (nuėjo: nueiti, from eiti), " +
			"and their negated forms (nepamiršk). " + aiNotice + " Shared under [CC BY-SA 4.0](" + packkit.BySA4URI + ").",
	}
}

func aiMeaningManifest(id, gloss, version string) packkit.Manifest {
	language, words := "English", "the words of lt-words-ai"
	if gloss == "de" {
		language, words = "German", "the words of lt-words-ai, and of lt-words where German Wiktionary gives none (written from English Wiktionary's meanings)"
	}
	m := packkit.Manifest{
		ID: id, Name: "AI Lithuanian–" + language + " meanings", Version: version, Type: "dictionary", Language: "lt",
		License: "CC BY-SA 4.0", Format: "glosses-json", Attribution: aiCredit + "; from English Wiktionary's meanings (" + enCredit + ")",
		Notice: "The " + language + " meanings of " + words + ". " + aiNotice + " Install lt-words and lt-words-ai first. Because some were " +
			"written from Wiktionary's meanings, they are shared under the same licence, [CC BY-SA 4.0](" + packkit.BySA4URI + ").",
	}
	if gloss != "en" {
		m.GlossLanguage = gloss
	}
	return m
}

// write writes the four AI packs into dir; it returns the report's section.
func (ap *aiPacks) write(dir, version string, inputs []string, ovs []packkit.GlossOverride, wiktKeys map[string]string) (string, error) {
	lines := make([]dictLine, 0, len(ap.words))
	var en, de []glossLine
	for _, w := range ap.words {
		g, _ := json.Marshal(grammar{POS: grammarPos(w.pos), Gender: w.gender})
		lines = append(lines, dictLine{Written: w.word, Key: w.key, Kind: "word", POS: []string{w.pos}, Attrs: map[string]string{"grammar": string(g)}})
		if len(w.en) > 0 {
			en = append(en, glossLine{Word: w.word, Key: w.key, Senses: w.en})
		}
	}
	for _, k := range ap.deOrder {
		w := ap.deWikt[k]
		de = append(de, glossLine{Word: w.word, Key: w.key, Senses: w.de})
	}
	for _, w := range ap.words {
		if len(w.de) > 0 {
			de = append(de, glossLine{Word: w.word, Key: w.key, Senses: w.de})
		}
	}
	keys := maps.Clone(wiktKeys)
	for _, w := range ap.words {
		keys[w.key] = w.word
	}
	ap.st.overrides = map[string]int{}
	var miss []string
	ap.plus = append(plusOutcomes(en, "en", ovs, keys), plusOutcomes(de, "de", ovs, keys)...)
	en, ap.st.overrides["en"], miss = packkit.ApplyGlossOverrides(en, "en", ovs, keys)
	ap.overrideMissed = append(ap.overrideMissed, miss...)
	de, ap.st.overrides["de"], miss = packkit.ApplyGlossOverrides(de, "de", ovs, keys)
	ap.overrideMissed = append(ap.overrideMissed, miss...)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return "", err
	}
	m := aiWordsManifest(version)
	if err := packkit.WritePack(filepath.Join(dir, idWordsAI), m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(packkit.BySALicence("the Lithuanian words in this directory (dictionary.json), written by an AI model for qinqin.")),
		"ATTRIBUTION.md":  []byte(attribution(m, append(inputs, fmt.Sprintf("%d words", len(lines)))...)),
	}); err != nil {
		return "", err
	}
	for _, p := range []struct {
		id, gloss string
		lines     []glossLine
	}{{idMeaningENAI, "en", en}, {idMeaningDEAI, "de", de}} {
		data, err := packkit.EntriesFile(p.lines)
		if err != nil {
			return "", err
		}
		mm := aiMeaningManifest(p.id, p.gloss, version)
		if err := packkit.WritePack(filepath.Join(dir, p.id), mm, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(packkit.BySALicence("the meanings of Lithuanian words in this directory (glosses.json), written by an AI model for qinqin.")),
			"ATTRIBUTION.md": []byte(attribution(mm, append(inputs, fmt.Sprintf("%d words", len(p.lines)))...)),
		}); err != nil {
			return "", err
		}
	}
	var b bytes.Buffer
	for _, r := range ap.forms {
		b.WriteString(r.line() + "\n")
	}
	scanned, err := lemmaforms.Scan("lt", bytes.NewReader(b.Bytes()), func(lemmaforms.Row) error { return nil })
	if err != nil {
		return "", fmt.Errorf("%s: the written forms.tsv is refused: %w", idFormsAI, err)
	}
	var gz bytes.Buffer
	zw, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := zw.Write(b.Bytes()); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	fm := aiFormsManifest(version)
	if err := packkit.WritePack(filepath.Join(dir, idFormsAI), fm, map[string][]byte{
		lemmaforms.FileGz: gz.Bytes(),
		"LICENSE":         []byte(packkit.BySALicence("the Lithuanian word forms in this directory (forms.tsv.gz), written by an AI model for qinqin.")),
		"ATTRIBUTION.md":  []byte(attribution(fm, append(inputs, fmt.Sprintf("%d forms", scanned.Rows))...)),
	}); err != nil {
		return "", err
	}
	st := ap.st
	var r strings.Builder
	fmt.Fprintf(&r, "\n## AI packs\n\n- ai-gaps lines: %d; names, foreign words and errors: %d; no usable word: %d\n", st.gapLines, st.notes, st.badLemma)
	fmt.Fprintf(&r, "- forms whose word is in lt-words: %d; new words (%s): %d; forms (%s): %d, of them derived (derive.go) %d\n", st.wiktLemma, idWordsAI, st.newWords, idFormsAI, scanned.Rows, st.derived)
	fmt.Fprintf(&r, "- %s: %d words; %s: %d lt-words words and %d new words (ai-de lines left empty by the AI %d, whose word has German meanings or is gone %d, "+
		"left out for naming several homographs %d)\n", idMeaningENAI, len(en), idMeaningDEAI, st.deWikt, st.deNew, st.deEmpty, st.deNoWord, st.deHomographs)
	return r.String(), nil
}
