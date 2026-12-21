package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

const (
	sampleList     = "testdata/frequency/ru_list.txt"
	sampleListPin  = "testdata/frequency/pin.json"
	sampleStoplist = "testdata/frequency/stoplist.tsv"
	frequencyGold  = "testdata/golden-frequency"
)

// buildFrequency builds the sample's ru-words and, from it, ru-frequency with
// the fixture list; it returns the packs' directory and the report.
func buildFrequency(t *testing.T, stoplist string) (string, string) {
	t.Helper()
	out, _ := buildSample(t, sampleOverrides)
	var log bytes.Buffer
	err := run([]string{"frequency", "--words", filepath.Join(out, idWords), "--list", sampleList, "--list-pin", sampleListPin,
		"--stoplist", stoplist, "--version", "FrequencyWords@525f9b5", "--out", out}, &log)
	if err != nil {
		t.Fatalf("frequency: %v\n%s", err, log.String())
	}
	return out, log.String()
}

// freqRows reads freq.csv as term|reading -> rank, in order.
func freqRows(t *testing.T, dir string) ([]string, map[string]int) {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, idFrequency, "freq.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(recs[0], []string{"term", "reading", "rank"}) {
		t.Fatalf("header %v", recs[0])
	}
	var order []string
	ranks := map[string]int{}
	for i, r := range recs[1:] {
		k := r[0] + "|" + r[1]
		order = append(order, k)
		ranks[k] = i + 1
		if r[2] != strings.TrimSpace(r[2]) || r[2] == "" {
			t.Errorf("row %d: rank %q", i, r[2])
		}
	}
	return order, ranks
}

// TestFrequencyGolden: the sample's ru-frequency is testdata/golden-frequency,
// file for file (LICENSE apart).
func TestFrequencyGolden(t *testing.T) {
	out, _ := buildFrequency(t, sampleStoplist)
	files := []string{"REPORT-frequency.md", idFrequency + "/manifest.json", idFrequency + "/freq.csv", idFrequency + "/ATTRIBUTION.md"}
	for _, rel := range files {
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(frequencyGold, rel)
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
			t.Errorf("%s: %v (run with -update after a deliberate change)", rel, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file (run with -update after a deliberate change, and read the diff)", rel)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, idFrequency, "LICENSE"))
	if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
		t.Errorf("LICENSE: %v", err)
	}
	p, err := pack.LoadPack(filepath.Join(out, idFrequency))
	if err != nil {
		t.Fatal(err)
	}
	if p.Manifest.Type != "frequency" || p.Manifest.Language != "ru" || p.Manifest.GlossLanguage != "" || p.Manifest.License != "CC BY-SA 4.0" {
		t.Errorf("manifest = %+v", p.Manifest)
	}
}

// The counts of a form go to every word it is a form of, through the
// tables; е for ё only when it is the one ё reading; the stoplist keeps
// words out.
func TestFrequencyCounts(t *testing.T) {
	out, report := buildFrequency(t, sampleStoplist)
	order, ranks := freqRows(t, out)
	want := []string{
		"человек|челове́к", // челове́ка 600 + лю́ди 500 (its plural)
		"и|и",
		"за|за",
		"быть|быть",        // был
		"ещё|ещё",          // еще, е for ё
		"сказать|сказа́ть", // сказал
		"идти|идти́",       // идет → идёт
		"замок|за́мок",     // a homograph: the form counts for both
		"замок|замо́к",
		"стать|стать", // the verb; the noun is on the stoplist
		"год|год",     // лет, the genitive plural
		"время|вре́мя",
		"хороший|хоро́ший",
		"кофе|ко́фе",
		"ребёнок|ребёнок", // ребенок
	}
	if !slices.Equal(order, want) {
		t.Errorf("rows\n got %v\nwant %v", order, want)
	}
	if _, ok := ranks["конференц-зал|конфере́нц-за́л"]; ok {
		t.Error("конференц-зал is on the stoplist by its written form")
	}
	for _, s := range []string{
		"lines: 20 (malformed: 2)",
		"written with е for ё, one ё spelling known: 3",
		"еще → ещё", "идет → идёт", "ребенок → ребёнок",
		"kept out by the stoplist: 2: стать|noun (250), конфере́нц-за́л|noun (5)",
		"stoplist lines that matched no counted word: 1 нет|other",
		"джон 70, п 60",
	} {
		if !strings.Contains(report, s) {
			t.Errorf("the report lacks %q:\n%s", s, report)
		}
	}
}

// The ё rule: a known е form never moves (все stays весь and все, apart
// from всё); an unknown one moves only to its one known ё spelling.
func TestFrequencyYo(t *testing.T) {
	ix := newLemmaIndex()
	for _, l := range []struct {
		key, written string
		forms        []string
	}{
		{"весь|adjective", "весь", []string{"все", "всё", "всего́", "вся"}},
		{"все|other", "все", nil},
		{"всё|other", "всё", nil},
		{"ещё|other", "ещё", nil},
		{"лёсе|noun", "лёсе", nil}, // two made-up words: лесе may be either
		{"лесё|noun", "лесё", nil},
		{"Вера|noun", "Ве́ра", nil}, // a name and a noun of one spelling
		{"ве́ра|noun", "ве́ра", nil},
		{"Москва́|noun", "Москва́", nil},
	} {
		i := len(ix.lemmas)
		ix.lemmas = append(ix.lemmas, lemma{key: l.key, written: plain(l.written), stress: l.written})
		ix.add(l.written, i)
		for _, f := range l.forms {
			ix.add(f, i)
		}
	}
	list := "вся 200\nвсе 100\nвсё 50\nеще 40\nлесе 30\nвсего 20\nвера 10\nмосква 5\n"
	var st freqStats
	rows, err := ix.rank(strings.NewReader(list), stoplist{forms: map[string]string{}, matched: map[string]bool{}}, &st)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.stress] = r.count
	}
	want := map[string]int64{"весь": 370, "все": 100, "всё": 50, "ещё": 40, "ве́ра": 10, "Москва́": 5}
	if len(got) != len(want) {
		t.Errorf("rows %v, want %v", got, want)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s = %d, want %d (all: %v)", k, got[k], n, got)
		}
	}
	if st.yoAmbiguous != 1 || st.yo != 1 {
		t.Errorf("ё: %d moved, %d ambiguous; want 1 and 1", st.yo, st.yoAmbiguous)
	}
}

// A "list:" line of the stoplist names a listed form that counts for no
// word: subtitle junk, or a form written with е that is a word of its own
// ru-words lacks (чем, "than", is not чём).
func TestFrequencyListForms(t *testing.T) {
	dir := t.TempDir()
	stop := filepath.Join(dir, "stop.tsv")
	if err := os.WriteFile(stop, []byte("list:еще\tthe test: a listed form that counts for nothing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, report := buildFrequency(t, stop)
	_, ranks := freqRows(t, out)
	if _, ok := ranks["ещё|ещё"]; ok {
		t.Error("еще is a stopped list form, so ещё takes no count")
	}
	if !strings.Contains(report, "listed forms kept out by the stoplist: 1 (еще 700)") {
		t.Errorf("the report lacks the stopped form:\n%s", report)
	}
}

// The Top decks: with ru-words and ru-frequency installed, a Russian
// workspace's Top 500 is the ranked words, resolved to their ru-words
// entries (the server's starter-deck resolution, unchanged).
func TestFrequencyTopDeck(t *testing.T) {
	out, _ := buildFrequency(t, sampleStoplist)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idMeaningEN, idFrequency} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		if id == idFrequency {
			_, err = freq.Import(ctx, sqlDB, &p)
		} else {
			_, err = dict.ImportLexicon(ctx, sqlDB, &p)
		}
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
	}
	fs := freq.Store{DB: sqlDB}
	packs, err := fs.Packs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ru *freq.PackInfo
	for i := range packs {
		if packs[i].PackID == idFrequency && packs[i].Language == "ru" {
			ru = &packs[i]
		}
	}
	if ru == nil {
		t.Fatalf("no ru frequency pack in %+v", packs)
	}
	lx := lexicon.Store{DB: sqlDB}
	top, err := fs.Top(ctx, freq.StarterResolver{Lexicon: lx}, *ru, 500)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, e := range top {
		en, err := lx.Get(ctx, e.EntryID)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, en.Key)
	}
	// A row's stressed reading is compared without its marks, so both rows of
	// замок resolve to the first word of the form, замо́к (homograph-order.tsv
	// puts it first), and the second is skipped; стать resolves to the verb,
	// which the file also puts first (REVIEW.md, "ru-frequency").
	want := []string{"челове́к|noun", "и|other", "за|other", "быть|verb", "ещё|other", "сказа́ть|verb", "идти́|verb",
		"замо́к|noun", "стать|verb", "год|noun", "вре́мя|noun", "хоро́ший|adjective", "ко́фе|noun", "ребёнок|noun"}
	if !slices.Equal(keys, want) {
		t.Errorf("Top 500\n got %v\nwant %v", keys, want)
	}
}

func TestFrequencyPin(t *testing.T) {
	dir := t.TempDir()
	b, err := os.ReadFile(sampleList)
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(dir, "ru_full.txt")
	if err := os.WriteFile(list, append(b, "ещё 1\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ := buildSample(t, sampleOverrides)
	err = run([]string{"frequency", "--words", filepath.Join(out, idWords), "--list", list, "--list-pin", sampleListPin,
		"--stoplist", "", "--version", "v", "--out", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "the pin says") {
		t.Errorf("a changed list: %v, want the pin to refuse it", err)
	}
	// The committed pin is the real list's, as docs/sources.md records it.
	if _, err := checkListPin("frequency-pin.json", "/nonexistent"); err == nil {
		t.Error("checkListPin read a missing list")
	}
	raw, _ := os.ReadFile("frequency-pin.json")
	if !bytes.Contains(raw, []byte(`"bytes": 28999417`)) || !bytes.Contains(raw, []byte("525f9b560de45753a5ea01069454e72e9aa541c6")) {
		t.Errorf("frequency-pin.json = %s", raw)
	}
	// The committed stoplist reads.
	if _, err := readStoplist("frequency-stoplist.tsv"); err != nil {
		t.Error(err)
	}
}

// A form of several words counts for those that are established (whose
// evidence, the counts of their own forms and of their headword, is at least
// half the best one's) and those with no other form. уже is the adverb, not
// у́же of у́зкий; мой is мой, not мыть's imperative; том is тот (о том), not
// the noun том (at 320 its evidence is under half of тот's 1700); рад takes
// рад and ра́да (its headword is its own evidence), not ра́достный, whose
// short forms they also are; правила is the homographs пра́вило and прави́ло
// (правилам is evidence for both), not the verb пра́вить; тут is both the noun and the adverb (neither has
// other forms).
func TestFrequencyEstablished(t *testing.T) {
	ix := newLemmaIndex()
	for _, l := range []struct {
		key, stress string
		forms       []string
	}{
		{"уже́|other", "уже́", nil},
		{"у́зкий|adjective", "у́зкий", []string{"у́зкая", "у́же"}},
		{"том|noun", "том", []string{"то́ма", "то́му"}},
		{"тот|adjective", "тот", []string{"того́", "том", "тому́"}},
		{"мыть|verb", "мыть", []string{"мо́ю", "мой"}},
		{"мой|adjective", "мой", []string{"моя́", "мою́"}},
		{"рад|adjective", "рад", []string{"ра́да", "ра́ды"}}, // its forms are another word's short forms too
		{"ра́достный|adjective", "ра́достный", []string{"ра́достная", "рад", "ра́да", "ра́ды"}},
		{"пра́вило|noun", "пра́вило", []string{"пра́вила", "пра́вил", "пра́вилам"}}, // homographs sharing every form
		{"прави́ло|noun", "прави́ло", []string{"прави́ла", "прави́л", "прави́лам"}},
		{"пра́вить|verb", "пра́вить", []string{"пра́вила", "пра́вил", "пра́вит"}},
		{"ту́т|noun", "тут", nil}, // two words of one form, neither with other forms: both keep the count
		{"тут|other", "тут", nil},
	} {
		i := len(ix.lemmas)
		ix.lemmas = append(ix.lemmas, lemma{key: l.key, written: plain(l.stress), stress: l.stress})
		ix.add(l.stress, i)
		for _, f := range l.forms {
			ix.add(f, i)
		}
	}
	list := "уже 1000\nтого 900\nтот 800\nмой 700\nмоя 400\nрад 350\nтом 300\nтут 200\nрада 150\nмою 100\nмыть 30\nтома 20\nузкий 10\nрадостный 8\nузкая 5\nправила 100\nправилам 30\nправит 10\n"
	var st freqStats
	rows, err := ix.rank(strings.NewReader(list), stoplist{forms: map[string]string{}, matched: map[string]bool{}}, &st)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.stress] = r.count
	}
	want := map[string]int64{"уже́": 1000, "у́зкий": 15, "тот": 2000, "том": 20, "мой": 1200, "мыть": 30, "тут": 200, "рад": 500, "ра́достный": 8, "пра́вило": 130, "прави́ло": 130, "пра́вить": 10}
	if len(got) != len(want) {
		t.Errorf("rows %v, want %v", got, want)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s = %d, want %d (all: %v)", k, got[k], n, got)
		}
	}
}

// The words of ru-words-wiktionary (#717) count too: --words takes it after
// ru-words, so a word the export lacks (вчера) and a form of one (пылесосом)
// rank.
func TestFrequencyWiktionaryWords(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	dir := t.TempDir()
	list := filepath.Join(dir, "ru_full.txt")
	body := []byte("вчера 50\nпылесосом 20\nпылесос 10\nчеловека 5\n")
	if err := os.WriteFile(list, body, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	pin := filepath.Join(dir, "pin.json")
	pj := fmt.Sprintf(`{"repository":"r","commit":"525f9b5","path":"p","bytes":%d,"sha256":"%x","licence":"CC BY-SA 4.0"}`, len(body), sum)
	if err := os.WriteFile(pin, []byte(pj), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"frequency", "--words", filepath.Join(out, idWords), "--words", filepath.Join(out, "ru-words-wiktionary"),
		"--list", list, "--list-pin", pin, "--stoplist", "", "--version", "v", "--out", out}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	order, _ := freqRows(t, out)
	want := []string{"вчера|вчера́", "пылесос|пылесо́с", "человек|челове́к"}
	if !slices.Equal(order, want) {
		t.Errorf("rows %v, want %v", order, want)
	}
}
