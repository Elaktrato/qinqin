package inactivity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const contractDir = "../../../docs/contracts/inactivity"

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractDir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func timePtr(t *testing.T, s *string) *time.Time {
	t.Helper()
	if s == nil {
		return nil
	}
	v, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		t.Fatal(err)
	}
	return &v
}

// policy.json: Validate gives each draft's rule.
func TestPolicyContract(t *testing.T) {
	var fx struct {
		Cases []struct {
			Name   string  `json:"name"`
			Policy Policy  `json:"policy"`
			Rule   *string `json:"rule"`
		} `json:"cases"`
	}
	readFixture(t, "policy.json", &fx)
	if len(fx.Cases) < 10 {
		t.Fatalf("%d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		got := Policy.Validate(c.Policy)
		switch {
		case c.Rule == nil && got != nil:
			t.Errorf("%s: refused with %s", c.Name, got.Code)
		case c.Rule != nil && (got == nil || got.Code != *c.Rule):
			t.Errorf("%s: %v, want %s", c.Name, got, *c.Rule)
		}
	}
}

// timeline.json: Plan gives each case's stage, reason, next step and date;
// Dates the dates a warning names.
func TestTimelineContract(t *testing.T) {
	type fxPolicy struct {
		Enabled            *bool   `json:"enabled"`
		WarnMonths         *int    `json:"warnMonths"`
		DisableMonths      *int    `json:"disableMonths"`
		DeleteMonths       *int    `json:"deleteMonths"`
		ExemptTokenHolders *bool   `json:"exemptTokenHolders"`
		EnabledAt          *string `json:"enabledAt"`
	}
	var fx struct {
		Defaults struct {
			Policy  json.RawMessage `json:"policy"`
			Account json.RawMessage `json:"account"`
		} `json:"defaults"`
		Cases []struct {
			Name    string          `json:"name"`
			Policy  json.RawMessage `json:"policy"`
			Account json.RawMessage `json:"account"`
			Now     string          `json:"now"`
			Stage   string          `json:"stage"`
			Reason  string          `json:"reason"`
			Next    Step            `json:"next"`
			At      *string         `json:"at"`
			Due     bool            `json:"due"`
		} `json:"cases"`
		Dates struct {
			Cases []struct {
				Name       string   `json:"name"`
				Policy     fxPolicy `json:"policy"`
				LastActive string   `json:"lastActive"`
				SentAt     string   `json:"sentAt"`
				DisableOn  *string  `json:"disableOn"`
				DeleteOn   *string  `json:"deleteOn"`
			} `json:"cases"`
		} `json:"dates"`
	}
	readFixture(t, "timeline.json", &fx)
	if len(fx.Cases) < 15 || len(fx.Dates.Cases) < 2 {
		t.Fatalf("%d cases, %d date cases", len(fx.Cases), len(fx.Dates.Cases))
	}
	type fxAccount struct {
		LastActive     string  `json:"lastActive"`
		Admin          bool    `json:"admin"`
		GroupAdmin     bool    `json:"groupAdmin"`
		Exempt         bool    `json:"exempt"`
		ExemptGroup    bool    `json:"exemptGroup"`
		TokenHolder    bool    `json:"tokenHolder"`
		Disabled       bool    `json:"disabled"`
		PolicyDisabled bool    `json:"policyDisabled"`
		Warnable       bool    `json:"warnable"`
		WarnedAt       *string `json:"warnedAt"`
		DisableDue     *string `json:"disableDue"`
		DeleteDue      *string `json:"deleteDue"`
	}
	for _, c := range fx.Cases {
		var fp fxPolicy
		var fa fxAccount
		// The defaults, then the case's own fields over them.
		for _, raw := range []json.RawMessage{fx.Defaults.Policy, c.Policy} {
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &fp); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, raw := range []json.RawMessage{fx.Defaults.Account, c.Account} {
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &fa); err != nil {
					t.Fatal(err)
				}
			}
		}
		p := Policy{Enabled: *fp.Enabled, WarnMonths: *fp.WarnMonths, DisableMonths: *fp.DisableMonths, DeleteMonths: *fp.DeleteMonths,
			ExemptTokenHolders: *fp.ExemptTokenHolders, EnabledAt: timePtr(t, fp.EnabledAt)}
		a := Account{ID: 2, LastActive: *timePtr(t, &fa.LastActive), Admin: fa.Admin, GroupAdmin: fa.GroupAdmin, Exempt: fa.Exempt,
			ExemptGroup: fa.ExemptGroup, TokenHolder: fa.TokenHolder, Disabled: fa.Disabled, PolicyDisabled: fa.PolicyDisabled,
			Warnable: fa.Warnable, WarnedAt: timePtr(t, fa.WarnedAt), DisableDue: timePtr(t, fa.DisableDue), DeleteDue: timePtr(t, fa.DeleteDue)}
		d := Plan(p, a, *timePtr(t, &c.Now))
		var at *string
		if !d.At.IsZero() {
			s := stamp(d.At)
			at = &s
		}
		if d.Stage != c.Stage || d.Reason != c.Reason || d.Next != c.Next || d.Due != c.Due || (at == nil) != (c.At == nil) || (at != nil && *at != *c.At) {
			t.Errorf("%s: got %s %q %s %v due %v", c.Name, d.Stage, d.Reason, d.Next, at, d.Due)
		}
	}
	for _, c := range fx.Dates.Cases {
		p := Policy{WarnMonths: *c.Policy.WarnMonths, DisableMonths: *c.Policy.DisableMonths, DeleteMonths: *c.Policy.DeleteMonths}
		dis, del := Dates(p, *timePtr(t, &c.LastActive), *timePtr(t, &c.SentAt))
		same := func(got *time.Time, want *string) bool {
			return (got == nil) == (want == nil) && (got == nil || stamp(*got) == *want)
		}
		if !same(dis, c.DisableOn) || !same(del, c.DeleteOn) {
			t.Errorf("%s: %v %v", c.Name, dis, del)
		}
	}
}
