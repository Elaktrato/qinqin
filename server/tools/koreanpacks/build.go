package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	krdict, version, out, pin string
	// overrides is a meaning-overrides file in the format of overrides.tsv; empty means the embedded overrides.tsv
	// (the tests build their excerpt with overrides of its own, as the real ones name entries the excerpt lacks).
	overrides string
}

// pinFile is pin.json: the mirror's repository, commit, the export's date and the file hashes.
type pinFile struct {
	Repository string            `json:"repository"`
	Commit     string            `json:"commit"`
	ExportDate string            `json:"exportDate"`
	Licence    string            `json:"licence"`
	Files      map[string]string `json:"files"`
}

// checkPin reads the pin and checks every file it names in dir against its
// SHA-256, and that dir holds no other export file.
func checkPin(path, dir string) (pinFile, error) {
	var p pinFile
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	if p.Commit == "" || p.ExportDate == "" || p.Licence != licence || len(p.Files) == 0 {
		return p, fmt.Errorf("%s: needs the commit, the export date, the licence %s and the file hashes", path, licence)
	}
	present, err := filepath.Glob(filepath.Join(dir, "*.xml"))
	if err != nil {
		return p, err
	}
	for _, f := range present {
		if _, ok := p.Files[filepath.Base(f)]; !ok {
			return p, fmt.Errorf("%s: %s is not in the pin", dir, filepath.Base(f))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.Files)) {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return p, err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return p, err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != p.Files[name] {
			return p, fmt.Errorf("%s: sha256 %s, the pin says %s: clone %s at %s", name, got, p.Files[name], p.Repository, p.Commit)
		}
	}
	return p, nil
}

// The meaning packs: id, krdict's Korean name of the language, its code and English name.
var pairs = []struct{ id, krdictName, gloss, language string }{
	{idMeaningEN, "영어", "en", "English"},
	{idMeaningES, "스페인어", "es", "Spanish"},
}

func build(c buildConfig, out io.Writer) error {
	pin, err := checkPin(c.pin, c.krdict)
	if err != nil {
		return err
	}
	entries, rs, err := readExport(c.krdict)
	if err != nil {
		return err
	}
	ovText := overridesTSV
	if c.overrides != "" {
		b, err := os.ReadFile(c.overrides)
		if err != nil {
			return err
		}
		ovText = string(b)
	}
	ovs, err := readOverrides(ovText)
	if err != nil {
		return err
	}
	st := newWordStats()
	built := dictionary(entries, &st)
	lines := make([]dictLine, len(built))
	for i, b := range built {
		lines[i] = b.line
	}
	src := source{repository: pin.Repository, commit: pin.Commit, exportDate: pin.ExportDate}
	inputs := "Input: " + pin.Repository + " at commit " + pin.Commit + " (krdict export of " + pin.ExportDate +
		"), every file checked against its SHA-256 in server/tools/koreanpacks/pin.json"
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return err
	}
	data, err := packkit.EntriesFile(lines)
	if err != nil {
		return err
	}
	wm := wordsManifest(c.version, src)
	if err := packkit.WritePack(filepath.Join(c.out, idWords), wm, map[string][]byte{
		"dictionary.json": data,
		"LICENSE":         []byte(licenceText("the Korean words, pronunciations, origins, forms and related words in this directory (dictionary.json), from the Basic Korean Dictionary (" + krdictURL + ").")),
		"ATTRIBUTION.md":  []byte(attribution(wm, inputs, fmt.Sprintf("%d entries", st.kept))),
	}); err != nil {
		return err
	}
	report := buildReport(c, pin, rs, st)
	for _, p := range pairs {
		var ms meaningStats
		gl := meanings(built, p.krdictName, &ms)
		gl, applied := applyOverrides(p.id, gl, ovs)
		pruneSenses(gl, &ms)
		tally(gl, &ms)
		report += meaningReport(p.id, ms, applied)
		m := meaningManifest(p.id, p.gloss, p.language, c.version, src)
		data, err := packkit.EntriesFile(gl)
		if err != nil {
			return err
		}
		if err := packkit.WritePack(filepath.Join(c.out, p.id), m, map[string][]byte{
			"glosses.json":   data,
			"LICENSE":        []byte(licenceText("the " + p.language + " meanings of Korean words in this directory (glosses.json), from the Basic Korean Dictionary (" + krdictURL + ").")),
			"ATTRIBUTION.md": []byte(attribution(m, inputs, fmt.Sprintf("%d words with %d senses", ms.words, ms.senses))),
		}); err != nil {
			return err
		}
	}
	if stale := unusedOverrides(ovs); len(stale) > 0 {
		return fmt.Errorf("overrides.tsv: %d lines match no sense: %s", len(stale), strings.Join(stale, "; "))
	}
	fmt.Fprint(out, report)
	return os.WriteFile(filepath.Join(c.out, "REPORT.md"), []byte(report), 0o644)
}

func counts(m map[string]int) string {
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// buildReport is REPORT.md's head: what was read and what ko-words holds.
func buildReport(c buildConfig, pin pinFile, rs readStats, st wordStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Korean packs %s\n\n", c.version)
	fmt.Fprintf(&b, "krdict export of %s, %s at %s.\n\n", pin.ExportDate, pin.Repository, short(pin.Commit))
	b.WriteString("## Read\n\n")
	fmt.Fprintf(&b, "- files: %d\n- entries: %d\n- control characters removed: %d\n\n", rs.files, rs.entries, rs.controls)
	b.WriteString("## " + idWords + "\n\n")
	fmt.Fprintf(&b, "- entries written: %d (left out without a headword or id: %d, with a key already taken: %d)\n", st.kept, st.noWritten, st.duplicateKeys)
	fmt.Fprintf(&b, "- by unit: %s\n", counts(st.byUnit))
	fmt.Fprintf(&b, "- by level: %s\n", counts(st.byLevel))
	fmt.Fprintf(&b, "- by part of speech: %s\n", counts(st.byPOS))
	fmt.Fprintf(&b, "- pronunciations: %d\n- sample forms: %d\n- related words: %d\n", st.readings, st.forms, st.related)
	fmt.Fprintf(&b, "- origins: %d (%s)\n", st.origins, counts(st.originKinds))
	fmt.Fprintf(&b, "- unknown parts of speech: %s\n- unknown relation types: %s\n\n", counts(st.unknownPOS), counts(st.unknownRelation))
	return b.String()
}

func meaningReport(id string, ms meaningStats, applied int) string {
	var b strings.Builder
	b.WriteString("## " + id + "\n\n")
	fmt.Fprintf(&b, "- words: %d, senses: %d, meanings: %d\n", ms.words, ms.senses, ms.glosses)
	fmt.Fprintf(&b, "- words without an equivalent: %d\n", ms.none)
	fmt.Fprintf(&b, "- senses with no lemma, from the translated definition's first clause: %d\n", ms.fromDefinition)
	fmt.Fprintf(&b, "- senses whose lemma has more than six words (review candidates): %d\n", ms.longLemma)
	fmt.Fprintf(&b, "- meanings left out (over 300 characters or a control character): %d; cut past the limits: %d\n", ms.dropped, ms.cut)
	fmt.Fprintf(&b, "- words over 100 characters left out: %d\n", ms.longWord)
	fmt.Fprintf(&b, "- overrides applied: %d\n", applied)
	fmt.Fprintf(&b, "- senses left out, after the overrides: only the headword's romanization %d, only \"no equivalent expression\" %d, the same as an earlier sense %d, only glosses an earlier sense gives %d\n\n", ms.romanized, ms.noEquivalent, ms.repeated, ms.covered)
	return b.String()
}
