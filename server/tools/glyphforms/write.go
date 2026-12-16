package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/internal/glyphforms"
)

// packID is the bundled pack's manifest id.
const packID = "glyph-forms"

// scriptSources are the printed works the project traced each script from
// (Commons:Ancient Chinese characters project), for ATTRIBUTION.md.
var scriptSources = []struct{ Script, Name, Source string }{
	{"oracle", "Oracle bone script (甲骨文), Shang, c. 1300-1046 BCE", "續甲骨文編 (Jin Xiangheng)"},
	{"bronze", "Bronze script (金文), Shang and Zhou, c. 1200-221 BCE", "金文編 (Rong Geng)"},
	{"seal", "Small seal script (小篆), Qin and Han", "說文解字 (Xu Shen; the Xu Xuan edition)"},
	{"clerical", "Clerical script (隸書), Qin and early Han", "隸辨 and Han manuscripts"},
}

const notice = "Historical forms of Han characters (oracle bone, bronze, seal and clerical script) from the " +
	"[Ancient Chinese characters project](https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project) " +
	"on Wikimedia Commons. Each drawing carries its own licence (public domain, CC0, CC BY or CC BY-SA) and credit, " +
	"shown where it is drawn; the file page on Commons has its history. qinqin stores each drawing cleaned of editor " +
	"metadata and, where it is drawn in black alone, recoloured to the text colour."

// write writes the pack into a fresh directory beside the target and swaps
// it in, so a failed run leaves the old pack.
func (b *build) write(lists []list) error {
	if len(b.rows) == 0 {
		return fmt.Errorf("no usable forms: nothing written")
	}
	tmp := b.cfg.out + ".tmp"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(tmp, glyphforms.Dir), 0o755); err != nil {
		return err
	}
	var index strings.Builder
	index.WriteString(glyphforms.Header + "\n")
	written := map[string]bool{}
	licences := map[string]int{}
	for _, r := range b.rows {
		index.WriteString(r.Line() + "\n")
		if written[r.File] {
			continue
		}
		written[r.File] = true
		licences[r.License]++
		if err := os.WriteFile(filepath.Join(tmp, filepath.FromSlash(r.File)), b.files[r.File].SVG, 0o644); err != nil {
			return err
		}
	}
	m := map[string]any{
		"id": packID, "name": "Historical character forms", "version": b.cfg.date, "type": glyphforms.Type,
		"format":      glyphforms.Format,
		"license":     "Per file: public domain, CC0, CC BY or CC BY-SA",
		"attribution": "Ancient Chinese characters project, Wikimedia Commons (https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project); author and licence per drawing",
		"notice":      notice,
	}
	mj, _ := json.MarshalIndent(m, "", "  ")
	report := b.report(lists, len(written))
	files := map[string]string{
		"manifest.json":  string(mj) + "\n",
		glyphforms.File:  index.String(),
		"LICENSE":        licenceText,
		"ATTRIBUTION.md": b.attribution(licences, len(written)),
		"REPORT.md":      report,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(body), 0o644); err != nil {
			return err
		}
	}
	// The new pack must load as the server will load it before it replaces the old one; a
	// refused one stays in tmp for a look.
	if _, err := glyphforms.Load(tmp); err != nil {
		return fmt.Errorf("the new pack in %s does not load (the old pack is kept): %w", tmp, err)
	}
	if err := os.RemoveAll(b.cfg.out); err != nil {
		return err
	}
	if err := os.Rename(tmp, b.cfg.out); err != nil {
		return err
	}
	fmt.Fprintf(b.log, "wrote %s: %d forms, %d drawings\n\n%s", b.cfg.out, len(b.rows), len(written), report)
	return nil
}

const licenceText = `Each drawing in this pack carries its own licence, recorded per row in forms.tsv
(license column) and on its Wikimedia Commons file page (page column):

- "Public domain": no rights reserved (the Ancient Chinese characters project
  releases its drawings into the public domain; attribution appreciated).
- "CC0 1.0": https://creativecommons.org/publicdomain/zero/1.0/
- "CC BY x.y" and "CC BY-SA x.y" (2.0 to 4.0; national ports of 2.0 to 3.0 included):
  https://creativecommons.org/licenses/by/x.y/ and
  https://creativecommons.org/licenses/by-sa/x.y/ (the port's own page for a
  port), with the author in the author column.

No other licence is bundled. A drawing under CC BY-SA stays under its own
licence; qinqin's changes to it (editor metadata removed, black recoloured to
the text colour) are shared under the same licence.
`

func (b *build) attribution(licences map[string]int, drawings int) string {
	var s strings.Builder
	fmt.Fprintf(&s, "# Historical character forms\n\n")
	fmt.Fprintf(&s, "Snapshot of %s of drawings from the Ancient Chinese characters project on Wikimedia Commons\n", b.cfg.date)
	s.WriteString("(https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project), built with\n")
	s.WriteString("`go run ./tools/glyphforms` (server/). Every drawing's licence was read from its own Commons file page\n")
	s.WriteString("at snapshot time; forms.tsv records per row the author, the licence, the file page and the time of the\n")
	s.WriteString("revision that was taken.\n\n## Scripts and the works they were traced from\n\n")
	for _, src := range scriptSources {
		fmt.Fprintf(&s, "- `%s`: %s; traced from %s.\n", src.Script, src.Name, src.Source)
	}
	fmt.Fprintf(&s, "\n## Drawings by licence (%d)\n\n", drawings)
	for _, k := range slices.Sorted(maps.Keys(licences)) {
		fmt.Fprintf(&s, "- %s: %d\n", k, licences[k])
	}
	if len(b.dropped) > 0 {
		s.WriteString("\n## Left out\n\n")
		for _, k := range slices.Sorted(maps.Keys(b.dropped)) {
			fmt.Fprintf(&s, "- %s: %d\n", k, b.dropped[k])
		}
	}
	s.WriteString("\nChanges: editor metadata, comments and text removed; a drawing in black alone recoloured to\n")
	fmt.Fprintf(&s, "currentColor (%d drawings); a fixed width and height replaced by the viewBox.\n", b.recolor)
	return s.String()
}

// report is REPORT.md: how many characters of each coverage list have at
// least one form, and per script.
func (b *build) report(lists []list, drawings int) string {
	have := map[string]map[string]bool{}
	for _, r := range b.rows {
		if have[r.Char] == nil {
			have[r.Char] = map[string]bool{}
		}
		have[r.Char][r.Script] = true
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# Coverage of the glyph-forms snapshot %s\n\n", b.cfg.date)
	fmt.Fprintf(&s, "%d forms of %d characters, %d drawings.\n\n", len(b.rows), len(have), drawings)
	s.WriteString("| List | Characters | With a form |")
	for _, sc := range glyphforms.Scripts {
		s.WriteString(" " + sc + " |")
	}
	s.WriteString("\n|---|---|---|" + strings.Repeat("---|", len(glyphforms.Scripts)) + "\n")
	for _, l := range lists {
		any, per := 0, map[string]int{}
		for _, c := range l.Chars {
			if len(have[c]) > 0 {
				any++
			}
			for sc := range have[c] {
				per[sc]++
			}
		}
		fmt.Fprintf(&s, "| %s | %d | %d (%s) |", l.Name, len(l.Chars), any, pct(any, len(l.Chars)))
		for _, sc := range glyphforms.Scripts {
			fmt.Fprintf(&s, " %d |", per[sc])
		}
		s.WriteString("\n")
	}
	return s.String()
}

func pct(n, of int) string {
	if of == 0 {
		return "0%"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(of))
}
