package main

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

// ccBySA2KR is the CC BY-SA 2.0 KR legal code (Korean, the only official
// text), the LICENSE of every krdict pack: read from the Creative Commons
// legal tools data, docs/licenses/by-sa/2.0/kr/legalcode.ko.html in
// github.com/creativecommons/cc-legal-tools-data (2026-12-23), as plain text.
//
//go:embed templates/CC-BY-SA-2.0-KR.txt
var ccBySA2KR string

// ccBySA4 is the CC BY-SA 4.0 legal code (the LICENSE of the packs from
// FrequencyWords and Wiktionary), verbatim as tools/russianpacks has it.
//
//go:embed templates/CC-BY-SA-4.0.txt
var ccBySA4 string

// manifest is a pack manifest in a fixed field order.
type manifest struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Type          string `json:"type"`
	Language      string `json:"language"`
	GlossLanguage string `json:"glossLanguage,omitempty"`
	RudeLabels    bool   `json:"rudeLabels,omitempty"`
	License       string `json:"license"`
	Attribution   string `json:"attribution"`
	Notice        string `json:"notice,omitempty"`
	Format        string `json:"format"`
}

// encode validates m as the server would load it and returns its JSON.
func (m manifest) encode() ([]byte, error) {
	b, err := marshal(m, "  ")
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

func marshal(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// entriesFile writes {"entries": [...]} with one entry per line, so a
// change shows as a line diff.
func entriesFile[T any](entries []T) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n  \"entries\": [\n")
	for i, e := range entries {
		b, err := marshal(e, "")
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

// writePack writes a pack into dir, which must be absent or empty, so
// nothing stale survives: manifest.json plus files.
func writePack(dir string, m manifest, files map[string][]byte) error {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s is not empty; remove it first", dir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	raw, err := m.encode()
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
