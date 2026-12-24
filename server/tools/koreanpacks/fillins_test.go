package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	levelpkg "qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

const (
	sampleList         = "testdata/frequency/ko_full.txt"
	sampleListPin      = "testdata/frequency/pin.json"
	sampleStoplist     = "testdata/frequency/stoplist.tsv"
	sampleContractions = "testdata/frequency/contractions.tsv"
	sampleExtract      = "testdata/wiktionary/extract.jsonl"
	fillinsGold        = "testdata/golden-fillins"
)

// buildFillins builds the excerpt's krdict packs, then from them the
// Wiktionary fill-ins, ko-frequency and ko-levels as the korean-packs
// workflow does; it returns the krdict packs' directory, the directory of
// the others and the logs.
func buildFillins(t *testing.T) (string, string, string) {
	t.Helper()
	words, _ := buildSample(t)
	out := filepath.Join(t.TempDir(), "fillins")
	var log bytes.Buffer
	steps := [][]string{
		{"wiktionary", "--words", filepath.Join(words, idWords), "--extract", sampleExtract, "--version", "kaikki@2026-12-23", "--out", out},
		{"frequency", "--words", filepath.Join(words, idWords), "--words", filepath.Join(out, idWordsWikt), "--list", sampleList,
			"--list-pin", sampleListPin, "--stoplist", sampleStoplist, "--contractions", sampleContractions,
			"--meanings", filepath.Join(words, idMeaningEN), "--meanings", filepath.Join(out, idMeaningWikt), "--meanings", filepath.Join(words, idMeaningES),
			"--version", "frequencywords@525f9b5", "--out", out},
		{"levels", "--words", filepath.Join(words, idWords), "--frequency", filepath.Join(out, idFrequency), "--pin", samplePin,
			"--version", "krdict@42c0d01", "--out", out},
	}
	for _, args := range steps {
		if err := run(args, &log, &log); err != nil {
			t.Fatalf("%s: %v\n%s", args[0], err, log.String())
		}
	}
	return words, out, log.String()
}

// TestFillinsGolden: the excerpt's fill-ins, frequency and levels are
// testdata/golden-fillins, file for file (LICENSE apart, checked here).
func TestFillinsGolden(t *testing.T) {
	_, out, _ := buildFillins(t)
	compareGolden(t, out, fillinsGold)
	for id, want := range map[string]string{
		idWordsWikt: "Attribution-ShareAlike 4.0 International", idMeaningWikt: "Attribution-ShareAlike 4.0 International",
		idFrequency: "Attribution-ShareAlike 4.0 International", idLevels: "저작자표시-동일조건변경허락 2.0",
	} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), want) || !strings.Contains(string(b), "Applies to:") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
	for id, licence := range map[string]string{idWordsWikt: "CC BY-SA 4.0", idMeaningWikt: "CC BY-SA 4.0", idFrequency: "CC BY-SA 4.0", idLevels: "CC BY-SA 2.0 KR"} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		if p.Manifest.Language != "ko" || p.Manifest.License != licence {
			t.Errorf("%s manifest %+v", id, p.Manifest)
		}
	}
}

// The frequency rows: 학생이 counts for 학생 and the particle 이, 가요 for
// 가다 alone (the test contractions), the bare 가 for the verb (a beginner
// word before the particle of no level), 알렉스 is stopped, and 약실 comes
// from the Wiktionary words.
func TestFrequencyRows(t *testing.T) {
	_, out, _ := buildFillins(t)
	b, err := os.ReadFile(filepath.Join(out, idFrequency, "freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		cols := strings.Split(line, ",")
		got = append(got, cols[0]+"/"+cols[1])
	}
	want := []string{"이/", "가다/가다", "먹다/먹따", "학생/학쌩", "학교/학꾜", "가/", "배/배", "값/갑", "춥다/춥따", "듣다/듣따", "약실/약씰"}
	if !slices.Equal(got, want) {
		t.Errorf("rows\n got %v\nwant %v", got, want)
	}
	report, err := os.ReadFile(filepath.Join(out, "REPORT-frequency.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"kept out by the stoplist: 1 (알렉스 60)", "matched nothing: 1 텔레비전", "frequency-contractions.tsv: 1", "사랑해 70"} {
		if !strings.Contains(string(report), s) {
			t.Errorf("the report lacks %q:\n%s", s, report)
		}
	}
}

// The level and Top decks: with ko-words, ko-levels and ko-frequency
// installed, the server's imports (unchanged) give a Korean level scheme of
// four levels and a Top deck whose rows resolve to the ko-words entries; a
// row of a particle resolves to the particle, a level entry of 가 to the
// noun, as basicFirst orders them.
func TestKoreanDecks(t *testing.T) {
	words, out, _ := buildFillins(t)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, dir := range []string{filepath.Join(words, idWords), filepath.Join(out, idWordsWikt), filepath.Join(out, idMeaningWikt), filepath.Join(out, idFrequency)} {
		p, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if p.Manifest.ID == idFrequency {
			_, err = freq.Import(ctx, sqlDB, &p)
		} else {
			var res dict.Result
			res, err = dict.ImportLexicon(ctx, sqlDB, &p)
			if err == nil && res.Unknown != 0 {
				t.Errorf("%s: %d lines found no word", p.Manifest.ID, res.Unknown)
			}
		}
		if err != nil {
			t.Fatalf("import %s: %v", dir, err)
		}
	}
	lp, err := pack.LoadPack(filepath.Join(out, idLevels))
	if err != nil {
		t.Fatal(err)
	}
	res, err := levelpkg.Import(ctx, sqlDB, lp)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 0 {
		t.Errorf("level import skipped %v", res.Skipped)
	}
	schemes, err := levelpkg.List(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemes) != 1 || schemes[0].Language != "ko" || schemes[0].Unit != "word" {
		t.Fatalf("schemes %+v", schemes)
	}
	lx := lexicon.Store{DB: sqlDB}
	names := map[string]string{}
	for _, dir := range []string{filepath.Join(words, idWords), filepath.Join(out, idWordsWikt)} {
		for _, l := range readLines[dictLine](t, filepath.Join(dir, "dictionary.json")) {
			names[l.Key] = l.Written + "|" + strings.Join(l.POS, ",")
		}
	}
	written := func(ids []int64) []string {
		var ws []string
		for _, id := range ids {
			e, err := lx.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			ws = append(ws, names[e.Key])
		}
		return ws
	}
	counts := map[string]int{}
	for _, name := range levelNames {
		ids, err := levelpkg.EntryIDs(ctx, sqlDB, schemes[0].ID, name)
		if err != nil {
			t.Fatal(err)
		}
		counts[name] = len(ids)
		if name == levelNames[2] {
			if got := written(ids); !slices.Equal(got, []string{"먹다|verb"}) {
				t.Errorf("%s = %v", name, got)
			}
		}
	}
	// each homonym is its own entry (배 the belly, the boat and the pear): 17 beginner words, and the advanced 배
	// homonyms in the rest, not among the most frequent (the frequency is the beginner 배's)
	if counts[levelNames[0]] != 17 || counts[levelNames[3]] != 4 {
		t.Errorf("level sizes %v", counts)
	}
	fs := freq.Store{DB: sqlDB}
	packs, err := fs.Packs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ko *freq.PackInfo
	for i := range packs {
		if packs[i].PackID == idFrequency && packs[i].Language == "ko" {
			ko = &packs[i]
		}
	}
	if ko == nil {
		t.Fatalf("no ko frequency pack in %+v", packs)
	}
	top, err := fs.Top(ctx, freq.StarterResolver{Lexicon: lx}, *ko, 500)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, e := range top {
		ids = append(ids, e.EntryID)
	}
	want := []string{"이|particle", "가다|verb", "먹다|verb", "학생|noun", "학교|noun", "가|particle", "배|noun", "값|noun", "춥다|adjective", "듣다|verb", "약실|noun"}
	if got := written(ids); !slices.Equal(got, want) {
		t.Errorf("Top 500\n got %v\nwant %v", got, want)
	}
}

// TestFrequencyPin: a changed list is refused, and the committed pin is the
// real list's, as docs/sources.md records it.
func TestFrequencyPin(t *testing.T) {
	b, err := os.ReadFile(sampleList)
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(t.TempDir(), "ko_full.txt")
	if err := os.WriteFile(list, append(b, "학생 1\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	words, _ := buildSample(t)
	err = run([]string{"frequency", "--words", filepath.Join(words, idWords), "--list", list, "--list-pin", sampleListPin,
		"--stoplist", "", "--contractions", "", "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "the pin says") {
		t.Errorf("a changed list: %v, want the pin to refuse it", err)
	}
	p, err := checkListPin("frequency-pin.json", sampleList)
	if err == nil || p.Commit != "525f9b560de45753a5ea01069454e72e9aa541c6" || p.Bytes != 10946004 ||
		p.SHA256 != "a6495622eb095d1d4cf6e934199a5cb674fbba7d8179525e273e9fcd0d4ac325" {
		t.Errorf("frequency-pin.json = %+v, %v", p, err)
	}
}

// The committed stoplist and contractions parse, and every word a
// contraction names is a ko-words headword (checked on the real export by
// the workflow; here the file's shape).
func TestFrequencyFiles(t *testing.T) {
	if _, err := readStoplist("frequency-stoplist.tsv"); err != nil {
		t.Error(err)
	}
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, body := range []string{"알렉스\n", "알렉스\tname\n알렉스\tagain\n", "\treason\n"} {
		if _, err := readStoplist(write("stop.tsv", body)); err == nil {
			t.Errorf("stoplist %q: no error", body)
		}
	}
	lx := newWordLexicon()
	lx.add([]dictLine{
		{Written: "것", Key: "k1", Kind: "word", POS: []string{"bound noun"}, Readings: []dictReading{{readingPron, "걷"}}},
		{Written: "은", Key: "k2", Kind: "word", POS: []string{"particle"}},
	})
	r, err := lx.readContractions(write("c.tsv", "# comment\n건\t것 은\n"))
	if err != nil || len(r["건"].particles) != 1 {
		t.Errorf("contractions = %+v, %v", r, err)
	}
	for _, body := range []string{"건\n", "건\t것\n건\t것\n", "건\t없다\n", "건\t것 없다\n"} {
		if _, err := lx.readContractions(write("c.tsv", body)); err == nil {
			t.Errorf("contractions %q: no error", body)
		}
	}
	// The committed file only names words the excerpt lacks; its shape is read
	// against a lexicon of every word it names.
	b, err := os.ReadFile("frequency-contractions.tsv")
	if err != nil {
		t.Fatal(err)
	}
	all := newWordLexicon()
	seen := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 2 {
			t.Fatalf("frequency-contractions.tsv: %q", line)
		}
		for _, w := range strings.Fields(cols[1]) {
			if !seen[w] {
				seen[w] = true
				all.add([]dictLine{{Written: w, Key: w, Kind: "word", POS: []string{"noun"}, Readings: []dictReading{{readingPron, w}}}})
			}
		}
	}
	if _, err := all.readContractions("frequency-contractions.tsv"); err != nil {
		t.Error(err)
	}
}

// TestWiktionaryWords: what the extract's lines became: the word krdict has
// (학생), the one-syllable noun, the name, the pointer-only and the other
// language's lines are left out; two etymologies merge; the coarse sense goes
// last with its label.
func TestWiktionaryWords(t *testing.T) {
	_, out, _ := buildFillins(t)
	got := readLines[glossLine](t, filepath.Join(out, idMeaningWikt, "glosses.json"))
	var words []string
	for _, g := range got {
		words = append(words, g.Word)
		if g.Word == "씹새끼" && (len(g.Senses) != 2 || !strings.HasPrefix(g.Senses[1][0], "(vulgar, offensive) ")) {
			t.Errorf("coarse sense not last: %+v", g)
		}
		if g.Word == "약실" && len(g.Senses) != 3 {
			t.Errorf("etymologies not merged: %+v", g)
		}
	}
	if !slices.Equal(words, []string{"약실", "씹새끼", "쩔다", "요컨대"}) {
		t.Errorf("words %v", words)
	}
	p, err := pack.LoadPack(filepath.Join(out, idMeaningWikt))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Manifest.RudeLabels {
		t.Error("enwiktionary-ko-en: rudeLabels not set")
	}
}
