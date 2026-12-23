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
	enwikt, dewikt, enURL, deURL, version, out, overrides string
	// The fill-in from translation tables (#742, fill.go): German Wiktionary's German entries and English
	// Wiktionary's English entries; each is optional.
	dewiktDE, enwiktEN, deDEURL, enENURL, fillChecks string
	glossOverrides                                   string // gloss-overrides.tsv (#799)
	ipaOverrides                                     string // ipa-overrides.tsv (#750)
	grammarOverrides                                 string // grammar-overrides.tsv (#860)
	// FrequencyWords' list pt-frequency is built from and its pin: the form index leaves out rare verbs' forms that
	// are another word's (rarelemmas.go); optional.
	frequencyList, frequencyPin string
	sample                      int
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// readFile reads one extract into the lexicon with add.
func readFile(path string, add func(kEntry), st *readStats) (source, error) {
	size, sum, err := packkit.FileSHA256(path)
	if err != nil {
		return source{}, err
	}
	r, err := packkit.Open(path)
	if err != nil {
		return source{}, err
	}
	defer r.Close()
	if err := readExtract(r, add, st); err != nil {
		return source{}, fmt.Errorf("%s: %w", path, err)
	}
	return source{size: size, sha256: sum}, nil
}

func build(c buildConfig, out io.Writer) error {
	ovs, err := readOverrides(c.overrides)
	if err != nil {
		return err
	}
	ipaOvs, err := readIPAOverrides(c.ipaOverrides)
	if err != nil {
		return err
	}
	grammarOvs, err := readGrammarOverrides(c.grammarOverrides)
	if err != nil {
		return err
	}
	lx := newLexicon()
	var enSt, deSt readStats
	enSrc, err := readFile(c.enwikt, lx.addEnglish, &enSt)
	if err != nil {
		return err
	}
	lx.addOwnDeterminers()
	if lx.st.lemmas == 0 {
		return fmt.Errorf("%s: no Portuguese entry with a meaning: is this kaikki.org's extract of English Wiktionary's Portuguese entries?", c.enwikt)
	}
	lx.resolveSpellings()
	lx.readIPA()
	deSrc, err := readFile(c.dewikt, lx.addGerman, &deSt)
	if err != nil {
		return err
	}
	if deSt.entries == 0 {
		return fmt.Errorf("%s: no Portuguese entry: is this kaikki.org's extract of German Wiktionary's Portuguese entries?", c.dewikt)
	}
	lx.applyOverrides(ovs)
	ipaMissed := lx.applyIPAOverrides(ipaOvs)
	lx.finish()
	lx.dropFormSpellings()
	lx.assignKeys()
	grammarMissed := lx.applyGrammarOverrides(grammarOvs)
	enSrc.url, deSrc.url = c.enURL, c.deURL
	fills := map[string]*wiktfill.Filler{}
	var checks []wiktfill.Check
	if c.dewiktDE != "" || c.enwiktEN != "" {
		if checks, err = ptFill.ReadChecks(c.fillChecks); err != nil {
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
		fsrc, f, err := wiktfill.Fill(fillSet, guesses, ptFill, x.path, x.lang, checks)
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
	applied := map[string]int{}
	keys := map[string]string{}
	for _, l := range lines {
		keys[l.Key] = l.Written
	}
	enLines, enApplied, enMissed := packkit.ApplyGlossOverrides(enLines, "en", govs, keys)
	deLines, deApplied, deMissed := packkit.ApplyGlossOverrides(deLines, "de", govs, keys)
	applied["en"], applied["de"] = enApplied, deApplied
	report := buildReport(c, lx, enSrc, deSrc, enSt, deSt, en, de) + fillText + packkit.GlossOverridesReport("#799", applied, append(enMissed, deMissed...)) +
		ipaOverridesReport(ipaOvs, ipaMissed) + grammarOverridesReport(grammarOvs, grammarMissed)
	fmt.Fprint(out, report)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	inputs := []string{enSrc.line("English Wiktionary extract"), deSrc.line("German Wiktionary extract")}
	wm := wordsManifest(c.version, lx.st.overrides > 0)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	counts := fmt.Sprintf("%d entries (%s); variety corrections from the teacher review: %d (server/tools/portuguesepacks/variety-overrides.tsv)",
		len(lines), varietyCounts(lx), lx.st.overrides)
	if err := packkit.WritePack(filepath.Join(c.out, idWords), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE": []byte(packkit.BySALicence("the Portuguese words, IPA, grammar, inflection tables and variety labels in this directory " +
			"(dictionary.json), from English Wiktionary (" + enWiktURL + ") and German Wiktionary (" + deWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(wm, append(inputs, counts)...)),
	}); err != nil {
		return err
	}
	prune := formsPrune{noTables: lx.obsoleteFormKeys()}
	if c.frequencyList != "" {
		if prune.counts, err = readFrequencyList(c.frequencyList, c.frequencyPin); err != nil {
			return err
		}
	}
	formsReport, err := writeForms(filepath.Join(c.out, idForms), c.version, lines, lx.formPages, inputs, prune)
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
		m := meaningManifest(p.id, p.gloss, p.language, c.version, f != nil)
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
			"LICENSE":        []byte(packkit.BySALicence("the " + p.language + " meanings of Portuguese words in this directory (glosses.json), from " + p.wikt + " via kaikki.org.")),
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

// reviewSample is the teacher review's sample of a build (the plan's P2 acceptance: the most established words, every
// word with a variety or a spelling link, every homograph), at most n lines: word, key, part of speech, variety,
// spelling, IPA, the first English and German meanings. Without a frequency list (P5a) "established" is the number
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
	fmt.Fprintf(&b, "# Portuguese packs %s\n\n", c.version)
	b.WriteString("## Read\n\n")
	fmt.Fprintf(&b, "- %s\n- %s\n", enSrc.line("English Wiktionary"), deSrc.line("German Wiktionary"))
	for _, r := range []struct {
		name string
		st   readStats
	}{{"English", enSt}, {"German", deSt}} {
		fmt.Fprintf(&b, "- %s extract: %d lines (%d unreadable), %d of other languages, %d letters, affixes or symbols, %d Portuguese entries read\n",
			r.name, r.st.lines, r.st.bad, r.st.otherLang, r.st.skippedPos, r.st.entries)
		b.WriteString(packkit.BadLinesLine("the "+r.name+" extract", r.st.badLines))
	}
	fmt.Fprintf(&b, "- form pages (the form index's; no entry unless a word of its own, below): %d; English pages with meanings: %d\n", st.formPages, st.lemmas)
	fmt.Fprintf(&b, "- other-spelling pages: %d (%s)\n", st.altPages, mapLine(st.alt))
	fmt.Fprintf(&b, "- European spellings made the headword of a word English Wiktionary files under its Brazilian spelling: %d\n", st.inverted)
	fmt.Fprintf(&b, "- European forms given the meanings of the Brazilian form they name (another word: planear, planejar): %d\n", st.formsCopied)
	fmt.Fprintf(&b, "- European alternative forms of another word kept with their own line (terrar, friolento): %d\n", st.ptFormsOwn)
	fmt.Fprintf(&b, "- other-spelling pages read from a gloss that only points at the spelling (no alt_of link): %d\n", st.pointers)
	fmt.Fprintf(&b, "- alternative forms read as words of their own (abbreviations, clippings, contractions, dialect and eye-dialect forms, …): %d\n", st.variantPages)
	fmt.Fprintf(&b, "- other spellings linked to a headword in the extract: %d; to one it lacks, or European spellings with no Brazilian page (kept as entries): %d\n", st.altResolved, st.altUnresolved)
	fmt.Fprintf(&b, "- form pages that are words of their own (a comparative; a determiner form of a word with no determiner page): %d: %s\n",
		len(st.ownForms), strings.Join(st.ownForms, ", "))
	fmt.Fprintf(&b, "- obsolete spellings and forms left out as forms of another word (pt-forms links them): %d: %s\n", len(st.formSpellings), strings.Join(st.formSpellings, ", "))
	fmt.Fprintf(&b, "- variety overrides applied: %d; naming a word not in the extracts: %d (%s); whose headword is ambiguous (two of its part of speech): %d\n",
		st.overrides, st.overrideMissing, strings.Join(st.overrideExamples, ", "), st.overrideAmbiguous)
	fmt.Fprintf(&b, "- sense labels read: %s\n", mapLine(st.senseLabels))
	fmt.Fprintf(&b, "- German pages: joined to an entry %d (by IPA among homographs %d, via another spelling to its headword %d), new entries %d, without a meaning %d\n",
		st.deMatched, st.deByIPA, st.deRedirected, st.deNew, st.deDropped)

	b.WriteString("\n## pt-words\n\n")
	fmt.Fprintf(&b, "- entries: %d (%s); keys over 100 characters left out: %d\n", len(lx.lemmas), varietyCounts(lx), st.keysTooLong)
	fmt.Fprintf(&b, "- IPA of Portugal: %d entries; only a Brazilian pronunciation (none written): %d; none: %d; regional pronunciations left out: %d\n",
		st.ipa.portugal, st.ipa.brazilOnly, st.ipa.none, st.ipa.regional)
	t := st.tables
	fmt.Fprintf(&b, "- grammar: %d; conjugations: %d; comparisons: %d\n", t.grammars, t.conjugations, t.comparisons)
	fmt.Fprintf(&b, "- tenses with fewer than six persons (kept, the cells empty): %d; Brazilian forms left out beside a European one: %d; verb forms with a space left out: %d\n",
		t.partialTenses, t.brazilFormsDropped, t.spacedFormsDropped)
	fmt.Fprintf(&b, "- form tags read (the most common): %s\n", topTags(t.formTags, 30))
	for _, m := range []struct {
		id string
		st meaningStats
	}{{idMeaningEN, en}, {idMeaningDE, de}} {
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
