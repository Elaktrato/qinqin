package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dict"
	"qinqin/tools/internal/packkit"
)

const sampleAnswers = "testdata/ai/ai-glosses-de.jsonl"

func buildAISample(t *testing.T, answers string) (string, string, error) {
	t.Helper()
	packs, _ := buildSample(t)
	out := filepath.Join(t.TempDir(), "ai")
	var log bytes.Buffer
	err := run([]string{"aipack", "--words", filepath.Join(packs, idWords), "--meanings", filepath.Join(packs, idMeaningEN),
		"--glosses", answers, "--version", "krdict@42c0d01+qinqin@test", "--out", out, "--pin", samplePin}, &log, &log)
	return out, log.String(), err
}

// TestAIPackGolden: ko-de-ai from the answers excerpt is testdata/golden-ai, file for file; the importer takes it.
func TestAIPackGolden(t *testing.T) {
	out, report, err := buildAISample(t, sampleAnswers)
	if err != nil {
		t.Fatalf("aipack: %v\n%s", err, report)
	}
	compareGolden(t, out, "testdata/golden-ai")
	b, err := os.ReadFile(filepath.Join(out, idMeaningDEAI, "LICENSE"))
	if err != nil || !strings.Contains(string(b), "저작자표시-동일조건변경허락 2.0") || !strings.Contains(string(b), "written by an AI model") {
		t.Errorf("LICENSE: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(out, idMeaningDEAI, "glosses.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := dict.ParseGlosses(data); err != nil || n != 6 {
		t.Errorf("ParseGlosses = %d, %v; want the six answered words", n, err)
	}
	for _, want := range []string{
		"answers: 9; written: 6 words",
		"unknown key 1, headword not the entry's 1, no meaning left 1",
		"with Hangul 1",
		"empty senses 2",
		"differs from krdict-en's: 2 (krdict:61178 그렇다 (2, krdict-en 3); krdict:66649 사랑 (3, krdict-en 2))",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	m := readManifest(t, filepath.Join(out, idMeaningDEAI))
	if m.GlossLanguage != "de" || m.Language != "ko" || m.License != licence || !strings.Contains(m.Notice, "AI model") ||
		!strings.Contains(m.Notice, "nobody has checked them") || !strings.HasPrefix(m.Name, "AI ") {
		t.Errorf("manifest %+v", m)
	}
}

func readManifest(t *testing.T, dir string) packkit.Manifest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m packkit.Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestAIPackRefuses: a key answered twice, an unknown field and answers that name no entry stop the build.
func TestAIPackRefuses(t *testing.T) {
	for name, text := range map[string]string{
		"twice":   `{"key":"krdict:73276","word":"학교","senses":[["die Schule"]]}` + "\n" + `{"key":"krdict:73276","word":"학교","senses":[["die Schule"]]}`,
		"field":   `{"key":"krdict:73276","word":"학교","senses":[["die Schule"]],"gloss":"x"}`,
		"nothing": `{"key":"krdict:1","word":"없다","senses":[["fehlen"]]}`,
	} {
		path := filepath.Join(t.TempDir(), "answers.jsonl")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, report, err := buildAISample(t, path); err == nil {
			t.Errorf("%s: aipack took it\n%s", name, report)
		}
	}
}

// TestAIInput: the batches hold the excerpt's beginner words, most basic level first, each sense of krdict-en's line
// in its order with its definitions and the Spanish of the same krdict sense.
func TestAIInput(t *testing.T) {
	packs, _ := buildSample(t)
	out := filepath.Join(t.TempDir(), "batches")
	var log bytes.Buffer
	if err := run([]string{"ai-input", "--krdict", sampleExport, "--pin", samplePin, "--overrides", sampleOverrides, "--size", "5", "--out", out}, &log, &log); err != nil {
		t.Fatalf("ai-input: %v\n%s", err, log.String())
	}
	if !strings.Contains(log.String(), "17 words (beginner 17)") || !strings.Contains(log.String(), "4 batches") {
		t.Errorf("report: %s", log.String())
	}
	en := map[string]glossLine{}
	for _, l := range readLines[glossLine](t, filepath.Join(packs, idMeaningEN, "glosses.json")) {
		en[l.Key] = l
	}
	var lines []aiInputLine
	for _, name := range []string{"batch-01.jsonl", "batch-02.jsonl", "batch-03.jsonl", "batch-04.jsonl"} {
		f, err := os.Open(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<20)
		n := 0
		for sc.Scan() {
			var l aiInputLine
			if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			lines = append(lines, l)
			n++
		}
		f.Close()
		if want := min(5, 17-len(lines)+n); n != want {
			t.Errorf("%s: %d lines, want %d", name, n, want)
		}
	}
	byKey := map[string]aiInputLine{}
	for _, l := range lines {
		byKey[l.Key] = l
		g, ok := en[l.Key]
		if !ok || len(g.Senses) != len(l.Senses) {
			t.Errorf("%s %s: %d senses, krdict-en %d", l.Key, l.Word, len(l.Senses), len(g.Senses))
			continue
		}
		for i, s := range l.Senses {
			if strings.Join(s.EN, "|") != strings.Join(g.Senses[i], "|") || s.KODefinition == "" || s.ENDefinition == "" {
				t.Errorf("%s sense %d: %+v, krdict-en %v", l.Key, i+1, s, g.Senses[i])
			}
		}
	}
	gl, ok := byKey["krdict:58079"] // 배 the counter of glasses
	if !ok || gl.POS != "bound noun" || gl.Origin != "杯" || gl.Level != "beginner" || gl.Reading != "배" ||
		!strings.Contains(gl.Senses[0].KODefinition, "잔") {
		t.Errorf("배 (glass): %+v", gl)
	}
	if _, ok := byKey["krdict:72337"]; ok {
		t.Error("an affix is in the batches")
	}
	if err := run([]string{"ai-input", "--krdict", sampleExport, "--pin", samplePin, "--overrides", sampleOverrides, "--out", out}, &log, &log); err == nil {
		t.Error("ai-input wrote into a folder that is not empty")
	}
}
