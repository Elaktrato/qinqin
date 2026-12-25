package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/collocations"
	"qinqin/internal/pack"
)

// build runs the tool on a sample and returns the pack's rows as "word|phrase|partner" and its report.
func build(t *testing.T, language, input string) ([]string, string) {
	t.Helper()
	out := t.TempDir()
	var log bytes.Buffer
	if err := run([]string{"build", "--language", language, "--input", input, "--version", "2026-12-25", "--out", out}, &log); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(out, language+"-collocations")
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if m := p.Manifest; m.Type != collocations.Type || m.Format != collocations.Format || m.Language != language ||
		m.License != "CC BY-SA 4.0" || m.Version != "2026-12-25" || !strings.Contains(m.Notice, "may contain errors") {
		t.Fatalf("manifest %+v", m)
	}
	for _, f := range []string{"LICENSE", "ATTRIBUTION.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(filepath.Join(dir, collocations.File))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := collocations.ParseRows(f)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, r.Word+"|"+r.Phrase+"|"+r.Partner)
	}
	report, err := os.ReadFile(filepath.Join(out, language+"-collocations.report.md"))
	if err != nil {
		t.Fatal(err)
	}
	return got, string(report)
}

func mustHave(t *testing.T, got []string, want, not []string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missing %s in %v", w, got)
		}
	}
	for _, n := range not {
		if slices.Contains(got, n) {
			t.Errorf("kept %s", n)
		}
	}
}

// Short Mandarin examples with two words of pinyin, in simplified characters; dialect examples, sentences, compounds
// and three-word phrases left out.
func TestChineseFromWiktionaryExamples(t *testing.T) {
	got, report := build(t, "zh", "testdata/kaikki-chinese-sample.jsonl")
	mustHave(t, got,
		[]string{"问题|解决问题|解决", "问题|提出问题|提出", "电话|接通电话|接通", "版|出版|出", "打|打蚊子|蚊子", "决定|决定因素|因素"},
		[]string{"問題|解決問題|解決", "打|打开|开", "打|打一人物|一人物", "吃|吃苦|苦", "阳|石阳|石", "版|版权纠纷|权纠纷"})
	for _, s := range []string{"a dialect example", "more than two words", "one word (a compound or an idiom)", "a name (capitalised pinyin)", "the head word part of a longer word", "first unreadable lines"} {
		if !strings.Contains(report, s) {
			t.Errorf("report lacks %q:\n%s", s, report)
		}
	}
}

// Noun + を/が/に + verb expressions whose parts are JMdict words, under the noun and under the verb; で inside a
// word and a part that is no JMdict word left out.
func TestJapaneseFromJMdictExpressions(t *testing.T) {
	got, _ := build(t, "ja", "testdata/jmdict-sample.xml")
	want := []string{"電話|電話を切る|切る", "気|気が合う|合う", "切る|電話を切る|電話", "合う|気が合う|気"}
	if !slices.Equal(got, want) {
		t.Fatalf("rows %v, want %v", got, want)
	}
}

// German Wiktionary's lists: labels, templates and brackets dropped, a bare partner borrowing its neighbour's phrase,
// the German section only, names and other namespaces skipped, each phrase under its partner too when that is an
// entry.
func TestGermanFromWortkombinationen(t *testing.T) {
	got, report := build(t, "de", "testdata/dewiktionary-sample.xml")
	mustHave(t, got,
		[]string{
			"Entscheidung|Entscheidung treffen|treffen", "Entscheidung|Entscheidung tragen|tragen", "Entscheidung|falsche Entscheidung|falsche",
			"Kaffee|Kaffee trinken|trinken", "Kaffee|Tasse Kaffee|Tasse", "Frage|eine Frage beantworten|beantworten",
			"Hund|bissiger Hund|bissiger", "Angst|Angst machen|machen", "leer|leere Flasche|Flasche", "Geld|Geld verdienen|verdienen",
			"trinken|Kaffee trinken|Kaffee", "treffen|Entscheidung treffen|Entscheidung",
			"Wahl|eine Wahl treffen|treffen", "Wahl|eine freie Wahl|freie", "Wahl|eine geheime Wahl|geheime",
		},
		[]string{"Kaffee|Kaffee english|english", "Wilhelmshaven|in Wilhelmshaven wohnen|wohnen", "X|X y|y", "Wahl|eine Wahl schwere|schwere"})
	for _, r := range got {
		if strings.ContainsAny(r, "[]{}'()") {
			t.Errorf("markup left in %q", r)
		}
	}
	if !strings.Contains(report, "under the partner") {
		t.Errorf("report:\n%s", report)
	}
}

func TestRefusesBadArguments(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"build", "--language", "xx", "--input", "x", "--version", "2026-12-25", "--out", "x"},
		{"build", "--language", "de", "--input", "x", "--version", "today", "--out", "x"},
		{"build", "--language", "de", "--version", "2026-12-25", "--out", "x"},
	} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}
