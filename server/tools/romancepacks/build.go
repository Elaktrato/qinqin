package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"qinqin/tools/internal/packkit"
	"qinqin/tools/internal/wiktfill"
)

type buildConfig struct {
	lang                                       *language
	enwikt, dewikt, enURL, deURL, version, out string
	// The fill-in from translation tables (fill.go): German Wiktionary's German entries and English Wiktionary's
	// English entries; each is optional.
	dewiktDE, enwiktEN, deDEURL, enENURL, fillChecks string
	glossOverrides                                   string // gloss-overrides-<code>.tsv (the teacher review's meaning fixes)
	sample                                           int
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// readFile reads one extract into the lexicon with add.
func readFile(lg *language, path string, add func(kEntry), st *readStats) (source, error) {
	size, sum, err := packkit.FileSHA256(path)
	if err != nil {
		return source{}, err
	}
	r, err := packkit.Open(path)
	if err != nil {
		return source{}, err
	}
	defer r.Close()
	if err := lg.readExtract(r, add, st); err != nil {
		return source{}, fmt.Errorf("%s: %w", path, err)
	}
	return source{size: size, sha256: sum}, nil
}

func build(c buildConfig, out io.Writer) error {
	lg := c.lang
	idWords, idMeaningEN, idMeaningDE := lg.idWords(), lg.idMeaningEN(), lg.idMeaningDE()
	lx := newLexicon(lg)
	var enSt, deSt readStats
	enSrc, err := readFile(lg, c.enwikt, lx.addEnglish, &enSt)
	if err != nil {
		return err
	}
	if lx.st.lemmas == 0 {
		return fmt.Errorf("%s: no %s entry with a meaning: is this kaikki.org's extract of English Wiktionary's %s entries?", c.enwikt, lg.Name, lg.Name)
	}
	lx.resolveSpellings()
	lx.readIPA()
	deSrc, err := readFile(lg, c.dewikt, lx.addGerman, &deSt)
	if err != nil {
		return err
	}
	if deSt.entries == 0 {
		return fmt.Errorf("%s: no %s entry: is this kaikki.org's extract of German Wiktionary's %s entries?", c.dewikt, lg.Name, lg.Name)
	}
	lx.finish()
	lx.assignKeys()
	enSrc.url, deSrc.url = c.enURL, c.deURL
	fills := map[string]*wiktfill.Filler{}
	fillLang := lg.fillLang()
	var checks []wiktfill.Check
	if c.dewiktDE != "" || c.enwiktEN != "" {
		if checks, err = fillLang.ReadChecks(c.fillChecks); err != nil {
			return err
		}
	}
	fillSet, fillBackTo, guesses := fillEntries(lx)
	fillInputs := map[string]string{}
	var fillText string
	for _, x := range []struct{ path, lang, url, id, what string }{
		{c.enwiktEN, "en", c.enENURL, idMeaningEN, "English Wiktionary's English entries' translation tables"},
		{c.dewiktDE, "de", c.deDEURL, idMeaningDE, "German Wiktionary's German entries' translation tables"},
	} {
		if x.path == "" {
			continue
		}
		fsrc, f, err := wiktfill.Fill(fillSet, guesses, fillLang, x.path, x.lang, checks)
		if err != nil {
			return err
		}
		src := source{url: x.url, size: fsrc.Size, sha256: fsrc.SHA256}
		fills[x.lang] = f
		fillInputs[x.lang] = src.line(map[string]string{"en": "English Wiktionary extract of English entries (their translation tables)",
			"de": "German Wiktionary extract of German entries (their translation tables)"}[x.lang])
		fillText += f.Report(x.id, x.what)
	}
	fillBack(fillBackTo)

	lines := dictionary(lx)
	var en, de meaningStats
	enLines := meanings(lx, "en", &en)
	deLines := meanings(lx, "de", &de)
	govs, err := packkit.ReadGlossOverrides(c.glossOverrides)
	if err != nil {
		return err
	}
	keys := map[string]string{}
	for _, l := range lines {
		keys[l.Key] = l.Written
	}
	enLines, enApplied, enMissed := packkit.ApplyGlossOverrides(enLines, "en", govs, keys)
	deLines, deApplied, deMissed := packkit.ApplyGlossOverrides(deLines, "de", govs, keys)
	report := buildReport(c, lx, enSrc, deSrc, enSt, deSt, en, de) + fillText +
		packkit.GlossOverridesReport(lg.Name+" teacher review", map[string]int{"en": enApplied, "de": deApplied}, append(enMissed, deMissed...))
	fmt.Fprint(out, report)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	inputs := []string{enSrc.line("English Wiktionary extract"), deSrc.line("German Wiktionary extract")}
	wm := lg.wordsManifest(c.version)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	counts := fmt.Sprintf("%d entries (%s)", len(lines), varietyCounts(lx))
	if err := packkit.WritePack(filepath.Join(c.out, idWords), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE": []byte(packkit.BySALicence("the " + lg.Name + " words, IPA, grammar, inflection tables and variety labels in this directory " +
			"(dictionary.json), from English Wiktionary (" + enWiktURL + ") and German Wiktionary (" + deWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(wm, append(inputs, counts)...)),
	}); err != nil {
		return err
	}
	formsReport, err := writeForms(filepath.Join(c.out, lg.idForms()), c.version, lx, inputs)
	if err != nil {
		return err
	}
	report += formsReport
	fmt.Fprint(out, formsReport)
	for _, p := range []struct {
		id, gloss, language, wikt string
		lines                     []glossLine
		st                        meaningStats
		input                     string
	}{
		{idMeaningEN, "en", "English", enWiktURL, enLines, en, inputs[0]},
		{idMeaningDE, "de", "German", deWiktURL, deLines, de, inputs[1]},
	} {
		f := fills[p.gloss]
		m := lg.meaningManifest(p.id, p.gloss, p.language, c.version, f != nil)
		extra := []string{p.input}
		if f != nil {
			extra = append(extra, fillInputs[p.gloss])
		}
		extra = append(extra, fmt.Sprintf("%d words with %d senses, and %d other spellings with the line naming their headword", p.st.words, p.st.senses, p.st.spellings))
		if f != nil {
			fw, fs := f.Counts()
			extra = append(extra, fmt.Sprintf("of these words, %d with %d senses from the %s word's translations (%s Wiktionary's translation tables of %s words, "+
				"read the other way round), for words with no meaning of their own", fw, fs, p.language, p.language, p.language))
		}
		data, err := packkit.EntriesFile(p.lines)
		if err != nil {
			return err
		}
		if err := packkit.WritePack(filepath.Join(c.out, p.id), m, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(packkit.BySALicence("the " + p.language + " meanings of " + lg.Name + " words in this directory (glosses.json), from " + p.wikt + " via kaikki.org.")),
			"ATTRIBUTION.md": []byte(attribution(m, extra...)),
		}); err != nil {
			return err
		}
	}
	if len(fills) > 0 {
		if err := os.WriteFile(filepath.Join(c.out, "filled.tsv"), []byte(wiktfill.FilledTSV(fills, map[string]string{"en": idMeaningEN, "de": idMeaningDE})), 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(c.out, "review-sample.tsv"), []byte(reviewSample(lx, c.sample)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(report), 0o644)
}

// reviewSample is the teacher review's sample of a build (the most established words, every word with a variety or a
// spelling link, every homograph), at most n lines: word, key, part of speech, variety,
// spelling, IPA, the first English and German meanings. Without a frequency list "established" is the number
// of meanings in both languages.
func reviewSample(lx *lexicon, n int) string {
	homograph := map[string]int{}
	for _, l := range lx.lemmas {
		homograph[l.word]++
	}
	rank := func(l *lemma) int {
		switch {
		case l.variety != "" || l.spelling != "":
			return 0
		case homograph[l.word] > 1:
			return 1
		}
		return 2
	}
	ls := slices.Clone(lx.lemmas)
	slices.SortStableFunc(ls, func(a, b *lemma) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(len(b.en)+len(b.de), len(a.en)+len(a.de)))
	})
	if len(ls) > n {
		ls = ls[:n]
	}
	first := func(ss []sense) string {
		var gs []string
		for i, s := range ss {
			if i == 2 {
				break
			}
			gs = append(gs, s.gloss)
		}
		return strings.Join(gs, " | ")
	}
	var b strings.Builder
	b.WriteString("word\tkey\tpos\tvariety\tspelling\tipa\ten\tde\n")
	for _, l := range ls {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", l.word, l.key, l.pos, l.variety, l.spelling, strings.Join(l.ipa, " "),
			tsvField(first(l.en)), tsvField(first(l.de)))
	}
	return b.String()
}

func tsvField(s string) string { return strings.NewReplacer("\t", " ", "\n", " ").Replace(s) }

// buildReport is REPORT.md: what was read, written and left out.
func buildReport(c buildConfig, lx *lexicon, enSrc, deSrc source, enSt, deSt readStats, en, de meaningStats) string {
	var b strings.Builder
	st := lx.st
	lg := lx.lang
	fmt.Fprintf(&b, "# %s packs %s\n\n", lg.Name, c.version)
	b.WriteString("## Read\n\n")
	fmt.Fprintf(&b, "- %s\n- %s\n", enSrc.line("English Wiktionary"), deSrc.line("German Wiktionary"))
	for _, r := range []struct {
		name string
		st   readStats
	}{{"English", enSt}, {"German", deSt}} {
		fmt.Fprintf(&b, "- %s extract: %d lines (%d unreadable), %d of other languages, %d letters, affixes or symbols, %d %s entries read\n",
			r.name, r.st.lines, r.st.bad, r.st.otherLang, r.st.skippedPos, r.st.entries, lg.Name)
		b.WriteString(packkit.BadLinesLine("the "+r.name+" extract", r.st.badLines))
	}
	fmt.Fprintf(&b, "- form pages (the form index's): %d, of which entries too (pronoun forms, female nouns, comparatives): %d; English pages with meanings: %d\n", st.formPages, st.formWords, st.lemmas)
	fmt.Fprintf(&b, "- other-spelling pages: %d (%s)\n", st.altPages, mapLine(st.alt))
	fmt.Fprintf(&b, "- other spellings linked to a headword: %d; to one the extract lacks (kept as entries with their line): %d; misspellings left out: %d\n",
		st.altResolved, st.altOwn, st.misspellings)
	fmt.Fprintf(&b, "- sense labels read: %s\n", mapLine(st.senseLabels))
	fmt.Fprintf(&b, "- German pages: joined to an entry %d (by gender among homographs %d, by IPA %d), new entries %d, without a meaning %d\n",
		st.deMatched, st.deByGender, st.deByIPA, st.deNew, st.deDropped)

	b.WriteString("\n## " + lg.idWords() + "\n\n")
	fmt.Fprintf(&b, "- entries: %d (%s); keys over 100 characters left out: %d\n", len(lx.lemmas), varietyCounts(lx), st.keysTooLong)
	fmt.Fprintf(&b, "- IPA of %s: %d entries; only a regional pronunciation (none written): %d; none: %d; "+
		"pronominal verbs given their base verb's: %d\n", lg.TaughtName, st.ipa.taught, st.ipa.otherOnly, st.ipa.none, st.ipa.reflexive)
	t := st.tables
	fmt.Fprintf(&b, "- grammar: %d; conjugations: %d (with their auxiliary: %d)\n", t.grammars, t.conjugations, t.auxiliaries)
	fmt.Fprintf(&b, "- tenses with fewer than six persons (kept, the cells empty): %d; regional forms left out of the tables: %d; "+
		"verb forms with a space left out: %d; "+
		"later tables read only for the form index: %d; one-word forms with pronouns indexed: %d\n",
		t.partialTenses, t.otherDropped, t.spacedFormsDropped, t.laterTables, t.combinedForms)
	fmt.Fprintf(&b, "- form tags read (the most common): %s\n", topTags(t.formTags, 30))
	for _, m := range []struct {
		id string
		st meaningStats
	}{{lg.idMeaningEN(), en}, {lg.idMeaningDE(), de}} {
		fmt.Fprintf(&b, "\n## %s\n\n", m.id)
		fmt.Fprintf(&b, "- words with meanings: %d (%d senses); other spellings with their line: %d; entries without a meaning: %d\n",
			m.st.words, m.st.senses, m.st.spellings, m.st.none)
		fmt.Fprintf(&b, "- senses left out: over 300 characters %d, past 32 %d\n", m.st.long, m.st.cut)
	}
	return b.String()
}

func mapLine(m map[string]int) string {
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// topTags is the n most common tag sets, most common first.
func topTags(m map[string]int, n int) string {
	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b string) int { return cmp.Or(cmp.Compare(m[b], m[a]), cmp.Compare(a, b)) })
	if len(keys) > n {
		keys = keys[:n]
	}
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "; ")
}
