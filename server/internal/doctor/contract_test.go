package doctor_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/doctor"
)

type contract struct {
	Levels  []string `json:"levels"`
	Repairs []string `json:"repairs"`
	Slow    []string `json:"slowChecks"`
	Checks  []struct {
		ID    string            `json:"id"`
		Codes map[string]string `json:"codes"`
	} `json:"checks"`
}

var (
	contractOnce sync.Once
	contractData contract
	contractErr  error
)

func loadContract() (contract, error) {
	contractOnce.Do(func() {
		raw, err := os.ReadFile("../../../docs/contracts/health/report.json")
		if err != nil {
			contractErr = err
			return
		}
		contractErr = json.Unmarshal(raw, &contractData)
	})
	return contractData, contractErr
}

// checkAgainstContract fails on a finding whose code or level
// docs/contracts/health/report.json does not list (every report the tests
// make goes through it).
func checkAgainstContract(t *testing.T, r *doctor.Report) {
	t.Helper()
	c, err := loadContract()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range r.Findings {
		if f.Code == "more" {
			continue
		}
		if f.Code == "error" {
			t.Errorf("%s could not run: %s", f.Check, f.Message)
			continue
		}
		i := slices.IndexFunc(c.Checks, func(x struct {
			ID    string            `json:"id"`
			Codes map[string]string `json:"codes"`
		}) bool {
			return x.ID == f.Check
		})
		if i < 0 {
			t.Errorf("check %s is not in the contract", f.Check)
			continue
		}
		if lv := c.Checks[i].Codes[f.Code]; lv != string(f.Level) {
			t.Errorf("%s %s at level %s: the contract says %q", f.Check, f.Code, f.Level, lv)
		}
		if f.Fix != nil && f.Fix.Repair != "" && !slices.Contains(c.Repairs, f.Fix.Repair) {
			t.Errorf("%s %s: repair %s is not in the contract", f.Check, f.Code, f.Fix.Repair)
		}
	}
}

func TestContractListsTheChecksAndRepairs(t *testing.T) {
	c, err := loadContract()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, ch := range c.Checks {
		ids = append(ids, ch.ID)
		if ch.Codes["ok"] != "ok" {
			t.Errorf("%s has no ok code", ch.ID)
		}
		if !strings.Contains(ch.ID, ".") {
			t.Errorf("check id %s has no area", ch.ID)
		}
	}
	if !slices.Equal(ids, doctor.Checks) {
		t.Errorf("checks %v, the server's %v", ids, doctor.Checks)
	}
	if !slices.Equal(c.Slow, doctor.SlowChecks) {
		t.Errorf("slow checks %v, the server's %v", c.Slow, doctor.SlowChecks)
	}
	if !slices.Equal(c.Repairs, doctor.Repairs) {
		t.Errorf("repairs %v, the server's %v", c.Repairs, doctor.Repairs)
	}
	if !slices.Equal(c.Levels, []string{string(doctor.OK), string(doctor.Warning), string(doctor.Problem)}) {
		t.Errorf("levels %v", c.Levels)
	}
}
