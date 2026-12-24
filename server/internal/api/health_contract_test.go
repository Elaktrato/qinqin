package api_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"qinqin/internal/doctor"
)

// The live answers have exactly the keys of docs/contracts/health/report.json.
func TestHealthAnswersMatchTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/health/report.json")
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	same := func(name string, resp *http.Response, want any) {
		t.Helper()
		var got any
		decodeJSON(t, resp, &got)
		if shape(got) != shape(want) {
			t.Errorf("%s:\n live    %s\n fixture %s", name, shape(got), shape(want))
		}
	}
	e := newHealthEnv(t)
	same("GET /api/admin/health", doJSON(t, "GET", e.ts.URL, "/api/admin/health", e.owner, nil), c["answer"])
	// A fast run has the same keys (its first finding is another check), and pending names the fixture's slow checks.
	fast := doJSON(t, "GET", e.ts.URL, "/api/admin/health?fast=1", e.owner, nil)
	if fast.StatusCode != http.StatusOK {
		t.Fatalf("fast = %d", fast.StatusCode)
	}
	var fastAnswer map[string]any
	decodeJSON(t, fast, &fastAnswer)
	want, _ := c["answer"].(map[string]any)
	if !slices.Equal(slices.Sorted(maps.Keys(fastAnswer)), slices.Sorted(maps.Keys(want))) {
		t.Errorf("fast keys %v, fixture %v", slices.Sorted(maps.Keys(fastAnswer)), slices.Sorted(maps.Keys(want)))
	}
	if got, want := fmt.Sprint(fastAnswer["pending"]), fmt.Sprint(c["slowChecks"]); got != want {
		t.Errorf("fast pending %s, slowChecks %s", got, want)
	}
	same("checkpoint", doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairCheckpoint}), c["repairDone"])
	same("reindex", doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairReindexSearch}), c["repairAccepted"])
	select {
	case <-e.done:
	case <-time.After(30 * time.Second):
		t.Fatal("the reindex did not finish")
	}
}
