package readnext_test

import (
	"context"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"qinqin/internal/readnext"
)

// BenchmarkFiguresOf: one chapter's tally (3,000 entries) against a known set of 10,000 entries — what a request
// does per candidate once the tallies are cached (plan, Ruling 6).
func BenchmarkFiguresOf(b *testing.B) {
	t := readnext.Tally{Tokens: 0}
	for i := range 3000 {
		t.Types = append(t.Types, readnext.TypeCount{Entry: int64(i * 7), Count: 1 + i%9})
		t.Tokens += 1 + i%9
	}
	known := readnext.Known{}
	for i := range 10000 {
		known[int64(i*3)] = true
	}
	b.ResetTimer()
	for range b.N {
		readnext.FiguresOf(t, known)
	}
}

// BenchmarkSuggestCachedLibrary: a workspace of 30 books whose next chapters (20,000 characters of 3,000 distinct
// characters each) are counted already, against 10,000 known entries — a request of a large library after the first
// visit: the books listed, 30 tally files read and summed.
func BenchmarkSuggestCachedLibrary(b *testing.B) {
	t := &testing.T{}
	w := newWorld(t)
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range 30 {
		var ps []string
		for range 40 {
			var sb strings.Builder
			for range 500 {
				sb.WriteRune(rune(0x4E00 + rng.IntN(3000)))
			}
			ps = append(ps, sb.String())
		}
		w.addBook(t, w.a, w.wa, "upload", "b"+itoa(int64(i)), ps)
	}
	s := w.service("dev")
	s.Budget = time.Hour
	ctx := context.Background()
	known := readnext.Known{}
	for i := range 10000 {
		known[int64(0x4E00+i*3%3000)] = true
	}
	if ans, err := s.Suggest(ctx, w.a, w.wa, known); err != nil || ans.Pending != 0 || len(ans.Candidates) != 32 {
		b.Fatalf("warm-up: %d candidates, %d pending, %v", len(ans.Candidates), ans.Pending, err)
	}
	b.ResetTimer()
	for range b.N {
		if _, err := s.Suggest(ctx, w.a, w.wa, known); err != nil {
			b.Fatal(err)
		}
	}
}
