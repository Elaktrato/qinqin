package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

// The Wiktionary packs (#717).
const (
	idWordsWikt = "ru-words-wiktionary"
	idWiktEN    = "enwiktionary-ru-en"
	idWiktDE    = "dewiktionary-ru-de"

	wiktCredit = "Wiktionary contributors (English Wiktionary, https://en.wiktionary.org, and German Wiktionary, https://de.wiktionary.org), " +
		"extracted by kaikki.org (https://kaikki.org, wiktextract)"
	wiktNotice = "qinqin converted Wiktionary's stress marks and chose the forms automatically, without a person checking each; " +
		"this may contain errors."
)

// maxWiktLines is the importer's limit of a glosses-json pack (lines past it
// are left out and counted).
const maxWiktLines = 100000

// editionCredit credits one Wiktionary (a meaning pack's).
func editionCredit(ed string) string {
	if ed == "de" {
		return "German Wiktionary contributors (https://de.wiktionary.org), extracted by kaikki.org (https://kaikki.org, wiktextract)"
	}
	return "English Wiktionary contributors (https://en.wiktionary.org), extracted by kaikki.org (https://kaikki.org, wiktextract)"
}

func wiktLink(ed string) string {
	if ed == "de" {
		return "[German Wiktionary](https://de.wiktionary.org)"
	}
	return "[English Wiktionary](https://en.wiktionary.org)"
}

// withStressCredit adds the Wiktionary credit to ru-words' manifest when its
// stress was filled in from there.
func (wk *wikt) withStressCredit(m packkit.Manifest) packkit.Manifest {
	n := wk.fill.fromEN + wk.fill.fromDE
	if n == 0 {
		return m
	}
	m.Attribution += "; stress of " + fmt.Sprint(n) + " words: " + wiktCredit
	m.Notice += fmt.Sprintf(" The stress of %d words the export leaves unmarked comes from English or German Wiktionary (via [kaikki.org](https://kaikki.org)), "+
		"shared under [CC BY-SA 4.0](%s), where Wiktionary's lemmas of that spelling give one stress.", n, bySA4URI)
	return m
}

func (wk *wikt) inputs() []string {
	var out []string
	for _, x := range wk.extracts {
		out = append(out, x.inputLine())
	}
	return out
}

func wordsWiktManifest(version string) packkit.Manifest {
	return packkit.Manifest{
		ID: idWordsWikt, Name: "Russian words (Wiktionary)", Version: version, Type: "dictionary",
		Language: "ru", License: "CC BY-SA 4.0", Format: "json", Attribution: wiktCredit,
		Notice: "Russian words that ru-words lacks, with their stress, part of speech, gender, animacy, aspect and aspect partners and their " +
			"declension and conjugation tables, from " + wiktLink("en") + " and " + wiktLink("de") + " (via [kaikki.org](https://kaikki.org)), " +
			"shared under [CC BY-SA 4.0](" + bySA4URI + "). This pack holds no meanings: the meaning packs of one language each " +
			"(enwiktionary-ru-en, dewiktionary-ru-de) add them. Names and inflected forms are left out. " + wiktNotice,
	}
}

func wiktMeaningManifest(id, gloss, version string) packkit.Manifest {
	language, from := "English", wiktLink("en")
	if gloss == "de" {
		language, from = "German", wiktLink("de")
	}
	m := packkit.Manifest{
		ID: id, Name: "Wiktionary Russian–" + language, Version: version, Type: "dictionary",
		Language: "ru", RudeLabels: true, License: "CC BY-SA 4.0", Format: "glosses-json", Attribution: editionCredit(gloss),
		Notice: "The " + language + " meanings " + from + " gives Russian words that have none in openrussian-" + gloss + ", via " +
			"[kaikki.org](https://kaikki.org), shared under [CC BY-SA 4.0](" + bySA4URI + "). They attach to the words of ru-words " +
			"and ru-words-wiktionary (install those first). Each sense is Wiktionary's gloss as written; nothing was rewritten. " +
			"Vulgar, obscene, derogatory and offensive senses come after the others; they and slang senses are labelled in front with Wiktionary's own label or the word of its tag.",
	}
	if gloss != "en" {
		m.GlossLanguage = gloss
	}
	return m
}

// write writes the three Wiktionary packs, gaps.tsv and stress-filled.tsv.
func (wk *wikt) write(c buildConfig) error {
	inputs := wk.inputs()
	m := wordsWiktManifest(c.version)
	data, err := packkit.EntriesFile(wk.newWords)
	if err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idWordsWikt), m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(bySALicence("the Russian words, stress marks, grammar and inflection tables in this directory (dictionary.json), from English and German Wiktionary via kaikki.org.")),
		"ATTRIBUTION.md":  []byte(attribution(m, append(inputs, fmt.Sprintf("%d words", wk.newSt.words))...)),
	}); err != nil {
		return err
	}
	for _, p := range pairs {
		x := wk.edition(p.gloss)
		if x == nil {
			continue
		}
		lines := wk.lines[p.gloss]
		if len(lines) == 0 {
			continue
		}
		if len(lines) > maxWiktLines {
			lines = lines[:maxWiktLines]
		}
		m := wiktMeaningManifest(p.wikt, p.gloss, c.version)
		if wk.reviewed[p.wikt] {
			m.Notice = reviewedNotice(m.Notice)
		}
		data, err := packkit.EntriesFile(lines)
		if err != nil {
			return err
		}
		st := wk.meanSt[p.gloss]
		if err := packkit.WritePack(filepath.Join(c.out, p.wikt), m, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(bySALicence("the meanings of Russian words in this directory (glosses.json), from " + x.label + " via kaikki.org.")),
			"ATTRIBUTION.md": []byte(attribution(m, x.inputLine(), fmt.Sprintf("%d words with %d senses", len(lines), st.senses))),
		}); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(c.out, "gaps.tsv"), wk.gapsFile(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "stress-filled.tsv"), []byte(strings.Join(wk.filledRows, "\n")+"\n"), 0o644)
}

// report is REPORT.md's Wiktionary section.
func (wk *wikt) report() string {
	var b strings.Builder
	b.WriteString("\n## Wiktionary\n\n")
	for _, x := range wk.extracts {
		s := x.st
		fmt.Fprintf(&b, "### %s\n\n", x.label)
		fmt.Fprintf(&b, "- %s\n", x.inputLine())
		fmt.Fprintf(&b, "- lines: %d (not JSON: %d); entries of another language: %d\n", s.lines, s.bad, s.otherLang)
		fmt.Fprintf(&b, "- left out: inflected forms %d, alternative forms and entries without a meaning %d, other parts of speech %d (%s), not Russian letters %d\n",
			s.forms, s.noMeaning, s.otherPos, strings.Join(s.otherPosNames, ", "), s.notRussian)
		var byPos []string
		for _, p := range []string{posNoun, posVerb, posAdjective, posOther} {
			byPos = append(byPos, fmt.Sprintf("%s %d", p, s.byPos[p]))
		}
		fmt.Fprintf(&b, "- lemmas: %d (%s; names %d), %d senses; glosses over 300 characters or with a control character left out: %d\n",
			len(x.lemmas), strings.Join(byPos, ", "), s.names, s.senses, s.glossesLong)
		fmt.Fprintf(&b, "- with a stressed head (a mark or ё): %d; with gender or aspect: %d; with tables: %d\n", s.stressed, s.grammar, s.tables)
		fmt.Fprintf(&b, "- senses left out: German descriptions rather than translations %d, \"diminutive of\" senses of a lemma with others %d\n", s.definitions, s.diminutives)
		fmt.Fprintf(&b, "- senses labelled vulgar, obscene, derogatory or offensive (kept, after the others): %d\n\n", s.coarse)
	}
	f := wk.fill
	b.WriteString("### ru-words: stress filled in\n\n")
	fmt.Fprintf(&b, "- stress filled in: %d from English Wiktionary, %d from German Wiktionary (ё put back: %d, letter case taken: %d)\n", f.fromEN, f.fromDE, f.yo, f.letterCase)
	var kinds []string
	for _, k := range slices.Sorted(maps.Keys(f.kinds)) {
		kinds = append(kinds, fmt.Sprintf("%s %d", k, f.kinds[k]))
	}
	fmt.Fprintf(&b, "- kinds (read in full before pinning, REVIEW.md round 4): %s\n", strings.Join(kinds, ", "))
	fmt.Fprintf(&b, "- left unmarked: the two Wiktionaries disagree %d (%s); several stresses %d; surnames %d; a name where the export's English meaning is none %d; no lemma %d\n",
		f.disagree, strings.Join(f.disagreeExamples, "; "), f.several, f.surnames, f.notAName, f.none)
	b.WriteString("- every word filled in is listed in stress-filled.tsv, with its kinds and meanings\n\n")
	n := wk.newSt
	fmt.Fprintf(&b, "### %s\n\n", idWordsWikt)
	fmt.Fprintf(&b, "- words: %d (homographs of export words: %d; only from German Wiktionary: %d)\n", n.words, n.homographs, n.fromDE)
	fmt.Fprintf(&b, "- left out: names %d, removed by the teacher review %d, every sense obsolete, archaic or dialectal %d, nouns without animacy %d, "+
		"the export's words %d, unmarked where Wiktionary gives several stresses %d, longer than 100 characters %d\n\n",
		n.names, n.removed, n.labelled, n.noAnimacy, n.inRuWords, n.unmarkedSeveral, n.tooLong)
	for _, p := range pairs {
		if wk.edition(p.gloss) == nil {
			continue
		}
		st := wk.meanSt[p.gloss]
		fmt.Fprintf(&b, "### %s\n\n", p.wikt)
		fmt.Fprintf(&b, "- ru-words words without a meaning in %s that gain one: %d; ru-words-wiktionary words: %d; senses: %d\n", p.openRussian, st.ruWords, st.newWords, st.senses)
		fmt.Fprintf(&b, "- left out: words whose spelling has several stresses in Wiktionary %d; senses past 32 %d", st.ambiguous, st.cut)
		if over := len(wk.lines[p.gloss]) - maxWiktLines; over > 0 {
			fmt.Fprintf(&b, "; lines past the importer's %d: %d", maxWiktLines, over)
		}
		b.WriteString("\n\n")
	}
	b.WriteString("### gaps.tsv\n\n")
	var gs []string
	for _, k := range slices.Sorted(maps.Keys(wk.gapCount)) {
		gs = append(gs, fmt.Sprintf("%s %d", k, wk.gapCount[k]))
	}
	if len(gs) == 0 {
		gs = []string{"none"}
	}
	fmt.Fprintf(&b, "- lines by reason (no-meaning: among the first %d of each export file): %s\n", gapRanks, strings.Join(gs, ", "))
	return b.String()
}
