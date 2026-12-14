package safety

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/groups"
)

// The reasons a report gives (docs/contracts/safety/rules.json).
var reasons = []string{"spam", "harassment", "hate", "sexual", "violence", "selfHarm", "personalInfo", "impersonation", "other"}

// Reasons returns the report reasons in display order.
func Reasons() []string { return slices.Clone(reasons) }

// Limits of the texts, in characters.
const (
	MaxNoteRunes    = 1000
	MaxMessageRunes = 500
)

// The report states.
const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

// The moderation actions.
const (
	ActionDismiss = "dismiss"
	ActionHide    = "hide"
	ActionUnhide  = "unhide"
	ActionWarn    = "warn"
	ActionSuspend = "suspend"
)

var actions = []string{ActionDismiss, ActionHide, ActionUnhide, ActionWarn, ActionSuspend}

// Actions returns the moderation actions.
func Actions() []string { return slices.Clone(actions) }

// Target names what a report is about.
type Target struct {
	Kind string `json:"kind"`
	ID   int64  `json:"id"`
}

// ReportInput is a report as its author sends it.
type ReportInput struct {
	Target  Target `json:"target"`
	Reason  string `json:"reason"`
	Note    string `json:"note"`
	GroupID *int64 `json:"groupId"`
}

// NameRef is an id with a name.
type NameRef = auth.NameRef

// Report is one report as a moderator sees it. A server admin's view names
// the reporter (null once their account is gone); a group admin's view
// never carries the field.
type Report struct {
	ID         int64
	Target     Target
	Subject    NameRef
	Reporter   *NameRef
	Group      *NameRef
	Reason     string
	Note       string
	Status     string
	Resolution *string
	Hidden     bool
	// HiddenHere: a hide this scope may lift (the server's view: any hide;
	// a group's: the hide its admins made).
	HiddenHere   bool
	CreatedAt    string
	ResolvedAt   *string
	withReporter bool
}

// MarshalJSON writes the report; reporter only in the server's view.
func (r Report) MarshalJSON() ([]byte, error) {
	m := map[string]any{
		"id": r.ID, "target": r.Target, "subject": r.Subject, "group": r.Group, "reason": r.Reason, "note": r.Note,
		"status": r.Status, "resolution": r.Resolution, "hidden": r.Hidden, "hiddenHere": r.HiddenHere, "createdAt": r.CreatedAt, "resolvedAt": r.ResolvedAt,
	}
	if r.withReporter {
		m["reporter"] = r.Reporter
	}
	return json.Marshal(m)
}

// Scope is whose queue: the server's (every report) or one group's (the
// reports filed in it, never one about the viewing group admin).
type Scope struct {
	GroupID int64 // 0: the server
	Viewer  int64 // the group admin (group scope)
}

// ServerScope is the server admins' queue.
func ServerScope() Scope { return Scope{} }

// GroupScope is the queue of group g as its group admin viewer sees it.
func GroupScope(g, viewer int64) Scope { return Scope{GroupID: g, Viewer: viewer} }

func (sc Scope) server() bool { return sc.GroupID == 0 }

func validReason(r string) bool { return slices.Contains(reasons, r) }

// Report files a report by reporterID. It returns whether it was stored:
// a target the reporter may not know or see, oneself, an unknown id and a
// second open report by the same reporter are silently not stored (the API
// answers all alike). ErrInput for an unknown kind or reason or a bad note.
func (s *Store) Report(ctx context.Context, reporterID int64, in ReportInput) (bool, error) {
	if !validReason(in.Reason) {
		return false, fmt.Errorf("%w: unknown reason", ErrInput)
	}
	note, err := cleanText("note", in.Note, MaxNoteRunes)
	if err != nil {
		return false, err
	}
	var subject int64
	var group *int64
	switch k, registered := kindOf(in.Target.Kind); {
	case in.Target.Kind == KindUser:
		known, err := s.Knows(ctx, reporterID, in.Target.ID)
		if err != nil || !known {
			return false, err
		}
		subject = in.Target.ID
		if in.GroupID != nil {
			both := true
			for _, id := range []int64{reporterID, subject} {
				st, err := groups.StandingOf(ctx, s.DB, *in.GroupID, id)
				if err != nil {
					return false, err
				}
				both = both && st.Active()
			}
			if both {
				group = in.GroupID
			}
		}
	case registered:
		c, err := k.Lookup(ctx, s.DB, reporterID, in.Target.ID)
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !c.Visible {
			return false, nil
		}
		subject, group = c.Owner, c.GroupID
	default:
		return false, fmt.Errorf("%w: unknown target kind", ErrInput)
	}
	if subject == reporterID {
		return false, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin report: %w", err)
	}
	defer tx.Rollback()
	var open int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reports WHERE created_by = ? AND content_kind = ? AND content_id = ? AND status = 'open'`,
		reporterID, in.Target.Kind, in.Target.ID).Scan(&open); err != nil {
		return false, fmt.Errorf("read open reports: %w", err)
	}
	if open > 0 {
		return false, nil
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO reports (created_by, target_id, content_kind, content_id, group_id, reason, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, reporterID, subject, in.Target.Kind, in.Target.ID, group, in.Reason, note, s.now())
	if err != nil {
		return false, fmt.Errorf("insert report: %w", err)
	}
	id, _ := res.LastInsertId()
	// The reporter is the actor; the reported person is not named in the
	// log (the queue names them to moderators).
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "report_created", ActorID: reporterID,
		Detail: map[string]any{"reportId": id, "kind": in.Target.Kind, "reason": in.Reason}}); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit report: %w", err)
	}
	return true, nil
}

// reportColumns are a report's columns in a scope: hidden is any hide of
// the content, hiddenHere a hide the scope may lift (sc.GroupID is an
// integer, written into the SQL).
func reportColumns(sc Scope) string {
	here := ""
	if !sc.server() {
		here = ` AND h.scope_group = ` + strconv.FormatInt(sc.GroupID, 10)
	}
	return `r.id, r.content_kind, r.content_id, r.target_id, t.username, r.created_by, p.username, r.group_id, g.name,
	r.reason, r.note, r.status, r.resolution, r.created_at, r.resolved_at,
	EXISTS (SELECT 1 FROM hidden_content h WHERE h.content_kind = r.content_kind AND h.content_id = r.content_id),
	EXISTS (SELECT 1 FROM hidden_content h WHERE h.content_kind = r.content_kind AND h.content_id = r.content_id` + here + `)
	FROM reports r JOIN users t ON t.id = r.target_id LEFT JOIN users p ON p.id = r.created_by LEFT JOIN user_groups g ON g.id = r.group_id`
}

func scanReport(sc interface{ Scan(...any) error }, sc2 Scope) (Report, error) {
	var r Report
	var reporter, group sql.NullInt64
	var reporterName, groupName, resolution, resolved sql.NullString
	if err := sc.Scan(&r.ID, &r.Target.Kind, &r.Target.ID, &r.Subject.ID, &r.Subject.Name, &reporter, &reporterName, &group, &groupName,
		&r.Reason, &r.Note, &r.Status, &resolution, &r.CreatedAt, &resolved, &r.Hidden, &r.HiddenHere); err != nil {
		return Report{}, err
	}
	if sc2.server() {
		r.withReporter = true
		if reporter.Valid && reporterName.Valid {
			r.Reporter = &NameRef{ID: reporter.Int64, Name: reporterName.String}
		}
	}
	if group.Valid && groupName.Valid {
		r.Group = &NameRef{ID: group.Int64, Name: groupName.String}
	}
	if resolution.Valid {
		r.Resolution = &resolution.String
	}
	if resolved.Valid {
		r.ResolvedAt = &resolved.String
	}
	return r, nil
}

// scopeWhere is the queue's condition: a group's reports never include
// one about the viewing group admin.
func scopeWhere(sc Scope) (string, []any) {
	if sc.server() {
		return "1 = 1", nil
	}
	return "r.group_id = ? AND r.target_id <> ?", []any{sc.GroupID, sc.Viewer}
}

// CountOpen is how many open reports a scope's queue holds: the same
// condition as List, so a group admin's count never includes a report
// about themselves (the group dashboard, #382).
func (s *Store) CountOpen(ctx context.Context, sc Scope) (int64, error) {
	where, args := scopeWhere(sc)
	var n int64
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM reports r WHERE `+where+` AND r.status = ?`, append(args, StatusOpen)...).Scan(&n)
	return n, err
}

// MaxList is how many reports a queue lists at most (newest first).
const MaxList = 200

// List is the queue of a scope; status "" lists every state.
func (s *Store) List(ctx context.Context, sc Scope, status string) ([]Report, error) {
	where, args := scopeWhere(sc)
	if status != "" {
		if status != StatusOpen && status != StatusClosed {
			return nil, fmt.Errorf("%w: unknown status", ErrInput)
		}
		where += " AND r.status = ?"
		args = append(args, status)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT `+reportColumns(sc)+` WHERE `+where+` ORDER BY r.created_at DESC, r.id DESC LIMIT `+fmt.Sprint(MaxList), args...)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		r, err := scanReport(rows, sc)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Get is one report in a scope; ErrNotFound outside it.
func (s *Store) Get(ctx context.Context, sc Scope, id int64) (Report, error) {
	where, args := scopeWhere(sc)
	r, err := scanReport(s.DB.QueryRowContext(ctx, `SELECT `+reportColumns(sc)+` WHERE r.id = ? AND `+where, append([]any{id}, args...)...), sc)
	if errors.Is(err, sql.ErrNoRows) {
		return Report{}, ErrNotFound
	}
	if err != nil {
		return Report{}, fmt.Errorf("read report: %w", err)
	}
	return r, nil
}

// Act takes a moderation action on a report in a scope, closes it and
// audits it (report_action: the moderator, the reported person, reportId and
// the action). Group admins may dismiss, hide, unhide and warn; suspending
// is for server admins and never reaches an administrator. hide and unhide
// are for content only. A hide belongs to its scope (#330 review authz-3):
// a group admin's unhide lifts only their group's hide (ErrNotAllowed when
// the only hides are another scope's); a server admin's lifts every hide.
// message goes with a warning.
func (s *Store) Act(ctx context.Context, actorID int64, sc Scope, reportID int64, action, message string) (Report, error) {
	if !slices.Contains(actions, action) {
		return Report{}, fmt.Errorf("%w: unknown action", ErrInput)
	}
	r, err := s.Get(ctx, sc, reportID)
	if err != nil {
		return Report{}, err
	}
	msg := ""
	switch action {
	case ActionHide, ActionUnhide:
		if r.Target.Kind == KindUser {
			return Report{}, fmt.Errorf("%w: only content can be hidden", ErrInput)
		}
	case ActionWarn:
		if msg, err = cleanText("message", message, MaxMessageRunes); err != nil {
			return Report{}, err
		}
	case ActionSuspend:
		if !sc.server() {
			return Report{}, ErrNotAllowed
		}
		ok, admin, err := accountState(ctx, s.DB, r.Subject.ID)
		if err != nil {
			return Report{}, err
		}
		if admin {
			return Report{}, ErrNotAllowed
		}
		if ok {
			if s.Suspend == nil {
				return Report{}, errors.New("safety: no Suspend configured")
			}
			if err := s.Suspend(ctx, actorID, r.Subject.ID); err != nil {
				return Report{}, err
			}
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Report{}, fmt.Errorf("begin report action: %w", err)
	}
	defer tx.Rollback()
	at := s.now()
	switch action {
	case ActionHide:
		if _, err := tx.ExecContext(ctx, `INSERT INTO hidden_content (content_kind, content_id, scope_group, report_id, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (content_kind, content_id, scope_group) DO NOTHING`, r.Target.Kind, r.Target.ID, sc.GroupID, r.ID, actorID, at); err != nil {
			return Report{}, fmt.Errorf("hide: %w", err)
		}
	case ActionUnhide:
		if sc.server() {
			if _, err := tx.ExecContext(ctx, `DELETE FROM hidden_content WHERE content_kind = ? AND content_id = ?`, r.Target.Kind, r.Target.ID); err != nil {
				return Report{}, fmt.Errorf("unhide: %w", err)
			}
			break
		}
		if r.Hidden && !r.HiddenHere {
			return Report{}, ErrNotAllowed
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM hidden_content WHERE content_kind = ? AND content_id = ? AND scope_group = ?`, r.Target.Kind, r.Target.ID, sc.GroupID); err != nil {
			return Report{}, fmt.Errorf("unhide: %w", err)
		}
	case ActionWarn:
		source, group := SourceServer, (*int64)(nil)
		if !sc.server() {
			source, group = SourceGroup, &sc.GroupID
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO safety_warnings (user_id, source, group_id, reason, message, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.Subject.ID, source, group, r.Reason, msg, actorID, at); err != nil {
			return Report{}, fmt.Errorf("warn: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE reports SET status = 'closed', resolution = ?, updated_by = ?, resolved_at = ? WHERE id = ?`,
		action, actorID, at, r.ID); err != nil {
		return Report{}, fmt.Errorf("close report: %w", err)
	}
	detail := map[string]any{"reportId": r.ID, "to": action}
	if !sc.server() {
		detail["groupId"] = sc.GroupID
	}
	target := r.Subject.ID
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "report_action", ActorID: actorID, TargetID: &target, Detail: detail}); err != nil {
		return Report{}, err
	}
	if err := tx.Commit(); err != nil {
		return Report{}, fmt.Errorf("commit report action: %w", err)
	}
	return s.Get(ctx, sc, reportID)
}
