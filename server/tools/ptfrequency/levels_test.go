package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

const (
	sampleFrequency  = "testdata/golden/pt-frequency"
	samplePlacements = "testdata/levels-placements.tsv"
	levelsGold       = "testdata/golden-levels"
)

// buildLevelsSample builds pt-levels from the test pt-words, the golden
// pt-frequency and the given placements, with B1 and B2 sizes of 4 and 3.
func buildLevelsSample(t *testing.T, placements string, extra ...string) (string, string) {
	t.Helper()
	out := t.TempDir()
	var log bytes.Buffer
	args := append([]string{"levels", "--words", "testdata/pt-words", "--frequency", sampleFrequency, "--placements", placements,
		"--brazilian", "testdata/brazilian.tsv", "--b1", "4", "--b2", "3", "--version", "test", "--out", out}, extra...)
	if err := run(args, &log); err != nil {
		t.Fatalf("levels: %v\n%s", err, log.String())
	}
	return out, log.String()
}

// TestLevelsGolden: the sample's pt-levels is testdata/golden-levels, file
// for file (LICENSE apart), and its manifest says the levels are estimated.
func TestLevelsGolden(t *testing.T) {
	out, _ := buildLevelsSample(t, samplePlacements)
	for _, rel := range []string{"REPORT-levels.md", portuguese.levelsPack + "/manifest.json", portuguese.levelsPack + "/levels.json", portuguese.levelsPack + "/ATTRIBUTION.md"} {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(levelsGold, rel)
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (go test ./tools/ptfrequency -update after a deliberate change)", rel, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file (go test ./tools/ptfrequency -update after a deliberate change):\n%s", rel, got)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, portuguese.levelsPack, "LICENSE"))
	if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
		t.Errorf("LICENSE: %v", err)
	}
	p, err := pack.LoadPack(filepath.Join(out, portuguese.levelsPack))
	if err != nil {
		t.Fatal(err)
	}
	m := p.Manifest
	if m.Type != pack.TypeLevels || m.Language != "pt" || m.GlossLanguage != "" || m.License != "CC BY-SA 4.0" ||
		!strings.Contains(m.Name, "estimated") || !strings.Contains(m.Name, "not official Camões levels") ||
		!strings.Contains(m.Notice, "not the official Camões / CAPLE levels") || !strings.Contains(m.Notice, "not yet by a person") ||
		!strings.Contains(m.Notice, "holds 15 words") {
		t.Errorf("manifest = %+v", m)
	}
}

// levelWords reads the built levels.json as level name -> forms, in order.
func levelWords(t *testing.T, dir string) map[string][]string {
	t.Helper()
	f, err := os.ReadFile(filepath.Join(dir, portuguese.levelsPack, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lj struct {
		Unit   string
		Levels []struct {
			Name    string
			Entries []levelsEntry
		}
	}
	if err := json.Unmarshal(f, &lj); err != nil {
		t.Fatal(err)
	}
	if lj.Unit != "word" {
		t.Errorf("unit %q", lj.Unit)
	}
	out := map[string][]string{}
	var names []string
	for _, l := range lj.Levels {
		names = append(names, l.Name)
		out[l.Name] = []string{}
		for _, e := range l.Entries {
			if e.Reading != "" {
				t.Errorf("%s: %q has the reading %q, want none", l.Name, e.Form, e.Reading)
			}
			out[l.Name] = append(out[l.Name], e.Form)
		}
	}
	if !slices.Equal(names, levelDeckNames) {
		t.Errorf("levels %v, want %v", names, levelDeckNames)
	}
	return out
}

// The levels: A1 and A2 are the placements alone; B1 and B2 take their
// placements and then the most frequent taught words no line names, up to
// their sizes; each level is ordered by rank, unranked words last. The
// placements naming a pre-1990 spelling, a Brazilian word (by pt-words or by
// brazilian.tsv) or no word are refused and reported.
func TestLevelsPlacement(t *testing.T) {
	out, report := buildLevelsSample(t, samplePlacements)
	got := levelWords(t, out)
	want := map[string][]string{
		"≈ A1": {"que", "não", "comboio", "autocarro", "casa"},
		"≈ A2": {"ótimo", "fazer", "pato"},
		"≈ B1": {"para", "deixar", "ação", "chamar"},
		"≈ B2": {"parar", "dar", "colher"},
	}
	for _, name := range levelDeckNames {
		if !slices.Equal(got[name], want[name]) {
			t.Errorf("%s = %v, want %v", name, got[name], want[name])
		}
	}
	for _, s := range []string{
		"- placed by hand: 9 (A1 5, A2 3, B1 1, B2 0); kept out of every level: 1 (doutor)",
		"- refused, a Brazilian word or a spelling from before 1990 in pt-words: 2 (óptimo A2, ônibus A1)",
		"- refused, a Brazilian word of brazilian.tsv: 1 (cadê A1)",
		"- no word of pt-words: 1 (livro A1)",
		"- B1: 3 by frequency (ranks 3–6)",
		"- B2: 3 by frequency (ranks 7–12)",
		"- transport: A1 2",
		"- not taught (Brazilian or pre-1990 in pt-words), passed over: 1 (trem)",
	} {
		if !strings.Contains(report, s) {
			t.Errorf("the report lacks %q:\n%s", s, report)
		}
	}
}

// Brazilian words and pre-1990 spellings never get a level, whatever the
// sizes: trem and ônibus (BR), óptimo and acção (pre1990), and cadê
// (brazilian.tsv), even when every frequency row fits; names stay out too.
func TestLevelsNeverBrazilian(t *testing.T) {
	out, _ := buildLevelsSample(t, samplePlacements, "--b1", "1000", "--b2", "1000")
	got := levelWords(t, out)
	var all []string
	for _, ws := range got {
		all = append(all, ws...)
	}
	for _, w := range []string{"trem", "ônibus", "óptimo", "acção", "cadê", "Maria", "Rosa", "doutor"} {
		if slices.Contains(all, w) {
			t.Errorf("%s has a level: %v", w, got)
		}
	}
	for _, w := range []string{"ver", "colher", "pôr", "guarda-chuva", "pacto"} {
		if !slices.Contains(got["≈ B1"], w) {
			t.Errorf("B1 lacks %s: %v", w, got["≈ B1"])
		}
	}
}

// The level decks: with pt-words and pt-levels installed, the server's level
// import (unchanged) gives a Portuguese scheme whose levels hold the pt-words
// entries, every form resolved; colher (verb and noun) is one card.
func TestLevelsImport(t *testing.T) {
	out, _ := buildLevelsSample(t, samplePlacements, "--b2", "6")
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	p, err := pack.LoadPack("testdata/pt-words")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
		t.Fatal(err)
	}
	lp, err := pack.LoadPack(filepath.Join(out, portuguese.levelsPack))
	if err != nil {
		t.Fatal(err)
	}
	res, err := levels.Import(ctx, sqlDB, lp)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 0 || res.Derived != 0 || res.Levels != 4 {
		t.Errorf("import: %+v", res)
	}
	schemes, err := levels.List(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemes) != 1 || schemes[0].Language != "pt" || schemes[0].Name != portuguese.levelsName || schemes[0].Unit != "word" {
		t.Fatalf("schemes %+v", schemes)
	}
	lx := lexicon.Store{DB: sqlDB}
	got := map[string][]string{}
	for _, name := range levelDeckNames {
		ids, err := levels.EntryIDs(ctx, sqlDB, schemes[0].ID, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			e, err := lx.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			got[name] = append(got[name], e.Key)
		}
		slices.Sort(got[name])
	}
	want := map[string][]string{
		"≈ A1": {"autocarro|noun", "casa|noun", "comboio|noun", "não|adv", "que|pron"},
		"≈ A2": {"fazer|verb", "pato|noun", "ótimo|adj"},
		"≈ B1": {"ação|noun", "chamar|verb", "deixar|verb", "para|prep"},
		"≈ B2": {"colher|verb", "dar|verb", "pacto|noun", "parar|verb", "rosa|noun", "ver|verb"},
	}
	for _, name := range levelDeckNames {
		if !slices.Equal(got[name], want[name]) {
			t.Errorf("%s = %v, want %v", name, got[name], want[name])
		}
	}
}

// The inputs are checked: pt-frequency must be that pack, its freq.csv well
// formed; the placements file has three columns, a known level and each word
// once; the sizes are positive.
func TestLevelsBadInputs(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ name, body, want string }{
		{"columns", "que\tA1\n", "want the word, the level"},
		{"level", "que\tC1\tx\n", `level "C1"`},
		{"twice", "que\tA1\tx\nque\tA2\ty\n", "on line 1 too"},
		{"long", strings.Repeat("a", 201) + "\tA1\tx\n", "over 200 bytes"},
	} {
		p := filepath.Join(dir, tc.name+".tsv")
		if err := os.WriteFile(p, []byte(tc.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readPlacements(p); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
	for _, tc := range []struct{ name, body, want string }{
		{"header", "word,reading,rank\nque,,1\n", "the header"},
		{"rank", "term,reading,rank\nque,,x\n", `rank "x"`},
		{"order", "term,reading,rank\nque,,2\nnão,,1\n", "not in rank order"},
		{"fields", "term,reading,rank\nque,1\n", "wrong number of fields"},
		{"utf8", "term,reading,rank\n\xff,,1\n", "not UTF-8"},
	} {
		if _, err := readFrequencyRows(strings.NewReader(tc.body)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
	freq := filepath.Join(dir, "freq")
	if err := os.MkdirAll(freq, 0o755); err != nil {
		t.Fatal(err)
	}
	m, err := os.ReadFile(filepath.Join(sampleFrequency, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(freq, "manifest.json"), bytes.Replace(m, []byte(`"pt-frequency"`), []byte(`"ru-frequency"`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(freq, "freq.csv"), []byte("term,reading,rank\nque,,1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	levelsRun := func(extra ...string) error {
		args := append([]string{"levels", "--words", "testdata/pt-words", "--frequency", sampleFrequency, "--placements", samplePlacements,
			"--brazilian", "testdata/brazilian.tsv", "--version", "v", "--out", t.TempDir()}, extra...)
		return run(args, &bytes.Buffer{})
	}
	if err := levelsRun("--frequency", freq); err == nil || !strings.Contains(err.Error(), "not a pt-frequency pack") {
		t.Errorf("another pack: %v", err)
	}
	if err := levelsRun("--b1", "0"); err == nil || !strings.Contains(err.Error(), "--b1 and --b2") {
		t.Errorf("a zero size: %v", err)
	}
	if err := run([]string{"levels", "--words", "x"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "levels needs") {
		t.Errorf("missing flags: %v", err)
	}
}

// keptSpellings are words the automatic pre-1990 rule could change but that
// Portugal writes today: a c or p it could drop (ruling P1.5; the pt-frequency
// review: facto, contacto, secção, pacto stay), and, since #741 taught the rule
// the hyphens the agreement dropped, a compound that keeps its hyphens
// (cor-de-rosa, one of the agreement's named exceptions; languages/diacritics.json).
var keptSpellings = []string{"facto", "contacto", "pacto", "secção", "cor-de-rosa"}

// TestCommittedPlacements reads levels-placements.tsv: it places at least
// 400 words at A1 and 500 at A2 (the teachers' full lists), and no line
// places a word brazilian.tsv names, an older spelling spellings.tsv leads
// to another word, or a word whose silent c or p or whose hyphen the 1990
// agreement dropped.
func TestCommittedPlacements(t *testing.T) {
	ps, err := readPlacements("levels-placements.tsv")
	if err != nil {
		t.Fatal(err)
	}
	br, err := readBrazilian("brazilian.tsv")
	if err != nil {
		t.Fatal(err)
	}
	sp, err := readSpellings("spellings.tsv")
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]int{}
	for _, p := range ps {
		by[p.level]++
		if p.level == removeLevel {
			continue
		}
		if _, ok := br[p.word]; ok {
			t.Errorf("line %d places %s, a Brazilian word (brazilian.tsv)", p.line, p.word)
		}
		if to, ok := sp[strings.ToLower(p.word)]; ok && strings.Split(to, "|")[0] != p.word {
			t.Errorf("line %d places %s, an older spelling (spellings.tsv)", p.line, p.word)
		}
		if len(lang.CurrentSpellings("pt", strings.ToLower(p.word))) > 0 && !slices.Contains(keptSpellings, p.word) {
			t.Errorf("line %d places %s, which may keep a c, p or hyphen the 1990 agreement dropped (or add it to keptSpellings after review)", p.line, p.word)
		}
	}
	if by["A1"] < 400 || by["A2"] < 500 {
		t.Errorf("levels-placements.tsv: %v, want the full A1 and A2 lists", by)
	}
}

// FuzzFrequencyRows feeds arbitrary text to the freq.csv reader: it must
// never panic, and the rows it gives are in rank order.
func FuzzFrequencyRows(f *testing.F) {
	b, err := os.ReadFile(filepath.Join(sampleFrequency, "freq.csv"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(b))
	f.Add("term,reading,rank\n\"a\nb\",,1\nc,,1\n")
	f.Fuzz(func(t *testing.T, s string) {
		rows, err := readFrequencyRows(strings.NewReader(s))
		if err != nil {
			return
		}
		for i := 1; i < len(rows); i++ {
			if rows[i].rank < rows[i-1].rank {
				t.Fatalf("rows out of order: %+v", rows)
			}
		}
	})
}
