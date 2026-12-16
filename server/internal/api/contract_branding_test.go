package api_test

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/branding"
	"qinqin/internal/intake"
)

// docs/contracts/branding/branding.json (#339): the limits match the code,
// the public answer of an unbranded server, the legal page kinds, the error
// codes and their statuses in the one catalogue, the restriction and the
// audit actions a change writes.
func TestBrandingContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/branding/branding.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Limits struct {
			NameChars       int   `json:"nameChars"`
			BodyChars       int   `json:"bodyChars"`
			Languages       int   `json:"languages"`
			LogoMaxSide     int   `json:"logoMaxSide"`
			LogoUploadBytes int64 `json:"logoUploadBytes"`
		} `json:"limits"`
		Public      json.RawMessage `json:"public"`
		Kinds       []string        `json:"kinds"`
		Errors      map[string]int  `json:"errors"`
		Restriction struct {
			Name, Code, Home string
		} `json:"restriction"`
		Audit    []string          `json:"audit"`
		Markdown []json.RawMessage `json:"markdown"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	l := fx.Limits
	if l.NameChars != branding.MaxNameRunes || l.BodyChars != branding.MaxBodyRunes || l.Languages != branding.MaxTranslations ||
		l.LogoMaxSide != branding.LogoMaxSide || l.LogoUploadBytes != intake.Logo.MaxBytes {
		t.Errorf("limits %+v do not match the code", l)
	}
	if !slices.Equal(fx.Kinds, branding.Kinds) {
		t.Errorf("kinds = %v, code %v", fx.Kinds, branding.Kinds)
	}
	if len(fx.Markdown) == 0 {
		t.Error("no markdown cases")
	}

	e := newBrandingEnv(t)
	var want, got any
	json.Unmarshal(fx.Public, &want)
	json.Unmarshal([]byte(e.want("GET", "/api/branding", "", nil, 200)), &got)
	if w, _ := json.Marshal(want); string(w) != string(mustJSON(got)) {
		t.Errorf("public answer = %v, fixture %v", got, want)
	}

	// Every code is in the catalogue with the fixture's status.
	cat, err := os.ReadFile("../../../docs/contracts/auth/errors.json")
	if err != nil {
		t.Fatal(err)
	}
	var codes map[string]json.RawMessage
	if err := json.Unmarshal(cat, &codes); err != nil {
		t.Fatal(err)
	}
	snake := regexp.MustCompile(`([a-z])([A-Z])`)
	for name, status := range fx.Errors {
		code := strings.ToLower(snake.ReplaceAllString(name, "${1}_${2}"))
		var entry struct{ Status int }
		if err := json.Unmarshal(codes[code], &entry); err != nil || entry.Status != status {
			t.Errorf("%s: catalogue %s, fixture %d", code, codes[code], status)
		}
	}
	if fx.Restriction.Name != "terms_acceptance" || fx.Restriction.Code != "terms_acceptance_required" {
		t.Errorf("restriction = %+v", fx.Restriction)
	}

	// The restriction and the audit actions, live: terms required, a member is held.
	e.putTerms("Be kind.", false, 200)
	e.want("PATCH", "/api/admin/branding", e.root, map[string]any{"name": "Acme", "termsRequired": true}, 200)
	if got := e.want("GET", "/api/workspaces", e.ben, nil, 403); !strings.Contains(got, `"`+fx.Restriction.Code+`"`) {
		t.Errorf("held member = %s", got)
	}
	for _, action := range fx.Audit {
		var n int
		e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = ?`, action).Scan(&n)
		if n == 0 {
			t.Errorf("no %s row", action)
		}
	}
}
