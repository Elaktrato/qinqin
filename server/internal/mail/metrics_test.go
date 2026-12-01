package mail

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/mail/mailtest"
	"qinqin/internal/metrics"
)

// Each queued mail's outcome is counted (#158): sent, dropped by the cap,
// failed.
func TestDeliveriesAreCounted(t *testing.T) {
	val := func(r string) float64 {
		return metrics.Value("qinqin_mail_deliveries_total", map[string]string{"result": r})
	}
	sent, dropped, failed := val("sent"), val("dropped"), val("failed")

	fake, _ := mailtest.New(mailtest.Options{})
	defer fake.Close()
	sink := &logSink{}
	s := svcFor(t, fake, sink)
	s.GlobalPerHour = 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)
	s.Enqueue(Job{Kind: KindMFACode, UserID: 1, To: "bob@example.com"})
	s.Enqueue(Job{Kind: KindMFACode, UserID: 2, To: "bob@example.com"})
	wait(t, func() bool { return strings.Contains(sink.all(), "reason=hourly_cap") })
	wait(t, func() bool { return val("sent") >= sent+1 })
	if got := val("dropped"); got < dropped+1 {
		t.Errorf("dropped = %v, want at least %v", got, dropped+1)
	}

	stall, _ := mailtest.New(mailtest.Options{Stall: true})
	defer stall.Close()
	sink2 := &logSink{}
	s2 := svcFor(t, stall, sink2)
	go s2.Run(ctx)
	s2.Enqueue(Job{Kind: KindLoginCode, UserID: 3, To: "bob@example.com"})
	wait(t, func() bool { return strings.Contains(sink2.all(), "category=timeout") })
	if got := val("failed"); got < failed+1 {
		t.Errorf("failed = %v, want at least %v", got, failed+1)
	}
}
