package aibudget_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"qinqin/internal/aibudget"
)

// The rules of docs/contracts/ai-server/budget.json (#342).

type budgetFixture struct {
	Keys       []string `json:"keys"`
	NearShare  float64  `json:"nearShare"`
	KeepMonths int      `json:"keepMonths"`
	Refusal    struct {
		Status       int      `json:"status"`
		Code         string   `json:"code"`
		Members      []string `json:"members"`
		TotalMembers []string `json:"totalMembers"`
	} `json:"refusal"`
	Resolution []struct {
		Name   string             `json:"name"`
		Server aibudget.Limits    `json:"server"`
		Groups []aibudget.Limits  `json:"groups"`
		User   aibudget.Limits    `json:"user"`
		Want   aibudget.Effective `json:"want"`
	} `json:"resolution"`
	Check []struct {
		Name       string             `json:"name"`
		Person     aibudget.Effective `json:"person"`
		Spent      aibudget.Spent     `json:"spent"`
		Total      aibudget.Effective `json:"total"`
		SpentTotal aibudget.Spent     `json:"spentTotal"`
		Want       *struct {
			Scope string `json:"scope"`
			Key   string `json:"key"`
			Used  int64  `json:"used"`
			Limit int64  `json:"limit"`
		} `json:"want"`
	} `json:"check"`
	Months []struct {
		Name     string    `json:"name"`
		At       time.Time `json:"at"`
		Month    string    `json:"month"`
		ResetsAt time.Time `json:"resetsAt"`
	} `json:"months"`
}

func readFixture(t *testing.T) budgetFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/ai-server/budget.json")
	if err != nil {
		t.Fatal(err)
	}
	var f budgetFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Resolution) < 5 || len(f.Check) < 6 || len(f.Months) < 3 {
		t.Fatalf("fixture too small: %d, %d, %d", len(f.Resolution), len(f.Check), len(f.Months))
	}
	return f
}

func TestConstantsMatchTheContract(t *testing.T) {
	f := readFixture(t)
	if f.NearShare != aibudget.NearShare || f.KeepMonths != aibudget.KeepMonths {
		t.Errorf("nearShare %v keepMonths %d, want %v %d", f.NearShare, f.KeepMonths, aibudget.NearShare, aibudget.KeepMonths)
	}
	if len(f.Keys) != 2 || f.Keys[0] != aibudget.KeyCalls || f.Keys[1] != aibudget.KeyTokens {
		t.Errorf("keys %v", f.Keys)
	}
	if f.Refusal.Status != 429 || f.Refusal.Code != "budget_exhausted" || len(f.Refusal.Members) != 5 || len(f.Refusal.TotalMembers) != 3 {
		t.Errorf("refusal %+v", f.Refusal)
	}
}

func TestResolveFixture(t *testing.T) {
	for _, c := range readFixture(t).Resolution {
		if got := aibudget.Resolve(c.User, c.Groups, c.Server); got != c.Want {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, c.Want)
		}
	}
}

func TestCheckFixture(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, c := range readFixture(t).Check {
		err := aibudget.Check(c.Person, c.Spent, c.Total, c.SpentTotal, now)
		var ex *aibudget.ExhaustedError
		switch {
		case c.Want == nil && err != nil:
			t.Errorf("%s: refused %v", c.Name, err)
		case c.Want != nil && !errors.As(err, &ex):
			t.Errorf("%s: allowed, want %+v", c.Name, *c.Want)
		case c.Want != nil:
			if ex.Scope != c.Want.Scope || ex.Key != c.Want.Key || ex.Used != c.Want.Used || ex.Limit != c.Want.Limit {
				t.Errorf("%s: got %+v, want %+v", c.Name, *ex, *c.Want)
			}
			if !ex.ResetsAt.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("%s: resets at %v", c.Name, ex.ResetsAt)
			}
		}
	}
}

func TestMonthsFixture(t *testing.T) {
	for _, c := range readFixture(t).Months {
		if got := aibudget.Month(c.At); got != c.Month {
			t.Errorf("%s: month %s, want %s", c.Name, got, c.Month)
		}
		if got := aibudget.NextMonth(c.At); !got.Equal(c.ResetsAt) {
			t.Errorf("%s: resets at %v, want %v", c.Name, got, c.ResetsAt)
		}
	}
}
