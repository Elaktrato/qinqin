package api

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"

	"qinqin/internal/intake"
	"qinqin/internal/storage"
)

type quotaContract struct {
	Version         int      `json:"version"`
	Rule            string   `json:"rule"`
	Doc             string   `json:"_doc"`
	Keys            []string `json:"keys"`
	Categories      []string `json:"categories"`
	UserCategories  []string `json:"userCategories"`
	NearShare       float64  `json:"nearShare"`
	StrayAgeSeconds int      `json:"strayAgeSeconds"`
	Refusal         struct {
		Status  int      `json:"status"`
		Code    string   `json:"code"`
		Members []string `json:"members"`
	} `json:"refusal"`
	Resolution []struct {
		Case   string           `json:"case"`
		Server storage.Limits   `json:"server"`
		Groups []storage.Limits `json:"groups"`
		User   storage.Limits   `json:"user"`
		Want   map[string]int64 `json:"want"`
	} `json:"resolution"`
	Answers map[string]json.RawMessage `json:"answers"`
}

func loadQuotaContract(t *testing.T) quotaContract {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/storage/quotas.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c quotaContract
	if err := dec.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if c.Version != 1 || c.Rule != "storage/quotas" {
		t.Fatalf("fixture %d %q", c.Version, c.Rule)
	}
	return c
}

// docs/contracts/storage/quotas.json: the keys, categories, constants, the
// refusal and the resolution vectors are the server's (#317).
func TestQuotaContract(t *testing.T) {
	c := loadQuotaContract(t)
	if !slices.Equal(c.Keys, storage.QuotaKeys) || !slices.Equal(c.Categories, storage.QuotaCategories) ||
		!slices.Equal(c.UserCategories, storage.UserCategories) {
		t.Errorf("keys %v, categories %v, user categories %v", c.Keys, c.Categories, c.UserCategories)
	}
	if c.NearShare != storage.NearShare || c.StrayAgeSeconds != int(storage.StrayAge.Seconds()) {
		t.Errorf("nearShare %v, strayAgeSeconds %d", c.NearShare, c.StrayAgeSeconds)
	}
	q := intake.QuotaExceeded
	if q.Status != http.StatusRequestEntityTooLarge || q.Code != "quota_exceeded" || q.Message != "This upload does not fit your storage quota." {
		t.Errorf("intake.QuotaExceeded %+v differs from what refuseOverQuota answers", q)
	}
	if c.Refusal.Status != q.Status || c.Refusal.Code != q.Code {
		t.Errorf("refusal %+v, the server's %+v", c.Refusal, q)
	}
	for _, r := range intake.Rules() {
		if r.Quota != "" && !slices.Contains(storage.QuotaCategories, r.Quota) {
			t.Errorf("rule %s counts toward %q, not a quota category", r.Name, r.Quota)
		}
	}
	for _, v := range c.Resolution {
		if got := storage.Resolve(v.User, v.Groups, v.Server); !maps.Equal(got, v.Want) {
			t.Errorf("%s: %v, want %v", v.Case, got, v.Want)
		}
	}
	var refused struct {
		Answer map[string]any `json:"answer"`
	}
	if err := json.Unmarshal(c.Answers["refused"], &refused); err != nil {
		t.Fatal(err)
	}
	for _, m := range c.Refusal.Members {
		if _, ok := refused.Answer[m]; !ok {
			t.Errorf("the refused answer lacks %s", m)
		}
	}
	if refused.Answer["message"] != q.Message {
		t.Errorf("refusal message %q, the server's %q", refused.Answer["message"], q.Message)
	}
}
