package api_test

import (
	"encoding/json"
	"net/http"
	"os"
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
	fast := doJSON(t, "GET", e.ts.URL, "/api/admin/health?fast=1", e.owner, nil)
	var fastAnswer struct {
		Pending []string `json:"pending"`
	}
	decodeJSON(t, fast, &fastAnswer)
	if want, _ := c["slowChecks"].([]any); len(fastAnswer.Pending) != len(want) {
		t.Errorf("fast pending %v, slowChecks %v", fastAnswer.Pending, want)
	}
	same("checkpoint", doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairCheckpoint}), c["repairDone"])
	same("reindex", doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairReindexSearch}), c["repairAccepted"])
	select {
	case <-e.done:
	case <-time.After(30 * time.Second):
		t.Fatal("the reindex did not finish")
	}
}
