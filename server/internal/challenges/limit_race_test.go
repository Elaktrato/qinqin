package challenges_test

import (
	"errors"
	"sync"
	"testing"

	"qinqin/internal/challenges"
)

// The limit of open challenges per group holds under concurrent creates:
// the count and the insert are one statement (review: the count ran
// outside the insert, so parallel requests could all pass it).
func TestOpenLimitHoldsUnderConcurrentCreates(t *testing.T) {
	w := newWorld(t)
	today := date(t, "2026-12-02")
	const tries = 3 * challenges.MaxOpen
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, tries)
	for range tries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := w.s.Create(ctx, w.ann, w.class, challenges.New{Name: "c", Start: "2026-12-02", End: "2026-12-03"}, today)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	tooMany := 0
	for err := range errs {
		switch {
		case err == nil:
		case errors.Is(err, challenges.ErrTooMany):
			tooMany++
		default:
			t.Errorf("create: %v", err)
		}
	}
	var n int
	must(t, w.db.QueryRow(`SELECT COUNT(*) FROM challenges WHERE group_id = ?`, w.class).Scan(&n))
	if n != challenges.MaxOpen || tooMany != tries-challenges.MaxOpen {
		t.Errorf("%d open challenges and %d refusals after %d parallel creates, want %d and %d", n, tooMany, tries, challenges.MaxOpen, tries-challenges.MaxOpen)
	}
}
