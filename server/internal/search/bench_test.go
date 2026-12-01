package search_test

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
	"qinqin/internal/segment"

	_ "modernc.org/sqlite"
)

// QINQIN_SEARCH_BENCH=1 measures the two index designs the issue (#308)
// names on realistic Chinese and Japanese text: the bundled graded readers
// plus long fixtures of the Tatoeba packs' sentences cut into 5,000-rune
// chapters. (A) FTS5 with the trigram tokenizer over the plain text, short
// queries (< 3 runes) answered by a scan of the same rows; (B) the
// segmenter's words joined by spaces under FTS5's unicode61 tokenizer, a
// query segmented the same way and searched as a phrase. The truth is a
// plain substring test. It logs build time, index size, recall, precision
// and query times; the numbers are in docs/superpowers/plans/2026-12-01-308-search.md.
// QINQIN_SEARCH_BENCH_DB_ZH / _JA keep the imported dictionaries between runs.
func TestBenchIndexDesigns(t *testing.T) {
	if os.Getenv("QINQIN_SEARCH_BENCH") == "" {
		t.Skip("set QINQIN_SEARCH_BENCH=1")
	}
	for _, language := range []string{"zh", "ja"} {
		t.Run(language, func(t *testing.T) { benchLanguage(t, language) })
	}
}

const (
	benchSegRunes   = 100_000   // the corpus both designs index (the segmenter is slow)
	benchLargeRunes = 3_000_000 // the library the trigram design is timed on alone
	benchChapter    = 5000
)

func benchLanguage(t *testing.T, language string) {
	ctx := context.Background()
	data := filepath.Join("..", "..", "..", "plugins", "data")
	graded := gradedDocs(t, language)
	tatoeba := tatoebaText(t, data, language)
	docs := append(slices.Clone(graded), chapters(tatoeba, benchSegRunes-runesOf(graded))...)
	t.Logf("corpus: %d docs, %d runes (%d graded texts)", len(docs), runesOf(docs), len(graded))

	dictDB := dictionaryDB(t, data, language)
	svc := segment.Service{Lookup: lookup.Service{Lexicon: lexicon.Store{DB: dictDB}, Freq: freq.Store{DB: dictDB}, DB: dictDB}}

	// (A) trigram.
	triPath := filepath.Join(t.TempDir(), "tri.db")
	start := time.Now()
	tri := buildTrigram(t, triPath, docs)
	t.Logf("A trigram: build %v, file %s", time.Since(start), fileSize(t, tri, triPath))

	// (B) segmenter.
	segPath := filepath.Join(t.TempDir(), "seg.db")
	start = time.Now()
	tokenized := make([]string, len(docs))
	for i, d := range docs {
		tokenized[i] = tokens(t, ctx, svc, language, d)
	}
	segTime := time.Since(start)
	seg := openBench(t, segPath)
	mustExec(t, seg, `CREATE TABLE docs (id INTEGER PRIMARY KEY, body TEXT NOT NULL)`)
	mustExec(t, seg, `CREATE VIRTUAL TABLE fts USING fts5(body, content='', tokenize='unicode61')`)
	insStart := time.Now()
	for i, d := range docs {
		mustExec(t, seg, `INSERT INTO docs (id, body) VALUES (?, ?)`, i+1, d)
		mustExec(t, seg, `INSERT INTO fts (rowid, body) VALUES (?, ?)`, i+1, tokenized[i])
	}
	t.Logf("B segmenter: segmenting %v (%.0f runes/s), insert %v, file %s", segTime,
		float64(runesOf(docs))/segTime.Seconds(), time.Since(insStart), fileSize(t, seg, segPath))

	// Queries: random substrings of the text at each length, and words the
	// segmenter found (what a learner types).
	rng := rand.New(rand.NewPCG(308, uint64(len(language))))
	type qset struct {
		name    string
		queries []string
	}
	var sets []qset
	for _, n := range []int{1, 2, 3, 4, 6} {
		sets = append(sets, qset{fmt.Sprintf("substring %d", n), substrings(rng, docs, n, 200)})
	}
	sets = append(sets, qset{"dictionary word", words(t, ctx, rng, svc, language, docs, 200)})

	for _, s := range sets {
		var a, b score
		for _, q := range s.queries {
			truth := map[int]bool{}
			for i, d := range docs {
				if strings.Contains(d, q) {
					truth[i+1] = true
				}
			}
			start := time.Now()
			got := queryTrigram(t, tri, q)
			a.add(truth, got, time.Since(start))
			start = time.Now()
			got = querySegmented(t, ctx, seg, svc, language, q)
			b.add(truth, got, time.Since(start))
		}
		t.Logf("%-16s A trigram %s | B segmenter %s", s.name, a, b)
	}

	// The trigram design on a large library (the segmenter would need
	// benchLargeRunes / its speed to index it, logged above).
	// The packs hold fewer runes than that: their sentences repeat (the
	// times depend on the size, not on the text being new).
	var library []rune
	for len(library) < benchLargeRunes {
		library = append(library, tatoeba...)
	}
	large := chapters(library, benchLargeRunes)
	largePath := filepath.Join(t.TempDir(), "large.db")
	start = time.Now()
	big := buildTrigram(t, largePath, large)
	t.Logf("A trigram large: %d docs, %d runes, build %v, file %s", len(large), runesOf(large), time.Since(start), fileSize(t, big, largePath))
	for _, n := range []int{2, 3, 4} {
		var a score
		for _, q := range substrings(rng, large, n, 100) {
			start := time.Now()
			got := queryTrigram(t, big, q)
			a.add(nil, got, time.Since(start))
		}
		t.Logf("A trigram large, %d runes: %s", n, a)
	}
}

type score struct {
	found, truth, correct, returned int
	times                           []time.Duration
}

func (s *score) add(truth map[int]bool, got []int, d time.Duration) {
	s.times = append(s.times, d)
	if truth == nil {
		s.returned += len(got)
		return
	}
	s.truth += len(truth)
	s.returned += len(got)
	for _, id := range got {
		if truth[id] {
			s.correct++
		}
	}
}

func (s score) String() string {
	slices.Sort(s.times)
	var sum time.Duration
	for _, d := range s.times {
		sum += d
	}
	mean := sum / time.Duration(max(len(s.times), 1))
	p95 := s.times[len(s.times)*95/100]
	if s.truth == 0 {
		return fmt.Sprintf("mean %v p95 %v (%d hits)", mean.Round(time.Microsecond), p95.Round(time.Microsecond), s.returned)
	}
	recall := float64(s.correct) / float64(s.truth)
	precision := 1.0
	if s.returned > 0 {
		precision = float64(s.correct) / float64(s.returned)
	}
	return fmt.Sprintf("recall %.3f precision %.3f mean %v p95 %v", recall, precision, mean.Round(time.Microsecond), p95.Round(time.Microsecond))
}

func buildTrigram(t *testing.T, path string, docs []string) *sql.DB {
	sqlDB := openBench(t, path)
	mustExec(t, sqlDB, `CREATE TABLE docs (id INTEGER PRIMARY KEY, body TEXT NOT NULL)`)
	mustExec(t, sqlDB, `CREATE VIRTUAL TABLE fts USING fts5(body, content='docs', content_rowid='id', tokenize='trigram case_sensitive 1')`)
	for i, d := range docs {
		mustExec(t, sqlDB, `INSERT INTO docs (id, body) VALUES (?, ?)`, i+1, d)
		mustExec(t, sqlDB, `INSERT INTO fts (rowid, body) VALUES (?, ?)`, i+1, d)
	}
	return sqlDB
}

func queryTrigram(t *testing.T, sqlDB *sql.DB, q string) []int {
	if len([]rune(q)) < 3 {
		return ids(t, sqlDB, `SELECT id FROM docs WHERE instr(body, ?) > 0`, q)
	}
	return ids(t, sqlDB, `SELECT rowid FROM fts WHERE fts MATCH ?`, `"`+strings.ReplaceAll(q, `"`, `""`)+`"`)
}

func querySegmented(t *testing.T, ctx context.Context, sqlDB *sql.DB, svc segment.Service, language, q string) []int {
	tok := tokens(t, ctx, svc, language, q)
	if strings.TrimSpace(tok) == "" {
		return nil
	}
	return ids(t, sqlDB, `SELECT rowid FROM fts WHERE fts MATCH ?`, `"`+strings.ReplaceAll(tok, `"`, `""`)+`"`)
}

// tokens is the text as the segmenter reads it: each match's surface, and
// every other letter on its own, separated by spaces.
func tokens(t *testing.T, ctx context.Context, svc segment.Service, language, text string) string {
	ms, err := svc.Segment(ctx, language, text)
	if err != nil {
		t.Fatal(err)
	}
	runes := []rune(text)
	var b strings.Builder
	at := 0
	emit := func(s string) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(s)
	}
	for _, m := range ms {
		for ; at < m.Start; at++ {
			if unicode.IsLetter(runes[at]) || unicode.IsDigit(runes[at]) {
				emit(string(runes[at]))
			}
		}
		emit(m.Surface)
		at = m.End
	}
	for ; at < len(runes); at++ {
		if unicode.IsLetter(runes[at]) || unicode.IsDigit(runes[at]) {
			emit(string(runes[at]))
		}
	}
	return b.String()
}

func ids(t *testing.T, sqlDB *sql.DB, query string, args ...any) []int {
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		t.Fatalf("%s %v: %v", query, args, err)
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r)
}

// substrings picks n random substrings of runes CJK letters only.
func substrings(rng *rand.Rand, docs []string, size, n int) []string {
	var out []string
	for len(out) < n {
		d := []rune(docs[rng.IntN(len(docs))])
		if len(d) <= size {
			continue
		}
		at := rng.IntN(len(d) - size)
		cand := d[at : at+size]
		if !slices.ContainsFunc(cand, func(r rune) bool { return !isCJK(r) }) {
			out = append(out, string(cand))
		}
	}
	return out
}

// words picks n random words of at least two runes the segmenter found.
func words(t *testing.T, ctx context.Context, rng *rand.Rand, svc segment.Service, language string, docs []string, n int) []string {
	var out []string
	for tries := 0; len(out) < n && tries < 100*n; tries++ {
		d := []rune(docs[rng.IntN(len(docs))])
		if len(d) < 200 {
			continue
		}
		at := rng.IntN(len(d) - 100)
		ms, err := svc.Segment(ctx, language, string(d[at:at+100]))
		if err != nil {
			t.Fatal(err)
		}
		if len(ms) == 0 {
			continue
		}
		m := ms[rng.IntN(len(ms))]
		if len([]rune(m.Surface)) >= 2 {
			out = append(out, m.Surface)
		}
	}
	return out
}

func gradedDocs(t *testing.T, language string) []string {
	raw, err := os.ReadFile(filepath.Join("..", "library", "sources", "graded", "texts", language+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Texts []struct {
			Title      string   `json:"title"`
			Paragraphs []string `json:"paragraphs"`
		} `json:"texts"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, x := range f.Texts {
		out = append(out, strings.Join(x.Paragraphs, "\n"))
	}
	return out
}

func tatoebaText(t *testing.T, data, language string) []rune {
	raw, err := os.ReadFile(filepath.Join(data, language+"-sentences-tatoeba", "sentences.json"))
	if err != nil {
		t.Fatal(err)
	}
	var text []rune
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`"hanzi":"([^"]+)"`).FindAllStringSubmatch(string(raw), -1) {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		text = append(text, []rune(m[1]+"\n")...)
		if len(text) >= benchLargeRunes {
			break
		}
	}
	return text
}

// chapters cuts the first total runes of text into benchChapter-rune docs.
func chapters(text []rune, total int) []string {
	text = text[:min(total, len(text))]
	var out []string
	for len(text) > 0 {
		n := min(benchChapter, len(text))
		out = append(out, string(text[:n]))
		text = text[n:]
	}
	return out
}

func runesOf(docs []string) int {
	n := 0
	for _, d := range docs {
		n += len([]rune(d))
	}
	return n
}

func openBench(t *testing.T, path string) *sql.DB {
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(OFF)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	sqlDB.SetMaxOpenConns(1)
	return sqlDB
}

func mustExec(t *testing.T, sqlDB *sql.DB, q string, args ...any) {
	if _, err := sqlDB.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func fileSize(t *testing.T, sqlDB *sql.DB, path string) string {
	mustExec(t, sqlDB, `PRAGMA wal_checkpoint(TRUNCATE)`)
	mustExec(t, sqlDB, `VACUUM`)
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	var text int64
	if err := sqlDB.QueryRow(`SELECT COALESCE(SUM(length(CAST(body AS BLOB))), 0) FROM docs`).Scan(&text); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%.1f MB (text %.1f MB, %.1fx)", float64(st.Size())/1e6, float64(text)/1e6, float64(st.Size())/float64(max(text, 1)))
}

// dictionaryDB imports the shipped dictionary of language (and the word
// list the segmenter ranks by), reusing QINQIN_SEARCH_BENCH_DB_<LANG>.
func dictionaryDB(t *testing.T, data, language string) *sql.DB {
	ctx := context.Background()
	cache := os.Getenv("QINQIN_SEARCH_BENCH_DB_" + strings.ToUpper(language))
	if cache != "" {
		if _, err := os.Stat(cache); err == nil {
			sqlDB, err := db.Open(cache) // reopen: an earlier run of this test wrote it
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { sqlDB.Close() })
			return sqlDB
		}
	}
	sqlDB := dbtest.Open(t)
	dictPack := map[string]string{"zh": "cedict", "ja": "jmdict"}[language]
	p, err := pack.LoadPack(filepath.Join(data, dictPack))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
		t.Fatal(err)
	}
	if language == "zh" {
		lp, err := pack.LoadPack(filepath.Join(data, "hsk-words"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := levels.Import(ctx, sqlDB, lp); err != nil {
			t.Fatal(err)
		}
	} else {
		fdir := t.TempDir()
		for _, name := range []string{"manifest.json", "freq.csv"} {
			src, err := os.Open(filepath.Join(data, "jiten-frequency", name))
			var r io.Reader = src
			if err != nil {
				if src, err = os.Open(filepath.Join(data, "jiten-frequency", name+".gz")); err != nil {
					t.Fatal(err)
				}
				if r, err = gzip.NewReader(src); err != nil {
					t.Fatal(err)
				}
			}
			out, _ := os.Create(filepath.Join(fdir, name))
			if _, err := io.Copy(out, r); err != nil {
				t.Fatal(err)
			}
			out.Close()
			src.Close()
		}
		fp, err := pack.LoadPack(fdir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := freq.Import(ctx, sqlDB, &fp); err != nil {
			t.Fatal(err)
		}
	}
	if cache != "" {
		if _, err := sqlDB.Exec(`VACUUM INTO ?`, cache); err != nil {
			t.Fatal(err)
		}
	}
	return sqlDB
}
