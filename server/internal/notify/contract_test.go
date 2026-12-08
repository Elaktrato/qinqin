package notify_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/notify"
	"qinqin/internal/reminders"
	"qinqin/internal/studyday"
)

// The contract fixture (docs/contracts/notifications/items.json): the
// kinds and their push switches, the answers (strictly decoded), the
// challenge phases and the quiet-hours rule.

type fixture struct {
	Limits struct {
		KeepDays  int `json:"keepDays"`
		KeepItems int `json:"keepItems"`
		PageSize  int `json:"pageSize"`
	} `json:"limits"`
	Kinds []struct {
		Kind    string   `json:"kind"`
		Push    *string  `json:"push"`
		Members []string `json:"members"`
		Phases  []string `json:"phases"`
		Opens   string   `json:"opens"`
	} `json:"kinds"`
	PushSwitches []string `json:"pushSwitches"`
	List         struct {
		Answer struct {
			Unread int               `json:"unread"`
			Items  []json.RawMessage `json:"items"`
		} `json:"answer"`
	} `json:"list"`
	ChallengePhase struct {
		Cases []struct {
			Name, Start, End, Today, Phase string
		} `json:"cases"`
	} `json:"challengePhase"`
	Quiet struct {
		Cases []struct {
			Name  string           `json:"name"`
			Quiet *reminders.Quiet `json:"quiet"`
			Local string           `json:"local"`
			Held  bool             `json:"held"`
		} `json:"cases"`
	} `json:"quiet"`
}

func strict(t *testing.T, raw json.RawMessage, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Errorf("%s: %v", raw, err)
	}
}

func date(t *testing.T, s string) studyday.Date {
	t.Helper()
	d, err := studyday.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestContractFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/notifications/items.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if f.Limits.KeepDays != notify.KeepDays || f.Limits.KeepItems != notify.KeepItems || f.Limits.PageSize != notify.PageSize {
		t.Errorf("limits %+v", f.Limits)
	}
	if len(f.Kinds) != len(notify.Kinds) {
		t.Errorf("kinds %d, want %d", len(f.Kinds), len(notify.Kinds))
	}
	for i, k := range f.Kinds {
		if i < len(notify.Kinds) && notify.Kinds[i] != k.Kind {
			t.Errorf("kind %d = %q, want %q", i, notify.Kinds[i], k.Kind)
		}
		want := ""
		if k.Push != nil {
			want = *k.Push
		}
		if got := notify.PushSwitch(k.Kind); got != want {
			t.Errorf("%s: push switch %q, want %q", k.Kind, got, want)
		}
	}
	if len(f.PushSwitches) != len(reminders.PeopleSwitchNames) {
		t.Errorf("push switches %v, want %v", f.PushSwitches, reminders.PeopleSwitchNames)
	}
	for i, s := range f.PushSwitches {
		if i < len(reminders.PeopleSwitchNames) && reminders.PeopleSwitchNames[i] != s {
			t.Errorf("push switch %d = %q, want %q", i, reminders.PeopleSwitchNames[i], s)
		}
	}
	unread := 0
	for _, raw := range f.List.Answer.Items {
		var it notify.Item
		strict(t, raw, &it)
		if !notify.ValidKind(it.Kind) {
			t.Errorf("item kind %q", it.Kind)
		}
		if !it.Read {
			unread++
		}
	}
	if unread != f.List.Answer.Unread {
		t.Errorf("unread %d, items say %d", f.List.Answer.Unread, unread)
	}
	for _, c := range f.ChallengePhase.Cases {
		if got := notify.ChallengePhase(date(t, c.Start), date(t, c.End), date(t, c.Today)); got != c.Phase {
			t.Errorf("%s: phase %q, want %q", c.Name, got, c.Phase)
		}
	}
	for _, c := range f.Quiet.Cases {
		if got := notify.Held(c.Quiet, c.Local); got != c.Held {
			t.Errorf("%s: held %v, want %v", c.Name, got, c.Held)
		}
	}
}
