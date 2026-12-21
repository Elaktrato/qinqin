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
	"text/template"
)

// The Russian packs' licence and credits. The sentences keep Tatoeba's
// CC BY 2.0 FR (some CC0 1.0); the filing under words derives from ru-forms
// (CC BY-SA 4.0), as the zh and ja packs' readings derive from their
// dictionaries (docs/sources.md, "Russian").
const ruLicence = "CC BY 2.0 FR (some sentences CC0 1.0); filing under words from ru-forms, CC BY-SA 4.0"

var ruLanguageName = map[string]string{"en": "English", "de": "German"}

func ruAttribution() string {
	return "Tatoeba (https://tatoeba.org) and its contributors; each sentence shows its owner and links to its Tatoeba page (full list: the pack's credits.tsv)" +
		"; filed under words with the ru-forms index (OpenRussian.org and OpenCorpora, CC BY-SA 4.0)"
}

func ruNotice(p RussianPack, date string, perWord int) string {
	tr := ruLanguageName[p.gloss()]
	return "Russian example sentences with " + tr + " translations from [Tatoeba](https://tatoeba.org), downloaded on " + date +
		", written by Tatoeba's contributors and shared under [CC BY 2.0 FR](" + byURI + "); " +
		"some are [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Each sentence shows its owner (as listed by Tatoeba) and links to its page on Tatoeba, where it is shown in the app; " +
		"all of them are also listed in the pack's credits.tsv.\n\n" +
		"qinqin chose these sentences with a program: it kept sentences with a " + tr + " translation, dropped flagged, " +
		"negatively reviewed, duplicate and unsuitable ones and those with words its form index does not know, and filed each " +
		"under the dictionary words its words are forms of, through the ru-forms index (OpenRussian and OpenCorpora, " +
		"[CC BY-SA 4.0](" + bySAURI + ")), at most " + fmt.Sprint(perWord) + " a word, shortest first; a word that could be a form of " +
		"several words is not filed. Sentences that a review by agents acting as native-speaker teachers of Russian found " +
		"unnatural, wrong or unsuitable are left out; no person has reviewed them yet. The selection and the filing were " +
		"made automatically and may contain errors."
}

// ruManifest is a Russian pack's manifest, in a fixed field order.
type ruManifest struct {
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

// ruOutGroup is one word group of a Russian pack: the entry's written and
// stressed form and its key, which the importer files by (#720).
type ruOutGroup struct {
	Word      string        `json:"word"`
	Reading   string        `json:"reading"`
	Key       string        `json:"key"`
	Sentences []outSentence `json:"sentences"`
}

// writePacks writes each pack into OutDir/<pack id>, replacing what is there.
func (r *ruRun) writePacks() error {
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

func (r *ruRun) packFiles(p *ruPack) (map[string][]byte, error) {
	files := map[string][]byte{}
	m := ruManifest{
		ID: p.rules.PackID, Name: p.rules.Name, Version: r.cfg.Version, Type: "sentences", Language: "ru",
		GlossLanguage: p.rules.GlossLanguage, Format: "json", License: ruLicence, Attribution: ruAttribution(),
		Notice: ruNotice(p.rules, r.cfg.ExportDate, r.cfg.Rules.MaxPerWord),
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
		og := ruOutGroup{Word: g.word.written, Reading: g.word.stressed, Key: g.word.key}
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
	files["LICENSE"] = []byte(ruLicenceText(ruLanguageName[p.rules.gloss()]))
	return files, nil
}

func ruLicenceText(tr string) string {
	return `Applies to: the Russian sentences and their ` + tr + ` translations in this
directory (sentences.json, credits.tsv), which come from Tatoeba
(https://tatoeba.org), and the filing of the sentences under dictionary words,
which qinqin generated with the ru-forms form index.

Sentence text on Tatoeba is licensed under the Creative Commons Attribution
2.0 France licence (CC BY 2.0 FR). As that licence allows (section 4a), this
file gives its Uniform Resource Identifier instead of a copy:

    https://creativecommons.org/licenses/by/2.0/fr/legalcode

The owner of each sentence (as listed by Tatoeba) and its page are in
credits.tsv and, on every sentence of sentences.json, in "id" and "by" (and
"tid" and "tby" for its translation), and qinqin shows them with the sentence.
Sentences marked "CC0 1.0" there were also released by Tatoeba under CC0 1.0
Universal, whose legal code is at the end of this file.

The filing under words ("word", "reading" and "key" of sentences.json) derives
from the ru-forms pack (OpenRussian.org, https://en.openrussian.org, and
OpenCorpora, https://opencorpora.org), licensed under the Creative Commons
Attribution-ShareAlike 4.0 International licence (CC BY-SA 4.0): ` + bySAURI + `
The full CC BY-SA 4.0 text ships with that pack (ru-forms/LICENSE).

CC0 1.0 Universal, verbatim from
https://creativecommons.org/publicdomain/zero/1.0/legalcode.txt

` + cc0Text
}

var ruAttributionTemplate = template.Must(template.New("attribution").Parse(`# {{.Name}}

Russian example sentences with {{.Translation}} translations from Tatoeba
(https://tatoeba.org), a collection of sentences and translations written by
its contributors.

- Licence: sentence text CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/); sentences Tatoeba also
  releases under CC0 1.0 are marked "CC0 1.0" in credits.tsv. See LICENSE.
- Owners: the app shows, under every Tatoeba sentence, "Tatoeba · <owner>"
  linked to the sentence's page on Tatoeba; the pack carries them on every
  sentence of sentences.json ("id" and "by": its Tatoeba id and owner; "tid" and
  "tby": the id and owner of its translation), so they are available offline.
  credits.tsv lists every sentence of this pack with its Tatoeba id, page
  (https://tatoeba.org/en/sentences/show/<id>), licence and owner (the Tatoeba
  username listed for it), and the same for its translation.
- Filing: the sentences are filed under the words of {{.Words}}
  through the form index {{.Forms}} (OpenRussian.org and OpenCorpora,
  CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/), by each
  entry's key.
- Source: Tatoeba's files downloaded on {{.ExportDate}} by the russian-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on {{.ExportDate}}:
  {{.Statement}}
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 {{.RulesSum}}): only sentences with a {{.Translation}}
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over {{.MaxRunes}} characters)
  sentences dropped, and those with a word the form index does not know; at
  most {{.MaxPerWord}} sentences per word, shortest first. A word that could be
  a form of several dictionary words, or of a word with several entries of
  its part of speech, is not filed. The sentences of the skip list
  (server/tools/tatoeba/skip-ru.tsv, SHA-256 {{.SkipSum}}, {{.SkipLines}} lines),
  which a review by agents acting as native-speaker teachers of Russian found
  unnatural, wrong or unsuitable, are left out; no person has reviewed them
  yet. The selection and the filing were made by a program and may contain
  errors.
- Contents: {{.Sentences}} sentences under {{.Groups}} words.
`))

func (r *ruRun) attribution(p *ruPack) ([]byte, error) {
	skipSum := "none (no skip list)"
	if b, err := os.ReadFile(r.cfg.Skip); err == nil {
		skipSum = sha256Hex(b)
	}
	d := map[string]any{
		"Name": p.rules.Name, "Translation": ruLanguageName[p.rules.gloss()], "Words": strings.Join(r.words.packs, " and "),
		"Forms": strings.Join(r.forms.packs, " and "), "ExportDate": r.cfg.ExportDate, "Statement": r.cfg.licenceStatement,
		"RulesSum": r.cfg.Rules.sum, "MaxRunes": r.cfg.Rules.Russian.MaxRunes, "MaxPerWord": r.cfg.Rules.MaxPerWord,
		"SkipSum": skipSum, "SkipLines": len(r.skips), "Sentences": len(p.bundled), "Groups": len(p.groups),
	}
	var buf bytes.Buffer
	if err := ruAttributionTemplate.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeReports writes report-ru.txt (the counts) and review-ru.tsv (the
// teacher review's sample: every sentence shown for the most frequent
// words, with each pack's translation) into ReportDir.
func (r *ruRun) writeReports() error {
	if err := os.MkdirAll(r.cfg.ReportDir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	rr := r.cfg.Rules.Russian
	fmt.Fprintf(&b, "Tatoeba Russian sentences (#720), downloaded %s, version %s\n", r.cfg.ExportDate, r.cfg.Version)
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
	for _, l := range []struct {
		how  ruLink
		what string
	}{
		{linkFiled, "filed under one word"}, {linkName, "names (not filed)"}, {linkAmbiguous, "forms of several words (not filed)"},
		{linkHomograph, "lemmas with several entries of their part of speech (not filed)"},
		{linkNoWord, "lemmas without a ru-words entry (not filed)"}, {linkSkipWord, "skipWords (not filed)"},
		{linkUnknown, "not in the form index"},
	} {
		fmt.Fprintf(&b, "  %s: %d (%s)\n", l.what, r.links[l.how], percent(r.links[l.how], total))
	}
	for _, t := range []struct {
		title string
		m     map[string]int
	}{
		{"most frequent ambiguous words", r.ambiguous}, {"most frequent homograph lemmas", r.homograph},
		{"most frequent lemmas without a ru-words entry", r.noWord}, {"most frequent words the index does not know", r.unknown},
	} {
		fmt.Fprintf(&b, "\n%s:\n", t.title)
		for i, k := range sortedReview(t.m) {
			if i == 25 {
				break
			}
			fmt.Fprintf(&b, "  %s (%d)\n", k, t.m[k])
		}
	}
	fmt.Fprintf(&b, "\nskip list: %d lines, %d matched a sentence\n", len(r.skips), len(r.skipUsed))
	for _, s := range r.skips {
		if !r.skipUsed[s.line] {
			fmt.Fprintf(&b, "  line %d matched nothing (sentence %d gone, filtered out or no longer filed under %s)\n", s.line, s.id, s.key)
		}
	}
	if err := os.WriteFile(filepath.Join(r.cfg.ReportDir, "report-ru.txt"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.cfg.ReportDir, "review-ru.tsv"), r.reviewSample(), 0o644)
}

// reviewSample lists, for the reviewWords most frequent words, every
// sentence either pack shows under the word, with each pack's translation
// (empty where that pack does not show it): the input of
// scripts/ru-sentence-review.mjs.
func (r *ruRun) reviewSample() []byte {
	var b strings.Builder
	b.WriteString("rank\tkey\tword\tid\ttext")
	for _, p := range r.packs {
		b.WriteString("\t" + p.rules.gloss())
	}
	b.WriteString("\n")
	keys := sortedKeys(r.frequency)
	slices.SortStableFunc(keys, func(a, b string) int { return r.frequency[b] - r.frequency[a] })
	shown := make([]map[string][]*candidate, len(r.packs))
	for i, p := range r.packs {
		shown[i] = map[string][]*candidate{}
		for _, g := range p.groups {
			shown[i][g.word.key] = g.sentences
		}
	}
	rank := 0
	for _, key := range keys {
		if rank == r.cfg.Rules.Russian.ReviewWords {
			break
		}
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
		if len(ids) == 0 {
			continue
		}
		rank++
		for _, id := range ids {
			fmt.Fprintf(&b, "%d\t%s\t%s\t%d\t%s\t%s\n", rank, key, r.byKey[key].written, id, texts[id], strings.Join(trs[id], "\t"))
		}
	}
	return []byte(b.String())
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
