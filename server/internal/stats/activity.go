// Package stats aggregates the study-event log into the numbers the
// home heatmap shows, in SQL, driven by the core activity rules
// (rules.go).
package stats

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"qinqin/internal/events"
	"qinqin/internal/studyday"
)

// tsLayout is the stored event instant format (study_events.ts); window
// bounds use exactly it so text comparison stays chronological.
const tsLayout = "2006-01-02T15:04:05Z"

// Cell is the activity of one rule in one learner day and workspace.
type Cell struct {
	Day       string  `json:"day"`
	Workspace int64   `json:"workspace"`
	Type      string  `json:"type"`
	Points    int64   `json:"points"`
	Raw       float64 `json:"raw"`
}

// Activity returns the non-zero cells of the user's events for the
// given rules, bucketed by the learner's day: windows come from
// studyday.History.Windows (ascending, contiguous; an empty window, a
// skipped date, has no events and no cell). A non-nil workspace
// restricts the cells to that workspace. The result is sorted by day,
// workspace, type and is never nil.
func Activity(ctx context.Context, sqlDB *sql.DB, userID int64, windows []studyday.Window, workspace *int64, rules []Rule) ([]Cell, error) {
	cells := []Cell{}
	type jsonWindow struct {
		D  string `json:"d"`
		Lo string `json:"lo"`
		Hi string `json:"hi"`
	}
	var list []jsonWindow
	var first, last time.Time
	for _, w := range windows {
		if !w.Start.Before(w.End) {
			continue
		}
		if len(list) == 0 {
			first = w.Start
		}
		last = w.End
		list = append(list, jsonWindow{w.Day.String(), w.Start.UTC().Format(tsLayout), w.End.UTC().Format(tsLayout)})
	}
	if len(list) == 0 {
		return cells, nil
	}
	encoded, err := json.Marshal(list)
	if err != nil {
		return nil, fmt.Errorf("stats: encode windows: %w", err)
	}
	fromS, toS := first.UTC().Format(tsLayout), last.UTC().Format(tsLayout)
	// The plain count rules (every drill, scripts) share one statement
	// (#589): one index range per type and window, as before, but one
	// round trip instead of one per rule.
	var counted []string
	for _, r := range rules {
		if r.Kind() == KindCount && r.Type != reviewType && r.Type != practiceType {
			counted = append(counted, r.Type)
		}
	}
	if len(counted) > 1 {
		got, err := countCells(ctx, sqlDB, userID, counted, workspace, string(encoded))
		if err != nil {
			return nil, err
		}
		cells = append(cells, got...)
	} else {
		counted = nil
	}
	// The replaced reviews and practice answers, read once for both rules.
	voided := ""
	for _, r := range rules {
		if slices.Contains(counted, r.Type) {
			continue
		}
		query := ruleQuery(r, workspace != nil)
		args := ruleArgs(r, userID, r.Type, fromS, toS, workspace, string(encoded))
		if r.Type == reviewType || r.Type == practiceType {
			if voided == "" {
				v, err := replacedReviews(ctx, sqlDB, userID, fromS, toS)
				if err != nil {
					return nil, err
				}
				voided = v
			}
			query = withoutReplaced(query)
			args = append(args, voided)
		}
		rows, err := sqlDB.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, fmt.Errorf("stats: activity of %s: %w", r.Type, err)
		}
		for rows.Next() {
			c := Cell{Type: r.Type}
			if err := rows.Scan(&c.Day, &c.Workspace, &c.Points, &c.Raw); err != nil {
				rows.Close()
				return nil, fmt.Errorf("stats: scan activity of %s: %w", r.Type, err)
			}
			if c.Points > 0 {
				cells = append(cells, c)
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, fmt.Errorf("stats: activity of %s: %w", r.Type, err)
		}
	}
	sort.Slice(cells, func(i, j int) bool {
		a, b := cells[i], cells[j]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		if a.Workspace != b.Workspace {
			return a.Workspace < b.Workspace
		}
		return a.Type < b.Type
	})
	return cells, nil
}

// Parameters are numbered so one statement shape serves every kind:
// ?1 user, ?2 type, ?3 from, ?4 to (exclusive; the first window's start
// and the last one's end; not referenced by the statements, see below),
// ?5 workspace, ?6 payload field, ?7 min, ?8
// max, ?9 pointsPer, ?10 the day windows as JSON [{"d","lo","hi"}].
// Field names come from validated rules and are bound, never
// concatenated into SQL.
//
// CROSS JOIN fixes json_each (the windows) as the outer loop and
// study_events as the inner one, searched once per window on the type
// index with ts >= lo AND ts < hi. INDEXED BY pins that index (renaming
// or dropping idx_study_events_user_type_ts in a migration needs a
// matching change here, or every activity query fails with "no such
// index"): with a workspace filter the planner otherwise prefers
// idx_study_events_workspace_ts (which ignores the type) on a table it
// has no statistics for. The overall bounds ?3/?4 are deliberately not
// in the WHERE clause: with them the planner takes the whole range as
// the index constraint and filters every window against it (91 days
// cost 8 s on 400k events); without them each window is its own index
// range. The study_events columns are qualified where
// json_each has a column of the same name (type).
const window = `FROM json_each(?10) AS w CROSS JOIN study_events INDEXED BY idx_study_events_user_type_ts
	WHERE study_events.user_id = ?1 AND study_events.type = ?2
	AND ts >= w.value->>'lo' AND ts < w.value->>'hi'`

// countCells scores several plain count rules in one statement: the
// window query of a count rule with the type taken from ?2 as a JSON
// array, grouped by type too. Each type is still its own index range per
// window (the CROSS JOIN keeps json_each outside study_events).
func countCells(ctx context.Context, sqlDB *sql.DB, userID int64, types []string, workspace *int64, windows string) ([]Cell, error) {
	encoded, err := json.Marshal(types)
	if err != nil {
		return nil, fmt.Errorf("stats: encode types: %w", err)
	}
	where := strings.Replace(window, `FROM json_each(?10) AS w CROSS JOIN`, `FROM json_each(?10) AS w CROSS JOIN json_each(?2) AS t CROSS JOIN`, 1)
	where = strings.Replace(where, `study_events.type = ?2`, `study_events.type = t.value`, 1)
	if workspace != nil {
		where += ` AND workspace_id = ?5`
	}
	query := `SELECT ty, d, ws, COUNT(*) FROM (
		SELECT t.value AS ty, w.value->>'d' AS d, workspace_id AS ws ` + where + `
	) GROUP BY ty, d, ws`
	args := ruleArgs(Rule{}, userID, string(encoded), "", "", workspace, windows)
	rows, err := sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("stats: activity of %d count rules: %w", len(types), err)
	}
	defer rows.Close()
	var cells []Cell
	for rows.Next() {
		var c Cell
		if err := rows.Scan(&c.Type, &c.Day, &c.Workspace, &c.Points); err != nil {
			return nil, fmt.Errorf("stats: scan count rules: %w", err)
		}
		c.Raw = float64(c.Points)
		if c.Points > 0 {
			cells = append(cells, c)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("stats: activity of %d count rules: %w", len(types), err)
	}
	return cells, nil
}

// ruleQuery returns the SQL that scores one rule, grouped by learner day
// and workspace, selecting day, workspace, points, raw.
func ruleQuery(rule Rule, withWorkspace bool) string {
	where := window
	if withWorkspace {
		where += ` AND workspace_id = ?5`
	}
	switch rule.Kind() {
	case KindMeasure:
		// Real division: integer r / p would truncate (301 s must give 2).
		return `SELECT d, ws, SUM(CAST(q AS INTEGER) + (q > CAST(q AS INTEGER))), SUM(r) FROM (
			SELECT d, ws, r, r * 1.0 / ?9 AS q FROM (
				SELECT d, ws, MIN(v, ?8) AS r FROM (
					SELECT w.value->>'d' AS d, workspace_id AS ws,
						CASE WHEN json_valid(payload) THEN
							CASE WHEN json_type(payload, '$.' || ?6) IN ('integer', 'real')
							THEN json_extract(payload, '$.' || ?6) END
						END AS v ` + where + `
				) WHERE v >= ?7
			)
		) GROUP BY d, ws`
	case KindDistinct:
		if item, ok := items[rule.Item]; ok {
			return `SELECT d, ws, COUNT(DISTINCT v), COUNT(DISTINCT v) FROM (
			SELECT w.value->>'d' AS d, workspace_id AS ws, ` + item + ` AS v ` + where + `
		) GROUP BY d, ws`
		}
		return `SELECT d, ws, COUNT(DISTINCT v), COUNT(DISTINCT v) FROM (
			SELECT w.value->>'d' AS d, workspace_id AS ws,
				CASE WHEN json_valid(payload) THEN
					CASE WHEN json_type(payload, '$.' || ?6) = 'text'
					THEN json_extract(payload, '$.' || ?6) END
				END AS v ` + where + `
		) GROUP BY d, ws`
	default:
		return `SELECT d, ws, COUNT(*), COUNT(*) FROM (
			SELECT w.value->>'d' AS d, workspace_id AS ws ` + where + `
		) GROUP BY d, ws`
	}
}

// ruleArgs returns the ten positional arguments every statement refers
// to (SQLite counts up to the highest ?N used, and ?10 is always used);
// slots a rule does not need stay nil.
func ruleArgs(rule Rule, userID int64, typ, from, to string, workspace *int64, windows string) []any {
	var ws any
	if workspace != nil {
		ws = *workspace
	}
	args := []any{userID, typ, from, to, ws, nil, nil, nil, nil, windows}
	switch rule.Kind() {
	case KindMeasure:
		args[5], args[6], args[7], args[8] = rule.Measure.Field, rule.Measure.Min, rule.Measure.Max, rule.PointsPer
	case KindDistinct:
		args[5] = rule.DistinctBy
	}
	return args
}

// reviewType is the core review event: a changed grade (#131) replaces an
// earlier review, which then scores nothing (events.Replaced). A practice
// answer (#303) follows the same rule among practice answers.
const (
	reviewType   = "review"
	practiceType = "practice"
)

// withoutReplaced narrows a rule statement to events not listed in ?11
// (a JSON array of ids).
func withoutReplaced(query string) string {
	return strings.Replace(query, window, window+` AND study_events.id NOT IN (SELECT value FROM json_each(?11))`, 1)
}

// replacedReviews returns, as a JSON array, the ids of the user's reviews
// and practice answers (#303, each type a rule of its own) in [from, to)
// that a changed grade replaced (docs/contracts/events/
// review-replace.json). A link needs the same second, so a family never
// leaves the window: the replacements in it are read first, then their
// targets by id, always of this user only. The LIKE prefilter skips the
// JSON parse of every review that has no "replaces" text at all (a payload
// writing the key with escapes is not a replacement any client writes).
func replacedReviews(ctx context.Context, sqlDB *sql.DB, userID int64, from, to string) (string, error) {
	scan := func(rows *sql.Rows, list []events.Review) ([]events.Review, error) {
		defer rows.Close()
		for rows.Next() {
			var r events.Review
			var payload string
			if err := rows.Scan(&r.ID, &r.WorkspaceID, &r.TS, &r.Type, &payload); err != nil {
				return nil, err
			}
			r.Payload = json.RawMessage(payload)
			list = append(list, r)
		}
		return list, rows.Err()
	}
	rows, err := sqlDB.QueryContext(ctx, `SELECT id, workspace_id, ts, type, payload FROM study_events INDEXED BY idx_study_events_user_type_ts
		WHERE user_id = ? AND type IN (?, ?) AND ts >= ? AND ts < ?
		AND payload LIKE '%"replaces"%' AND json_valid(payload) AND json_type(payload, '$.replaces') = 'text'`, userID, reviewType, practiceType, from, to)
	if err != nil {
		return "", fmt.Errorf("stats: replaced reviews: %w", err)
	}
	list, err := scan(rows, nil)
	if err != nil {
		return "", fmt.Errorf("stats: replaced reviews: %w", err)
	}
	if len(list) == 0 {
		return "[]", nil
	}
	targets := []string{}
	for _, r := range list {
		var p struct {
			Replaces string `json:"replaces"`
		}
		if json.Unmarshal(r.Payload, &p) == nil && p.Replaces != "" {
			targets = append(targets, p.Replaces)
		}
	}
	ids, _ := json.Marshal(targets)
	rows, err = sqlDB.QueryContext(ctx, `SELECT id, workspace_id, ts, type, payload FROM study_events
		WHERE user_id = ? AND type IN (?, ?) AND id IN (SELECT value FROM json_each(?))`, userID, reviewType, practiceType, string(ids))
	if err != nil {
		return "", fmt.Errorf("stats: replaced review targets: %w", err)
	}
	if list, err = scan(rows, list); err != nil {
		return "", fmt.Errorf("stats: replaced review targets: %w", err)
	}
	voided := []string{}
	for id := range events.Replaced(list) {
		voided = append(voided, id)
	}
	sort.Strings(voided)
	out, _ := json.Marshal(voided)
	return string(out), nil
}
