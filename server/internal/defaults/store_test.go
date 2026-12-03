package defaults_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/defaults"
	"qinqin/internal/features"
	"qinqin/internal/groups"
	"qinqin/internal/keyed"
	"qinqin/internal/lang"
	"qinqin/internal/model"
	"qinqin/internal/workspaces"
)

var ctx = context.Background()

type world struct {
	db            *sql.DB
	g             *groups.Store
	d             *defaults.Store
	root          int64
	class, family int64
}

func user(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func newWorld(t *testing.T) world {
	t.Helper()
	db := dbtest.Open(t)
	for _, code := range []string{"zh", "ja"} {
		if err := lang.AddDataRow(ctx, db, code); err != nil {
			t.Fatal(err)
		}
	}
	w := world{db: db, g: &groups.Store{DB: db}, d: &defaults.Store{DB: db, Now: func() time.Time {
		return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	}}}
	w.root = user(t, db, "root")
	class, err := w.g.Create(ctx, w.root, "Class", "")
	if err != nil {
		t.Fatal(err)
	}
	family, err := w.g.Create(ctx, w.root, "Family", "")
	if err != nil {
		t.Fatal(err)
	}
	w.class, w.family = class.ID, family.ID
	return w
}

func profile(t *testing.T, raw string) defaults.Profile {
	t.Helper()
	p, err := defaults.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return p
}

func (w world) setGroup(t *testing.T, groupID int64, raw string) {
	t.Helper()
	if err := w.d.SetGroup(ctx, w.root, groupID, profile(t, raw)); err != nil {
		t.Fatal(err)
	}
}

func (w world) join(t *testing.T, groupID, userID int64) {
	t.Helper()
	if _, _, err := w.g.SetMember(ctx, w.root, groupID, userID, groups.RoleMember); err != nil {
		t.Fatal(err)
	}
	if err := w.d.ApplyJoined(ctx, userID, groupID); err != nil {
		t.Fatal(err)
	}
}

func language(t *testing.T, db *sql.DB, userID int64) string {
	t.Helper()
	l, err := auth.InterfaceLanguage(ctx, db, userID)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func appearanceMode(t *testing.T, db *sql.DB, userID int64) string {
	t.Helper()
	row, err := keyed.Get(ctx, db, userID, nil, "appearance")
	if errors.Is(err, keyed.ErrNotFound) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(row.Data, &v); err != nil {
		t.Fatal(err)
	}
	return v.Mode
}

// TestTwoGroupsApplyInJoinOrder: the group joined first wins over the one
// joined later, and both over the server; precedence fills what the first
// leaves open from the next.
func TestTwoGroupsApplyInJoinOrder(t *testing.T) {
	w := newWorld(t)
	if err := w.d.SetServer(ctx, w.root, profile(t, `{"version":1,"interfaceLanguage":"fr","features":{"stats":false}}`)); err != nil {
		t.Fatal(err)
	}
	w.setGroup(t, w.class, `{"version":1,"interfaceLanguage":"de","appearance":{"version":1,"mode":"dark"}}`)
	w.setGroup(t, w.family, `{"version":1,"interfaceLanguage":"ja","appearance":{"version":1,"mode":"light"},"features":{"journal":false}}`)

	ann := user(t, w.db, "ann")
	w.join(t, w.class, ann)
	w.join(t, w.family, ann)
	if got := language(t, w.db, ann); got != "de" {
		t.Errorf("ann's language = %q, want de (Class, joined first)", got)
	}
	if got := appearanceMode(t, w.db, ann); got != "dark" {
		t.Errorf("ann's mode = %q, want dark (Class)", got)
	}

	ben := user(t, w.db, "ben")
	w.join(t, w.family, ben)
	w.join(t, w.class, ben)
	if got := language(t, w.db, ben); got != "ja" {
		t.Errorf("ben's language = %q, want ja (Family, joined first)", got)
	}
	if got := appearanceMode(t, w.db, ben); got != "light" {
		t.Errorf("ben's mode = %q, want light (Family)", got)
	}
	sw, err := features.List(ctx, w.db, ben)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sw {
		if s.ID == "journal" && s.Enabled {
			t.Error("ben's journal is on, want off (Family's default)")
		}
		if s.ID == "stats" && s.UpdatedAt != nil {
			t.Error("joining a group applied the server's feature default; joining applies what the group names")
		}
	}

	// A new account: its groups (none here) then the server.
	cy := user(t, w.db, "cy")
	if err := w.d.ApplyNewAccount(ctx, cy); err != nil {
		t.Fatal(err)
	}
	if got := language(t, w.db, cy); got != "fr" {
		t.Errorf("cy's language = %q, want fr (server)", got)
	}
}

// TestAGroupJoinedLaterReplacesAServerDefault: a value the server default
// wrote was nobody's choice, so a group's default replaces it.
func TestAGroupJoinedLaterReplacesAServerDefault(t *testing.T) {
	w := newWorld(t)
	if err := w.d.SetServer(ctx, w.root, profile(t, `{"version":1,"interfaceLanguage":"fr","appearance":{"version":1,"mode":"light"}}`)); err != nil {
		t.Fatal(err)
	}
	w.setGroup(t, w.class, `{"version":1,"interfaceLanguage":"de","appearance":{"version":1,"mode":"dark"}}`)
	ann := user(t, w.db, "ann")
	if err := w.d.ApplyNewAccount(ctx, ann); err != nil {
		t.Fatal(err)
	}
	if got := language(t, w.db, ann); got != "fr" {
		t.Fatalf("language = %q, want fr", got)
	}
	w.join(t, w.class, ann)
	if got := language(t, w.db, ann); got != "de" {
		t.Errorf("language = %q, want de: the server's default was not ann's choice", got)
	}
	if got := appearanceMode(t, w.db, ann); got != "dark" {
		t.Errorf("mode = %q, want dark", got)
	}
}

// TestAUsersChoiceIsNeverOverwritten: values the user set themselves stay,
// on joining and on an explicit apply to existing members; a value a
// default wrote and the user changed since is theirs too.
func TestAUsersChoiceIsNeverOverwritten(t *testing.T) {
	w := newWorld(t)
	ann := user(t, w.db, "ann")
	if err := auth.SetInterfaceLanguage(ctx, w.db, ann, "ja"); err != nil {
		t.Fatal(err)
	}
	if _, err := keyed.Put(ctx, w.db, ann, nil, "appearance", json.RawMessage(`{"version":1,"mode":"light"}`), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := features.Set(ctx, w.db, ann, "journal", true); err != nil {
		t.Fatal(err)
	}
	ws, err := workspaces.Create(ctx, w.db, workspaces.NewWorkspace{UserID: ann, Language: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Update(ctx, w.db, ann, ws.ID, workspaces.Patch{Settings: []byte(`{"romanisation":{"pinyin":"always"}}`)}); err != nil {
		t.Fatal(err)
	}
	wsID := ws.ID
	if _, err := keyed.Put(ctx, w.db, ann, &wsID, "study-setup", json.RawMessage(`{"version":1,"newLimit":30}`), nil); err != nil {
		t.Fatal(err)
	}
	w.setGroup(t, w.class, `{"version":1,"interfaceLanguage":"de","appearance":{"version":1,"mode":"dark"},"features":{"journal":false},
		"workspaces":[{"language":"zh","name":"","settings":{"romanisation":{"pinyin":"never"},"hints":{"pinyin":{"vocab":"never"}}},"studySetup":{"version":1,"newLimit":5}}]}`)
	w.join(t, w.class, ann)
	if _, err := w.d.ApplyExisting(ctx, w.root, &w.class, nil, false); err != nil {
		t.Fatal(err)
	}
	if got := language(t, w.db, ann); got != "ja" {
		t.Errorf("language = %q, want ja (ann's own)", got)
	}
	if got := appearanceMode(t, w.db, ann); got != "light" {
		t.Errorf("mode = %q, want light (ann's own)", got)
	}
	sw, _ := features.List(ctx, w.db, ann)
	for _, s := range sw {
		if s.ID == "journal" && !s.Enabled {
			t.Error("journal switched off, want ann's own on")
		}
	}
	list, err := workspaces.List(ctx, w.db, ann)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(list[0].Settings, &settings); err != nil {
		t.Fatal(err)
	}
	if got := defaults.Canonical(settings["romanisation"]); got != `{"pinyin":"always"}` {
		t.Errorf("romanisation = %s, want ann's own", got)
	}
	if got := defaults.Canonical(settings["hints"]); got != `{"pinyin":{"vocab":"never"}}` {
		t.Errorf("hints = %s, want the group's default (ann never set them)", got)
	}
	row, err := keyed.Get(ctx, w.db, ann, &wsID, "study-setup")
	if err != nil {
		t.Fatal(err)
	}
	if got := defaults.Canonical(row.Data); got != `{"newLimit":30,"version":1}` {
		t.Errorf("study setup = %s, want ann's own", got)
	}

	// A default's value that ann changes later is hers: a second group's
	// default (joined later, but even the first group's) leaves it alone.
	ben := user(t, w.db, "ben")
	w.join(t, w.class, ben)
	if got := language(t, w.db, ben); got != "de" {
		t.Fatalf("ben's language = %q, want de", got)
	}
	if err := auth.SetInterfaceLanguage(ctx, w.db, ben, "fr"); err != nil {
		t.Fatal(err)
	}
	w.setGroup(t, w.class, `{"version":1,"interfaceLanguage":"ja"}`)
	if _, err := w.d.ApplyExisting(ctx, w.root, &w.class, []string{"interfaceLanguage"}, false); err != nil {
		t.Fatal(err)
	}
	if got := language(t, w.db, ben); got != "fr" {
		t.Errorf("ben's language = %q, want fr (changed by ben after the default)", got)
	}
}

// TestANewMemberGetsTheGroupsDefaults: workspaces, settings, rows and deck
// grants; the rows a default writes lose to any pushed edit.
func TestANewMemberGetsTheGroupsDefaults(t *testing.T) {
	w := newWorld(t)
	w.setGroup(t, w.class, `{"version":1,"workspaces":[{"language":"zh","name":"Class",
		"settings":{"romanisation":{"pinyin":"never"}},"studySetup":{"version":1,"newLimit":5},
		"goal":{"metric":"flashcards:new","target":10},
		"decks":[{"type":"level","packId":"hsk-words","level":"HSK 1"},{"type":"starter"}]}]}`)
	ann := user(t, w.db, "ann")
	w.join(t, w.class, ann)
	list, err := workspaces.List(ctx, w.db, ann)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Language != "zh" || list[0].Name != "Class" {
		t.Fatalf("workspaces = %+v, want the one the group names", list)
	}
	wsID := list[0].ID
	if !json.Valid(list[0].Settings) || defaults.Canonical(list[0].Settings) != `{"romanisation":{"pinyin":"never"}}` {
		t.Errorf("settings = %s", list[0].Settings)
	}
	goal, err := keyed.Get(ctx, w.db, ann, &wsID, "goals:workspace")
	if err != nil {
		t.Fatal(err)
	}
	if got := defaults.Canonical(goal.Data); got != `{"history":[{"from":"2026-12-01","metric":"flashcards:new","target":10}],"showStreak":true,"version":1}` {
		t.Errorf("goal row = %s", got)
	}
	pending, err := defaults.PendingDecks(ctx, w.db, ann)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 || pending[0].WorkspaceID != wsID {
		t.Fatalf("pending decks = %+v", pending)
	}
	if err := defaults.DeckDone(ctx, w.db, ann, wsID, "starter"); err != nil {
		t.Fatal(err)
	}
	if err := defaults.DeckDone(ctx, w.db, ann, wsID, "starter"); !errors.Is(err, defaults.ErrNoGrant) {
		t.Errorf("done twice: %v, want ErrNoGrant", err)
	}
	other := user(t, w.db, "other")
	if err := defaults.DeckDone(ctx, w.db, other, wsID, "level:hsk-words:HSK 1"); !errors.Is(err, defaults.ErrNoGrant) {
		t.Errorf("another user's grant: %v, want ErrNoGrant", err)
	}
	// Applying again grants nothing twice.
	if _, err := w.d.ApplyExisting(ctx, w.root, &w.class, nil, false); err != nil {
		t.Fatal(err)
	}
	if pending, _ = defaults.PendingDecks(ctx, w.db, ann); len(pending) != 1 {
		t.Errorf("pending after re-apply = %+v, want the one left", pending)
	}

	// An edit a device made (even before the default was written) beats it.
	edited := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	changed, err := keyed.Apply(ctx, w.db, ann, model.KeyedRow{Key: "study-setup", WorkspaceID: &wsID,
		Data: json.RawMessage(`{"version":1,"newLimit":40}`), UpdatedAt: edited})
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Error("a pushed edit lost to a default's row")
	}
}

// TestApplyExistingPreviewCountsAndWritesNothing.
func TestApplyExistingPreviewCountsAndWritesNothing(t *testing.T) {
	w := newWorld(t)
	ann, ben := user(t, w.db, "ann"), user(t, w.db, "ben")
	w.join(t, w.class, ann)
	w.join(t, w.class, ben)
	if err := auth.SetInterfaceLanguage(ctx, w.db, ben, "ja"); err != nil {
		t.Fatal(err)
	}
	w.setGroup(t, w.class, `{"version":1,"interfaceLanguage":"de"}`)
	res, err := w.d.ApplyExisting(ctx, w.root, &w.class, []string{"interfaceLanguage"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Users != 1 || res.Applied {
		t.Errorf("preview = %+v, want 1 user, not applied", res)
	}
	if got := language(t, w.db, ann); got != "" {
		t.Errorf("a preview wrote %q", got)
	}
	res, err = w.d.ApplyExisting(ctx, w.root, &w.class, []string{"interfaceLanguage"}, false)
	if err != nil || res.Users != 1 || !res.Applied {
		t.Fatalf("apply = %+v, %v", res, err)
	}
	if got := language(t, w.db, ann); got != "de" {
		t.Errorf("language = %q, want de", got)
	}
	var n int
	if err := w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'defaults_applied'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("audit rows = %d, %v; want 1", n, err)
	}
}

// TestDeletingTheGroupOrTheWorkspaceRemovesItsRows.
func TestDeletingTheGroupOrTheWorkspaceRemovesItsRows(t *testing.T) {
	w := newWorld(t)
	w.setGroup(t, w.class, `{"version":1,"workspaces":[{"language":"zh","name":"","decks":[{"type":"starter"}]}]}`)
	ann := user(t, w.db, "ann")
	w.join(t, w.class, ann)
	list, err := workspaces.List(ctx, w.db, ann)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Create(ctx, w.db, workspaces.NewWorkspace{UserID: ann, Language: "ja"}); err != nil {
		t.Fatal(err)
	}
	if _, err := workspaces.Delete(ctx, w.db, ann, list[0].ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := w.db.QueryRow(`SELECT COUNT(*) FROM default_marks WHERE user_id = ?`, ann).Scan(&n); err != nil || n != 0 {
		t.Errorf("marks after the workspace went: %d, %v", n, err)
	}
	if err := w.g.Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	if err := w.db.QueryRow(`SELECT COUNT(*) FROM group_default_profiles`).Scan(&n); err != nil || n != 0 {
		t.Errorf("profiles after the group went: %d, %v", n, err)
	}
}
