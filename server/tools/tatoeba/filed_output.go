package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// filedManifest is a filed pack's manifest, in a fixed field order.
type filedManifest struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Type          string `json:"type"`
	Language      string `json:"language"`
	GlossLanguage string `json:"glossLanguage,omitempty"`
	Format        string `json:"format"`
	License       string `json:"license"`
	Attribution   string `json:"attribution"`
	Notice        string `json:"notice"`
}

// keyedGroup is one word group of a filed pack: the entry's written and
// stressed form and its key, which the importer files by (#720).
type keyedGroup struct {
	Word      string        `json:"word"`
	Reading   string        `json:"reading"`
	Key       string        `json:"key"`
	Sentences []outSentence `json:"sentences"`
}

// writePacks writes each pack into OutDir/<pack id>, replacing what is there.
func (r *filedRun) writePacks() error {
	for _, p := range r.packs {
		files, err := r.packFiles(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p.rules.PackID, err)
		}
		dir := filepath.Join(r.cfg.OutDir, p.rules.PackID)
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, name := range sortedKeys(files) {
			if err := os.WriteFile(filepath.Join(dir, name), files[name], 0o644); err != nil {
				return err
			}
		}
		fmt.Fprintf(r.cfg.Log, "%s: %d sentences under %d words -> %s\n", p.rules.PackID, len(p.bundled), len(p.groups), dir)
	}
	return nil
}

func (r *filedRun) packFiles(p *filedPack) (map[string][]byte, error) {
	files := map[string][]byte{}
	m := filedManifest{
		ID: p.rules.PackID, Name: p.rules.Name, Version: r.cfg.Version, Type: "sentences", Language: r.cfg.lang.code,
		GlossLanguage: p.rules.GlossLanguage, Format: "json", License: r.cfg.lang.licence, Attribution: r.cfg.lang.attribution,
		Notice: r.cfg.lang.notice(p.rules, r.cfg.ExportDate, r.cfg.Rules.MaxPerWord),
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	files["manifest.json"] = append([]byte(nil), buf.Bytes()...)

	// sentences.json: one word group a line, so a filter change is a
	// readable diff.
	buf.Reset()
	buf.WriteString("{\"entries\":[\n")
	line := json.NewEncoder(&buf)
	line.SetEscapeHTML(false)
	for i, g := range p.groups {
		og := keyedGroup{Word: g.word.written, Reading: g.word.stressed, Key: g.word.key}
		for _, c := range g.sentences {
			og.Sentences = append(og.Sentences, outSentence{ID: c.s.ID, Hanzi: c.s.Text, Translation: c.tr.Text, By: c.s.Owner, TID: c.tr.ID, TBy: c.tr.Owner})
		}
		if err := line.Encode(og); err != nil {
			return nil, err
		}
		if i < len(p.groups)-1 {
			buf.Truncate(buf.Len() - 1)
			buf.WriteString(",\n")
		}
	}
	buf.WriteString("]}\n")
	files["sentences.json"] = append([]byte(nil), buf.Bytes()...)

	var credits strings.Builder
	credits.WriteString("sentence\turl\tlicence\towner\ttranslation\ttranslation_url\ttranslation_licence\ttranslation_owner\n")
	for _, c := range p.bundled {
		fmt.Fprintf(&credits, "%d\t%s%d\t%s\t%s\t%d\t%s%d\t%s\t%s\n",
			c.s.ID, sentenceURL, c.s.ID, c.s.Licence, c.s.Owner, c.tr.ID, sentenceURL, c.tr.ID, c.tr.Licence, c.tr.Owner)
	}
	files["credits.tsv"] = []byte(credits.String())
	if err := checkCredits(p.bundled); err != nil {
		return nil, err
	}

	att, err := r.attribution(p)
	if err != nil {
		return nil, err
	}
	files["ATTRIBUTION.md"] = att
	files["LICENSE"] = []byte(r.cfg.lang.licenceText(languageName[p.rules.gloss()]))
	return files, nil
}

func (r *filedRun) attribution(p *filedPack) ([]byte, error) {
	skipSum := "none (no skip list)"
	if b, err := os.ReadFile(r.cfg.Skip); err == nil {
		skipSum = sha256Hex(b)
	}
	d := map[string]any{
		"Name": p.rules.Name, "Translation": languageName[p.rules.gloss()], "ATranslation": withArticle(languageName[p.rules.gloss()]), "Words": strings.Join(r.words.packs, " and "),
		"Forms": strings.Join(r.forms.packs, " and "), "ExportDate": r.cfg.ExportDate, "Statement": r.cfg.licenceStatement,
		"RulesSum": r.cfg.Rules.sum, "MaxRunes": r.cfg.lang.section(r.cfg.Rules).MaxRunes, "MaxPerWord": r.cfg.Rules.MaxPerWord,
		"SkipSum": skipSum, "SkipLines": len(r.skips), "Sentences": len(p.bundled), "Groups": len(p.groups),
	}
	var buf bytes.Buffer
	if err := r.cfg.lang.attributionTemplate.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeReports writes report-<lang>.txt (the counts) and review-<lang>.tsv (the
// teacher review's sample: every sentence shown for the most frequent
// words, with each pack's translation) into ReportDir.
func (r *filedRun) writeReports() error {
	if err := os.MkdirAll(r.cfg.ReportDir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	rr := r.cfg.lang.section(r.cfg.Rules)
	fmt.Fprintf(&b, "Tatoeba %s sentences (%s), downloaded %s, version %s\n", r.cfg.lang.name, r.cfg.lang.issue, r.cfg.ExportDate, r.cfg.Version)
	fmt.Fprintf(&b, "rules SHA-256 %s, max %d per word, %d to %d characters\n", r.cfg.Rules.sum, r.cfg.Rules.MaxPerWord, rr.MinRunes, rr.MaxRunes)
	fmt.Fprintf(&b, "words: %s; form index: %s (%d rows read)\n", strings.Join(r.words.packs, ", "), strings.Join(r.forms.packs, ", "), r.forms.rows)
	fmt.Fprintf(&b, "licence statement as read: %s\n", r.cfg.licenceStatement)
	for _, p := range r.packs {
		fmt.Fprintf(&b, "\n%s (translations: %s)\n", p.rules.PackID, p.rules.Translation)
		fmt.Fprintf(&b, "  sentences read (%s): %d, past the text filters: %d\n", rr.Tatoeba, p.read, p.filtered)
		b.WriteString("  dropped:\n")
		for _, step := range p.drops.order {
			fmt.Fprintf(&b, "    %s: %d\n", step, p.drops.n[step])
		}
		rows := 0
		for _, g := range p.groups {
			rows += len(g.sentences)
		}
		fmt.Fprintf(&b, "  bundled: %d sentences under %d words (%d sentence rows after import)\n", len(p.bundled), len(p.groups), rows)
	}
	total := 0
	for _, n := range r.links {
		total += n
	}
	b.WriteString("\nfiling (each word of the sentences past the text filters):\n")
	type kind struct {
		how  linkKind
		what string
	}
	kinds := []kind{
		{linkFiled, "filed under one word"}, {linkName, "names (not filed)"}, {linkAmbiguous, "forms of several words (not filed)"},
		{linkHomograph, "lemmas with several entries of their part of speech (not filed)"},
		{linkNoWord, "lemmas without a " + r.cfg.lang.code + "-words entry (not filed)"}, {linkSkipWord, "skipWords (not filed)"},
	}
	if len(rr.HeldWords) > 0 {
		kinds = append(kinds, kind{linkHeld, "heldWords (filed for the review only)"})
	}
	for _, l := range append(kinds, kind{linkUnknown, "not in the form index"}) {
		fmt.Fprintf(&b, "  %s: %d (%s)\n", l.what, r.links[l.how], percent(r.links[l.how], total))
	}
	for _, t := range []struct {
		title string
		m     map[string]int
	}{
		{"most frequent ambiguous words", r.ambiguous}, {"most frequent homograph lemmas", r.homograph},
		{"most frequent lemmas without a " + r.cfg.lang.code + "-words entry", r.noWord}, {"most frequent words the index does not know", r.unknown},
	} {
		fmt.Fprintf(&b, "\n%s:\n", t.title)
		for i, k := range sortedReview(t.m) {
			if i == 25 {
				break
			}
			fmt.Fprintf(&b, "  %s (%d)\n", k, t.m[k])
		}
	}
	if len(rr.HeldWords) > 0 {
		b.WriteString("\nheld for the teacher review (heldWords; review-" + r.cfg.lang.code + ".tsv lists their sentences under rank 0):\n")
		held := r.heldCounts()
		for _, w := range rr.HeldWords {
			if n := held[w]; n > 0 {
				fmt.Fprintf(&b, "  %s: %d\n", w, n)
			} else {
				fmt.Fprintf(&b, "  %s: 0 (no sentence to review: hand-pick its examples)\n", w)
			}
		}
	}
	if r.cfg.lang.variety != nil {
		r.varietyReport(&b)
	}
	fmt.Fprintf(&b, "\nskip list: %d lines, %d matched a sentence\n", len(r.skips), len(r.skipUsed))
	for _, s := range r.skips {
		if !r.skipUsed[s.line] {
			fmt.Fprintf(&b, "  line %d matched nothing (sentence %d gone, filtered out or no longer filed under %s)\n", s.line, s.id, s.key)
		}
	}
	if err := os.WriteFile(filepath.Join(r.cfg.ReportDir, "report-"+r.cfg.lang.code+".txt"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	if r.cfg.lang.variety != nil {
		if err := os.WriteFile(filepath.Join(r.cfg.ReportDir, "variety-"+r.cfg.lang.code+".tsv"), r.varietyList(), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(r.cfg.ReportDir, "check-"+r.cfg.lang.code+".tsv"), r.checkSample(), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(r.cfg.ReportDir, "review-"+r.cfg.lang.code+".tsv"), r.reviewSample(), 0o644)
}

// varietyDropped are the sentences the variety filter drops: those past
// the text filters and the coverage rule with a marker, by id.
func (r *filedRun) varietyDropped() []int64 {
	rr := r.cfg.lang.section(r.cfg.Rules)
	var out []int64
	for _, id := range sortedIDs(r.sentences) {
		if s := r.sentences[id]; s.variety.mark != "" && len(s.tokens) > 0 && s.coverage >= rr.MinCoverage {
			out = append(out, id)
		}
	}
	return out
}

// varietyReport writes the variety filter's counts, a few sentences of
// each marker and the tags that may name a variety into the report.
func (r *filedRun) varietyReport(b *strings.Builder) {
	rr := r.cfg.lang.section(r.cfg.Rules)
	byMark := map[string][]int64{}
	kept := 0
	for _, id := range r.varietyDropped() {
		m := r.sentences[id].variety.mark
		byMark[m] = append(byMark[m], id)
	}
	for _, id := range sortedIDs(r.sentences) {
		if s := r.sentences[id]; s.variety.keptByTag && len(s.tokens) > 0 && s.coverage >= rr.MinCoverage {
			kept++
		}
	}
	b.WriteString("\nvariety filter (sentences past the text filters and the coverage rule; variety-" + r.cfg.lang.code + ".tsv lists every one dropped):\n")
	fmt.Fprintf(b, "  kept, tagged %s: %d\n", r.cfg.lang.variety.keptTagged, kept)
	for _, m := range r.cfg.lang.variety.marks {
		fmt.Fprintf(b, "  %s: %d\n", m, len(byMark[m]))
	}
	for _, m := range r.cfg.lang.variety.marks {
		if len(byMark[m]) == 0 {
			continue
		}
		fmt.Fprintf(b, "\nfirst sentences dropped for %s:\n", m)
		for i, id := range byMark[m] {
			if i == 10 {
				break
			}
			fmt.Fprintf(b, "  %d %s [%s]\n", id, r.text[id], r.sentences[id].variety.detail)
		}
	}
	r.rankReport(b)
	r.topicTagReport(b)
	b.WriteString("\ntags that may name a variety (sentences; check keepTags and brazilTags against them):\n")
	for i, t := range sortedReview(r.tagCounts) {
		if i == 25 {
			break
		}
		fmt.Fprintf(b, "  %s (%d)\n", t, r.tagCounts[t])
	}
}

// varietyList is variety-<lang>.tsv: every sentence the variety filter
// drops, with the marker and what showed it.
func (r *filedRun) varietyList() []byte {
	var b strings.Builder
	b.WriteString("id\tmarker\tdetail\ttext\n")
	for _, id := range r.varietyDropped() {
		v := r.sentences[id].variety
		fmt.Fprintf(&b, "%d\t%s\t%s\t%s\n", id, v.mark, strings.ReplaceAll(v.detail, "\t", " "), r.text[id])
	}
	return []byte(b.String())
}

// reviewSample lists, for the reviewWords most frequent words, every
// sentence either pack shows under the word, with each pack's translation
// (empty where that pack does not show it): the input of
// scripts/ru-sentence-review.mjs and scripts/pt-sentence-review.mjs.
func (r *filedRun) reviewSample() []byte {
	var b strings.Builder
	b.WriteString("rank\tkey\tword\tid\ttext")
	for _, p := range r.packs {
		b.WriteString("\t" + p.rules.gloss())
	}
	b.WriteString("\n")
	shown := make([]map[string][]*candidate, len(r.packs))
	held := make([]map[string][]*candidate, len(r.packs))
	for i, p := range r.packs {
		shown[i], held[i] = map[string][]*candidate{}, map[string][]*candidate{}
		for _, g := range p.groups {
			shown[i][g.word.key] = g.sentences
		}
		for _, g := range p.held {
			held[i][g.word.key] = g.sentences
		}
	}
	write := func(rank int, key string, shown []map[string][]*candidate) bool {
		var ids []int64
		texts := map[int64]string{}
		trs := map[int64][]string{}
		for i := range r.packs {
			for _, c := range shown[i][key] {
				if _, ok := trs[c.s.ID]; !ok {
					ids = append(ids, c.s.ID)
					trs[c.s.ID] = make([]string, len(r.packs))
					texts[c.s.ID] = c.s.Text
				}
				trs[c.s.ID][i] = c.tr.Text
			}
		}
		for _, id := range ids {
			fmt.Fprintf(&b, "%d\t%s\t%s\t%d\t%s\t%s\n", rank, key, r.byKey[key].written, id, texts[id], strings.Join(trs[id], "\t"))
		}
		return len(ids) > 0
	}
	rank := 0
	for _, key := range r.rankedKeys() {
		if rank == r.cfg.lang.section(r.cfg.Rules).ReviewWords {
			break
		}
		if write(rank+1, key, shown) {
			rank++
		}
	}
	// The heldWords, whatever their frequency: rank 0.
	var heldKeys []string
	for i := range r.packs {
		heldKeys = append(heldKeys, sortedKeys(held[i])...)
	}
	slices.Sort(heldKeys)
	for _, key := range slices.Compact(heldKeys) {
		write(0, key, held)
	}
	return []byte(b.String())
}

// rankedKeys are the entries filed under, the most frequent first.
func (r *filedRun) rankedKeys() []string {
	keys := sortedKeys(r.frequency)
	slices.SortStableFunc(keys, func(a, b string) int { return r.frequency[b] - r.frequency[a] })
	return keys
}

// heldCounts are the heldWords (as written) and the sentences either pack
// would show under them.
func (r *filedRun) heldCounts() map[string]int {
	ids := map[string]map[int64]bool{}
	for _, p := range r.packs {
		for _, g := range p.held {
			w := g.word.written
			if ids[w] == nil {
				ids[w] = map[int64]bool{}
			}
			for _, c := range g.sentences {
				ids[w][c.s.ID] = true
			}
		}
	}
	out := map[string]int{}
	for k, v := range ids {
		out[k] = len(v)
	}
	return out
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// topicTags are the bare country tags (normTag) that owners might also use
// for a topic: never in keepTags. The report lists their sentences, for the
// teachers to decide. The teachers read the 40 of the 2026-12-22 export:
// owners use a bare brazil or brasil for the variety, so those are on
// brazilTags (rules round 4); portugal tags European Portuguese, but stays
// out of keepTags while its two sentences pass the filter anyway.
var topicTags = map[string]bool{"portugal": true}

// topicTagReport lists every sentence of the language with a bare country
// tag: its id, the tag, what the variety filter found (or "past the
// filter", or "not past the text filters") and the text.
func (r *filedRun) topicTagReport(b *strings.Builder) {
	if len(r.topicTags) == 0 {
		return
	}
	b.WriteString("\nsentences with a bare country tag (portugal; not used as a variety tag):\n")
	for _, id := range sortedIDs(r.topicTags) {
		what := "not past the text filters"
		if s := r.sentences[id]; s != nil {
			what = "past the filter"
			if s.variety.mark != "" {
				what = s.variety.mark + ": " + s.variety.detail
			}
		}
		fmt.Fprintf(b, "  %d [%s] %s (%s)\n", id, r.topicTags[id], r.text[id], what)
	}
}

// rankReport counts, for each rankLower phrase, the sentences past the
// filter it matched (shown after the others of a word), with the first
// few.
func (r *filedRun) rankReport(b *strings.Builder) {
	rr := r.cfg.lang.section(r.cfg.Rules)
	if len(rr.Variety.RankLower) == 0 {
		return
	}
	hits := make([][]int64, len(rr.Variety.RankLower))
	for _, id := range sortedIDs(r.sentences) {
		s := r.sentences[id]
		if s.variety.mark != "" || len(s.tokens) == 0 || s.coverage < rr.MinCoverage {
			continue
		}
		for _, k := range s.variety.lower {
			hits[k] = append(hits[k], id)
		}
	}
	b.WriteString("\nranked lower (rankLower: kept, shown after the other sentences of a word; sentences past the filter):\n")
	for k, ph := range rr.Variety.RankLower {
		fmt.Fprintf(b, "  %s: %d", ph.Why, len(hits[k]))
		for i, id := range hits[k] {
			if i == 3 {
				break
			}
			fmt.Fprintf(b, "; %d %s", id, r.text[id])
		}
		b.WriteString("\n")
	}
}
