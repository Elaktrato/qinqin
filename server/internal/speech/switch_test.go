package speech

import (
	"context"
	"slices"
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
	for i, want := range []bool{false, true, false, false} {
		changed, err := SetEnabled(ctx, sqlDB, want, 0)
		if err != nil {
			t.Fatal(err)
		}
		if changed != (i < 3) {
			t.Errorf("SetEnabled(%v) #%d changed = %v", want, i, changed)
		}
		if on, err := Enabled(ctx, sqlDB); err != nil || on != want {
			t.Errorf("after SetEnabled(%v): %v %v", want, on, err)
		}
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM server_meta WHERE key = 'speech_enabled'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows of the key = %d %v, want 1", n, err)
	}
	// Each change is audited with it; setting the same value again is not (#583).
	var details []string
	rows, err := sqlDB.Query(`SELECT detail FROM auth_audit WHERE action = 'settings_changed' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var d string
		rows.Scan(&d)
		details = append(details, d)
	}
	want := []string{`{"enabled":false,"field":"speech"}`, `{"enabled":true,"field":"speech"}`, `{"enabled":false,"field":"speech"}`}
	if !slices.Equal(details, want) {
		t.Errorf("audit = %v, want %v", details, want)
	}
}
