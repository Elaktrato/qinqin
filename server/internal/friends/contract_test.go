package friends_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/friends"
)

// The contract fixture (docs/contracts/friends/api.json): its answers
// decode strictly into the store's types, and its limits and streak cases
// are the store's.

type fixture struct {
	Limits struct {
		MaxFriends  int            `json:"maxFriends"`
		RequestDays int            `json:"requestDays"`
		GoalMinutes [2]int         `json:"goalMinutes"`
		NudgeKinds  []string       `json:"nudgeKinds"`
		Budgets     map[string]int `json:"budgets"`
	} `json:"limits"`
	Friends struct {
		Answer struct {
			Sharing  json.RawMessage   `json:"sharing"`
			Friends  []json.RawMessage `json:"friends"`
			Incoming []json.RawMessage `json:"incoming"`
			Outgoing []json.RawMessage `json:"outgoing"`
		} `json:"answer"`
	} `json:"friends"`
	Candidates struct {
		Answer struct {
			Candidates []json.RawMessage `json:"candidates"`
		} `json:"answer"`
	} `json:"candidates"`
	Nudges struct {
		Answer struct {
			Nudges []json.RawMessage `json:"nudges"`
		} `json:"answer"`
	} `json:"nudges"`
	Streak struct {
		Cases []struct {
			Today  string   `json:"today"`
			Days   []string `json:"days"`
			Expect int      `json:"expect"`
		} `json:"cases"`
	} `json:"streak"`
}

func strict(t *testing.T, raw json.RawMessage, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Errorf("%s: %v", raw, err)
	}
}

func TestContractFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/friends/api.json")
	must(t, err)
	var f fixture
	must(t, json.Unmarshal(b, &f))
	if f.Limits.MaxFriends != friends.MaxFriends || f.Limits.RequestDays != friends.RequestDays ||
		f.Limits.GoalMinutes != [2]int{friends.MinGoalMinutes, friends.MaxGoalMinutes} {
		t.Errorf("limits %+v", f.Limits)
	}
	for _, k := range f.Limits.NudgeKinds {
		if !friends.ValidNudge(k) {
			t.Errorf("nudge kind %s", k)
		}
	}
	strict(t, f.Friends.Answer.Sharing, &friends.Sharing{})
	for _, raw := range f.Friends.Answer.Friends {
		var v struct {
			friends.Friend
			Shared json.RawMessage `json:"shared"`
			Goal   json.RawMessage `json:"goal"`
		}
		strict(t, raw, &v)
		strict(t, v.Shared, &friends.Shared{})
	}
	for _, raw := range f.Friends.Answer.Incoming {
		strict(t, raw, &friends.Incoming{})
	}
	for _, raw := range f.Friends.Answer.Outgoing {
		strict(t, raw, &friends.Outgoing{})
	}
	for _, raw := range f.Candidates.Answer.Candidates {
		strict(t, raw, &friends.Candidate{})
	}
	for _, raw := range f.Nudges.Answer.Nudges {
		strict(t, raw, &friends.NudgeView{})
	}
	for _, c := range f.Streak.Cases {
		days := map[string]bool{}
		for _, d := range c.Days {
			days[d] = true
		}
		if got := friends.StreakFrom(days, date(t, c.Today)); got != c.Expect {
			t.Errorf("streak %v on %s = %d, want %d", c.Days, c.Today, got, c.Expect)
		}
	}
}
