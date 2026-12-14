package api

import (
	"context"
	"testing"
	"time"

	"qinqin/internal/update"
)

// A provider call that ran out its whole limit may still be pulling the
// image: no refusal, so the maintenance is not ended (#380 review). A quick
// failure, a timeout included, changed nothing.
func TestMayStillRunOnlyAfterTheWholeLimit(t *testing.T) {
	expired, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	live, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	for _, c := range []struct {
		ctx  context.Context
		kind string
		want bool
	}{
		{expired, update.FailTimeout, true},
		{live, update.FailTimeout, false},
		{expired, update.FailUnauthorized, false},
		{live, update.FailUnreachable, false},
	} {
		if got := mayStillRun(c.ctx, c.kind); got != c.want {
			t.Errorf("mayStillRun(%v, %s) = %v, want %v", c.ctx.Err(), c.kind, got, c.want)
		}
	}
}
