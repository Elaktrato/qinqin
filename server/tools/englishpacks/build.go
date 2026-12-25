package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/tools/internal/packkit"
)

type buildConfig struct {
	enwikt, dewikt, enURL, deURL, freq, version, out string
	glossOverrides, freqPin, aiGlosses               string
	freqCommit                                       string // the list's commit, from freqPin
	freqTop                                          int
	sample                                           int
}

// readFile reads one extract with add.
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

// readFreq reads the first top word forms of a FrequencyWords list ("word count" per line), lower case, each with
// its rank (1 is the most frequent).
func readFreq(path string, top int) (map[string]int, error) {
	out := map[string]int{}
	if path == "" {
		return out, nil
	}
	r, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	sc := bufio.NewScanner(r)
	for sc.Scan() && len(out) < top {
		w, _, _ := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		if w = strings.ToLower(w); w != "" && out[w] == 0 {
			out[w] = len(out) + 1
		}
	}
	return out, sc.Err()
}

// keeper is the rule that decides which English Wiktionary entries become en-words entries (English plan §3): a word
// a learner meets (among the list's most frequent forms), a listed word (German Wiktionary explains it, or a
// frequent spelling spells it), or a word whose translation table has a German or Croatian line. That keeps the
// everyday vocabulary and the words with meanings in the learners' languages, and leaves out most of English
// Wiktionary's 600,000 rare, technical and dialect words.
func keeper(freq map[string]int, listed map[string]bool) func(string, kEntry) bool {
	return func(word string, e kEntry) bool {
		if e.Pos == "name" {
			// A name (January, England, Earth) is a word a learner needs when it is frequent, has a German or
			// Croatian line and is no person's name (Paul: "A male given name").
			return freq[strings.ToLower(word)] > 0 && hasWanted(e) && !personalName(e)
		}
		// The frequency list is lower case, so it speaks for a capitalised page (Onion, a Bermudian) only through
		// the page's translations or German Wiktionary.
		// An all-capitals word (TV, OK) is the list's lower-case form.
		if listed[word] || freq[word] > 0 || len(word) > 1 && strings.ToUpper(word) == word && freq[strings.ToLower(word)] > 0 {
			return true
		}
		return hasWanted(e)
	}
}

// givenName reports whether a name page's first meaning is a given name (Harry: "A male given name"), not a surname.
func givenName(e kEntry) bool {
	if len(e.Senses) == 0 {
		return false
	}
	s := e.Senses[0]
	return slices.Contains(s.Tags, "given-name") || strings.Contains(strings.ToLower(glossOf(s)), "given name")
}

// hasWanted reports whether a page's translation tables have a German or Croatian line.
func hasWanted(e kEntry) bool {
	for _, t := range e.Translations {
		if wantedCode(t.Code) {
			return true
		}
	}
	for _, s := range e.Senses {
		for _, t := range s.Translations {
			if wantedCode(t.Code) {
				return true
			}
		}
	}
	return false
}

// personalName reports whether a name page's first sense is a given name or a surname.
func personalName(e kEntry) bool {
	if len(e.Senses) == 0 {
		return true
	}
	s := e.Senses[0]
	g := strings.ToLower(glossOf(s))
	return hasAny(s.Tags, []string{"given-name", "surname"}) || strings.Contains(g, "given name") || strings.Contains(g, "surname")
}

func build(c buildConfig, out io.Writer) error {
	freq, err := readFreq(c.freq, c.freqTop)
	if err != nil {
		return err
	}
	// German Wiktionary is read first: its words are kept, and its meanings join the entries (for words with no German
	// table line) after the English read.
	var germanPages []kEntry
	german := map[string]bool{}
	var deSt readStats
	deSrc, err := readFile(c.dewikt, func(e kEntry) {
		if formOnly(e) || slices.Contains(e.Tags, "form-of") {
			return
		}
		germanPages = append(germanPages, e)
		german[e.Word] = true
	}, &deSt)
	if err != nil {
		return err
	}
	if deSt.entries == 0 {
		return fmt.Errorf("%s: no English entry: is this kaikki.org's extract of German Wiktionary's English entries?", c.dewikt)
	}
	// A frequent spelling (or one German Wiktionary explains) keeps the headword it spells: rigor (frequent in the US-heavy subtitles) keeps rigour, colour
	// keeps color, whose page has the meanings. That takes a first read of the English extract.
	listed := maps.Clone(german)
	var preSt readStats
	if _, err := readFile(c.enwikt, func(e kEntry) {
		if sp, _, ok := spellingTarget(e); ok && (freq[e.Word] > 0 || german[e.Word]) {
			listed[sp.target] = true
		} else if t, ok := plainAlt(e); ok && (freq[e.Word] > 0 || freq[strings.ToLower(e.Word)] > 0 && strings.ToUpper(e.Word) == e.Word) {
			listed[t] = true // okay keeps OK
		}
	}, &preSt); err != nil {
		return err
	}
	lx := newLexicon()
	keep := keeper(freq, listed)
	var enSt readStats
	enSrc, err := readFile(c.enwikt, func(e kEntry) { lx.add(e, keep) }, &enSt)
	if err != nil {
		return err
	}
	if len(lx.lemmas) == 0 {
		return fmt.Errorf("%s: no English entry with a meaning: is this kaikki.org's extract of English Wiktionary's English entries?", c.enwikt)
	}
	lx.finish()
	for _, e := range germanPages {
		lx.readGerman(e)
	}
	enSrc.url, deSrc.url = c.enURL, c.deURL

	var en, de, hr meaningStats
	enLines := englishMeanings(lx, &en)
	deLines := translatedMeanings(lx, "de", &de)
	hrLines := translatedMeanings(lx, "hr", &hr)
	govs, err := packkit.ReadGlossOverrides(c.glossOverrides)
	if err != nil {
		return err
	}
	lines := dictionary(lx)
	keys := map[string]string{}
	for _, l := range lines {
		keys[l.Key] = l.Written
	}
	applied := map[string]int{}
	var missed []string
	for _, p := range []struct {
		lang  string
		lines *[]glossLine
	}{{"en", &enLines}, {"de", &deLines}, {"hr", &hrLines}} {
		var n int
		var m []string
		*p.lines, n, m = packkit.ApplyGlossOverrides(*p.lines, p.lang, govs, keys)
		applied[p.lang] = n
		missed = append(missed, m...)
	}

	report := buildReport(c, lx, enSrc, deSrc, enSt, deSt, len(freq), en, de, hr) + packkit.GlossOverridesReport("English plan", applied, missed)
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	inputs := []string{enSrc.line("English Wiktionary extract"), deSrc.line("German Wiktionary extract")}
	wm := wordsManifest(c.version)
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	if err := packkit.WritePack(filepath.Join(c.out, idWords), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE": []byte(packkit.BySALicence("the English words, IPA and variety labels in this directory (dictionary.json), from " +
			"English Wiktionary (" + enWiktURL + ") via kaikki.org.")),
		"ATTRIBUTION.md": []byte(attribution(wm, inputs[0], fmt.Sprintf("%d entries", len(lines)))),
	}); err != nil {
		return err
	}
	formsReport, err := writeForms(filepath.Join(c.out, idForms), c.version, lx, inputs[:1])
	if err != nil {
		return err
	}
	report += formsReport
	if c.freq != "" {
		freqReport, ranked, err := writeFrequency(c, lx, []string{freqInput(c), inputs[0]})
		if err != nil {
			return err
		}
		report += freqReport
		aiReport, err := writeAI(c, lx, ranked, hrLines, enLines, deLines, inputs[:1])
		if err != nil {
			return err
		}
		report += aiReport
	}
	for _, p := range []struct {
		id, gloss string
		lines     []glossLine
		st        meaningStats
		inputs    []string
		applies   string
	}{
		{idMeaningEN, "en", enLines, en, inputs[:1], "the English definitions of English words in this directory (glosses.json), from English Wiktionary (" + enWiktURL + ") via kaikki.org."},
		{idMeaningDE, "de", deLines, de, inputs, "the German meanings of English words in this directory (glosses.json), from German Wiktionary (" + deWiktURL + ") and the translation tables of English Wiktionary (" + enWiktURL + ") via kaikki.org."},
		{idMeaningHR, "hr", hrLines, hr, inputs[:1], "the Croatian meanings of English words in this directory (glosses.json), from the translation tables of English Wiktionary (" + enWiktURL + ") via kaikki.org."},
	} {
		m := meaningManifest(p.id, p.gloss, c.version)
		data, err := packkit.EntriesFile(p.lines)
		if err != nil {
			return err
		}
		extra := append(slices.Clone(p.inputs), fmt.Sprintf("%d words with %d senses, and %d US spellings with the line naming their British headword", p.st.words, p.st.senses, p.st.spellings))
		if err := packkit.WritePack(filepath.Join(c.out, p.id), m, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(packkit.BySALicence(p.applies)),
			"ATTRIBUTION.md": []byte(attribution(m, extra...)),
		}); err != nil {
			return err
		}
	}
	fmt.Fprint(out, report)
	if err := os.WriteFile(filepath.Join(c.out, "review-sample.tsv"), []byte(reviewSample(lx, deLines, hrLines, freq, c.sample)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(report), 0o644)
}

// reviewSample is the teacher review's sample: the entries whose word is among the list's most frequent forms, then
// American words and spellings, at most n lines: word, key, part of speech, variety, spelling, IPA, US IPA, the first
// two English, German and Croatian meanings.
func reviewSample(lx *lexicon, de, hr []glossLine, freq map[string]int, n int) string {
	first := func(ls []glossLine) map[string]string {
		m := map[string]string{}
		for _, l := range ls {
			var gs []string
			for i, s := range l.Senses {
				if i == 2 {
					break
				}
				gs = append(gs, strings.Join(s, "; "))
			}
			m[l.Key] = strings.Join(gs, " | ")
		}
		return m
	}
	deM, hrM := first(de), first(hr)
	// Three quarters of the sample are frequent words spread over the whole list (every step-th by rank), the rest
	// are labelled words (US spellings, North American words), which the spelling rules decide.
	var frequent, labelled []*lemma
	for _, l := range lx.lemmas {
		if freq[strings.ToLower(l.word)] > 0 {
			frequent = append(frequent, l)
		} else if l.variety != "" {
			labelled = append(labelled, l)
		}
	}
	slices.SortStableFunc(frequent, func(a, b *lemma) int { return freq[strings.ToLower(a.word)] - freq[strings.ToLower(b.word)] })
	var picked []*lemma
	if want := n * 3 / 4; want > 0 && len(frequent) > 0 {
		step := max(1, len(frequent)/want)
		for i := 0; i < len(frequent) && len(picked) < want; i += step {
			picked = append(picked, frequent[i])
		}
	}
	for _, l := range labelled {
		if len(picked) < n {
			picked = append(picked, l)
		}
	}
	var b strings.Builder
	b.WriteString("word\tkey\tpos\tvariety\tspelling\tipa\tipaUS\ten\tde\thr\n")
	for _, l := range picked {
		var en []string
		for i, s := range l.senses {
			if i == 2 {
				break
			}
			en = append(en, s.gloss)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", l.word, l.key, l.pos, l.variety, l.spelling, l.ipa, l.ipaUS,
			tsvField(strings.Join(en, " | ")), tsvField(deM[l.key]), tsvField(hrM[l.key]))
	}
	return b.String()
}

func tsvField(s string) string { return strings.NewReplacer("\t", " ", "\n", " ").Replace(s) }

// buildReport is REPORT.md: what was read, written and left out.
func buildReport(c buildConfig, lx *lexicon, enSrc, deSrc source, enSt, deSt readStats, freqWords int, en, de, hr meaningStats) string {
	var b strings.Builder
	st := lx.st
	fmt.Fprintf(&b, "# English packs %s\n\n## Read\n\n", c.version)
	fmt.Fprintf(&b, "- %s\n- %s\n", enSrc.line("English Wiktionary"), deSrc.line("German Wiktionary"))
	fmt.Fprintf(&b, "- frequency list: the %d most frequent forms of %s keep their words\n", freqWords, filepath.Base(c.freq))
	for _, r := range []struct {
		name string
		st   readStats
	}{{"English", enSt}, {"German", deSt}} {
		fmt.Fprintf(&b, "- %s extract: %d lines (%d unreadable), %d of other languages, %d letters, affixes or symbols, %d English entries read\n",
			r.name, r.st.lines, r.st.bad, r.st.otherLang, r.st.skippedPos, r.st.entries)
		b.WriteString(packkit.BadLinesLine("the "+r.name+" extract", r.st.badLines))
	}
	fmt.Fprintf(&b, "- form pages: %d; spelling pages: %d; pages merged into an entry of the same word and part of speech: %d\n", st.formPages, st.altPages, st.merged)
	fmt.Fprintf(&b, "- frequent pages that only point to a headword, made entries with its meanings (okay: OK): %d\n", st.plainAlts)
	fmt.Fprintf(&b, "- British spellings made the headword (colour for color): %d; their US headword missing: %d (%s)\n",
		st.britishSpellings, len(st.britishMissed), firstN(st.britishMissed, 20))
	fmt.Fprintf(&b, "- spelling pages of a word with an entry of its own: British left as it is %d, US joined to it (tire) %d\n", st.spellingKept, st.spellingJoined)
	fmt.Fprintf(&b, "- US spellings linked to their British headword (favorite): %d; the headword missing: %d (%s)\n",
		st.usSpellings, len(st.usMissed), firstN(st.usMissed, 20))
	fmt.Fprintf(&b, "- German pages joined to an entry: %d; with no entry of that word and part of speech: %d\n", st.deMatched, st.deUnmatched)
	b.WriteString("\n## en-words\n\n")
	fmt.Fprintf(&b, "- entries: %d; words used only in North America: %d; entries with only old or rare meanings, left out: %d; keys over 100 characters left out: %d\n",
		st.lemmas, st.usOnly, st.dropped, st.keysTooLong)
	fmt.Fprintf(&b, "- inflections whose own meanings are all labelled (girls: slang), left out for the form index: %d\n", st.marginalForms)
	fmt.Fprintf(&b, "- IPA: British %d; only an American one %d; none %d; taken from another part of speech of the word %d\n", st.ipaRP, st.ipaUSOnly, st.ipaNone, st.ipaShared)
	for _, m := range []struct {
		id string
		st meaningStats
	}{{idMeaningEN, en}, {idMeaningDE, de}, {idMeaningHR, hr}} {
		fmt.Fprintf(&b, "\n## %s\n\n", m.id)
		fmt.Fprintf(&b, "- words with meanings: %d (%d senses); US spellings with their line: %d; entries without a meaning: %d\n",
			m.st.words, m.st.senses, m.st.spellings, m.st.none)
		if m.id == idMeaningDE {
			fmt.Fprintf(&b, "- from German Wiktionary: %d words; from English Wiktionary's translation tables: %d words\n", m.st.fromDewikt, m.st.fromTables)
		}
		fmt.Fprintf(&b, "- senses over 300 characters cut at a sentence or clause: %d; senses left out: over 300 characters %d, past 32 %d\n", m.st.cutLong, m.st.long, m.st.cut)
		if len(m.st.dropped) > 0 {
			var parts []string
			for _, k := range slices.Sorted(mapsKeys(m.st.dropped)) {
				parts = append(parts, fmt.Sprintf("%s %d", k, m.st.dropped[k]))
			}
			fmt.Fprintf(&b, "- translation lines left out: %s\n", strings.Join(parts, ", "))
		}
	}
	return b.String()
}

func mapsKeys(m map[string]int) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func firstN(ss []string, n int) string {
	if len(ss) == 0 {
		return "none"
	}
	if len(ss) > n {
		return strings.Join(ss[:n], ", ") + ", …"
	}
	return strings.Join(ss, ", ")
}
