package segment_test

import (
	"bufio"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/freq"
	"qinqin/internal/levels"
	"qinqin/internal/pack"
	"qinqin/internal/realdict"
	"qinqin/internal/segment"
)

// dataDir is the repository's shipped data packs.
var dataDir = filepath.Join("..", "..", "..", "plugins", "data")

// tatoeba is the first n runes of the shipped Tatoeba sentences of
// language, sentence after sentence.
func tatoeba(t testing.TB, language string, n int) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dataDir, language+"-sentences-tatoeba", "sentences.json"))
	if err != nil {
		t.Fatal(err)
	}
	var text []rune
	for _, m := range regexp.MustCompile(`"hanzi":"([^"]+)"`).FindAllStringSubmatch(string(raw), -1) {
		text = append(text, []rune(m[1])...)
		if len(text) >= n {
			break
		}
	}
	return string(text[:n])
}

// corpus is the texts the batched and the unbatched path must segment
// alike: real sentences, both Chinese scripts, Japanese in kana, kanji and
// mixed, punctuation, Latin and digits, astral characters, empty text,
// and one long text (more keys than one IN list binds).
func corpus(t testing.TB, language string) []string {
	t.Helper()
	texts := []string{"", "。", "！？、", "ABC abc 123", "😀", "𠮷"}
	switch language {
	case "ja":
		texts = append(texts,
			"ひらがなだけでかいたぶんです", "コーヒーとケーキ", "ｶﾀｶﾅ", "漢字", "勉強しています。",
			"私はTomです！", "人々は2024年に東京へ行った。", "仕事をしている", "食べなかった", "はア",
			tatoeba(t, "ja", 300), tatoeba(t, "ja", 3000))
	case "zh":
		texts = append(texts,
			"我喜歡學習漢語。", "我喜欢学习汉语。", "這是一個很長的句子，對不對？", "我用iPhone 15打电话。",
			"他学得很好。", "那是我的书。", "２０２４年", tatoeba(t, "zh", 300), tatoeba(t, "zh", 3000))
	}
	return texts
}

// fixtureDB imports into a fresh database the shipped dictionary of
// language cut down to the corpus's windows, and the language's shipped
// ranking data the same way (ja: the Jiten frequency rows of those
// windows; zh: the HSK word list), and returns its path.
func fixtureDB(t testing.TB, language string, texts []string) string {
	t.Helper()
	sqlDB, path := dbtest.OpenPath(t)
	switch language {
	case "ja":
		words := realWords(texts)
		realdict.Import(t, sqlDB, "ja", words...)
		importFreqRows(t, sqlDB, words)
	case "zh":
		realdict.Import(t, sqlDB, "zh", zhRealWords(texts)...)
		p, err := pack.LoadPack(filepath.Join(dataDir, "hsk-words"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := levels.Import(context.Background(), sqlDB, p); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// importFreqRows imports the rows of the shipped Jiten frequency list
// whose term is one of words, under the shipped manifest.
func importFreqRows(t testing.TB, sqlDB *sql.DB, words []string) {
	t.Helper()
	keep := map[string]bool{}
	for _, w := range words {
		keep[w] = true
	}
	src := filepath.Join(dataDir, "jiten-frequency")
	f, err := os.Open(filepath.Join(src, "freq.csv.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	sc := bufio.NewScanner(zr)
	for first := true; sc.Scan(); first = false {
		line := sc.Text()
		if term, _, _ := strings.Cut(line, ","); first || keep[term] {
			out.WriteString(line + "\n")
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	manifest, err := os.ReadFile(filepath.Join(src, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"manifest.json": manifest, "freq.csv": []byte(out.String())} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := freq.Import(context.Background(), sqlDB, &p); err != nil {
		t.Fatal(err)
	}
}

// sameSegments fails unless svc segments every text the same way with
// and without the prefetch: the same matches, the same JSON bytes.
func sameSegments(t *testing.T, svc segment.Service, language string, texts []string) {
	t.Helper()
	ctx := context.Background()
	for _, readings := range []bool{false, true} {
		svc.WithReadings = readings
		old := segment.Unbatched(svc)
		for _, text := range texts {
			want, err := old.Segment(ctx, language, text)
			if err != nil {
				t.Fatal(err)
			}
			got, err := svc.Segment(ctx, language, text)
			if err != nil {
				t.Fatal(err)
			}
			wantJSON, _ := json.Marshal(want)
			gotJSON, _ := json.Marshal(got)
			if !reflect.DeepEqual(got, want) || string(gotJSON) != string(wantJSON) {
				t.Errorf("%s, readings %v, %d runes %.30q: the batched path differs\n got %.300s\nwant %.300s",
					language, readings, len([]rune(text)), text, gotJSON, wantJSON)
			}
		}
	}
}

// The prefetch changes how often the store is read, never a result: the
// corpus segments byte for byte as it did with a store read per position.
func TestPrefetchSegmentsAlike(t *testing.T) {
	for _, language := range []string{"ja", "zh"} {
		t.Run(language, func(t *testing.T) {
			texts := corpus(t, language)
			sqlDB, _ := dbtest.Counting(t, fixtureDB(t, language, texts))
			sameSegments(t, service(sqlDB), language, texts)
		})
	}
}

// QINQIN_SEGMENT_PREFETCH_DB / _ZH_DB name databases with the whole shipped
// dictionaries (the ones TestBenchLongChapter caches): 5,000 runes of
// Tatoeba segment alike there too. Skipped without them.
func TestPrefetchSegmentsAlikeOnShippedData(t *testing.T) {
	for language, env := range map[string]string{"ja": "QINQIN_SEGMENT_PREFETCH_DB", "zh": "QINQIN_SEGMENT_PREFETCH_ZH_DB"} {
		t.Run(language, func(t *testing.T) {
			path := os.Getenv(env)
			if path == "" {
				t.Skip("set " + env)
			}
			sqlDB, _ := dbtest.Counting(t, path)
			sameSegments(t, service(sqlDB), language, []string{tatoeba(t, language, 5000)})
		})
	}
}

// Segmenting reads the store in batches: 1,000 runes cost a few dozen
// statements, not several per rune (3,000 and more before the prefetch).
func TestSegmentReadsTheStoreInBatches(t *testing.T) {
	for _, language := range []string{"ja", "zh"} {
		t.Run(language, func(t *testing.T) {
			text := tatoeba(t, language, 1000)
			sqlDB, counter := dbtest.Counting(t, fixtureDB(t, language, []string{text}))
			svc := service(sqlDB)
			svc.WithReadings = true
			counter.Reset()
			if _, err := svc.Segment(context.Background(), language, text); err != nil {
				t.Fatal(err)
			}
			batched := counter.Statements()
			counter.Reset()
			if _, err := segment.Unbatched(svc).Segment(context.Background(), language, text); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s, 1,000 runes: %d statements (%d unbatched)", language, batched, counter.Statements())
			if batched > 75 {
				t.Errorf("%s: %d statements for 1,000 runes, want at most 75", language, batched)
			}
		})
	}
}

// BenchmarkSegment segments 1,000 runes of Tatoeba sentences with
// readings, batched and unbatched, and reports the statements per
// segmentation. QINQIN_SEGMENT_PREFETCH_DB / _ZH_DB run it on the whole
// shipped dictionaries; otherwise on the dictionaries cut down to the text.
func BenchmarkSegment(b *testing.B) {
	for _, language := range []string{"ja", "zh"} {
		env := map[string]string{"ja": "QINQIN_SEGMENT_PREFETCH_DB", "zh": "QINQIN_SEGMENT_PREFETCH_ZH_DB"}[language]
		text := tatoeba(b, language, 1000)
		path := os.Getenv(env)
		if path == "" {
			path = fixtureDB(b, language, []string{text})
		}
		sqlDB, counter := dbtest.Counting(b, path)
		for _, batched := range []bool{true, false} {
			svc := service(sqlDB)
			svc.WithReadings = true
			name := language + "/batched"
			if !batched {
				svc, name = segment.Unbatched(svc), language+"/unbatched"
			}
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				counter.Reset()
				for b.Loop() {
					if _, err := svc.Segment(context.Background(), language, text); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(counter.Statements())/float64(b.N), "stmts/op")
			})
		}
	}
}
