package friends

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"qinqin/internal/courses"
	"qinqin/internal/stats"
	"qinqin/internal/studyday"
)

// The numbers a person shares (docs/contracts/friends/README.md "The shared
// view"), computed on request from their event log and rows; never stored.

// Streak is the Stats streak: consecutive learner days with a review or a
// grammar lesson run, counted from today, or from yesterday while today
// has none. Vacation days are not applied.
type Streak struct {
	Current   int  `json:"current"`
	TodayDone bool `json:"todayDone"`
}

// Week is the current ISO week (Monday to today) of the person.
type Week struct {
	From         string `json:"from"`
	DaysActive   int    `json:"daysActive"`
	Reviews      int    `json:"reviews"`
	StudyMinutes int    `json:"studyMinutes"`
}

// GoalToday is one workspace's primary goal of today and how far it got.
type GoalToday struct {
	Language string `json:"language"`
	Metric   string `json:"metric"`
	Target   int    `json:"target"`
	Amount   int    `json:"amount"`
	Unit     string `json:"unit"` // count or minutes
	Met      bool   `json:"met"`
}

// Goals is the shared goal item: every workspace with a goal today.
type Goals struct {
	Workspaces []GoalToday `json:"workspaces"`
}

// Course is the course of the newest course step: its title, the section
// and the section's level (nil for a start section). All nil: no course.
type Course struct {
	Title   courses.Title `json:"title"`
	Section courses.Title `json:"section"`
	Level   *int          `json:"level"`
}

// Shared is what one person shows a friend; an item not shared is nil.
type Shared struct {
	Streak *Streak `json:"streak"`
	Goal   *Goals  `json:"goal"`
	Week   *Week   `json:"week"`
	Course *Course `json:"course"`
}

// studyTimeRule is the flashcards study time (docs/contracts/goals/,
// flashcards:studyTime): every review's meta.durationMs, capped at 60 s;
// raw is milliseconds.
var studyTimeRule = stats.Rule{Type: "review", Feature: "flashcards", Measure: &stats.Measure{Field: "meta.durationMs", Min: 0, Max: 60000}, PointsPer: 60000}

func ruleOf(typ string) (stats.Rule, bool) {
	for _, r := range stats.Rules {
		if r.Type == typ {
			return r, true
		}
	}
	return stats.Rule{}, false
}

// Monday is the first day of the ISO week of d.
func Monday(d studyday.Date) studyday.Date {
	wd := int(time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Weekday())
	if wd == 0 {
		wd = 7
	}
	return d.AddDays(-(wd - 1))
}

// Today is the person's learner date now.
func Today(ctx context.Context, db *sql.DB, userID int64, now time.Time) (studyday.History, studyday.Date, error) {
	hist, _, err := studyday.Load(ctx, db, userID)
	if err != nil {
		return studyday.History{}, studyday.Date{}, err
	}
	return hist, hist.DayOf(now), nil
}

// Day is a person's learner-day history and their date today, read once
// and handed to every number computed for them in one request (#589).
type Day struct {
	Hist  studyday.History
	Today studyday.Date
}

// DayOf reads the person's Day at now.
func DayOf(ctx context.Context, db *sql.DB, userID int64, now time.Time) (Day, error) {
	hist, today, err := Today(ctx, db, userID, now)
	return Day{Hist: hist, Today: today}, err
}

// Numbers computes the items of sh for userID at now.
func Numbers(ctx context.Context, db *sql.DB, userID int64, sh Sharing, now time.Time) (Shared, error) {
	if !sh.Any() {
		return Shared{}, nil
	}
	d, err := DayOf(ctx, db, userID, now)
	if err != nil {
		return Shared{}, err
	}
	return NumbersOn(ctx, db, userID, sh, d)
}

// NumbersOn is Numbers for a Day already read.
func NumbersOn(ctx context.Context, db *sql.DB, userID int64, sh Sharing, d Day) (Shared, error) {
	var out Shared
	if !sh.Any() {
		return out, nil
	}
	hist, today := d.Hist, d.Today
	var err error
	if sh.Streak {
		if out.Streak, err = streakOf(ctx, db, userID, hist, today); err != nil {
			return out, err
		}
	}
	if sh.Week {
		if out.Week, err = weekOf(ctx, db, userID, hist, today); err != nil {
			return out, err
		}
	}
	if sh.Goal {
		if out.Goal, err = goalsOf(ctx, db, userID, hist, today); err != nil {
			return out, err
		}
	}
	if sh.Course {
		if out.Course, err = courseOf(ctx, db, userID); err != nil {
			return out, err
		}
	}
	return out, nil
}

func streakOf(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, today studyday.Date) (*Streak, error) {
	var rules []stats.Rule
	for _, typ := range []string{"review", "grammar"} {
		if r, ok := ruleOf(typ); ok {
			rules = append(rules, r)
		}
	}
	cells, err := stats.Activity(ctx, db, userID, hist.Windows(today.AddDays(-365), today), nil, rules)
	if err != nil {
		return nil, fmt.Errorf("friends: streak: %w", err)
	}
	days := map[string]bool{}
	for _, c := range cells {
		if c.Raw > 0 {
			days[c.Day] = true
		}
	}
	return &Streak{Current: StreakFrom(days, today), TodayDone: days[today.String()]}, nil
}

// StreakFrom counts the run of days ending today, or ending yesterday while
// today is not in days (contract fixture streak.json).
func StreakFrom(days map[string]bool, today studyday.Date) int {
	d := today
	if !days[d.String()] {
		d = d.AddDays(-1)
	}
	n := 0
	for days[d.String()] && n <= 366 {
		n++
		d = d.AddDays(-1)
	}
	return n
}

func weekOf(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, today studyday.Date) (*Week, error) {
	return WeekBetween(ctx, db, userID, hist, Monday(today), today)
}

// WeekBetween is the Week numbers of the learner days from..to (a week's
// Monday up to its Sunday or today): days active, reviews and study
// minutes, by the rules of the friends' week (also the group board's).
func WeekBetween(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, from, to studyday.Date) (*Week, error) {
	cells, err := stats.Activity(ctx, db, userID, hist.Windows(from, to), nil, stats.Rules)
	if err != nil {
		return nil, fmt.Errorf("friends: week: %w", err)
	}
	w := &Week{From: from.String()}
	days := map[string]bool{}
	for _, c := range cells {
		if c.Raw > 0 {
			days[c.Day] = true
		}
		if c.Type == "review" {
			w.Reviews += int(c.Raw)
		}
	}
	w.DaysActive = len(days)
	ms, err := studyTime(ctx, db, userID, hist, from, to, nil)
	if err != nil {
		return nil, err
	}
	for _, v := range ms {
		w.StudyMinutes += int(v)
	}
	w.StudyMinutes /= 60000
	return w, nil
}

// studyTime is the study milliseconds per learner day of from..to: the
// capped answer time of reviews (studyTimeRule) plus the time of finished
// course lessons (lessonTime), as docs/contracts/goals/ counts
// flashcards:studyTime.
func studyTime(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, from, to studyday.Date, workspace *int64) (map[string]float64, error) {
	cells, err := stats.Activity(ctx, db, userID, hist.Windows(from, to), workspace, []stats.Rule{studyTimeRule})
	if err != nil {
		return nil, fmt.Errorf("friends: study time: %w", err)
	}
	out, err := lessonTime(ctx, db, userID, hist, from, to, workspace)
	if err != nil {
		return nil, fmt.Errorf("friends: lesson time: %w", err)
	}
	for _, c := range cells {
		out[c.Day] += c.Raw
	}
	return out, nil
}

// maxLessonMs caps the time one course lesson counts (docs/contracts/goals/).
const maxLessonMs = 30 * 60 * 1000

// lessonTime is the time of finished course lessons per learner day of
// from..to (the day of the finish), in milliseconds: each lesson-finished
// counts the time since the latest lesson-started of the same lesson
// (workspace, course, unit, lesson) after that lesson's previous finish,
// capped at maxLessonMs; a finish without such a start counts nothing.
// Every course event of the person is read (a start may lie days before),
// a few per lesson.
func lessonTime(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, from, to studyday.Date, workspace *int64) (map[string]float64, error) {
	q := `SELECT id, workspace_id, ts, type, payload FROM study_events WHERE user_id = ? AND type = ?`
	args := []any{userID, courses.EventType}
	if workspace != nil {
		q += ` AND workspace_id = ?`
		args = append(args, *workspace)
	}
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type step struct {
		key  string
		at   time.Time
		id   string
		done bool
	}
	var steps []step
	for rows.Next() {
		var e courses.StoredEvent
		var ws int64
		var payload string
		if err := rows.Scan(&e.ID, &ws, &e.TS, &e.Type, &payload); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		p, ok := courses.ParseProgress(e)
		if !ok || (p.Kind != courses.EventLessonStarted && p.Kind != courses.EventLessonFinished) {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, e.TS)
		if err != nil {
			continue
		}
		key, _ := json.Marshal([]any{ws, p.Course, p.Unit, p.Lesson})
		steps = append(steps, step{key: string(key), at: at, id: e.ID, done: p.Kind == courses.EventLessonFinished})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(steps, func(i, j int) bool {
		if !steps[i].at.Equal(steps[j].at) {
			return steps[i].at.Before(steps[j].at)
		}
		return steps[i].id < steps[j].id
	})
	started := map[string]time.Time{}
	out := map[string]float64{}
	for _, s := range steps {
		if !s.done {
			started[s.key] = s.at
			continue
		}
		start, ok := started[s.key]
		delete(started, s.key)
		if !ok {
			continue
		}
		day := hist.DayOf(s.at)
		if day.Before(from) || to.Before(day) {
			continue
		}
		out[day.String()] += float64(min(s.at.Sub(start).Milliseconds(), maxLessonMs))
	}
	return out, nil
}

// DaysReached counts the learner days of the ISO week starting at monday
// (up to today) on which the person studied at least minutes.
func DaysReached(ctx context.Context, db *sql.DB, userID int64, monday studyday.Date, minutes int, now time.Time) (int, error) {
	d, err := DayOf(ctx, db, userID, now)
	if err != nil {
		return 0, err
	}
	return DaysReachedOn(ctx, db, userID, d, monday, minutes)
}

// DaysReachedOn is DaysReached for a Day already read.
func DaysReachedOn(ctx context.Context, db *sql.DB, userID int64, d Day, monday studyday.Date, minutes int) (int, error) {
	hist, today := d.Hist, d.Today
	to := monday.AddDays(6)
	if today.Before(to) {
		to = today
	}
	if to.Before(monday) {
		return 0, nil
	}
	ms, err := studyTime(ctx, db, userID, hist, monday, to, nil)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, v := range ms {
		if v >= float64(minutes)*60000 {
			n++
		}
	}
	return n, nil
}

// goalRow is the part of a goals:workspace row (docs/contracts/goals/) the
// shared view reads: the primary history.
type goalRow struct {
	Version json.RawMessage   `json:"version"`
	History []json.RawMessage `json:"history"`
}

type goalEntry struct {
	From   string
	Metric string // "" for no goal
	Target int
}

// PrimaryGoal is the primary goal in effect on day of a goals:workspace
// row (the goals contract's parse and "goal of day D" rules); ok false: no
// goal (no row, a newer version, none in effect, a null entry).
func PrimaryGoal(data []byte, day studyday.Date) (metric string, target int, ok bool) {
	var row goalRow
	if json.Unmarshal(data, &row) != nil {
		return "", 0, false
	}
	var version float64
	if json.Unmarshal(row.Version, &version) != nil || version != 1 {
		return "", 0, false
	}
	var entries []goalEntry
	for _, raw := range row.History {
		var e struct {
			From   string          `json:"from"`
			Metric json.RawMessage `json:"metric"`
			Target json.RawMessage `json:"target"`
		}
		if json.Unmarshal(raw, &e) != nil {
			continue
		}
		if _, err := studyday.ParseDate(e.From); err != nil {
			continue
		}
		if string(e.Metric) == "null" && string(e.Target) == "null" {
			entries = append(entries, goalEntry{From: e.From})
			continue
		}
		var m string
		var t float64
		if json.Unmarshal(e.Metric, &m) != nil || json.Unmarshal(e.Target, &t) != nil || !validMetric(m) || t != float64(int(t)) || t < 1 || t > 9999 {
			continue
		}
		entries = append(entries, goalEntry{From: e.From, Metric: m, Target: int(t)})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].From < entries[j].From })
	var cur *goalEntry
	for i := range entries {
		if entries[i].From <= day.String() {
			cur = &entries[i]
		}
	}
	if cur == nil || cur.Metric == "" {
		return "", 0, false
	}
	return cur.Metric, cur.Target, true
}

func validMetric(m string) bool {
	if m == "flashcards:new" || m == "flashcards:studyTime" {
		return true
	}
	const p = "activity:"
	return len(m) > len(p) && len(m) <= len(p)+64 && m[:len(p)] == p
}

func goalsOf(ctx context.Context, db *sql.DB, userID int64, hist studyday.History, today studyday.Date) (*Goals, error) {
	rows, err := db.QueryContext(ctx, `SELECT k.workspace_id, w.language, k.data FROM keyed_rows k JOIN workspaces w ON w.id = k.workspace_id
		WHERE k.user_id = ? AND k.key = 'goals:workspace' AND k.deleted_at IS NULL ORDER BY k.workspace_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("friends: goals: %w", err)
	}
	type wsGoal struct {
		ws       int64
		language string
		metric   string
		target   int
	}
	var list []wsGoal
	for rows.Next() {
		var g wsGoal
		var data string
		if err := rows.Scan(&g.ws, &g.language, &data); err != nil {
			rows.Close()
			return nil, err
		}
		if m, t, ok := PrimaryGoal([]byte(data), today); ok {
			g.metric, g.target = m, t
			list = append(list, g)
		}
	}
	rows.Close()
	out := &Goals{Workspaces: []GoalToday{}}
	for _, g := range list {
		ws := g.ws
		gt := GoalToday{Language: g.language, Metric: g.metric, Target: g.target, Unit: "count"}
		switch {
		case g.metric == "flashcards:studyTime":
			ms, err := studyTime(ctx, db, userID, hist, today, today, &ws)
			if err != nil {
				return nil, err
			}
			gt.Unit, gt.Amount, gt.Met = "minutes", int(ms[today.String()]/60000), ms[today.String()] >= float64(g.target)*60000
		case g.metric == "flashcards:new":
			n, err := newCards(ctx, db, userID, ws, hist, today)
			if err != nil {
				return nil, err
			}
			gt.Amount, gt.Met = n, n >= g.target
		default:
			rule, ok := ruleOf(g.metric[len("activity:"):])
			if !ok {
				continue // not a current source: unavailable
			}
			cells, err := stats.Activity(ctx, db, userID, hist.Windows(today, today), &ws, []stats.Rule{rule})
			if err != nil {
				return nil, fmt.Errorf("friends: goal amount: %w", err)
			}
			var raw float64
			for _, c := range cells {
				raw += c.Raw
			}
			if rule.Unit() == "seconds" {
				gt.Unit, gt.Amount, gt.Met = "minutes", int(raw/60), raw >= float64(g.target)*60
			} else {
				gt.Amount, gt.Met = int(raw), raw >= float64(g.target)
			}
		}
		out.Workspaces = append(out.Workspaces, gt)
	}
	return out, nil
}

// newCards counts the cards whose first valid review is on today: the cards
// with a valid review today and none before it. Each card reviewed today is
// one probe of idx_study_events_review_card (migration 128), so the cost
// follows today's reviews, not the whole history (#589).
func newCards(ctx context.Context, db *sql.DB, userID, ws int64, hist studyday.History, today studyday.Date) (int, error) {
	win := hist.Windows(today, today)
	if len(win) == 0 {
		return 0, nil
	}
	const layout = "2006-01-02T15:04:05Z"
	// card is the indexed expression; valid is the goals contract's valid
	// review (a text card id that is not empty, an integer grade 1 to 4).
	const card = `(CASE WHEN json_valid(payload) THEN json_extract(payload, '$.cardId') END)`
	const valid = `json_valid(payload) AND json_type(payload, '$.cardId') = 'text' AND json_extract(payload, '$.cardId') <> ''
		AND json_type(payload, '$.grade') = 'integer' AND json_extract(payload, '$.grade') BETWEEN 1 AND 4`
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM (
		SELECT DISTINCT `+card+` AS c FROM study_events
		WHERE user_id = ?1 AND workspace_id = ?2 AND type = 'review' AND ts >= ?3 AND ts < ?4 AND `+valid+`) today
		WHERE NOT EXISTS (SELECT 1 FROM study_events INDEXED BY idx_study_events_review_card
			WHERE user_id = ?1 AND workspace_id = ?2 AND type = 'review' AND `+card+` = today.c AND ts < ?3 AND `+valid+`)`,
		userID, ws, win[0].Start.UTC().Format(layout), win[0].End.UTC().Format(layout)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("friends: new cards: %w", err)
	}
	return n, nil
}

func courseOf(ctx context.Context, db *sql.DB, userID int64) (*Course, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, ts, type, payload FROM study_events WHERE user_id = ? AND type = ? ORDER BY ts DESC, id DESC LIMIT 50`,
		userID, courses.EventType)
	if err != nil {
		return nil, fmt.Errorf("friends: course: %w", err)
	}
	var steps []courses.Progress
	for rows.Next() {
		var e courses.StoredEvent
		var payload string
		if err := rows.Scan(&e.ID, &e.TS, &e.Type, &payload); err != nil {
			rows.Close()
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		if p, ok := courses.ParseProgress(e); ok {
			steps = append(steps, p)
		}
	}
	rows.Close()
	for _, p := range steps {
		c, err := courses.Load(ctx, db, p.Course)
		if errors.Is(err, courses.ErrNotFound) || errors.Is(err, courses.ErrUnreadable) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("friends: course pack: %w", err)
		}
		for _, s := range c.Sections {
			hit := s.ID == p.Section
			for _, u := range s.Units {
				if p.Section == "" && u.ID == p.Unit {
					hit = true
				}
			}
			if hit {
				return &Course{Title: c.Title, Section: s.Title, Level: s.Level}, nil
			}
		}
	}
	return &Course{}, nil
}
