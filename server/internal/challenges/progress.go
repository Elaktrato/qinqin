package challenges

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"qinqin/internal/courses"
	"qinqin/internal/stats"
	"qinqin/internal/studyday"
)

// Progress (docs/contracts/challenges/README.md "Progress"), computed on
// request from a person's event log in the target's workspace; never stored.

// tsLayout is the stored event instant format (study_events.ts).
const tsLayout = "2006-01-02T15:04:05Z"

// eventTypes are the event types of the count kinds (the stats rules).
var eventTypes = map[string]string{
	KindReviews:        "review",
	KindReadingMinutes: "read",
	KindLessons:        "course",
	KindGrammarPoints:  "grammar",
	KindJournalEntries: "journal",
}

func ruleOf(typ string) stats.Rule {
	for _, r := range stats.Rules {
		if r.Type == typ {
			return r
		}
	}
	panic("challenges: no stats rule " + typ)
}

// Amount is how far userID got towards t in the challenge start..end at
// now: count kinds count the events of the person's learner days from
// start to end (or today) as one range, so a distinct item counts once;
// streakDays is the longest run of active days in that range; courseUnit
// and level are states reached by the end, also before the start.
func Amount(ctx context.Context, db *sql.DB, userID int64, t Target, start, end studyday.Date, now time.Time) (int, error) {
	hist, _, err := studyday.Load(ctx, db, userID)
	if err != nil {
		return 0, err
	}
	return AmountIn(ctx, db, hist, userID, t, start, end, now)
}

// AmountIn is Amount with the person's study-day history already loaded
// (for callers that ask about many challenges at once).
func AmountIn(ctx context.Context, db *sql.DB, hist studyday.History, userID int64, t Target, start, end studyday.Date, now time.Time) (int, error) {
	today := hist.DayOf(now)
	to := end
	if today.Before(to) {
		to = today
	}
	ws := t.WorkspaceID
	switch t.Kind {
	case KindCourseUnit, KindLevel:
		bound := now
		if w := hist.Windows(end, end); len(w) == 1 && w[0].End.Before(now) {
			bound = w[0].End
		}
		return courseState(ctx, db, userID, ws, t, bound)
	case KindStreakDays:
		if to.Before(start) {
			return 0, nil
		}
		cells, err := stats.Activity(ctx, db, userID, hist.Windows(start, to), &ws, []stats.Rule{ruleOf("review"), ruleOf("grammar")})
		if err != nil {
			return 0, fmt.Errorf("challenges: streak: %w", err)
		}
		days := map[string]bool{}
		for _, c := range cells {
			if c.Raw > 0 {
				days[c.Day] = true
			}
		}
		return LongestRun(days, start, to), nil
	}
	typ, ok := eventTypes[t.Kind]
	if !ok {
		return 0, fmt.Errorf("challenges: unknown kind %q", t.Kind)
	}
	if to.Before(start) {
		return 0, nil
	}
	wins := hist.Windows(start, to)
	if len(wins) == 0 {
		return 0, nil
	}
	whole := []studyday.Window{{Day: start, Start: wins[0].Start, End: wins[len(wins)-1].End}}
	rule := ruleOf(typ)
	cells, err := stats.Activity(ctx, db, userID, whole, &ws, []stats.Rule{rule})
	if err != nil {
		return 0, fmt.Errorf("challenges: %s: %w", t.Kind, err)
	}
	var raw float64
	for _, c := range cells {
		raw += c.Raw
	}
	if t.Kind == KindReadingMinutes {
		return int(raw / 60), nil
	}
	return int(raw), nil
}

// LongestRun is the longest run of consecutive days of from..to that are
// in days.
func LongestRun(days map[string]bool, from, to studyday.Date) int {
	best, run := 0, 0
	for d := from; !to.Before(d); d = d.AddDays(1) {
		if days[d.String()] {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 0
		}
	}
	return best
}

// UnitPosition is a unit's 1-based position in course order; 0: no such unit.
func UnitPosition(c *courses.Course, unit string) int {
	n := 0
	for _, s := range c.Sections {
		for _, u := range s.Units {
			n++
			if u.ID == unit {
				return n
			}
		}
	}
	return 0
}

// UnitReach is the furthest unit reached by the steps of one course (a
// finished lesson or a unit test in it; a passed section exam reaches the
// section's last unit, a placement its first) and the level of that
// point: the last section level at or before it (0: none).
func UnitReach(c *courses.Course, steps []courses.Progress) (position, level int) {
	type span struct{ first, last int }
	units := map[string]int{}
	sections := map[string]span{}
	n := 0
	for _, s := range c.Sections {
		sp := span{first: n + 1}
		for _, u := range s.Units {
			n++
			units[u.ID] = n
		}
		sp.last = n
		sections[s.ID] = sp
	}
	for _, p := range steps {
		at := 0
		switch p.Kind {
		case courses.EventLessonFinished, courses.EventUnitTest:
			at = units[p.Unit]
		case courses.EventSectionExam:
			if p.Passed {
				at = sections[p.Section].last
			}
		case courses.EventPlacement:
			at = sections[p.Section].first
		}
		if at > position {
			position = at
		}
	}
	if position == 0 {
		return 0, 0
	}
	n = 0
	for _, s := range c.Sections {
		if n >= position {
			break
		}
		if s.Level != nil {
			level = *s.Level
		}
		n += len(s.Units)
	}
	return position, level
}

// courseState reads the person's course steps in the workspace before
// bound and answers the unit position (courseUnit) or the highest level.
func courseState(ctx context.Context, db *sql.DB, userID, ws int64, t Target, bound time.Time) (int, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, ts, type, payload FROM study_events WHERE user_id = ? AND workspace_id = ? AND type = ? AND ts < ? ORDER BY ts, id`,
		userID, ws, courses.EventType, bound.UTC().Format(tsLayout))
	if err != nil {
		return 0, fmt.Errorf("challenges: course steps: %w", err)
	}
	byCourse := map[string][]courses.Progress{}
	var order []string
	for rows.Next() {
		var e courses.StoredEvent
		var payload string
		if err := rows.Scan(&e.ID, &e.TS, &e.Type, &payload); err != nil {
			rows.Close()
			return 0, err
		}
		e.Payload = json.RawMessage(payload)
		if p, ok := courses.ParseProgress(e); ok {
			if _, seen := byCourse[p.Course]; !seen {
				order = append(order, p.Course)
			}
			byCourse[p.Course] = append(byCourse[p.Course], p)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if t.Kind == KindCourseUnit {
		steps := byCourse[t.Course]
		if len(steps) == 0 {
			return 0, nil
		}
		c, err := LoadCourse(ctx, db, t.Course)
		if errors.Is(err, ErrNotFound) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		pos, _ := UnitReach(c, steps)
		return pos, nil
	}
	best := 0
	for _, id := range order {
		c, err := LoadCourse(ctx, db, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if _, lvl := UnitReach(c, byCourse[id]); lvl > best {
			best = lvl
		}
	}
	return best, nil
}

// RankRow is one participant as the ranking sees them.
type RankRow struct {
	Kind     string
	Language string
	Target   int
	Amount   int
}

// Rank ranks each row among the rows with the same kind, language and
// target (comparable targets) by amount, ties sharing a rank; 0 for a row
// without a comparable other (contract fixture rank.json).
func Rank(rows []RankRow) []int {
	out := make([]int, len(rows))
	for i, a := range rows {
		peers, above := 0, 0
		for j, b := range rows {
			if i == j || a.Kind != b.Kind || a.Language != b.Language || a.Target != b.Target {
				continue
			}
			peers++
			if b.Amount > a.Amount {
				above++
			}
		}
		if peers > 0 {
			out[i] = above + 1
		}
	}
	return out
}
