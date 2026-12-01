package update

import (
	"context"
	"testing"

	"qinqin/internal/metrics"
)

// Each request to GitHub is counted by result; an answer from the cache is
// not a check (#158).
func TestChecksAreCounted(t *testing.T) {
	val := func(r string) float64 {
		return metrics.Value("qinqin_update_checks_total", map[string]string{"result": r})
	}
	ok, limited := val("ok"), val("rate_limited")
	f := newFakeGitHub(t, rel("v0.6.0"))
	c := newChecker(f, start(), "")
	c.Check(context.Background(), false, false)
	c.Check(context.Background(), false, false) // cached: no request
	if got := val("ok"); got != ok+1 {
		t.Errorf("ok = %v, want %v", got, ok+1)
	}
	g := newFakeGitHub(t)
	g.status = 429
	newChecker(g, start(), "").Check(context.Background(), false, false)
	if got := val("rate_limited"); got != limited+1 {
		t.Errorf("rate_limited = %v, want %v", got, limited+1)
	}
}
