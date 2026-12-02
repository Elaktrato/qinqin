package inactivity

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func ptr(t time.Time) *time.Time { return &t }

var on = Policy{Enabled: true, WarnMonths: 11, DeleteMonths: 12, ExemptTokenHolders: true}

func TestPlanTimeline(t *testing.T) {
	last := day("2025-01-10T00:00:00Z")
	enabled := day("2025-01-01T00:00:00Z")
	p := on
	p.EnabledAt = &enabled
	acc := Account{ID: 2, LastActive: last, Warnable: true}
	cases := []struct {
		name string
		p    Policy
		a    Account
		now  string
		want Decision
	}{
		{"active: the warning is planned", p, acc, "2025-06-01T00:00:00Z",
			Decision{Stage: StageActive, Next: StepWarn, At: day("2025-12-10T00:00:00Z")}},
		{"the warning is due at 11 months", p, acc, "2025-12-10T00:00:00Z",
			Decision{Stage: StageActive, Next: StepWarn, At: day("2025-12-10T00:00:00Z"), Due: true}},
		{"warned: deletion on the named date", p, Account{ID: 2, LastActive: last, Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DeleteDue: ptr(day("2026-01-10T00:00:00Z"))}, "2026-01-09T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepDelete, At: day("2026-01-10T00:00:00Z")}},
		{"warned: deletion due", p, Account{ID: 2, LastActive: last, Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DeleteDue: ptr(day("2026-01-10T00:00:00Z"))}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepDelete, At: day("2026-01-10T00:00:00Z"), Due: true}},
		{"a longer timeline postpones the named date", Policy{Enabled: true, WarnMonths: 11, DeleteMonths: 14, EnabledAt: &enabled}, Account{ID: 2, LastActive: last, Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DeleteDue: ptr(day("2026-01-10T00:00:00Z"))}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepDelete, At: day("2026-03-10T00:00:00Z")}},
		{"signed in after the warning: cleared", p, Account{ID: 2, LastActive: day("2025-12-20T00:00:00Z"), Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DeleteDue: ptr(day("2026-01-10T00:00:00Z"))}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepClear, At: day("2026-01-10T00:00:00Z"), Due: true}},
		{"warned without a date for the next step: warned again", p, Account{ID: 2, LastActive: last, Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z"))}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepWarn, At: day("2026-01-10T00:00:00Z"), Due: true}},
		{"cannot be warned: disabled at the first action, never deleted", p, Account{ID: 2, LastActive: last}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageActive, Next: StepDisable, At: day("2026-01-10T00:00:00Z"), Due: true}},
		{"cannot be warned: switching on waits the notice gap", func() Policy { q := p; e := day("2026-01-05T00:00:00Z"); q.EnabledAt = &e; return q }(), Account{ID: 2, LastActive: last}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageActive, Next: StepDisable, At: day("2026-02-05T00:00:00Z")}},
		{"cannot be warned and disabled by the policy: stays", p, Account{ID: 2, LastActive: last, Disabled: true, PolicyDisabled: true}, "2027-01-10T00:00:00Z",
			Decision{Stage: StageDisabled, Next: StepNone}},
		{"disable step: warned, then disabled", Policy{Enabled: true, WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13, EnabledAt: &enabled}, Account{ID: 2, LastActive: last, Warnable: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DisableDue: ptr(day("2026-01-10T00:00:00Z")), DeleteDue: ptr(day("2026-02-10T00:00:00Z"))}, "2026-01-10T00:00:00Z",
			Decision{Stage: StageWarned, Next: StepDisable, At: day("2026-01-10T00:00:00Z"), Due: true}},
		{"disabled by the policy: deleted on the named date", Policy{Enabled: true, WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13, EnabledAt: &enabled}, Account{ID: 2, LastActive: last, Warnable: true, Disabled: true, PolicyDisabled: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z")), DeleteDue: ptr(day("2026-02-10T00:00:00Z"))}, "2026-02-10T00:00:00Z",
			Decision{Stage: StageDisabled, Next: StepDelete, At: day("2026-02-10T00:00:00Z"), Due: true}},
		{"disabled by the policy without a named deletion date: notified first", Policy{Enabled: true, WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13, EnabledAt: &enabled}, Account{ID: 2, LastActive: last, Warnable: true, Disabled: true, PolicyDisabled: true, WarnedAt: ptr(day("2025-12-10T00:00:00Z"))}, "2026-02-10T00:00:00Z",
			Decision{Stage: StageDisabled, Next: StepNotify, At: day("2026-02-10T00:00:00Z"), Due: true}},
		{"an administrator is exempt", p, Account{ID: 1, LastActive: last, Admin: true, Warnable: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonAdmin, Next: StepNone}},
		{"a disabled administrator is exempt", p, Account{ID: 1, LastActive: last, Admin: true, Disabled: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonAdmin, Next: StepNone}},
		{"a group admin is exempt", p, Account{ID: 3, LastActive: last, GroupAdmin: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonGroupAdmin, Next: StepNone}},
		{"a marked account is exempt", p, Account{ID: 3, LastActive: last, Exempt: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonMarked, Next: StepNone}},
		{"an exempt group's member is exempt", p, Account{ID: 3, LastActive: last, ExemptGroup: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonGroup, Next: StepNone}},
		{"a token holder is exempt", p, Account{ID: 3, LastActive: last, TokenHolder: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageExempt, Reason: ReasonToken, Next: StepNone}},
		{"a token holder is not exempt when the policy says so", Policy{Enabled: true, WarnMonths: 11, DeleteMonths: 12, EnabledAt: &enabled}, Account{ID: 3, LastActive: last, TokenHolder: true, Warnable: true}, "2025-12-10T00:00:00Z",
			Decision{Stage: StageActive, Next: StepWarn, At: day("2025-12-10T00:00:00Z"), Due: true}},
		{"an administrator's disable is left alone", p, Account{ID: 3, LastActive: last, Disabled: true, Warnable: true}, "2030-01-01T00:00:00Z",
			Decision{Stage: StageSkipped, Reason: ReasonDisabledByAdmin, Next: StepNone}},
		{"the policy off plans nothing", Policy{WarnMonths: 11, DeleteMonths: 12}, acc, "2030-01-01T00:00:00Z",
			Decision{Stage: StageActive, Next: StepNone}},
	}
	for _, c := range cases {
		got := Plan(c.p, c.a, day(c.now))
		if got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

func TestDatesNamedByAWarning(t *testing.T) {
	last := day("2025-01-10T00:00:00Z")
	// Sent on time: the dates follow the timeline.
	d, del := Dates(Policy{WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13}, last, day("2025-12-10T00:00:00Z"))
	if d == nil || !d.Equal(day("2026-01-10T00:00:00Z")) || del == nil || !del.Equal(day("2026-02-10T00:00:00Z")) {
		t.Errorf("on time: %v %v", d, del)
	}
	// Sent late (the policy was switched on long after): the full notice.
	_, del = Dates(Policy{WarnMonths: 11, DeleteMonths: 12}, last, day("2027-03-05T00:00:00Z"))
	if del == nil || !del.Equal(day("2027-04-05T00:00:00Z")) {
		t.Errorf("late: %v", del)
	}
	// A step that is off names no date.
	d, _ = Dates(Policy{WarnMonths: 11, DeleteMonths: 12}, last, day("2025-12-10T00:00:00Z"))
	if d != nil {
		t.Errorf("disable off named %v", d)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		p    Policy
		code string
	}{
		{Suggested(), ""},
		{Policy{WarnMonths: 11, DisableMonths: 12, DeleteMonths: 13}, ""},
		{Policy{WarnMonths: 11, DisableMonths: 12}, ""},
		{Policy{WarnMonths: 0, DeleteMonths: 12}, "warn_range"},
		{Policy{WarnMonths: 121, DeleteMonths: 130}, "warn_range"},
		{Policy{WarnMonths: 11, DeleteMonths: 121}, "delete_range"},
		{Policy{WarnMonths: 11, DisableMonths: -1, DeleteMonths: 12}, "disable_range"},
		{Policy{WarnMonths: 11}, "no_action"},
		{Policy{WarnMonths: 11, DeleteMonths: 11}, "order"},
		{Policy{WarnMonths: 11, DisableMonths: 13, DeleteMonths: 12}, "order"},
		{Policy{WarnMonths: 11, DisableMonths: 10}, "order"},
		{Policy{WarnMonths: 11, DeleteMonths: 12, ExemptGroups: []int64{3, 3}}, "groups"},
	}
	for _, c := range cases {
		got := ""
		if err := c.p.Validate(); err != nil {
			got = err.Code
		}
		if got != c.code {
			t.Errorf("%+v: %q, want %q", c.p, got, c.code)
		}
	}
	s := Suggested()
	if s.Enabled || s.WarnMonths != 11 || s.DeleteMonths != 12 || s.DisableMonths != 0 || !s.ExemptTokenHolders {
		t.Errorf("suggested %+v", s)
	}
}
