package update

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"qinqin/internal/maintenance"
)

// Maintenance around an update (#380): the apply switches maintenance on
// before it asks the provider, and the settle switches it off again once the
// new version runs, or keeps it on when the update failed.

// What an update did with maintenance (update_attempts.maintenance, an
// attempt's maintenance field; docs/contracts/updates/apply.json).
const (
	MaintUntouched = ""      // it was already on (or forced): the administrator's own
	MaintOn        = "on"    // switched on by this update, not settled yet
	MaintEnded     = "ended" // switched off again: the new version runs, or the provider refused
	MaintHeld      = "held"  // the update failed: maintenance stays on for an administrator
)

// UpdateActor is the actor of the maintenance changes an update makes.
var UpdateActor = maintenance.Actor{Name: "update"}

// StartMessage is the maintenance message while an update to target runs.
func StartMessage(target string) string {
	return fmt.Sprintf("Updating to version %s. Changes are paused for a few minutes.", target)
}

// HeldMessage is the maintenance message after an update failed.
const HeldMessage = "An update did not finish. Changes stay paused until an administrator has checked the server and ends maintenance."

// StartMaintenance switches maintenance on for attempt a, by the
// administrator actorID, with an expected end of WaitLimit from now. When it
// is already on (the administrator's own, or forced) it is left alone and
// the update will not end it; a failed update's held maintenance is taken
// over (the failed attempt stays held until this one completes).
func StartMaintenance(ctx context.Context, db *sql.DB, sw *maintenance.Switch, actorID int64, a Attempt, now time.Time) error {
	// Marked first: maintenance switched on with no mark would never be
	// ended by a settle. A mark with maintenance still off settles as ended.
	if err := markMaintenance(ctx, db, a.ID, MaintOn); err != nil {
		return err
	}
	start := maintenance.Change{Active: true, Message: StartMessage(a.Target), Until: now.Add(WaitLimit), OnlyIfOff: true}
	_, err := sw.Set(ctx, maintenance.Actor{ID: actorID}, start)
	if err == nil {
		// Maintenance was off: an administrator ended what a failed
		// attempt held, so that one is over and a refusal of this one
		// must not hold it again (heldBefore).
		_, err = db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE maintenance = ? AND id < ?`, MaintEnded, MaintHeld, a.ID)
		return err
	}
	if errors.Is(err, maintenance.ErrAlreadyOn) && sw.Forced == nil {
		// A failed update's held maintenance is the update's, not the
		// administrator's: the next attempt takes it over, and its settle
		// ends it (#380 review). Otherwise it stayed on after a retry that
		// worked.
		start.OnlyIfOff = false
		start.OnlyIf = func(cur maintenance.State) bool { return cur.Active && cur.Message == HeldMessage }
		if _, err = sw.Set(ctx, maintenance.Actor{ID: actorID}, start); err == nil {
			// The failed attempt stays "held" until this one completes; a
			// refusal holds the maintenance again (SettleMaintenance).
			return nil
		}
		if errors.Is(err, maintenance.ErrChanged) {
			err = maintenance.ErrAlreadyOn
		}
	}
	if err != nil {
		if errors.Is(err, maintenance.ErrAlreadyOn) {
			err = nil // the administrator's own (or forced): left alone
		}
		if uerr := markMaintenance(ctx, db, a.ID, MaintUntouched); uerr != nil {
			return errors.Join(err, uerr)
		}
		return err
	}
	return nil
}

var settleMu sync.Mutex

// changedMeanwhile is an attempt's maintenance once an administrator changed
// it between the settle's read and its write: ended by them, or theirs.
func changedMeanwhile(st maintenance.State) string {
	if st.Active {
		return MaintUntouched
	}
	return MaintEnded
}

// ownedBy reports whether maintenance in st is still the one attempt
// started at requested switched on: its message, and on since then. An
// administrator who ended it and switched it on again, or changed its
// message, made it their own.
func ownedBy(st maintenance.State, target string, requested time.Time) bool {
	// HeldMessage: a timed-out attempt whose version came up later
	// (settleLateArrival); only the newest attempt gets there.
	if st.Message != StartMessage(target) && st.Message != HeldMessage {
		return false
	}
	return st.Since.IsZero() || !st.Since.After(requested.Add(time.Minute))
}

func markMaintenance(ctx context.Context, db *sql.DB, id int64, state string) error {
	_, err := db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE id = ?`, state, id)
	return err
}

// SettleMaintenance decides the maintenance of the settled attempts that
// switched it on: a completed or refused update ends it, a failed one (timed
// out, or an older version came up) keeps it on with HeldMessage and no
// expected end. Maintenance an administrator already ended stays off, and
// maintenance they switched on again or changed is theirs and left alone.
// While QINQIN_MAINTENANCE forces maintenance on, a completed update cannot
// end it; the attempt stays "on" so a later settle ends it.
// Run it after SettleAttempts.
func SettleMaintenance(ctx context.Context, db *sql.DB, sw *maintenance.Switch) error {
	// One settle at a time (the update page, the settle after the wait and
	// the start can meet): a second one would read the first's held message
	// as not the update's own and record "" over "held".
	settleMu.Lock()
	defer settleMu.Unlock()
	rows, err := db.QueryContext(ctx, `SELECT id, state, target_version, requested_at FROM update_attempts
		WHERE maintenance = ? AND state NOT IN (?, ?) ORDER BY id`,
		MaintOn, AttemptRequested, AttemptSent)
	if err != nil {
		return err
	}
	type settled struct {
		id            int64
		state, target string
		requested     string
	}
	var list []settled
	for rows.Next() {
		var s settled
		if err := rows.Scan(&s.id, &s.state, &s.target, &s.requested); err != nil {
			rows.Close()
			return err
		}
		list = append(list, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, s := range list {
		st, err := sw.State(ctx)
		if err != nil {
			return err
		}
		requested, _ := time.Parse(time.RFC3339, s.requested)
		// Checked again inside the write's transaction: an administrator
		// may take maintenance over between this read and the write.
		owned := func(cur maintenance.State) bool { return cur.Active && ownedBy(cur, s.target, requested) }
		next := MaintEnded
		switch {
		case !st.Active:
		case !ownedBy(st, s.target, requested):
			next = MaintUntouched
		case s.state == AttemptRejected && heldBefore(ctx, db, s.id):
			// A refused retry of a failed update changed nothing: the
			// server is still the one that failed, so it stays held.
			next = MaintHeld
			now, err := sw.Set(ctx, UpdateActor, maintenance.Change{Active: true, Message: HeldMessage, OnlyIf: owned})
			switch {
			case errors.Is(err, maintenance.ErrChanged):
				next = changedMeanwhile(now)
			case err != nil:
				return err
			}
		case s.state == AttemptCompleted || s.state == AttemptRejected:
			now, err := sw.Set(ctx, UpdateActor, maintenance.Change{OnlyIf: owned})
			switch {
			case errors.Is(err, maintenance.ErrForced):
				continue
			case errors.Is(err, maintenance.ErrChanged):
				next = changedMeanwhile(now)
			case err != nil:
				return err
			}
		default:
			next = MaintHeld
			now, err := sw.Set(ctx, UpdateActor, maintenance.Change{Active: true, Message: HeldMessage, OnlyIf: owned})
			switch {
			case errors.Is(err, maintenance.ErrChanged):
				next = changedMeanwhile(now)
			case err != nil:
				return err
			}
		}
		// Only from "on" (settleMu orders the settles of one server).
		if _, err := db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE id = ? AND maintenance = ?`, next, s.id, MaintOn); err != nil {
			return err
		}
		if s.state == AttemptCompleted && next == MaintEnded {
			// The failed attempts whose held maintenance this one ended
			// (taken over, or held again by a refused retry).
			if _, err := db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE maintenance = ? AND id <> ?`, MaintEnded, MaintHeld, s.id); err != nil {
				return err
			}
		}
	}
	return releaseHeld(ctx, db, sw)
}

// releaseHeld brings the held attempts in step once no update is under way:
// maintenance an administrator ended makes them ended, and maintenance they
// made their own (another message) makes them "" (#380 review); otherwise
// the update page kept saying maintenance stays on.
func releaseHeld(ctx context.Context, db *sql.DB, sw *maintenance.Switch) error {
	var on int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM update_attempts WHERE maintenance = ?`, MaintOn).Scan(&on); err != nil {
		return err
	}
	if on > 0 || sw.Forced != nil {
		return nil // a takeover keeps the failed attempt held until it settles
	}
	st, err := sw.State(ctx)
	if err != nil {
		return err
	}
	next := MaintEnded
	switch {
	case st.Active && st.Message == HeldMessage:
		return nil
	case st.Active:
		next = MaintUntouched
	}
	_, err = db.ExecContext(ctx, `UPDATE update_attempts SET maintenance = ? WHERE maintenance = ?`, next, MaintHeld)
	return err
}

// heldBefore reports whether an attempt before id still holds maintenance:
// id took it over (StartMaintenance).
func heldBefore(ctx context.Context, db *sql.DB, id int64) bool {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM update_attempts WHERE maintenance = ? AND id < ?`, MaintHeld, id).Scan(&n)
	return err == nil && n > 0
}
