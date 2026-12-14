package backup

import (
	"context"
	"os"
	"testing"
	"time"

	"qinqin/internal/storage"
)

// Every personal restore writes a full pre-restore export outside every
// quota (#424 review): restoring one's own export again and again at the
// restore limit must not pile up copies on the server's disk.
func TestRepeatedRestoresKeepThreeSafetyExports(t *testing.T) {
	w := newWorld(t)
	uid := w.AliceUID
	a := openExport(t, w, uid)
	clock := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	d := deps(w)
	d.Now = func() time.Time { return clock }
	const restores = 25 // five hours at the restore limit (5, then one per 12 min)
	for i := 0; i < restores; i++ {
		if _, _, err := Restore(context.Background(), d, uid, 0, a, Options{}); err != nil {
			t.Fatal(err)
		}
		clock = clock.Add(12 * time.Minute)
	}
	ents, _ := os.ReadDir(SafetyDir(w.Data, uid))
	used := storage.QuotaUsed(storage.UserFiles(w.Data, uid))
	files := storage.UserFiles(w.Data, uid)
	t.Logf("safety exports kept: %d, bytes %d; quota total counts %d bytes (books %d)",
		len(ents), files[storage.CatBackups].Bytes, used[storage.QuotaTotal], used[storage.CatBooks])
	if len(ents) > 4 {
		t.Errorf("%d pre-restore exports kept after %d restores in five hours; (#424: none of them counts towards a quota)", len(ents), restores)
	}
	// The copy taken before the first restore of the burst stays (#424
	// review): restoring again and again cannot push it out within a week.
	if len(ents) == 0 || ents[0].Name() != "20261214-120000.000.zip" {
		t.Errorf("oldest kept export %v, want the one before the first restore", ents)
	}
}
