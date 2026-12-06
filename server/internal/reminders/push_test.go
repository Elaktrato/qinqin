package reminders

import (
	"context"
	"testing"

	"qinqin/internal/webpush"
)

// #407: a one-off notice (SendNotice: journal sharing, the test push) counts a failed send like the scheduler does,
// so an endpoint that keeps failing is pruned there too; a success resets the count and a gone endpoint goes at once.
func TestSendNoticeCountsFailuresAndPrunesAFailingEndpoint(t *testing.T) {
	w := newWorld(t, "")
	ctx := context.Background()
	ep := "https://push.example/dead"
	if _, _, err := AddSubscription(ctx, w.db, w.user, NewSubscription{Endpoint: ep, P256dh: make([]byte, 65), Auth: make([]byte, 16)}, w.now); err != nil {
		t.Fatal(err)
	}
	w.push.errs[ep] = &webpush.SendError{Kind: "network"}
	for i := 1; i < MaxPushFailures; i++ {
		if d, total, err := SendNotice(ctx, w.db, w.push, w.user, KindJournal, "/shared-journal", w.now); err != nil || d != 0 || total != 1 {
			t.Fatalf("send %d: delivered %d of %d, %v", i, d, total, err)
		}
		if n, ok := failures(t, w); !ok || n != i {
			t.Fatalf("after %d failed sends: failures %d, exists %v", i, n, ok)
		}
	}
	delete(w.push.errs, ep)
	if d, _, _ := SendNotice(ctx, w.db, w.push, w.user, KindJournal, "/shared-journal", w.now); d != 1 {
		t.Fatalf("delivered %d", d)
	}
	if n, ok := failures(t, w); !ok || n != 0 {
		t.Fatalf("a success resets the count: %d %v", n, ok)
	}
	w.push.errs[ep] = &webpush.SendError{Kind: "rejected", Status: 500}
	for i := 0; i < MaxPushFailures; i++ {
		SendNotice(ctx, w.db, w.push, w.user, KindJournal, "/shared-journal", w.now)
	}
	if _, ok := failures(t, w); ok {
		t.Fatal("a subscription that keeps failing on notices must be dropped")
	}
}

func TestSendNoticeDropsAGoneEndpointAtOnce(t *testing.T) {
	w := newWorld(t, "")
	ctx := context.Background()
	ep := "https://push.example/gone"
	if _, _, err := AddSubscription(ctx, w.db, w.user, NewSubscription{Endpoint: ep, P256dh: make([]byte, 65), Auth: make([]byte, 16)}, w.now); err != nil {
		t.Fatal(err)
	}
	w.push.errs[ep] = webpush.ErrGone
	SendNotice(ctx, w.db, w.push, w.user, KindJournal, "/shared-journal", w.now)
	if _, ok := failures(t, w); ok {
		t.Fatal("a gone endpoint must be deleted")
	}
}

// recordDelivery reports a database failure instead of discarding it (#407).
func TestRecordDeliveryReportsADatabaseError(t *testing.T) {
	w := newWorld(t, "")
	w.db.Close()
	if _, err := recordDelivery(context.Background(), w.db, 1, nil, w.now); err == nil {
		t.Fatal("a closed database must surface as an error")
	}
}
