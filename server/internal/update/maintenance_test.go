package update

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/maintenance"
)

// #380: an update switches maintenance on, and its settle ends it, keeps it
// (failed update) or leaves an administrator's own maintenance alone.
func TestUpdateMaintenanceLifecycle(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name      string
		already   bool   // the administrator had switched it on
		running   string // the version that runs at the settle
		at        time.Time
		wantState string
		wantMaint string
		wantOn    bool
		wantMsg   string
	}{
		{"completed", false, "0.10.0", t0.Add(time.Minute), AttemptCompleted, MaintEnded, false, ""},
		{"timed out", false, "0.9.0", t0.Add(WaitLimit + time.Minute), AttemptTimedOut, MaintHeld, true, HeldMessage},
		{"older came up", false, "0.8.0", t0.Add(time.Minute), AttemptOlder, MaintHeld, true, HeldMessage},
		{"still running", false, "0.9.0", t0.Add(time.Minute), AttemptRequested, MaintOn, true, StartMessage("0.10.0")},
		{"administrator's own", true, "0.10.0", t0.Add(time.Minute), AttemptCompleted, MaintUntouched, true, "mine"},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := dbtest.Open(t)
			now := t0
			sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
			if c.already {
				if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: true, Message: "mine"}); err != nil {
					t.Fatal(err)
				}
			}
			a, err := RecordAttempt(ctx, db, newAttempt(0))
			if err != nil {
				t.Fatal(err)
			}
			if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
				t.Fatal(err)
			}
			st, _ := sw.State(ctx)
			if !st.Active || (!c.already && (st.Message != StartMessage("0.10.0") || !st.Until.Equal(t0.Add(WaitLimit)))) {
				t.Fatalf("after start: %+v", st)
			}
			now = c.at
			if err := SettleAttempts(ctx, db, c.running, c.at); err != nil {
				t.Fatal(err)
			}
			if err := SettleMaintenance(ctx, db, sw); err != nil {
				t.Fatal(err)
			}
			got, err := getAttempt(ctx, db, a.ID)
			if err != nil {
				t.Fatal(err)
			}
			st, _ = sw.State(ctx)
			if got.State != c.wantState || got.Maintenance != c.wantMaint || st.Active != c.wantOn || st.Message != c.wantMsg {
				t.Errorf("attempt %s/%q, maintenance %+v", got.State, got.Maintenance, st)
			}
			if c.wantMaint == MaintHeld && !st.Until.IsZero() {
				t.Errorf("a held maintenance has an expected end: %v", st.Until)
			}
			// A second settle changes nothing.
			if err := SettleMaintenance(ctx, db, sw); err != nil {
				t.Fatal(err)
			}
			if again, _ := sw.State(ctx); again.Active != st.Active || again.Message != st.Message {
				t.Errorf("second settle: %+v", again)
			}
		})
	}
}

// A refused update ends the maintenance it switched on; one the
// administrator ended meanwhile stays off.
func TestUpdateMaintenanceRefusedOrEndedByHand(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return t0 }}
	a, _ := RecordAttempt(ctx, db, newAttempt(0))
	if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
		t.Fatal(err)
	}
	if err := MarkRejected(ctx, db, a.ID, FailUnauthorized, t0); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	if st, _ := sw.State(ctx); st.Active {
		t.Errorf("still on after a refusal: %+v", st)
	}
	var actor string
	db.QueryRow(`SELECT actor_name FROM auth_audit WHERE action = 'maintenance_ended'`).Scan(&actor)
	if actor != "update" {
		t.Errorf("maintenance_ended actor %q", actor)
	}

	b, _ := RecordAttempt(ctx, db, newAttempt(0))
	if err := StartMaintenance(ctx, db, sw, 0, b, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{}); err != nil {
		t.Fatal(err)
	}
	if err := SettleAttempts(ctx, db, "0.9.0", t0.Add(WaitLimit+time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	got, _ := getAttempt(ctx, db, b.ID)
	if st, _ := sw.State(ctx); st.Active || got.Maintenance != MaintEnded {
		t.Errorf("ended by hand: %+v, attempt %q", st, got.Maintenance)
	}
}

// Maintenance an administrator switched on again, or changed, during the
// update is theirs: the settle leaves it as it is.
func TestUpdateMaintenanceTakenOverByHand(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name   string
		change func(sw *maintenance.Switch) error
		msg    string
	}{
		{"switched on again", func(sw *maintenance.Switch) error {
			if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{}); err != nil {
				return err
			}
			_, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: true, Message: StartMessage("0.10.0")})
			return err
		}, StartMessage("0.10.0")},
		{"message changed", func(sw *maintenance.Switch) error {
			_, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: true, Message: "Moving house"})
			return err
		}, "Moving house"},
	} {
		for _, running := range []string{"0.10.0", "0.8.0"} {
			t.Run(c.name+" "+running, func(t *testing.T) {
				db := dbtest.Open(t)
				now := t0
				sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
				a, _ := RecordAttempt(ctx, db, newAttempt(0))
				if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
					t.Fatal(err)
				}
				now = t0.Add(3 * time.Minute)
				if err := c.change(sw); err != nil {
					t.Fatal(err)
				}
				if err := SettleAttempts(ctx, db, running, now); err != nil {
					t.Fatal(err)
				}
				if err := SettleMaintenance(ctx, db, sw); err != nil {
					t.Fatal(err)
				}
				got, _ := getAttempt(ctx, db, a.ID)
				if st, _ := sw.State(ctx); !st.Active || st.Message != c.msg || got.Maintenance != MaintUntouched {
					t.Errorf("state %+v, attempt %q", st, got.Maintenance)
				}
			})
		}
	}
}

// While QINQIN_MAINTENANCE forces maintenance, a completed update cannot end
// it: the attempt stays "on", and the settle after the variable is gone ends
// the update's maintenance.
func TestUpdateMaintenanceForcedAtTheSettle(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return t0 }}
	a, _ := RecordAttempt(ctx, db, newAttempt(0))
	if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
		t.Fatal(err)
	}
	if err := SettleAttempts(ctx, db, "0.10.0", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	sw.Forced = &maintenance.Forced{Message: "forced"}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	if got, _ := getAttempt(ctx, db, a.ID); got.Maintenance != MaintOn {
		t.Fatalf("attempt %q while forced", got.Maintenance)
	}
	sw.Forced = nil
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	got, _ := getAttempt(ctx, db, a.ID)
	if st, _ := sw.State(ctx); st.Active || got.Maintenance != MaintEnded {
		t.Errorf("after the variable is gone: %+v, attempt %q", st, got.Maintenance)
	}
}

// The settle's write checks ownership in its own transaction: an
// administrator who takes maintenance over after the settle read it keeps it.
func TestUpdateMaintenanceSettleChecksOwnershipAtTheWrite(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return t0 }}
	a, _ := RecordAttempt(ctx, db, newAttempt(0))
	if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
		t.Fatal(err)
	}
	// What the settle's write sees once "Moving house" replaced the update's message.
	if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: true, Message: "Moving house"}); err != nil {
		t.Fatal(err)
	}
	owned := func(cur maintenance.State) bool { return cur.Active && ownedBy(cur, "0.10.0", t0) }
	if _, err := sw.Set(ctx, UpdateActor, maintenance.Change{OnlyIf: owned}); !errors.Is(err, maintenance.ErrChanged) {
		t.Fatalf("ending another's maintenance = %v, want ErrChanged", err)
	}
	if st, _ := sw.State(ctx); !st.Active || st.Message != "Moving house" {
		t.Errorf("state %+v", st)
	}
}

// A slow update: the old version times the attempt out and holds
// maintenance, then the new version comes up after all. Its start
// completes the attempt and ends the held maintenance (#380 review); an
// administrator's message in the meantime is theirs and stays.
func TestUpdateMaintenanceEndsWhenTheVersionArrivesLate(t *testing.T) {
	ctx := context.Background()
	for _, takenOver := range []bool{false, true} {
		db := dbtest.Open(t)
		now := t0
		sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
		a, err := RecordAttempt(ctx, db, newAttempt(0))
		if err != nil {
			t.Fatal(err)
		}
		if err := StartMaintenance(ctx, db, sw, 0, a, t0); err != nil {
			t.Fatal(err)
		}
		now = t0.Add(WaitLimit + time.Minute)
		if err := SettleAttempts(ctx, db, "0.9.0", now); err != nil {
			t.Fatal(err)
		}
		if err := SettleMaintenance(ctx, db, sw); err != nil {
			t.Fatal(err)
		}
		if takenOver {
			if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{Active: true, Message: "mine"}); err != nil {
				t.Fatal(err)
			}
		}
		now = now.Add(5 * time.Minute)
		if err := SettleAttempts(ctx, db, "0.10.0", now); err != nil {
			t.Fatal(err)
		}
		if err := SettleMaintenance(ctx, db, sw); err != nil {
			t.Fatal(err)
		}
		got, err := getAttempt(ctx, db, a.ID)
		if err != nil {
			t.Fatal(err)
		}
		st, _ := sw.State(ctx)
		wantMaint := MaintEnded
		if takenOver {
			wantMaint = MaintUntouched
		}
		if got.State != AttemptCompleted || got.Maintenance != wantMaint || st.Active != takenOver {
			t.Errorf("taken over %v: attempt %s/%s, maintenance %+v; want completed/%s", takenOver, got.State, got.Maintenance, st, wantMaint)
		}
	}
}

// A retry after a failed update takes the held maintenance over: once the
// retry's version runs, maintenance ends (#380 review). Before, the held
// message stayed after the retry worked.
func TestUpdateMaintenanceRetryAfterAFailureEndsIt(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	now := t0
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
	first, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, first, now); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(WaitLimit + time.Minute)
	if err := SettleAttempts(ctx, db, "0.9.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	if st, _ := sw.State(ctx); st.Message != HeldMessage {
		t.Fatalf("after the failure: %+v", st)
	}
	retry := newAttempt(0)
	retry.Now = now
	second, err := RecordAttempt(ctx, db, retry)
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, second, now); err != nil {
		t.Fatal(err)
	}
	if st, _ := sw.State(ctx); st.Message != StartMessage("0.10.0") {
		t.Fatalf("the retry did not take the held maintenance over: %+v", st)
	}
	now = now.Add(2 * time.Minute)
	if err := SettleAttempts(ctx, db, "0.10.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	a1, _ := getAttempt(ctx, db, first.ID)
	a2, _ := getAttempt(ctx, db, second.ID)
	st, _ := sw.State(ctx)
	if st.Active || a1.Maintenance != MaintEnded || a2.State != AttemptCompleted || a2.Maintenance != MaintEnded {
		t.Errorf("maintenance %+v, first %s/%s, second %s/%s", st, a1.State, a1.Maintenance, a2.State, a2.Maintenance)
	}
}

// A late arrival interrupted between its two writes (completed, still
// held) is picked up by the next settle.
func TestUpdateMaintenanceLateArrivalResumes(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	now := t0
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
	a, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, a, now); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(WaitLimit + time.Minute)
	if err := SettleAttempts(ctx, db, "0.9.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE update_attempts SET state = ? WHERE id = ?`, AttemptCompleted, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := SettleAttempts(ctx, db, "0.10.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	got, _ := getAttempt(ctx, db, a.ID)
	if st, _ := sw.State(ctx); st.Active || got.Maintenance != MaintEnded {
		t.Errorf("maintenance %+v, attempt %s/%s", st, got.State, got.Maintenance)
	}
}

// A retry after a failure that the provider refuses changed nothing: the
// maintenance stays held (#380 review).
func TestUpdateMaintenanceRefusedRetryKeepsItHeld(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	now := t0
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
	first, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, first, now); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(WaitLimit + time.Minute)
	if err := SettleAttempts(ctx, db, "0.9.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	retry := newAttempt(0)
	retry.Now = now
	second, err := RecordAttempt(ctx, db, retry)
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, second, now); err != nil {
		t.Fatal(err)
	}
	if err := MarkRejected(ctx, db, second.ID, "auth", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	st, _ := sw.State(ctx)
	a1, _ := getAttempt(ctx, db, first.ID)
	a2, _ := getAttempt(ctx, db, second.ID)
	if !st.Active || st.Message != HeldMessage || a1.Maintenance != MaintHeld || a2.Maintenance != MaintHeld {
		t.Errorf("maintenance %+v, first %s, second %s/%s", st, a1.Maintenance, a2.State, a2.Maintenance)
	}
}

// An administrator who ended a failed update's held maintenance checked the
// server: a retry the provider then refuses ends its own maintenance and
// does not hold it again (#380 review).
func TestUpdateMaintenanceRefusedRetryAfterTheAdministratorEndedIt(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	now := t0
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
	first, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, first, now); err != nil {
		t.Fatal(err)
	}
	now = t0.Add(WaitLimit + time.Minute)
	if err := SettleAttempts(ctx, db, "0.9.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, maintenance.Change{}); err != nil {
		t.Fatal(err)
	}
	retry := newAttempt(0)
	retry.Now = now
	second, err := RecordAttempt(ctx, db, retry)
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, second, now); err != nil {
		t.Fatal(err)
	}
	if err := MarkRejected(ctx, db, second.ID, "auth", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	st, _ := sw.State(ctx)
	a1, _ := getAttempt(ctx, db, first.ID)
	a2, _ := getAttempt(ctx, db, second.ID)
	if st.Active || a1.Maintenance != MaintEnded || a2.Maintenance != MaintEnded {
		t.Errorf("maintenance %+v, first %s, second %s", st, a1.Maintenance, a2.Maintenance)
	}
}

// failThenRetryRefused: attempt one times out and holds maintenance, a
// retry takes it over and the provider refuses it.
func failThenRetryRefused(t *testing.T, ctx context.Context, db *sql.DB, sw *maintenance.Switch, now *time.Time) (Attempt, Attempt) {
	t.Helper()
	first, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, first, *now); err != nil {
		t.Fatal(err)
	}
	*now = t0.Add(WaitLimit + time.Minute)
	if err := SettleAttempts(ctx, db, "0.9.0", *now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	retry := newAttempt(0)
	retry.Now = *now
	second, err := RecordAttempt(ctx, db, retry)
	if err != nil {
		t.Fatal(err)
	}
	if err := StartMaintenance(ctx, db, sw, 0, second, *now); err != nil {
		t.Fatal(err)
	}
	if err := MarkRejected(ctx, db, second.ID, "unreachable", *now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	return first, second
}

// The first attempt's version comes up late after a refused retry: it
// still ends the held maintenance (#380 review).
func TestUpdateMaintenanceLateArrivalAfterARefusedRetry(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	now := t0
	sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
	first, second := failThenRetryRefused(t, ctx, db, sw, &now)
	now = now.Add(5 * time.Minute)
	if err := SettleAttempts(ctx, db, "0.10.0", now); err != nil {
		t.Fatal(err)
	}
	if err := SettleMaintenance(ctx, db, sw); err != nil {
		t.Fatal(err)
	}
	st, _ := sw.State(ctx)
	a1, _ := getAttempt(ctx, db, first.ID)
	a2, _ := getAttempt(ctx, db, second.ID)
	if st.Active || a1.State != AttemptCompleted || a1.Maintenance != MaintEnded || a2.Maintenance != MaintEnded {
		t.Errorf("maintenance %+v, first %s/%s, second %s/%s", st, a1.State, a1.Maintenance, a2.State, a2.Maintenance)
	}
}

// Held maintenance the administrator ended no longer shows as held on the
// update page after the next settle; one they made their own shows as
// theirs (#380 review).
func TestUpdateMaintenanceHeldFollowsTheAdministrator(t *testing.T) {
	ctx := context.Background()
	for _, ended := range []bool{true, false} {
		db := dbtest.Open(t)
		now := t0
		sw := &maintenance.Switch{DB: db, Now: func() time.Time { return now }}
		first, second := failThenRetryRefused(t, ctx, db, sw, &now)
		change := maintenance.Change{}
		want := MaintEnded
		if !ended {
			change = maintenance.Change{Active: true, Message: "Checking the server"}
			want = MaintUntouched
		}
		if _, err := sw.Set(ctx, maintenance.Actor{Name: "cli"}, change); err != nil {
			t.Fatal(err)
		}
		if err := SettleMaintenance(ctx, db, sw); err != nil {
			t.Fatal(err)
		}
		a1, _ := getAttempt(ctx, db, first.ID)
		a2, _ := getAttempt(ctx, db, second.ID)
		if a1.Maintenance != want || a2.Maintenance != want {
			t.Errorf("ended %v: first %q, second %q, want %q", ended, a1.Maintenance, a2.Maintenance, want)
		}
	}
}
