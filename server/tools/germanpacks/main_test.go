package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const rulesPath = "../../../plugins/data/de-lemma/rules.json"

func buildSample(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--wiktionary", "testdata/dewiktionary-sample.jsonl", "--version", "2026-12-18", "--out", out,
		"--rules", rulesPath, "--freq", "testdata/freq.txt",
		"--tatoeba-de", "testdata/deu.tsv", "--tatoeba-hr", "testdata/hrv.tsv", "--tatoeba-links", "testdata/links.tsv", "--tatoeba-version", "2026-12-17",
		"--tatoeba-en", "testdata/eng.tsv", "--tatoeba-links-en", "testdata/links-en.tsv", "--fixes", "none"}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out
}

func readEntries[T any](t *testing.T, path string) []T {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Entries []T }
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return f.Entries
}

func TestBuildDictionary(t *testing.T) {
	out := buildSample(t)
	lines := readEntries[dictLine](t, filepath.Join(out, idDictionary, "dictionary.json"))
	var got []string
	for _, l := range lines {
		var rs []string
		for _, r := range l.Readings {
			rs = append(rs, r.Type+"="+r.Value)
		}
		got = append(got, l.Written+" ["+strings.Join(rs, "; ")+"] "+strings.Join(l.Glosses, " | "))
	}
	want := []string{
		"Haus [article=das Haus, die Häuser; ipa=haʊ̯s] kuća | dom",
		"Haus [article=das Haus, die Häuser; ipa=haʊ̯s] dinastija",
		"gehen [ipa=ˈɡeːən] ići | hodati",
		"gut [] dobar",
		// Irregular forms only: Hauses, Häusern, gehe, gehst and geht are reached by the rule table.
		"Häuser [] množina imenice „Haus“ – kuća",
		"ging [] preterit glagola „gehen“ – ići",
		"ginge [] konjunktiv II glagola „gehen“ – ići",
		"gegangen [] particip perfekta glagola „gehen“ – ići",
		"besser [] komparativ pridjeva „gut“ – dobar",
	}
	if !slices.Equal(got, want) {
		t.Errorf("dictionary lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, id := range []string{idDictionary, idFrequency, idSentences} {
		for _, f := range []string{"manifest.json", "LICENSE", "ATTRIBUTION.md"} {
			if _, err := os.Stat(filepath.Join(out, id, f)); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
	}
}

func TestBuildFrequencyAndGaps(t *testing.T) {
	out := buildSample(t)
	freq, err := os.ReadFile(filepath.Join(out, idFrequency, "freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	// haus+häuser = 600, macht+machen = 500, kinder 40, geht 30; ich and xyzzy match no lemma, Tom is a name.
	if want := "term,reading,rank\nHaus,,1\nmachen,,2\nKind,,3\ngehen,,4\n"; string(freq) != want {
		t.Errorf("freq.csv:\n%s\nwant:\n%s", freq, want)
	}
	f, err := os.Open(filepath.Join(out, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gaps, err := readGaps(f)
	if err != nil {
		t.Fatal(err)
	}
	// Tom is a name; Haus and gehen are translated.
	if len(gaps) != 2 || gaps[0].word != "machen" || gaps[1].word != "Kind" {
		t.Fatalf("gaps: %+v", gaps)
	}
	if !slices.Equal(gaps[0].forms, []formOf{{"gemacht", kindParticiple}}) || gaps[0].meanings != "1) etwas herstellen ¦ 2) tun" {
		t.Errorf("machen gap: %+v", gaps[0])
	}
	if gaps[1].article != "das Kind, die Kinder" || len(gaps[1].forms) != 0 {
		t.Errorf("Kind gap: %+v", gaps[1])
	}
}

func TestBuildSentences(t *testing.T) {
	out := buildSample(t)
	groups := readEntries[outGroup](t, filepath.Join(out, idSentences, "sentences.json"))
	if len(groups) != 2 || groups[0].Word != "Haus" || groups[1].Word != "gehen" {
		t.Fatalf("groups: %+v", groups)
	}
	// Shortest first; "Hause" files under Haus through the rule table, "gehe" under gehen.
	if h := groups[0].Sentences; len(h) != 2 || h[0].ID != 11 || h[1].ID != 10 || h[1].TBy != "carla" || h[0].TBy != "" {
		t.Errorf("Haus sentences: %+v", h)
	}
	// The English pair: the same German sentences with their English translations, in a pack of its own that states
	// its translation language (the Croatian one too).
	en := readEntries[outGroup](t, filepath.Join(out, "de-sentences-tatoeba-en", "sentences.json"))
	if len(en) != 2 || en[0].Word != "Haus" || len(en[0].Sentences) != 2 || en[0].Sentences[1].TBy != "dave" {
		t.Fatalf("English groups: %+v", en)
	}
	for id, want := range map[string]string{idSentences: "hr", "de-sentences-tatoeba-en": "en"} {
		b, err := os.ReadFile(filepath.Join(out, id, "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			GlossLanguage string `json:"glossLanguage"`
		}
		if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != want {
			t.Errorf("%s: glossLanguage %q, want %q (%v)", id, m.GlossLanguage, want, err)
		}
	}
}

func TestAIPack(t *testing.T) {
	out := buildSample(t)
	answers := filepath.Join(t.TempDir(), "ai.jsonl")
	if err := os.WriteFile(answers, []byte(`{"word":"machen","senses":[["raditi","činiti"],["praviti"],["raditi","činiti"]]}`+"\n"+
		`{"word":"Unbekannt","senses":[["nepoznat"]]}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), idAI)
	var log bytes.Buffer
	if err := run([]string{"aipack", "--gaps", filepath.Join(out, "gaps.tsv"), "--glosses", answers, "--version", "2026-12-18", "--out", dir, "--fixes", "none"}, &log); err != nil {
		t.Fatal(err)
	}
	lines := readEntries[dictLine](t, filepath.Join(dir, "dictionary.json"))
	if len(lines) != 3 || !slices.Equal(lines[0].Glosses, []string{"raditi", "činiti"}) || !slices.Equal(lines[1].Glosses, []string{"praviti"}) ||
		lines[2].Written != "gemacht" || lines[2].Glosses[0] != "particip perfekta glagola „machen“ – raditi" {
		t.Errorf("AI lines: %+v", lines)
	}
	if !strings.Contains(log.String(), "1 gaps without an answer, 1 answers for unknown words") {
		t.Errorf("report: %s", log.String())
	}
	var m manifest
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != "hr" || m.Language != "de" {
		t.Errorf("manifest: %s", b)
	}
}

func TestSenseKeys(t *testing.T) {
	for in, want := range map[string][]string{"1": {"1"}, "1, 2": {"1", "2"}, "1–3": {"1", "2", "3"}, "2a": {"2a"}, "": nil, "[1, 4]": {"1", "4"}} {
		if got := senseKeys(in); !slices.Equal(got, want) {
			t.Errorf("senseKeys(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestLicenceTemplateMatchesGlosspacks(t *testing.T) {
	a, _ := os.ReadFile("templates/CC-BY-SA-4.0.txt")
	b, _ := os.ReadFile("../glosspacks/templates/CC-BY-SA-4.0.txt")
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Error("templates/CC-BY-SA-4.0.txt differs from glosspacks' copy")
	}
}

func TestLemmasOfPrefersEstablishedWords(t *testing.T) {
	src := `{"word":"sein","lang_code":"de","pos":"verb","senses":[{"glosses":["a"]},{"glosses":["b"]},{"glosses":["c"]}],"translations":[{"word":"x","lang_code":"en"},{"word":"y","lang_code":"fr"}],"forms":[{"form":"ist","tags":["present","third-person","singular"]}]}
{"word":"Ist","lang_code":"de","pos":"noun","senses":[{"glosses":["Bestand"]}]}
{"word":"Vater","lang_code":"de","pos":"noun","senses":[{"glosses":["a"]},{"glosses":["b"]}],"translations":[{"word":"otac","lang_code":"hr"},{"word":"father","lang_code":"en"}]}
{"word":"vatern","lang_code":"de","pos":"verb","senses":[{"glosses":["dem Vater ähneln"]}],"forms":[{"form":"vater","tags":["present","first-person","singular"]}]}
`
	lx, err := readExtract(strings.NewReader(src), "hr")
	if err != nil {
		t.Fatal(err)
	}
	idx := lx.formIndex()
	for word, want := range map[string]string{"ist": "sein", "vater": "Vater", "Ist": "Ist"} {
		if got := lx.lemmasOf(word, false, false, idx, nil); !slices.Equal(got, []string{want}) {
			t.Errorf("lemmasOf(%q) = %v, want [%s]", word, got, want)
		}
	}
}

// TestCaselessFrequency: a word of a lower-case list is also the noun
// spelled with a capital when both are headwords, its count shared by how
// the example sentences write it inside a sentence; a hyphenated word
// capitalises each part when only that is a headword; a word as written in a sentence stays the
// headword spelled so.
func TestCaselessFrequency(t *testing.T) {
	src := `{"word":"abendessen","lang_code":"de","pos":"verb","senses":[{"glosses":["zu Abend essen"],"examples":[{"text":"Wir abendessen um sieben."}]}]}
{"word":"Abendessen","lang_code":"de","pos":"noun","senses":[{"glosses":["a"],"examples":[{"text":"Das Abendessen ist fertig. Wir kochen das Abendessen, dann das Abendessen!"}]}]}
{"word":"klasse","lang_code":"de","pos":"adj","senses":[{"glosses":["toll"]}],"translations":[{"word":"great","lang_code":"en"}]}
{"word":"Klasse","lang_code":"de","pos":"noun","senses":[{"glosses":["a"]},{"glosses":["b"]}]}
{"word":"T-Shirt","lang_code":"de","pos":"noun","senses":[{"glosses":["Hemd"]}]}
{"word":"Make-up","lang_code":"de","pos":"noun","senses":[{"glosses":["Schminke"]}]}
{"word":"ansagen","lang_code":"de","pos":"verb","senses":[{"glosses":["ankündigen"],"examples":[{"text":"Weißt du, dass ich das ansage?"}]}]}
{"word":"Ansage","lang_code":"de","pos":"noun","senses":[{"glosses":["Mitteilung"],"examples":[{"text":"Die Ansage war klar. Er hört die Ansage."}]}]}
`
	lx, err := readExtract(strings.NewReader(src), "hr")
	if err != nil {
		t.Fatal(err)
	}
	idx := lx.formIndex()
	idx["ansage"] = []string{"ansagen"} // dass ich ansage
	for word, want := range map[string][]string{"abendessen": {"abendessen", "Abendessen"}, "klasse": {"klasse", "Klasse"}, "t-shirt": {"T-Shirt"}, "make-up": {"Make-up"}, "ansage": {"ansagen", "Ansage"}} {
		if got := lx.lemmasOf(word, false, true, idx, nil); !slices.Equal(got, want) {
			t.Errorf("caseless lemmasOf(%q) = %v, want %v", word, got, want)
		}
	}
	if got := lx.lemmasOf("klasse", false, false, idx, nil); !slices.Equal(got, []string{"klasse"}) {
		t.Errorf("lemmasOf(klasse) as written = %v, want [klasse]", got)
	}
	// Abendessen is written with a capital 3 times of 4 inside a sentence
	// (the first word of a sentence does not count): (3+1)/(4+2) of 1000.
	// Ansage, a form of ansagen too, is a capital 2 times of 3: (2+1)/(3+2).
	ranks, _ := lx.readFrequency(strings.NewReader("abendessen 1000\nklasse 10\nansage 100\n"), idx, nil)
	got := map[string]int64{}
	for _, r := range ranks {
		got[r.word] = r.count
	}
	if got["Abendessen"] != 667 || got["abendessen"] != 333 || got["Klasse"] != 5 || got["klasse"] != 5 || got["Ansage"] != 60 || got["ansagen"] != 40 {
		t.Errorf("counts = %v, want Abendessen 667, abendessen 333, Klasse 5, klasse 5, Ansage 60, ansagen 40", got)
	}
	// A word answered before stays a gap past the limit.
	gaps, n := lx.gapsTSV(ranks, 1, map[string]bool{"Ansage": true}, nil)
	if n != 2 || !strings.Contains(string(gaps), "\tAbendessen\t") || !strings.Contains(string(gaps), "\tAnsage\t") {
		t.Errorf("gaps with limit 1 and Ansage answered = %d lines:\n%s", n, gaps)
	}
}

// TestCommittedAIAnswers: every committed answer decodes as aipack reads it, one per word, sorted by word.
func TestCommittedAIAnswers(t *testing.T) {
	r, err := openMaybeGzip("ai-glosses.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	prev, n := "", 0
	for i, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		var a aiGloss
		dec := json.NewDecoder(strings.NewReader(line))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&a); err != nil || a.Word == "" {
			t.Fatalf("line %d: %v", i+1, err)
		}
		if i > 0 && a.Word <= prev {
			t.Fatalf("line %d: %q is not after %q", i+1, a.Word, prev)
		}
		prev, n = a.Word, n+1
	}
	if n < 10000 {
		t.Errorf("only %d answers", n)
	}
}
