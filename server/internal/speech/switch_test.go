package speech

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
)

// The switch is on until an administrator switches it off, and keeps what
// was set.
func TestEnabledSwitch(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if on, err := Enabled(ctx, sqlDB); err != nil || !on {
		t.Fatalf("never set: %v %v, want on", on, err)
	}
	for _, want := range []bool{false, true, false} {
		if err := SetEnabled(ctx, sqlDB, want); err != nil {
			t.Fatal(err)
		}
		if on, err := Enabled(ctx, sqlDB); err != nil || on != want {
			t.Errorf("after SetEnabled(%v): %v %v", want, on, err)
		}
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM server_meta WHERE key = 'speech_enabled'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows of the key = %d %v, want 1", n, err)
	}
}
