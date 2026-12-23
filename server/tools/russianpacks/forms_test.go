package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

const (
	sampleOC        = "testdata/opencorpora/dict.opcorpora.xml"
	sampleStatement = "testdata/opencorpora/statement.html"
	sampleBySA3     = "testdata/opencorpora/by-sa-3.0.txt"
)

// buildFormsSample builds the sample's ru-words and ru-words-wiktionary,
// then ru-forms from them with the extra flags; it returns the output
// directory and the log.
func buildFormsSample(t *testing.T, extra ...string) (string, string) {
	t.Helper()
	words, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	out := filepath.Join(t.TempDir(), "forms")
	var log bytes.Buffer
	args := append([]string{"forms", "--words", filepath.Join(words, idWords), "--words", filepath.Join(words, idWordsWikt),
		"--version", "openrussian@50e210c", "--out", out}, extra...)
	if err := run(args, &log); err != nil {
		t.Fatalf("forms: %v\n%s", err, log.String())
	}
	return out, log.String()
}

// formsTSV is the pack's forms.tsv.gz, uncompressed.
func formsTSV(t *testing.T, dir string) string {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, idForms, lemmaforms.FileGz))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestFormsGolden: ru-forms of the sample with the OpenCorpora sample is
// testdata/golden-forms (forms.tsv uncompressed; -update rewrites it).
func TestFormsGolden(t *testing.T) {
	out, _ := buildFormsSample(t, "--opencorpora", sampleOC, "--opencorpora-statement", sampleStatement, "--by-sa-3", sampleBySA3)
	got := map[string][]byte{"forms.tsv": []byte(formsTSV(t, out))}
	for _, name := range []string{"manifest.json", "ATTRIBUTION.md"} {
		b, err := os.ReadFile(filepath.Join(out, idForms, name))
		if err != nil {
			t.Fatal(err)
		}
		got[name] = b
	}
	b, err := os.ReadFile(filepath.Join(out, "REPORT-forms.md"))
	if err != nil {
		t.Fatal(err)
	}
	got["REPORT-forms.md"] = b
	golden := "testdata/golden-forms"
	for name, b := range got {
		path := filepath.Join(golden, name)
		if *update {
			if err := os.MkdirAll(golden, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, b, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(b, want) {
			t.Errorf("%s differs from the golden file (%v; run with -update after a deliberate change, and read the diff)", name, err)
		}
	}
	lic, err := os.ReadFile(filepath.Join(out, idForms, "LICENSE"))
	if err != nil || !strings.Contains(string(lic), "Attribution-ShareAlike 4.0 International") || !strings.Contains(string(lic), "Attribution-ShareAlike 3.0 Unported") {
		t.Errorf("LICENSE carries both legal codes: %v", err)
	}
}

// The rows of the sample: the tables in OpenCorpora's grammeme names, the
// word itself where no cell gives it, stress where the cell has it;
// OpenCorpora's forms filed under the infinitive or the full adjective, a
// proper name with its capital, pronoun-adjectives as other words, and what
// OpenRussian gives already left out.
func TestFormsRows(t *testing.T) {
	out, report := buildFormsSample(t, "--opencorpora", sampleOC, "--opencorpora-statement", sampleStatement, "--by-sa-3", sampleBySA3)
	tsv := formsTSV(t, out)
	lines := strings.Split(strings.TrimSuffix(tsv, "\n"), "\n")
	for _, want := range []string{
		"людьми\tчеловек\tnoun\tNOUN,ablt,plur\tлюдьми́",
		"дети\tребёнок\tnoun\tNOUN,nomn,plur\tде́ти",
		"идти\tидти\tverb\tINFN\tидти́",
		"шёл\tидти\tverb\tVERB,past,masc,sing",
		"пошла\tпойти\tverb\tVERB,past,femn,sing\tпошла́",
		"лучше\tхороший\tadjective\tCOMP\tлу́чше",
		"кофе\tкофе\tnoun\tNOUN\tко́фе",
		"шла\tидти\tverb\tVERB,past,femn,sing",
		"идущая\tидти\tverb\tPRTF,femn,sing,nomn",
		"получше\tхороший\tadjective\tCOMP,Cmp2",
		"хороша\tхороший\tadjective\tADJS,femn,sing\tхороша́",
		"моего\tмой\tother\tADJF,masc,sing,gent",
		"Москвы\tМосква\tnoun\tNOUN,sing,gent",
		"ежами\tёж\tnoun\tNOUN,plur,ablt",
		"человече\tчеловек\tnoun\tNOUN,sing,voct",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("no line %q", want)
		}
	}
	// OpenRussian gives шла and человека already; хорошо is linked by a type that files nothing.
	for _, unwanted := range []string{"человека\tчеловек\tnoun\tNOUN,sing,gent", "шла\tидти\tverb\tVERB,femn", "бежим", "т.е.", "хорошо\tхороший\tadjective\tADVB"} {
		if strings.Contains(tsv, unwanted) {
			t.Errorf("a line with %q", unwanted)
		}
	}
	for _, want := range []string{"revision 417150", "rows the words packs give already (form, lemma and part of speech): 11",
		"a verb form without its infinitive, or no part of speech: 1 (бежим)", "not one word of letters: 1 (т.е.)"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// A licence statement that is not CC BY-SA leaves OpenCorpora out (R0.2):
// the pack holds OpenRussian's forms alone and the report says so.
func TestFormsWithoutBySAStatement(t *testing.T) {
	out, report := buildFormsSample(t, "--opencorpora", sampleOC, "--opencorpora-statement", "testdata/opencorpora/statement-other.html", "--by-sa-3", sampleBySA3)
	if !strings.Contains(report, "**left out**") || strings.Contains(formsTSV(t, out), "\tёж\t") {
		t.Errorf("OpenCorpora was not left out:\n%s", report)
	}
	m, err := os.ReadFile(filepath.Join(out, idForms, "manifest.json"))
	if err != nil || strings.Contains(string(m), "opencorpora.org") || strings.Contains(string(m), "opencorpora@") {
		t.Errorf("manifest names OpenCorpora: %s (%v)", m, err)
	}
	lic, err := os.ReadFile(filepath.Join(out, idForms, "LICENSE"))
	if err != nil || strings.Contains(string(lic), "3.0") {
		t.Errorf("LICENSE carries the 3.0 legal code without OpenCorpora (%v)", err)
	}
}

// The built packs install, and a lookup of an inflected word of the sample
// leads to its lemma through them: людьми to человек, шла to идти.
func TestFormsInstallAndLookUp(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	words, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	out := filepath.Join(t.TempDir(), "forms")
	var log bytes.Buffer
	if err := run([]string{"forms", "--words", filepath.Join(words, idWords), "--words", filepath.Join(words, idWordsWikt), "--version", "v", "--out", out,
		"--opencorpora", sampleOC, "--opencorpora-statement", sampleStatement, "--by-sa-3", sampleBySA3}, &log); err != nil {
		t.Fatal(err)
	}
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, dir := range []string{filepath.Join(words, idWords), filepath.Join(words, idWordsWikt), filepath.Join(words, idMeaningEN)} {
		p, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(filepath.Join(out, idForms))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lemmaforms.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	svc := lookup.Service{Lexicon: lexicon.Store{DB: sqlDB}, Freq: freq.Store{DB: sqlDB}, DB: sqlDB}
	for text, want := range map[string]string{"людьми": "человек", "шла": "идти", "Лучше": "хороший", "пошел": "пойти"} {
		rs, err := svc.Lookup(ctx, "ru", text, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(rs) == 0 || rs[0].Term != want || len(rs[0].Reasons) != 1 {
			t.Errorf("Lookup(%s) = %+v, want %s first, with its form named", text, rs, want)
		}
	}
}

// The statement check reads a link to the licence by its host and path only.
func TestLinksBySA3(t *testing.T) {
	for page, want := range map[string]bool{
		`<a href="https://creativecommons.org/licenses/by-sa/3.0/deed.ru">x</a>`:      true,
		`<a href='http://www.creativecommons.org/licenses/by-sa/3.0'>x</a>`:           true,
		`<a href="https://creativecommons.org.example/licenses/by-sa/3.0/">x</a>`:     false,
		`<a href="https://example.org/creativecommons.org/licenses/by-sa/3.0/">x</a>`: false,
		`<a href="https://creativecommons.org/licenses/by-nc-sa/3.0/">x</a>`:          false,
		`<a href="https://creativecommons.org/licenses/by-sa/3.01/">x</a>`:            false,
		`<p>https://creativecommons.org/licenses/by-sa/3.0/ (not a link)</p>`:         false,
	} {
		if got := linksBySA3(page); got != want {
			t.Errorf("linksBySA3(%s) = %v, want %v", page, got, want)
		}
	}
}
