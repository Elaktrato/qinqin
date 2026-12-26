package packkit

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"qinqin/internal/pack"
)

// CCBySA4 is the CC BY-SA 4.0 legal code, the same file the other CC BY-SA packs ship as LICENSE (glosspacks' test
// compares it with the wiktionary tool's copy and plugins/data/jmdict/LICENSE).
//
//go:embed templates/CC-BY-SA-4.0.txt
var CCBySA4 string

// BySA4URI is the CC BY-SA 4.0 deed.
const BySA4URI = "https://creativecommons.org/licenses/by-sa/4.0/"

// BySALicence is a pack's LICENSE: what it applies to, then the CC BY-SA 4.0 legal code.
func BySALicence(applies string) string {
	return "Applies to: " + applies + "\n\nCreative Commons Attribution-ShareAlike 4.0 International, verbatim from\n" +
		"https://creativecommons.org/licenses/by-sa/4.0/legalcode.txt\n\n" + CCBySA4
}

// Manifest is a pack manifest in a fixed field order.
type Manifest struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Type          string `json:"type"`
	Language      string `json:"language"`
	GlossLanguage string `json:"glossLanguage,omitempty"`
	RudeLabels    bool   `json:"rudeLabels,omitempty"` // the dictionary labels its rude senses (#799)
	License       string `json:"license"`
	Attribution   string `json:"attribution"`
	Notice        string `json:"notice,omitempty"`
	Format        string `json:"format"`
}

// Encode validates m as the server would load it and returns its JSON.
func (m Manifest) Encode() ([]byte, error) {
	b, err := Marshal(m, "  ")
	if err != nil {
		return nil, err
	}
	var pm pack.Manifest
	if err := json.Unmarshal(b, &pm); err != nil {
		return nil, err
	}
	pm.Normalize()
	if err := pm.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", m.ID, err)
	}
	return b, nil
}

// Marshal is JSON without HTML escaping, indented by indent ("" for one line), with a final newline.
func Marshal(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EntriesFile writes {"entries": [...]} with one entry per line, so a change shows as a line diff.
func EntriesFile[T any](entries []T) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n  \"entries\": [\n")
	for i, e := range entries {
		b, err := Marshal(e, "")
		if err != nil {
			return nil, err
		}
		buf.WriteString("    ")
		buf.Write(bytes.TrimSuffix(b, []byte("\n")))
		if i < len(entries)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("  ]\n}\n")
	return buf.Bytes(), nil
}

// WritePack writes a pack into dir, which must be absent or empty, so nothing stale survives: manifest.json plus
// files.
func WritePack(dir string, m Manifest, files map[string][]byte) error {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s is not empty; remove it first", dir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	raw, err := m.Encode()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	all := map[string][]byte{"manifest.json": raw}
	for k, v := range files {
		all[k] = v
	}
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), all[n], 0o644); err != nil {
			return err
		}
	}
	return nil
}
