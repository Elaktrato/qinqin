package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/api"
	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// reauthRouteOpts are the server options a route of adminReauthRoutes needs
// beyond the mail environment (by the route's name).
var reauthRouteOpts = map[string]func(*sql.DB) []api.Option{
	"remove a language's packs": func(*sql.DB) []api.Option {
		f := newFakeLanguagePacks()
		f.sticky = true
		return []api.Option{api.WithLanguagePacks(f)}
	},
	"remove a shared AI endpoint": func(db *sql.DB) []api.Option {
		svc := testAIService(db, ai.Fake{}, ai.SecretOK, 7)
		svc.Fake = true
		return []api.Option{api.WithAI(svc)}
	},
}

// newReauthEnv is the mail environment of one re-authenticated route.
func newReauthEnv(t *testing.T, rt adminReauthRoute) *mailEnv {
	t.Helper()
	return newMailEnv(t, mailOpts{configure: true, apiOptsDB: reauthRouteOpts[rt.name]})
}

// reauthDictPack installs a small dictionary pack "es-reauth-<n>" and
// answers its pack id.
func reauthDictPack(t *testing.T, e *mailEnv, n int) string {
	t.Helper()
	id := "es-reauth-" + strconv.Itoa(n)
	manifest := strings.Replace(packTestDictManifest, `"id":"es-test"`, `"id":"`+id+`"`, 1)
	d, err := pack.LoadPack(buildPackDir(t, manifest, packTestDict))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), e.db, d); err != nil {
		t.Fatal(err)
	}
	return id
}

// reauthSentencePack installs a small sentence pack "es-sent-<n>" and
// answers its pack id.
func reauthSentencePack(t *testing.T, e *mailEnv, n int) string {
	t.Helper()
	id := "es-sent-" + strconv.Itoa(n)
	manifest := strings.Replace(packTestSentManifest, `"id":"es-sent"`, `"id":"`+id+`"`, 1)
	dir := t.TempDir()
	for name, body := range map[string]string{"manifest.json": manifest, "sentences.json": packTestSentences} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), e.db, s); err != nil {
		t.Fatal(err)
	}
	return id
}

// reauthScheme imports the levels fixture and answers its scheme's id.
func reauthScheme(t *testing.T, e *mailEnv) string {
	t.Helper()
	lang.Register(lang.Zh{})
	pk, err := pack.LoadPack(levelsFixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := levels.Import(context.Background(), e.db, pk); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := e.db.QueryRow(`SELECT id FROM schemes WHERE pack_id = 'hsk-mini' AND deleted_at IS NULL`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatInt(id, 10)
}

// proofOf is the re-authentication body of a test account registered with
// registerUser (its password is "Secret-pass-1-<name>"; no second step).
func proofOf(name string) map[string]any {
	return map[string]any{"currentPassword": "Secret-pass-1-" + name}
}

// proofJSON is proofOf as a raw body.
func proofJSON(name string) string {
	return `{"currentPassword":"Secret-pass-1-` + name + `"}`
}

// TestAdminReauthContractRoutesAskForTheProof (#367): every route that
// admin-reauth.json lists answers an administrator without a proof with 422
// password_required and changes nothing first, so the list and the server
// cannot drift apart.
func TestAdminReauthContractRoutesAskForTheProof(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/auth/admin-reauth.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Routes []struct {
			Method string         `json:"method"`
			Path   string         `json:"path"`
			When   map[string]any `json:"when"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Routes) == 0 {
		t.Fatal("admin-reauth.json lists no routes")
	}
	e := newMailEnv(t, mailOpts{configure: true, apiOptsDB: reauthRouteOpts["remove a shared AI endpoint"]})
	registerUser(t, e.ts.URL, "bobby", e.owner)
	uid := userIDOf(t, e, "bobby")
	var gid int64
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/groups", e.owner, map[string]any{"name": "Club"})
	var g struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	decodeJSON(t, r, &g)
	gid = g.Group.ID
	fill := strings.NewReplacer("{id}/members/{userId}", strconv.FormatInt(gid, 10)+"/members/"+uid,
		"{id}", uid, "{type}", "dictionary", "{packId}", "es-test", "{pack}", "es-sent", "{code}", "pt")
	for _, rt := range fx.Routes {
		path := fill.Replace(rt.Path)
		if strings.HasPrefix(rt.Path, "/api/ai/custom-providers/") {
			path = "/api/ai/custom-providers/custom-aaaaaaaaaa"
		}
		// Routes that check their input before the proof get a valid one.
		body := map[string]any{}
		switch rt.Method + " " + rt.Path {
		case "DELETE /api/admin/users/{id}":
			body["confirm"] = "bobby"
		case "POST /api/admin/users/bulk":
			id, _ := strconv.ParseInt(uid, 10, 64)
			body = map[string]any{"scope": map[string]any{"userIds": []int64{id}}, "signOut": true}
		case "PUT /api/admin/ai/server":
			body = map[string]any{"provider": "anthropic", "key": "sk-ant-test-key-0123456789"}
		case "PUT /api/admin/settings/smtp":
			body = e.smtpPayload()
			delete(body, "currentPassword")
		}
		for k, v := range rt.When {
			body[k] = v
		}
		var eb errBody
		r := doJSON(t, rt.Method, e.ts.URL, path, e.owner, body)
		decodeJSON(t, r, &eb)
		if r.StatusCode != 422 || eb.Error != "password_required" {
			t.Errorf("%s %s without a proof = %d %q, want 422 password_required", rt.Method, rt.Path, r.StatusCode, eb.Error)
		}
	}
}
