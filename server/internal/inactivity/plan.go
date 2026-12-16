// Package inactivity is the inactive account policy (#341,
// docs/contracts/inactivity/): accounts that are not used for a set number
// of months are warned by email, then disabled and/or deleted, each step
// on a date the warning named. Off by default.
//
// The planner (Plan, Dates) is pure; the runner (Runner) applies it once an
// hour; the store (Load, Save, SetExempt, Accounts) reads and writes the
// policy and its state.
package inactivity

import (
	"time"
)

// Policy is the server's policy. A step of 0 months is off; the warning is
// always on.
type Policy struct {
	Enabled            bool    `json:"enabled"`
	WarnMonths         int     `json:"warnMonths"`
	DisableMonths      int     `json:"disableMonths"`
	DeleteMonths       int     `json:"deleteMonths"`
	ExemptTokenHolders bool    `json:"exemptTokenHolders"`
	ExemptGroups       []int64 `json:"exemptGroups"`
	// EnabledAt is when the policy was last switched on (read-only).
	EnabledAt *time.Time `json:"enabledAt"`
}

// MaxMonths bounds every step.
const MaxMonths = 120

// MaxExemptGroups bounds the exempt groups.
const MaxExemptGroups = 100

// Suggested is the stored default: off, and when an administrator switches
// it on, a warning at 11 months and deletion at 12 (owner decision
// 2026-11-27).
func Suggested() Policy {
	return Policy{WarnMonths: 11, DeleteMonths: 12, ExemptTokenHolders: true, ExemptGroups: []int64{}}
}

// ValidationError names the rule a draft breaks (the contract's codes:
// warn_range, disable_range, delete_range, no_action, order, groups).
type ValidationError struct{ Code string }

// Error names the broken rule's code.
func (e *ValidationError) Error() string { return "inactivity policy: " + e.Code }

// Validate checks a draft's months and groups (not whether the groups
// exist: Save does).
func (p Policy) Validate() *ValidationError {
	switch {
	case p.WarnMonths < 1 || p.WarnMonths > MaxMonths:
		return &ValidationError{"warn_range"}
	case p.DisableMonths < 0 || p.DisableMonths > MaxMonths:
		return &ValidationError{"disable_range"}
	case p.DeleteMonths < 0 || p.DeleteMonths > MaxMonths:
		return &ValidationError{"delete_range"}
	case p.DisableMonths == 0 && p.DeleteMonths == 0:
		return &ValidationError{"no_action"}
	case p.DisableMonths > 0 && p.DisableMonths <= p.WarnMonths,
		p.DeleteMonths > 0 && p.DeleteMonths <= p.WarnMonths,
		p.DisableMonths > 0 && p.DeleteMonths > 0 && p.DeleteMonths <= p.DisableMonths:
		return &ValidationError{"order"}
	}
	if len(p.ExemptGroups) > MaxExemptGroups {
		return &ValidationError{"groups"}
	}
	seen := map[int64]bool{}
	for _, g := range p.ExemptGroups {
		if g <= 0 || seen[g] {
			return &ValidationError{"groups"}
		}
		seen[g] = true
	}
	return nil
}

// Account is what the planner knows of one account.
type Account struct {
	ID       int64
	Username string
	// Admin covers disabled administrators too.
	Admin, GroupAdmin, Exempt, ExemptGroup, TokenHolder bool
	// Disabled: the account is disabled; PolicyDisabled: the policy did it.
	Disabled, PolicyDisabled bool
	// Warnable: mail is set up, the email policy is on and the address is
	// verified.
	Warnable bool
	// LastActive is when the clock started: the latest of the last activity,
	// the account's creation, a re-enable and a removed exemption.
	LastActive time.Time
	// WarnedAt and the dates the last warning named.
	WarnedAt, DisableDue, DeleteDue *time.Time
}

// Stages and reasons (the contract's values).
const (
	StageActive   = "active"
	StageWarned   = "warned"
	StageDisabled = "disabled" // by the policy
	StageExempt   = "exempt"
	StageSkipped  = "skipped" // disabled by an administrator

	ReasonAdmin           = "admin"
	ReasonGroupAdmin      = "groupAdmin"
	ReasonMarked          = "marked"
	ReasonGroup           = "group"
	ReasonToken           = "token"
	ReasonDisabledByAdmin = "disabledByAdmin"
)

// Step is what the policy does next to an account.
type Step string

const (
	StepNone    Step = "none"    // nothing to do
	StepWarn    Step = "warn"    // the warning mail, naming the dates
	StepNotify  Step = "notify"  // a disabled account is told its deletion date
	StepDisable Step = "disable" // disabled (sessions and tokens end)
	StepDelete  Step = "delete"  // the normal account deletion
	StepClear   Step = "clear"   // active again after a warning
)

// Decision is the plan for one account: its stage, the next step and when
// it is due (Due: at or before now).
type Decision struct {
	Stage  string
	Reason string
	Next   Step
	At     time.Time
	Due    bool
}

// addMonths adds n calendar months (Go's normalisation: 31 January plus one
// month is 3 March).
func addMonths(t time.Time, n int) time.Time { return t.AddDate(0, n, 0) }

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// firstAction is the first step after the warning: disabling when it is on,
// else deleting.
func (p Policy) firstAction() (Step, int) {
	if p.DisableMonths > 0 {
		return StepDisable, p.DisableMonths
	}
	return StepDelete, p.DeleteMonths
}

// Dates are the dates a warning sent at sentAt names: each step on its
// month count after the clock start, and never sooner after the warning
// than the timeline's own gap from the warning (a late warning still gives
// the full notice). A step that is off names none.
func Dates(p Policy, last, sentAt time.Time) (disable, del *time.Time) {
	if p.DisableMonths > 0 {
		d := later(addMonths(last, p.DisableMonths), addMonths(sentAt, p.DisableMonths-p.WarnMonths))
		disable = &d
	}
	if p.DeleteMonths > 0 {
		d := later(addMonths(last, p.DeleteMonths), addMonths(sentAt, p.DeleteMonths-p.WarnMonths))
		del = &d
	}
	return disable, del
}

func at(stage string, step Step, when, now time.Time) Decision {
	return Decision{Stage: stage, Next: step, At: when, Due: !now.Before(when)}
}

// Plan decides an account's next step under p at now. Exemptions come
// first; an account an administrator disabled is left alone; an action
// comes only on a date a warning (or the disabled notice) named, and never
// before the clock reaches it; an account that cannot be warned is only
// ever disabled, never deleted.
func Plan(p Policy, a Account, now time.Time) Decision {
	switch {
	case a.Admin:
		return Decision{Stage: StageExempt, Reason: ReasonAdmin, Next: StepNone}
	case a.Disabled && !a.PolicyDisabled:
		return Decision{Stage: StageSkipped, Reason: ReasonDisabledByAdmin, Next: StepNone}
	case a.GroupAdmin:
		return Decision{Stage: StageExempt, Reason: ReasonGroupAdmin, Next: StepNone}
	case a.Exempt:
		return Decision{Stage: StageExempt, Reason: ReasonMarked, Next: StepNone}
	case a.ExemptGroup:
		return Decision{Stage: StageExempt, Reason: ReasonGroup, Next: StepNone}
	case p.ExemptTokenHolders && a.TokenHolder:
		return Decision{Stage: StageExempt, Reason: ReasonToken, Next: StepNone}
	}
	stage := StageActive
	switch {
	case a.PolicyDisabled:
		stage = StageDisabled
	case a.WarnedAt != nil:
		stage = StageWarned
	}
	if !p.Enabled {
		return Decision{Stage: stage, Next: StepNone}
	}
	last := a.LastActive
	if a.PolicyDisabled {
		// Deleted only when it was warned and a mail named the date.
		if p.DeleteMonths == 0 || a.WarnedAt == nil {
			return Decision{Stage: stage, Next: StepNone}
		}
		if a.DeleteDue == nil {
			if a.Warnable {
				return at(stage, StepNotify, now, now)
			}
			return Decision{Stage: stage, Next: StepNone}
		}
		return at(stage, StepDelete, later(*a.DeleteDue, addMonths(last, p.DeleteMonths)), now)
	}
	if a.WarnedAt != nil && last.After(*a.WarnedAt) {
		return at(stage, StepClear, now, now)
	}
	step, months := p.firstAction()
	if a.WarnedAt != nil {
		due := a.DeleteDue
		if step == StepDisable {
			due = a.DisableDue
		}
		if due != nil {
			return at(stage, step, later(*due, addMonths(last, months)), now)
		}
		if a.Warnable {
			// The warning named no date for this step (the policy changed):
			// a new warning names it.
			return at(stage, StepWarn, now, now)
		}
	} else if a.Warnable {
		return at(stage, StepWarn, addMonths(last, p.WarnMonths), now)
	}
	// Cannot be warned: disabled at the first action point, never deleted,
	// and never sooner after switching on than the notice a warning gives.
	when := addMonths(last, months)
	if p.EnabledAt != nil {
		when = later(when, addMonths(*p.EnabledAt, months-p.WarnMonths))
	}
	return at(stage, StepDisable, when, now)
}
