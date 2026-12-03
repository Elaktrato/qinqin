package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"qinqin/internal/maintenance"
)

// docs/contracts/maintenance/maintenance.json against the server (#340).
type maintenanceContract struct {
	Status struct {
		On  maintenanceView `json:"on"`
		Off maintenanceView `json:"off"`
	} `json:"status"`
	Refused struct {
		Status int `json:"status"`
		Body   struct {
			Error       string          `json:"error"`
			Message     string          `json:"message"`
			Maintenance maintenanceView `json:"maintenance"`
		} `json:"body"`
	} `json:"refused"`
	Admin struct {
		Get map[string]any `json:"get"`
	} `json:"admin"`
	Limits struct {
		MessageChars int `json:"messageChars"`
		UntilMaxDays int `json:"untilMaxDays"`
	} `json:"limits"`
	Audit []string `json:"audit"`
	Env   struct {
		On  []string `json:"on"`
		Off []string `json:"off"`
	} `json:"env"`
}

func loadMaintenanceContract(t *testing.T) maintenanceContract {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/maintenance/maintenance.json")
	if err != nil {
		t.Fatal(err)
	}
	var c maintenanceContract
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMaintenanceContract(t *testing.T) {
	c := loadMaintenanceContract(t)
	if c.Limits.MessageChars != maintenance.MaxMessage || time.Duration(c.Limits.UntilMaxDays)*24*time.Hour != maintenance.MaxAhead {
		t.Fatalf("limits %+v differ from the package's", c.Limits)
	}
	for _, v := range c.Env.On {
		if f, err := maintenance.FromEnv(func(string) string { return v }); f == nil || err != nil {
			t.Errorf("env %q: %v %v; want forced", v, f, err)
		}
	}
	for _, v := range c.Env.Off {
		if f, err := maintenance.FromEnv(func(string) string { return v }); f != nil || err != nil {
			t.Errorf("env %q: %v %v; want not forced", v, f, err)
		}
	}

	s, h, _, a, _ := newGateServerFresh(t)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	s.clock = func() time.Time { return now }
	on := c.Status.On
	until, _ := time.Parse(time.RFC3339, *on.Until)
	if _, err := s.maint.sw.Set(context.Background(), maintenance.Actor{Name: "test"}, maintenance.Change{Active: true, Message: on.Message, Until: until}); err != nil {
		t.Fatal(err)
	}
	get := func(path, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	var status maintenanceView
	json.Unmarshal(get("/api/maintenance", "").Body.Bytes(), &status)
	if !reflect.DeepEqual(status, on) {
		t.Errorf("status = %+v, fixture %+v", status, on)
	}
	var admin map[string]any
	json.Unmarshal(get("/api/admin/maintenance", a.admin).Body.Bytes(), &admin)
	for k := range c.Admin.Get {
		if _, ok := admin[k]; !ok {
			t.Errorf("admin answer lacks %q: %v", k, admin)
		}
	}
	if len(admin) != len(c.Admin.Get) {
		t.Errorf("admin answer members %v, fixture %v", admin, c.Admin.Get)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/workspaces", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer "+a.user)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var body struct {
		Error       string          `json:"error"`
		Message     string          `json:"message"`
		Maintenance maintenanceView `json:"maintenance"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != c.Refused.Status || body.Error != c.Refused.Body.Error || body.Message != c.Refused.Body.Message || !reflect.DeepEqual(body.Maintenance, c.Refused.Body.Maintenance) {
		t.Errorf("refusal = %d %+v, fixture %+v", w.Code, body, c.Refused.Body)
	}
	if w.Header().Get("Retry-After") != "7200" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("headers %v", w.Header())
	}
	if _, err := s.maint.sw.Set(context.Background(), maintenance.Actor{Name: "test"}, maintenance.Change{}); err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(get("/api/maintenance", "").Body.Bytes(), &status)
	if !reflect.DeepEqual(status, c.Status.Off) {
		t.Errorf("off status = %+v, fixture %+v", status, c.Status.Off)
	}
}
