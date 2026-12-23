package friends

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/studyday"
)

// The goal-amounts fixture's cases with course events (docs/contracts/goals/):
// the study time friends see is the one the learner sees.
func TestStudyTimeCountsCourseLessons(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/goals/goal-amounts.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name    string `json:"name"`
			Zone    string `json:"zone"`
			Reviews []struct {
				ID         string `json:"id"`
				TS         string `json:"ts"`
				CardID     string `json:"cardId"`
				Grade      int    `json:"grade"`
				DurationMs int    `json:"durationMs"`
			} `json:"reviews"`
			Course []struct {
				ID      string          `json:"id"`
				TS      string          `json:"ts"`
				Payload json.RawMessage `json:"payload"`
			} `json:"course"`
			Expect map[string]struct {
				StudySeconds float64 `json:"studySeconds"`
			} `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	ran := 0
	for i, c := range f.Cases {
		if len(c.Course) == 0 || c.Zone != "UTC" {
			continue
		}
		ran++
		db := dbtest.Open(t)
		user := dbtest.User(t, db, fmt.Sprintf("u%d", i))
		ws := dbtest.Workspace(t, db, user, "zh")
		insert := func(id, ts, typ, payload string) {
			if _, err := db.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, ?, 'd', ?, ?, ?, 't')`,
				id, user, ws, ts, typ, payload); err != nil {
				t.Fatal(err)
			}
		}
		for _, r := range c.Reviews {
			insert(r.ID, r.TS, "review", fmt.Sprintf(`{"cardId":%q,"mode":"vocab","grade":%d,"meta":{"durationMs":%d}}`, r.CardID, r.Grade, r.DurationMs))
		}
		for _, e := range c.Course {
			insert(e.ID, e.TS, "course", string(e.Payload))
		}
		from, to := studyday.Date{Year: 2026, Month: 11, Day: 1}, studyday.Date{Year: 2026, Month: 11, Day: 30}
		got, err := studyTime(context.Background(), db, user, studyday.UTCHistory(), from, to, &ws)
		if err != nil {
			t.Fatal(err)
		}
		for day, want := range c.Expect {
			if got[day] != want.StudySeconds*1000 {
				t.Errorf("%s: %s = %v ms, want %v", c.Name, day, got[day], want.StudySeconds*1000)
			}
		}
		for day, ms := range got {
			if _, ok := c.Expect[day]; !ok && ms != 0 {
				t.Errorf("%s: %s = %v ms, want none", c.Name, day, ms)
			}
		}
	}
	if ran == 0 {
		t.Fatal("no fixture case with course events")
	}
}
