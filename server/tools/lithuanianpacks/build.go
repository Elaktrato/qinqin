package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

type buildConfig struct {
	enwikt, dewikt, enURL, deURL, version, out string
	aiGaps, aiDE                               string // the AI's answers (ai.go); "" leaves the AI packs out
	glossOverrides                             string // gloss-overrides.tsv (glossoverrides.go); "" reads none
}

// readFile reads one extract into lx and returns where it came from.
func readFile(path, url string, fn func(kEntry), st *readStats) (source, error) {
	size, sum, err := packkit.FileSHA256(path)
	if err != nil {
		return source{}, err
	}
	r, err := packkit.Open(path)
	if err != nil {
		return source{}, err
	}
	defer func() { _ = r.Close() }()
	if err := readExtract(r, fn, st); err != nil {
		return source{}, fmt.Errorf("%s: %w", path, err)
	}
	return source{url: url, sha256: sum, size: size}, nil
}

// build reads both extracts and writes lt-words, the two meaning packs, lt-forms and REPORT.md.
func build(c buildConfig) error {
	if c.enwikt == "" || c.dewikt == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("build needs --enwikt, --dewikt, --version and --out\n%s", usage)
	}
	lx := newLexicon()
	var enSt, deSt readStats
	enSrc, err := readFile(c.enwikt, c.enURL, lx.addEnglish, &enSt)
	if err != nil {
		return err
	}
	deSrc, err := readFile(c.dewikt, c.deURL, lx.addGerman, &deSt)
	if err != nil {
		return err
	}
	lx.finish()
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	govs, err := packkit.ReadGlossOverrides(c.glossOverrides)
	if err != nil {
		return err
	}
	// The AI packs are read before the meaning packs and lt-forms are written: a gloss override goes to the pack that
	// holds the word's meanings, and their verbs' derived forms go to lt-forms-ai.
	var ap *aiPacks
	if c.aiGaps != "" && c.aiDE != "" {
		if ap, err = readAI(lx, c.aiGaps, c.aiDE); err != nil {
			return err
		}
	}
	wiktOvs, aiOvs := splitGlossOverrides(lx, ap, govs)
	keys := map[string]string{}
	for _, l := range lx.lemmas {
		keys[l.key] = l.word
	}
	applied := map[string]int{}
	var missed []string
	var plus []plusOutcome
	inputs := []string{enSrc.line("English Wiktionary's extract"), deSrc.line("German Wiktionary's extract")}

	lines := dictionary(lx)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	m := wordsManifest(c.version)
	if err := packkit.WritePack(filepath.Join(c.out, idWords), m, map[string][]byte{
		"dictionary.json": data,
		"LICENSE": []byte(packkit.BySALicence("the Lithuanian words, accent marks, grammar and inflection tables in this directory " +
			"(dictionary.json), from English and German Wiktionary via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(m, append(inputs, fmt.Sprintf("%d words", len(lines)))...)),
	}); err != nil {
		return err
	}
	var report strings.Builder
	report.WriteString("# Lithuanian packs: build report\n\n")
	for _, in := range inputs {
		report.WriteString("- " + in + "\n")
	}
	report.WriteString(readReport("English Wiktionary", enSt))
	report.WriteString(readReport("German Wiktionary", deSt))
	report.WriteString(wordsReport(lx))
	for _, p := range []struct{ id, gloss, from string }{
		{idMeaningEN, "en", "English Wiktionary"}, {idMeaningDE, "de", "German Wiktionary"},
	} {
		gl, _ := meanings(lx, p.gloss)
		plus = append(plus, plusOutcomes(gl, p.gloss, wiktOvs, keys)...)
		gl, n, miss := packkit.ApplyGlossOverrides(gl, p.gloss, wiktOvs, keys)
		applied[p.gloss] += n
		missed = append(missed, miss...)
		senses := 0
		for _, l := range gl {
			senses += len(l.Senses)
		}
		data, err := packkit.EntriesFile(gl)
		if err != nil {
			return err
		}
		mm := meaningManifest(p.id, p.gloss, c.version)
		in := inputs[0]
		if p.gloss == "de" {
			in = inputs[1]
		}
		if err := packkit.WritePack(filepath.Join(c.out, p.id), mm, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(packkit.BySALicence("the meanings of Lithuanian words in this directory (glosses.json), from " + p.from + " via kaikki.org.")),
			"ATTRIBUTION.md": []byte(attribution(mm, in, fmt.Sprintf("%d words with %d senses", len(gl), senses))),
		}); err != nil {
			return err
		}
		fmt.Fprintf(&report, "\n## %s\n\n- words with meanings: %d (%d senses)\n", p.id, len(gl), senses)
	}
	fr, err := writeForms(filepath.Join(c.out, idForms), c.version, lx, ap, inputs)
	if err != nil {
		return err
	}
	report.WriteString(fr)
	if ap != nil {
		aiInputs := append(slices.Clone(inputs), "the AI's answers: server/tools/lithuanianpacks/ai-gaps.jsonl.gz and ai-de.jsonl.gz")
		ar, err := ap.write(c.out, c.version, aiInputs, aiOvs, keys)
		if err != nil {
			return err
		}
		report.WriteString(ar)
		applied["en"] += ap.st.overrides["en"]
		applied["de"] += ap.st.overrides["de"]
		missed = append(missed, ap.overrideMissed...)
		plus = append(plus, ap.plus...)
	}
	report.WriteString(packkit.GlossOverridesReport("#206", applied, missed))
	report.WriteString(plusReport(plus))
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(report.String()), 0o644)
}

func readReport(what string, st readStats) string {
	s := fmt.Sprintf("\n## %s\n\n- lines: %d (unreadable %d); other languages %d; names %d; letters, affixes, symbols and long phrases %d; read %d\n",
		what, st.lines, st.bad, st.otherLang, st.names, st.skippedPos, st.entries)
	if len(st.badLines) > 0 {
		s += "- first unreadable lines: " + strings.Join(st.badLines, "; ") + "\n"
	}
	return s
}

func wordsReport(lx *lexicon) string {
	st := lx.st
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s\n\n", idWords)
	fmt.Fprintf(&b, "- entries: %d (English Wiktionary %d, only German Wiktionary %d); German pages joined to an English entry %d\n",
		len(lx.lemmas), len(lx.lemmas)-st.deNew, st.deNew, st.deJoined)
	fmt.Fprintf(&b, "- form pages: English %d, German %d; other-spelling senses %d; pages without a meaning: English %d, German %d; not a word %d\n",
		st.formPages, st.deFormPages, st.altPages, st.noGloss, st.deNoGloss, st.notWord)
	fmt.Fprintf(&b, "- accented headword (reading stress): %d; none in the source: %d; a mark that does not fit the headword: %d\n",
		st.stressed, st.unstressed, st.mismatch)
	fmt.Fprintf(&b, "- gender: %d; declensions: %d; conjugations: %d; verbs with participles and gerunds: %d; comparisons: %d\n",
		st.genders, st.declensions, st.conjugations, st.participles, st.comparisons)
	fmt.Fprintf(&b, "- coarse senses (labelled, after the others): %d; senses naming a word of its own (a diminutive, a feminine, a verbal noun): %d\n", st.coarse, st.derivedWords)
	return b.String()
}
