package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// glossesOf reads a meaning pack's first glosses by key.
func glossesOf(t *testing.T, out, id string) map[string][]string {
	t.Helper()
	m := map[string][]string{}
	for k, ss := range meaningsOf(t, out, id) {
		for _, s := range ss {
			m[k] = append(m[k], s[0])
		}
	}
	return m
}

// TestFillFromTranslations (#742, REVIEW.md "P4"): a word with no German (English) meaning takes the German (English)
// words whose translation table lists it, by the teachers' decisions D1–D23.
func TestFillFromTranslations(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	de := glossesOf(t, out, idMeaningDE)
	en := glossesOf(t, out, idMeaningEN)
	for _, c := range []struct {
		name string
		pack map[string][]string
		key  string
		want []string
	}{
		{"own meanings kept (P4.1)", de, "casa|noun", []string{"Haus"}},
		{"Portugal qualifier; the first sense of a one-entry word bare (Starter Q1)", de, "comboio|noun", []string{"(Portugal) Zug"}},
		{"check word whose first meaning is not offered: held (trem: Satz, second real build)", de, "trem|noun", nil},
		{"one sense, no gloss", de, "pequeno-almoço|noun", []string{"(Portugal) Frühstück"}},
		{"Brazilian word", de, "celular|noun", []string{"(Brasilien) Handy"}},
		{"another part of speech", de, "celular|adjective", nil},
		{"line names every sense: no gloss", de, "bom|adjective", []string{"gut"}},
		{"longest table first; the first sense bare, not annehmen (entgegennehmen) (Starter Q1)", de, "aceitar|verb", []string{"annehmen", "akzeptieren"}},
		{"through another spelling (D8)", de, "bebé|noun", []string{"Baby"}},
		{"rude word: every meaning labelled, rude German first (D1)", de, "merda|noun",
			[]string{"(vulgär) Scheiße", "(vulgär) Scheiße (etwas sehr Schlechtes)", "(vulgär) Kot"}},
		{"rude German word on a word that is not: dropped (D1); a verb impersonal in every sense kept", de, "chover|verb", []string{"regnen"}},
		{"homographs take none", de, "sede|noun", []string{"Durst"}},
		{"article of an entry without one gender; another gender dropped (D13)", de, "capital|noun", []string{"(a capital) Hauptstadt", "(o capital) Kapital"}},
		{"another gender dropped (D13)", de, "ação|noun", []string{"Aktion"}},
		{"sich (D19); an impersonal German verb dropped", de, "haver|verb", []string{"sich ereignen"}},
		{"veraltet dropped, veraltend and Austrian after (D20)", de, "ótimo|adjective", []string{"optimal", "vortrefflich", "leiwand (österreichisch, umgangssprachlich)"}},
		{"check word (D10)", de, "fato|noun", []string{"(Portugal) Anzug", "(Brasilien) Tatsache"}},
		{"only Brazilian meanings held (D7)", de, "setor|noun", nil},
		{"homograph with no usable gloss (D16)", de, "contacto|noun", nil},
		{"table still to be checked (D14)", de, "guarda-chuva|noun", []string{"Regenschirm"}},
		{"English Portugal qualifier", en, "bica|noun", []string{"(Portugal) espresso"}},
		{"English sense gloss", en, "saudade|noun", []string{"longing (strong desire)", "nostalgia"}},
		{"English verb with to (D21)", en, "petiscar|verb", []string{"to nibble"}},
		{"English own meanings kept", en, "casa|noun", []string{"house", "home"}},
	} {
		if got := c.pack[c.key]; !slices.Equal(got, c.want) {
			t.Errorf("%s: %s: %q, want %q", c.name, c.key, got, c.want)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, "filled.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		filledHeader,
		"filled\tenwiktionary-pt-en\tsaudade|noun\tsaudade\tlonging (strong desire) | nostalgia\tSehnsucht | Wehmut",
		"held: only Brazilian meanings\tdewiktionary-pt-de\tsetor|noun\tsetor\tSektor\tsector",
		"dropped: rude word on a word that is not\tdewiktionary-pt-de\tchover|verb\tchover\tpissen (stark regnen)\t(impersonal) to rain",
		"dropped: Portugal line on a Brazilian word\tdewiktionary-pt-de\tcelular|noun\tcelular\tMobiltelefon\t(Brazil) mobile phone; cell phone",
		"dropped: another gender\tdewiktionary-pt-de\tação|noun\tação\tHandlung (o)\taction; act | share (unit of stock)",
		"dropped: homograph with no gloss\tdewiktionary-pt-de\tcontacto|noun\tcontacto\tKontakt\tcontact",
		// German Wiktionary's Durst names thirst beside sede: sede|noun, which has meanings (TestHomographsByEnglish).
		"not filled: two entries\tenwiktionary-pt-en\tsede|noun sede|noun|2\tsede\t\tsede|noun: Durst | sede|noun|2: Sitz",
		"dropped: impersonal German verb\tdewiktionary-pt-de\thaver|verb\thaver\tgeben\t(impersonal) there to be | (auxiliary, literary) to have",
	} {
		if !strings.Contains(string(b), line+"\n") {
			t.Errorf("filled.tsv lacks %q:\n%s", line, b)
		}
	}
	if strings.Contains(string(b), "casa|noun") {
		t.Errorf("filled.tsv lists casa, which has meanings of its own")
	}
	attr, err := os.ReadFile(filepath.Join(out, idMeaningDE, "ATTRIBUTION.md"))
	if err != nil || !strings.Contains(string(attr), "from the German word's translations") {
		t.Errorf("ATTRIBUTION.md does not credit the German word's translations: %v\n%s", err, attr)
	}
}

// TestFillCheckWordHeld (D10): a check word none of whose first meanings the tables give is not filled, and listed.
func TestFillCheckWordHeld(t *testing.T) {
	checks := filepath.Join(t.TempDir(), "checks.tsv")
	if err := os.WriteFile(checks, []byte("lang\tword\tfirst\tbrazil\tdrop\treason\nde\tbom\tschön\t\t\ta test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	if err := run([]string{"build", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "v", "--out", out, "--overrides", sampleOverrides, "--gloss-overrides", "", "--ipa-overrides", "", "--grammar-overrides", "",
		"--dewikt-de", sampleDEDE, "--fill-checks", checks}, &log); err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	de := glossesOf(t, out, idMeaningDE)
	if got := de["bom|adjective"]; got != nil {
		t.Errorf("bom filled with %q", got)
	}
	// The table line's Brazil qualifier (trem is a check word in the committed file).
	if got, want := de["trem|noun"], []string{"(Brasilien) Zug"}; !slices.Equal(got, want) {
		t.Errorf("Brazil qualifier: trem|noun: %q, want %q", got, want)
	}
	b, _ := os.ReadFile(filepath.Join(out, "filled.tsv"))
	if !strings.Contains(string(b), "held: check word\tdewiktionary-pt-de\tbom|adjective\tbom\tgut\tgood\n") {
		t.Errorf("filled.tsv:\n%s", b)
	}
}

// TestFillCap (D23): at most five meanings, and a rude one keeps the last place rather than vanish.
func TestFillCap(t *testing.T) {
	lx := newLexicon()
	l := &lemma{word: "x", pos: "noun", key: "x|noun"}
	lx.push(l)
	f := newFiller(lx, "de", nil)
	for i, g := range []string{"A", "B", "C", "D", "E", "F"} {
		f.cands[l] = append(f.cands[l], fillCand{gloss: g, base: g, lineReg: -1, headReg: -1, weight: 10 - i})
	}
	f.cands[l] = append(f.cands[l], fillCand{gloss: "R", base: "R", lineReg: -1, headReg: 1, weight: 1})
	f.order = []*lemma{l}
	f.apply()
	var got []string
	for _, s := range l.de {
		got = append(got, s.gloss)
	}
	if want := []string{"A", "B", "C", "D", "(vulgär) R"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestFillOptional: without the two extracts the meaning packs hold only the Portuguese entries' meanings, and no
// filled.tsv is written.
func TestFillOptional(t *testing.T) {
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	if err := run([]string{"build", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "v", "--out", out, "--overrides", sampleOverrides, "--gloss-overrides", "", "--ipa-overrides", "", "--grammar-overrides", ""}, &log); err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	if got := glossesOf(t, out, idMeaningDE)["feliz|adjective"]; got != nil {
		t.Errorf("feliz has German meanings %q without the fill", got)
	}
	if _, err := os.Stat(filepath.Join(out, "filled.tsv")); !os.IsNotExist(err) {
		t.Errorf("filled.tsv written without the fill: %v", err)
	}
}

// TestFillRefusesAnotherExtract: the fill stops on an extract with no entry of its language with a Portuguese
// translation (the Portuguese entries' extract given by mistake).
func TestFillRefusesAnotherExtract(t *testing.T) {
	var log bytes.Buffer
	err := run([]string{"build", "--enwikt", sampleEN, "--dewikt", sampleDE, "--version", "v", "--out", t.TempDir(), "--overrides", sampleOverrides, "--gloss-overrides", "", "--ipa-overrides", "", "--grammar-overrides", "",
		"--dewikt-de", sampleDE, "--fill-checks", "fill-checks.tsv"}, &log)
	if err == nil || !strings.Contains(err.Error(), "German Wiktionary's German entries") {
		t.Fatalf("err = %v", err)
	}
}

// TestCoverage: coverage counts the most frequent taught words with a meaning per pair before and after the fill, and
// lists the rest in gaps.tsv; Brazilian words and other spellings are not counted.
func TestCoverage(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	freq := filepath.Join(out, "pt-frequency")
	if err := os.MkdirAll(freq, 0o755); err != nil {
		t.Fatal(err)
	}
	// casa (meanings of its own), ônibus (Brazilian: not counted), feliz (filled in German), do (no meaning in German),
	// acção (an old spelling: not counted), saudade (German of its own, English filled), haver (no German).
	csv := "term,reading,rank\ncasa,,1\nônibus,,2\nfeliz,,3\ndo,,4\nacção,,5\nsaudade,,6\nhaver,,7\n"
	if err := os.WriteFile(filepath.Join(freq, "freq.csv"), []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if err := run([]string{"coverage", "--packs", out, "--filled", filepath.Join(out, "filled.tsv"), "--top", "4"}, &log); err != nil {
		t.Fatalf("coverage: %v\n%s", err, log.String())
	}
	report, err := os.ReadFile(filepath.Join(out, "REPORT-coverage.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{
		"| enwiktionary-pt-en | 3 (75.0 %) | 4 (100.0 %) |",
		"| dewiktionary-pt-de | 2 (50.0 %) | 3 (75.0 %) |",
	} {
		if !strings.Contains(string(report), row) {
			t.Errorf("REPORT-coverage.md lacks %q:\n%s", row, report)
		}
	}
	gaps, err := os.ReadFile(filepath.Join(out, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := "pair\trank\tword\tkeys\ndewiktionary-pt-de\t4\tdo\tdo|contraction\n"
	if string(gaps) != want {
		t.Errorf("gaps.tsv:\n%s\nwant:\n%s", gaps, want)
	}
}
