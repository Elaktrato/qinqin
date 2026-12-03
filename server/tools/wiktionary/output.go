package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"

	"qinqin/internal/origins"
)

// ccBySA4 is the CC BY-SA 4.0 legal code, the same file the other CC BY-SA
// packs ship as LICENSE (a test compares it with plugins/data/jmdict/LICENSE).
//
//go:embed templates/CC-BY-SA-4.0.txt
var ccBySA4 string

const (
	bySAURI     = "https://creativecommons.org/licenses/by-sa/4.0/"
	licence     = "CC BY-SA 4.0"
	wiktionary  = "https://en.wiktionary.org"
	kaikkiURL   = "https://kaikki.org/dictionary/"
	wiktextract = "https://github.com/tatuylonen/wiktextract"
)

type buildConfig struct {
	Pin       Pin
	Extract   Extract
	Upstream  string
	OutDir    string
	AllowSize bool
	Log       io.Writer
	// ID and Name name a dictionary pack.
	ID, Name string
}

// manifest is the pack manifest in a fixed field order.
type manifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Type        string `json:"type"`
	Language    string `json:"language"`
	Format      string `json:"format"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

func attribution(e Extract) string {
	return "Wiktionary contributors (" + wiktionary + "), " + e.Name + " entries; extracted by kaikki.org (" + kaikkiURL + ") with wiktextract, extract of " + e.ExtractDate
}

func sourceSentence(e Extract) string {
	return "They were taken from the [kaikki.org](" + kaikkiURL + ") extract of " + e.ExtractDate +
		", made with [wiktextract](" + wiktextract + "). "
}

func originsNotice(e Extract) string {
	return "Character origins from the \"Glyph origin\" sections of the " + e.Name + " entries of [Wiktionary](" + wiktionary +
		"), written by Wiktionary's contributors and shared under [CC BY-SA 4.0](" + bySAURI + "). " + sourceSentence(e) +
		"Each origin links to its Wiktionary page, where its authors are listed in the page history. " +
		"This derived data is shared under the same licence.\n\n" +
		"qinqin picked each explanation paragraph and its component breakdown with a program: a long explanation is shortened, " +
		"the historical forms are left out, and the result may contain errors."
}

func dictionaryNotice(e Extract) string {
	return "Words and meanings from the " + e.Name + " entries of [Wiktionary](" + wiktionary +
		"), written by Wiktionary's contributors and shared under [CC BY-SA 4.0](" + bySAURI + "). " + sourceSentence(e) +
		"Each word's Wiktionary page lists its authors in the page history. This derived data is shared under the same licence.\n\n" +
		"qinqin converted the entries with a program: parts of speech and inflection tables are left out, and the result may contain errors."
}

func encodeManifest(m manifest) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(m)
	return buf.Bytes(), err
}

// originsReport counts what the origins build did.
type originsReport struct {
	lines, identical         int
	bad                      []unreadable
	kinds, skips, templates  map[string]int
	withComponents, dropped  int
	truncated                int
	conflicts, noGlyphSample []string
}

func buildOrigins(cfg buildConfig) error {
	f, err := os.Open(filepath.Join(cfg.Upstream, cfg.Extract.file()))
	if err != nil {
		return err
	}
	defer f.Close()
	rep := originsReport{kinds: map[string]int{}, skips: map[string]int{}, templates: map[string]int{}}
	byChar := map[string]origins.Record{}
	var recs []origins.Record
	rep.lines, rep.bad, err = eachEntry(f, func(e kEntry) error {
		x := extractOrigin(e, cfg.Extract.Language)
		if x.skip != "" {
			rep.skips[x.skip]++
			if x.skip == skipNoGlyph {
				for _, t := range x.templates {
					rep.templates[t]++
				}
				if len(rep.noGlyphSample) < 30 && !slices.Contains(rep.noGlyphSample, e.Word) {
					rep.noGlyphSample = append(rep.noGlyphSample, e.Word)
				}
			}
			return nil
		}
		if have, seen := byChar[x.rec.Char]; seen {
			if reflect.DeepEqual(have, x.rec) {
				rep.identical++
			} else {
				rep.conflicts = append(rep.conflicts, x.rec.Char)
			}
			return nil
		}
		byChar[x.rec.Char] = x.rec
		recs = append(recs, x.rec)
		rep.kinds[x.rec.Kind]++
		if x.rec.Components != nil {
			rep.withComponents++
		}
		if x.droppedComponents {
			rep.dropped++
		}
		if x.truncated {
			rep.truncated++
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("read %s: %w", cfg.Extract.file(), err)
	}
	var data bytes.Buffer
	if err := origins.Write(&data, recs); err != nil {
		return err
	}
	if n := data.Len(); n > maxFileBytes && !cfg.AllowSize {
		return fmt.Errorf("%s/%s is %d bytes, above the %d-byte cap: pass --allow-size to write it anyway (ATTRIBUTION.md records that)", originsPackID, origins.File, n, maxFileBytes)
	}
	m := manifest{ID: originsPackID, Name: originsName, Version: cfg.Extract.ExtractDate, Type: origins.Type, Language: cfg.Extract.Language,
		Format: origins.Format, License: licence, Attribution: attribution(cfg.Extract), Notice: originsNotice(cfg.Extract)}
	mj, err := encodeManifest(m)
	if err != nil {
		return err
	}
	files := map[string][]byte{
		"manifest.json":  mj,
		origins.File:     data.Bytes(),
		"LICENSE":        []byte(ccBySA4),
		"ATTRIBUTION.md": originsAttribution(cfg, len(recs), rep),
	}
	dir, err := writePack(cfg, originsPackID, files)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cfg.Upstream, originsPackID+".report.md"), originsReportText(cfg, len(recs), rep), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(cfg.Log, "wrote %d records to %s; report: %s\n", len(recs), dir, filepath.Join(cfg.Upstream, originsPackID+".report.md"))
	return nil
}

func provenance(cfg buildConfig) string {
	e := cfg.Extract
	var b strings.Builder
	fmt.Fprintf(&b, "- Source: the kaikki.org extract %q of %s (%s), SHA-256 %s, made by wiktextract (%s) from English Wiktionary (%s).\n",
		e.Name, e.ExtractDate, e.URL, e.SHA256, wiktextract, wiktionary)
	fmt.Fprintf(&b, "- Licence check: read on %s: %s\n", cfg.Pin.Licence.Checked, cfg.Pin.Licence.Statement)
	fmt.Fprintf(&b, "- Licence: Wiktionary's text is CC BY-SA 4.0 (%s) and GFDL; this pack uses CC BY-SA 4.0 and is shared under the same licence. See LICENSE.\n", bySAURI)
	if cfg.AllowSize {
		fmt.Fprintf(&b, "- Size: built with --allow-size; the per-file cap of %d bytes was lifted.\n", maxFileBytes)
	}
	return b.String()
}

func originsAttribution(cfg buildConfig, n int, rep originsReport) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", originsName)
	b.WriteString("Character origins (how a Han character's shape came about: its kind and its components) from the\n" +
		"\"Glyph origin\" sections of the " + cfg.Extract.Name + " entries of English Wiktionary, written by Wiktionary's contributors.\n\n")
	b.WriteString("- Authors: every record links its Wiktionary page, " + strings.Replace(origins.PageURL("<char>", originsSection), "%3Cchar%3E", "<char>", 1) +
		", whose history lists its authors; qinqin shows the link with the origin.\n")
	b.WriteString(provenance(cfg))
	b.WriteString("- Changes: qinqin's tool server/tools/wiktionary took, for each single-character entry, the paragraph of the etymology that\n" +
		"  holds the glyph origin (the rest of the etymology is the word's, not the glyph's), shortened it after its last full\n" +
		"  sentence within 1,000 bytes where it was longer, named its kind and read its components from the templates and the\n" +
		"  text (docs/contracts/origins/README.md). The historical forms (oracle bone, bronze, seal script) are not included.\n" +
		"  This was done by a program and may contain errors.\n")
	fmt.Fprintf(&b, "- Contents: %d characters, %d with a component breakdown, %d shortened.\n", n, rep.withComponents, rep.truncated)
	return []byte(b.String())
}

func sortedCounts(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if m[keys[i]] != m[keys[j]] {
			return m[keys[i]] > m[keys[j]]
		}
		return keys[i] < keys[j]
	})
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = fmt.Sprintf("%s ×%d", k, m[k])
	}
	return out
}

func badLines(bad []unreadable) string {
	if len(bad) == 0 {
		return "0"
	}
	var parts []string
	for i, u := range bad {
		if i == 10 {
			break
		}
		parts = append(parts, fmt.Sprintf("line %d (%s)", u.line, u.err))
	}
	return fmt.Sprintf("%d; first: %s", len(bad), strings.Join(parts, "; "))
}

func originsReportText(cfg buildConfig, n int, rep originsReport) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: build report\n\n", originsPackID)
	fmt.Fprintf(&b, "Extract %q of %s (SHA-256 %s).\n\n", cfg.Extract.Name, cfg.Extract.ExtractDate, cfg.Extract.SHA256)
	fmt.Fprintf(&b, "- Lines read: %d; unreadable: %s\n", rep.lines, badLines(rep.bad))
	fmt.Fprintf(&b, "- Records: %d; by kind: %s\n", n, strings.Join(sortedCounts(rep.kinds), ", "))
	fmt.Fprintf(&b, "- With components: %d; breakdown dropped (a part not one code point, or too many): %d; text shortened: %d\n",
		rep.withComponents, rep.dropped, rep.truncated)
	fmt.Fprintf(&b, "- Skipped entries: %s\n", strings.Join(sortedCounts(rep.skips), ", "))
	fmt.Fprintf(&b, "- Repeated characters: %d identical; %d different (the first kept): %s\n",
		rep.identical, len(rep.conflicts), strings.Join(firstN(rep.conflicts, 50), " "))
	top := sortedCounts(rep.templates)
	fmt.Fprintf(&b, "- Character entries without a recognised glyph origin: %d. Their etymology templates, most frequent first: %s\n",
		rep.skips[skipNoGlyph], strings.Join(firstN(top, 30), ", "))
	fmt.Fprintf(&b, "  Sample: %s\n", strings.Join(rep.noGlyphSample, " "))
	b.WriteString("\nA template above that writes glyph origins belongs in glyphTemplates (origins.go) and the contract.\n")
	return []byte(b.String())
}

func firstN(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func buildDictionary(cfg buildConfig) error {
	f, err := os.Open(filepath.Join(cfg.Upstream, cfg.Extract.file()))
	if err != nil {
		return err
	}
	defer f.Close()
	var (
		data                    bytes.Buffer
		entries, kept, senses   int
		forms, noGloss, posLost int
	)
	data.WriteString("{\"entries\":[\n")
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	lines, bad, err := eachEntry(f, func(e kEntry) error {
		entries++
		out, st := dictionaryLines(e, cfg.Extract.Language)
		forms += st.forms
		noGloss += st.noGloss
		if st.posDropped {
			posLost++
		}
		if len(out) > 0 {
			kept++
		}
		for _, l := range out {
			if senses > 0 {
				data.Truncate(data.Len() - 1)
				data.WriteString(",\n")
			}
			if err := enc.Encode(l); err != nil {
				return err
			}
			senses++
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("read %s: %w", cfg.Extract.file(), err)
	}
	data.WriteString("]}\n")
	if n := data.Len(); n > maxFileBytes && !cfg.AllowSize {
		return fmt.Errorf("%s/dictionary.json is %d bytes, above the %d-byte cap: pass --allow-size to write it anyway", cfg.ID, n, maxFileBytes)
	}
	m := manifest{ID: cfg.ID, Name: cfg.Name, Version: cfg.Extract.ExtractDate, Type: "dictionary", Language: cfg.Extract.Language,
		Format: "json", License: licence, Attribution: attribution(cfg.Extract), Notice: dictionaryNotice(cfg.Extract)}
	mj, err := encodeManifest(m)
	if err != nil {
		return err
	}
	var attr strings.Builder
	fmt.Fprintf(&attr, "# %s\n\nWords and English meanings from the %s entries of English Wiktionary, written by Wiktionary's contributors.\n\n", cfg.Name, cfg.Extract.Name)
	attr.WriteString("- Authors: each word's page, https://en.wiktionary.org/wiki/<word>, lists its authors in the page history.\n")
	attr.WriteString(provenance(cfg))
	attr.WriteString("- Changes: qinqin's tool server/tools/wiktionary wrote one line per sense (Wiktionary's gloss with its labels), the\n" +
		"  first IPA transcriptions as readings, and kept form-of entries; parts of speech and inflection tables are left out\n" +
		"  (docs/contracts/origins/README.md). This was done by a program and may contain errors.\n")
	fmt.Fprintf(&attr, "- Contents: %d words, %d senses.\n", kept, senses)
	files := map[string][]byte{
		"manifest.json":   mj,
		"dictionary.json": data.Bytes(),
		"LICENSE":         []byte(ccBySA4),
		"ATTRIBUTION.md":  []byte(attr.String()),
	}
	dir, err := writePack(cfg, cfg.ID, files)
	if err != nil {
		return err
	}
	var rep strings.Builder
	fmt.Fprintf(&rep, "# %s: build report\n\nExtract %q of %s (SHA-256 %s).\n\n", cfg.ID, cfg.Extract.Name, cfg.Extract.ExtractDate, cfg.Extract.SHA256)
	fmt.Fprintf(&rep, "- Lines read: %d; unreadable: %s\n- Entries: %d read, %d kept; %d senses written; %d senses without a usable gloss\n",
		lines, badLines(bad), entries, kept, senses, noGloss)
	fmt.Fprintf(&rep, "- Not carried by the json format: the part of speech of %d entries, %d inflected forms\n- dictionary.json: %d bytes\n",
		posLost, forms, data.Len())
	report := filepath.Join(cfg.Upstream, cfg.ID+".report.md")
	if err := os.WriteFile(report, []byte(rep.String()), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(cfg.Log, "wrote %d words, %d senses to %s; report: %s\n", kept, senses, dir, report)
	return nil
}

// writePack writes the files into a staging directory in the upstream
// folder (never the pack folder, where an interrupted build would leave a
// directory for seed to find) and moves it to <OutDir>/<id> once complete.
func writePack(cfg buildConfig, id string, files map[string][]byte) (string, error) {
	if err := os.MkdirAll(cfg.Upstream, 0o755); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(cfg.Upstream, ".stage-"+id+"-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	if err := os.Chmod(stage, 0o755); err != nil {
		return "", err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0o644); err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return "", err
	}
	dir := filepath.Join(cfg.OutDir, id)
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.Rename(stage, dir); err == nil {
		return dir, nil
	}
	// Another file system: copy the finished files instead.
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", err
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return "", err
		}
	}
	return dir, nil
}
