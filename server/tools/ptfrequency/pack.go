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
	"strings"

	"qinqin/internal/pack"
)

//go:embed templates/CC-BY-SA-4.0.txt
var ccBySA4 string

const (
	freqURL  = "https://github.com/hermitdave/FrequencyWords"
	bySA4URI = "https://creativecommons.org/licenses/by-sa/4.0/"
)

// manifest is a pack's manifest.json.
type manifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Type        string `json:"type"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice,omitempty"`
	Format      string `json:"format"`
}

// encode validates m as the server would load it and returns its JSON.
func (m manifest) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	var pm pack.Manifest
	if err := json.Unmarshal(buf.Bytes(), &pm); err != nil {
		return nil, err
	}
	pm.Normalize()
	if err := pm.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", m.ID, err)
	}
	return buf.Bytes(), nil
}

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func frequencyManifest(version string, pin listPin) manifest {
	return manifest{
		ID: lg.freqPack, Name: lg.freqName, Version: version, Type: "frequency",
		Language: lg.code, License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + short(pin.Commit) + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms grouped by the words and tables of English and German Wiktionary (the " + lg.wordsPack + " pack)",
		Notice: lg.freqNotice,
	}
}

func bySALicence(applies string) string {
	return "Applies to: " + applies + "\n\nCreative Commons Attribution-ShareAlike 4.0 International, verbatim from\n" +
		"https://creativecommons.org/licenses/by-sa/4.0/legalcode.txt\n\n" + ccBySA4
}

func attribution(m manifest, extra ...string) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/ptfrequency (docs/wiki/Data-and-licences.md).\n")
	return b.String()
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
