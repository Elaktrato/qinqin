package maintenance

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

var t0 = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func newSwitch(t *testing.T, forced *Forced) *Switch {
	t.Helper()
	return &Switch{DB: dbtest.Open(t), Forced: forced, Now: func() time.Time { return t0 }}
}

func auditActions(t *testing.T, s *Switch) []string {
	t.Helper()
	rows, err := s.DB.Query(`SELECT action || ':' || actor_name FROM auth_audit ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func TestFreshServerIsNotInMaintenance(t *testing.T) {
	s := newSwitch(t, nil)
	st, err := s.State(context.Background())
	if err != nil || st.Active || st.Forced || st.Message != "" || !st.Until.IsZero() {
		t.Fatalf("fresh state = %+v, %v", st, err)
	}
}

func TestSetOnUpdateOffIsAuditedOncePerChange(t *testing.T) {
	ctx := context.Background()
	s := newSwitch(t, nil)
	until := t0.Add(2 * time.Hour)
	st, err := s.Set(ctx, Actor{Name: "cli"}, Change{Active: true, Message: "  Updating to v0.10.0.  ", Until: until})
	if err != nil {
		t.Fatal(err)
	}
	if !st.Active || st.Message != "Updating to v0.10.0." || !st.Until.Equal(until) || !st.Since.Equal(t0) {
		t.Fatalf("after on: %+v", st)
	}
	// The same values again: no audit row.
	if _, err := s.Set(ctx, Actor{Name: "cli"}, Change{Active: true, Message: "Updating to v0.10.0.", Until: until}); err != nil {
		t.Fatal(err)
	}
	// A new message while on: updated, and since is kept.
	s.Now = func() time.Time { return t0.Add(time.Minute) }
	st, err = s.Set(ctx, Actor{Name: "cli"}, Change{Active: true, Message: "Almost done."})
	if err != nil {
		t.Fatal(err)
	}
	if st.Message != "Almost done." || !st.Until.IsZero() || !st.Since.Equal(t0) {
		t.Fatalf("after update: %+v", st)
	}
	st, err = s.Set(ctx, Actor{Name: "cli"}, Change{Active: false, Message: "ignored"})
	if err != nil {
		t.Fatal(err)
	}
	if st.Active || st.Message != "" || !st.Until.IsZero() || !st.Since.IsZero() {
		t.Fatalf("after off: %+v", st)
	}
	// Off again: nothing to audit.
	if _, err := s.Set(ctx, Actor{Name: "cli"}, Change{}); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(auditActions(t, s), ",")
	if got != "maintenance_started:cli,maintenance_updated:cli,maintenance_ended:cli" {
		t.Fatalf("audit = %s", got)
	}
}

func TestSetValidates(t *testing.T) {
	ctx := context.Background()
	s := newSwitch(t, nil)
	cases := []struct {
		name string
		c    Change
	}{
		{"message too long", Change{Active: true, Message: strings.Repeat("字", MaxMessage+1)}},
		{"control character", Change{Active: true, Message: "a\x07b"}},
		{"end in the past", Change{Active: true, Until: t0.Add(-time.Minute)}},
		{"end too far", Change{Active: true, Until: t0.Add(MaxAhead + time.Minute)}},
	}
	for _, c := range cases {
		if _, err := s.Set(ctx, Actor{Name: "cli"}, c.c); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v; want ErrInvalid", c.name, err)
		}
	}
	// Exactly the limit, with line breaks, is fine.
	msg := strings.Repeat("字", MaxMessage-2) + "\r\nb"
	st, err := s.Set(ctx, Actor{Name: "cli"}, Change{Active: true, Message: msg})
	if err != nil {
		t.Fatal(err)
	}
	if st.Message != strings.Repeat("字", MaxMessage-2)+"\nb" {
		t.Fatalf("message = %q; want CRLF folded to LF", st.Message)
	}
	if n := len(auditActions(t, s)); n != 1 {
		t.Fatalf("audit rows = %d; refused changes must write none", n)
	}
}

func TestForcedByEnvironment(t *testing.T) {
	ctx := context.Background()
	s := newSwitch(t, &Forced{Message: "Restoring the backup."})
	st, err := s.State(ctx)
	if err != nil || !st.Active || !st.Forced || st.Message != "Restoring the backup." {
		t.Fatalf("forced state = %+v, %v", st, err)
	}
	if !s.Active(ctx) {
		t.Fatal("Active = false while forced")
	}
	// A row message wins over the environment's (the admin can still say more).
	if _, err := s.Set(ctx, Actor{Name: "cli"}, Change{Active: true, Message: "Back at noon."}); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.State(ctx); st.Message != "Back at noon." || !st.Forced {
		t.Fatalf("state = %+v", st)
	}
	// It cannot be switched off while forced.
	if _, err := s.Set(ctx, Actor{Name: "cli"}, Change{Active: false}); !errors.Is(err, ErrForced) {
		t.Fatalf("off while forced: err = %v; want ErrForced", err)
	}
}

func TestFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if f, err := FromEnv(env(nil)); f != nil || err != nil {
		t.Fatalf("unset: %v, %v", f, err)
	}
	for _, v := range []string{"on", "ON", "1", "true"} {
		f, err := FromEnv(env(map[string]string{"QINQIN_MAINTENANCE": v, "QINQIN_MAINTENANCE_MESSAGE": "x"}))
		if err != nil || f == nil || f.Message != "x" {
			t.Errorf("%q: %+v, %v", v, f, err)
		}
	}
	for _, v := range []string{"off", "0", "false", ""} {
		if f, err := FromEnv(env(map[string]string{"QINQIN_MAINTENANCE": v})); f != nil || err != nil {
			t.Errorf("%q: %+v, %v; want not forced", v, f, err)
		}
	}
	// Anything else is a mistake: refuse to guess (the caller stops the start).
	if _, err := FromEnv(env(map[string]string{"QINQIN_MAINTENANCE": "yes please"})); err == nil {
		t.Error("an unknown value was accepted")
	}
	if _, err := FromEnv(env(map[string]string{"QINQIN_MAINTENANCE": "on", "QINQIN_MAINTENANCE_MESSAGE": strings.Repeat("a", MaxMessage+1)})); err == nil {
		t.Error("an over-long message was accepted")
	}
}

func TestRetryAfter(t *testing.T) {
	st := State{Active: true}
	if _, ok := st.RetryAfter(t0); ok {
		t.Fatal("no end time: no Retry-After")
	}
	st.Until = t0.Add(90*time.Second + 300*time.Millisecond)
	if n, ok := st.RetryAfter(t0); !ok || n != 91 {
		t.Fatalf("RetryAfter = %d, %v; want 91 (rounded up)", n, ok)
	}
	if _, ok := st.RetryAfter(t0.Add(time.Hour)); ok {
		t.Fatal("past end time: no Retry-After")
	}
}

// A database that cannot be read pauses the jobs (fail closed).
func TestActiveFailsClosed(t *testing.T) {
	s := newSwitch(t, nil)
	s.DB.Close()
	if !s.Active(context.Background()) {
		t.Fatal("Active = false on a closed database; want true (pause)")
	}
}
