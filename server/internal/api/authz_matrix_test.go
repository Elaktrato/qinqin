package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/library"
	"qinqin/internal/library/sources"
	"qinqin/internal/offlinedict"
	"qinqin/internal/pack"
	"qinqin/internal/ratelimit"
)

// The authorization matrix (#323, docs/contracts/auth/permissions.json).
//
// The access column (anonymous, user, admin, the restricted sessions) is
// walked by TestRouteWalkMatchesDeclaredAccess (gate_test.go) and the token
// column (read, write, workspace-limited, expired, malformed tokens) by
// TestRouteWalkTokens (tokengate_test.go); both call every route of the
// table with every one of those identities. This walk adds the owner column:
// a second user (bob) whose objects are real, and alice, who tries to reach
// them by id and by workspace with her session and her tokens.

// authzMarker is in every text bob stores: no answer alice gets may hold it.
const authzMarker = "ZQXBOBSECRET"

const permissionsPath = "../../../docs/contracts/auth/permissions.json"

type permissionRow struct {
	Pattern string   `json:"pattern"`
	Access  string   `json:"access"`
	Allow   []string `json:"allow"`
	Token   *struct {
		Scope     string `json:"scope"`
		Workspace string `json:"workspace"`
	} `json:"token"`
	Owner string `json:"owner"`
}

type permissionsDoc struct {
	Routes []permissionRow `json:"routes"`
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// session opens a fresh full session of a user (no password hashing).
func (w *authzWorld) session(t *testing.T, user int64) string {
	t.Helper()
	tok, err := auth.NewSession(context.Background(), w.db, user, auth.LoginOptions{Level: "full"})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func readPermissions(t *testing.T) permissionsDoc {
	t.Helper()
	raw, err := os.ReadFile(permissionsPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc permissionsDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// authzWorld: an admin (root), alice and bob, each with a zh workspace; bob's
// is full of objects named in ids.
type authzWorld struct {
	dataDir string // the server's data directory
	url     string
	db      *sql.DB
	done    chan int64
	admin   string
	alice   string
	bob     string
	aliceID int64
	bobID   int64
	aliceR  string // alice's read token (all workspaces)
	aliceW  string // alice's write token (all workspaces)
	ids     map[string]string
	// bobExport is bob's backup unpacked, taken before the exercise's
	// seeded card (which a backup cannot read).
	bobExport string
	replacer  *strings.Replacer
}

func authzPolicy() api.AuthPolicy {
	p := api.DefaultAuthPolicy()
	p.Client.Burst, p.Account.Burst, p.Pair.Free = 1<<20, 1<<20, 1<<20
	named := map[string]ratelimit.BucketPolicy{}
	for k, b := range p.Named {
		b.Burst = 1 << 20
		named[k] = b
	}
	p.Named = named
	return p
}

func newAuthzWorld(t *testing.T) *authzWorld {
	t.Helper()
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
	sqlDB := dbtest.Open(t)
	svc := testAIService(sqlDB, ai.Fake{}, ai.SecretOK, 7)
	dataDir := t.TempDir()
	w := &authzWorld{dataDir: dataDir, db: sqlDB, done: make(chan int64, 16), ids: map[string]string{}}
	srcs := []sources.Source{&fakeSource{id: "stub"}}
	ts := newTestServer(sqlDB, api.New(sqlDB, dataDir, srcs, api.WithAI(svc), api.WithAuthPolicy(authzPolicy()),
		api.WithStageDone(w.done), api.WithOCR(newOCR()), waitForJobs(t)))
	t.Cleanup(ts.Close)
	w.url = ts.URL
	lookupImport(t, sqlDB, pack.Manifest{ID: "cedict-authz", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "CC-CEDICT", Format: "cedict"}, "dictionary.txt",
		"學習 学习 [xue2 xi2] /to learn/to study/\n你好 你好 [ni3 hao3] /hello/\n")
	w.admin = registerUser(t, w.url, "root", "")
	w.alice = registerUser(t, w.url, "alice", w.admin)
	w.bob = registerUser(t, w.url, "bob", w.admin)
	w.aliceID, w.bobID = userID(t, sqlDB, "alice"), userID(t, sqlDB, "bob")
	for _, tok := range []string{w.alice, w.bob} {
		if r := doJSON(t, http.MethodPut, w.url, "/api/ai/keys/anthropic", tok, map[string]string{"key": aiGoodKey}); r.StatusCode != 200 {
			t.Fatalf("PUT key: %d", r.StatusCode)
		}
	}
	wsA := createWorkspace(t, w.url, w.alice, "zh", "alice")
	wsB := createWorkspace(t, w.url, w.bob, "zh", authzMarker)
	w.set("wsA", wsA)
	w.set("wsB", wsB)
	w.set("entry", entryIDOf(t, sqlDB, "zh", "学习"))
	w.seedBob(t, dataDir, wsB)
	w.seedGroups(t)
	w.seedAnnouncements(t)
	w.seedSafety(t)
	w.seedSharedDecks(t)
	w.seedSharedDeckComments(t)
	w.seedFriends(t)
	w.seedChallenges(t)
	w.seedJournalShares(t)
	w.seedLibraryShares(t)
	w.seedAssignments(t)
	w.seedSharedNotes(t)
	w.seedCorrections(t)
	w.seedDictionaries(t)
	mint := func(user int64, scope string) string {
		tok, _, err := auth.CreateToken(context.Background(), sqlDB, user, auth.TokenRequest{Name: "walk", Scope: scope, ExpiresInDays: 30})
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	w.aliceR, w.aliceW = mint(w.aliceID, "read"), mint(w.aliceID, "write")
	var pairs []string
	for k, v := range w.ids {
		pairs = append(pairs, "{"+k+"}", v)
	}
	w.replacer = strings.NewReplacer(pairs...)
	return w
}

func (w *authzWorld) set(name string, id any) { w.ids[name] = fmt.Sprint(id) }

// seedDictionaries (#318): dictB is bob's personal dictionary, gdictB his
// group's dictionary.
func (w *authzWorld) seedDictionaries(t *testing.T) {
	t.Helper()
	for name, row := range map[string][]any{
		"dictB":  {"~u" + strconv.FormatInt(w.bobID, 10) + ".authz", "personal", w.bobID, nil},
		"gdictB": {"~g" + w.ids["grpB"] + ".authz", "group", nil, w.ids["grpB"]},
	} {
		res, err := w.db.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, local, scope, owner_user_id, owner_group_id, installed_by)
			VALUES (?, 'Bob dictionary', '1', 'CC0', 'bob', 't', 1, ?, ?, ?, ?)`, row[0], row[1], row[2], row[3], w.bobID)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		w.set(name, id)
		// #455: the offline file of the dictionary at revision 1, so bob's own chunk answers 200.
		st := offlinedict.Store{DB: w.db, Dir: filepath.Join(w.dataDir, "offline")}
		if err := st.Build(context.Background(), offlinedict.DictionaryKey(id)); err != nil {
			t.Fatal(err)
		}
	}
}

// seedBob gives bob one of every object a route names by id or workspace.
func (w *authzWorld) seedBob(t *testing.T, dataDir string, ws int64) {
	t.Helper()
	wsQ := "?workspace=" + strconv.FormatInt(ws, 10)
	ok := func(r *http.Response, want int, what string) string {
		t.Helper()
		b := readAll(t, r)
		if r.StatusCode != want {
			t.Fatalf("seed %s: %d %s", what, r.StatusCode, b)
		}
		return b
	}
	id := func(body, member string) string {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatalf("decode %s: %v", body, err)
		}
		v, found := m[member]
		if !found {
			t.Fatalf("no %s in %s", member, body)
		}
		if f, isNum := v.(float64); isNum {
			return strconv.FormatInt(int64(f), 10)
		}
		return fmt.Sprint(v)
	}
	// A study event, a keyed row, the typed study rows.
	batch := map[string]any{"events": []map[string]any{{"id": eventID(77), "workspaceId": ws, "device": "web",
		"ts": "2026-11-14T10:00:00Z", "type": "review", "payload": map[string]any{"cardId": authzMarker}}}}
	ok(doJSON(t, http.MethodPost, w.url, "/api/events/batch", w.bob, batch), 200, "events")
	ok(doRaw(t, http.MethodPut, w.url, "/api/rows/known:1"+wsQ, w.bob, `{"id":"`+authzMarker+`"}`), 200, "row")
	ok(doRaw(t, http.MethodPost, w.url, "/api/sync/push", w.bob, studyPush(ws)), 200, "push")
	// A book with a bookmark and a highlight.
	store := library.Store{DB: w.db, Dir: filepath.Join(dataDir, "books")}
	b, err := store.Create(context.Background(), library.Book{UserID: w.bobID, WorkspaceID: ws, Language: "zh",
		Title: authzMarker + " book", Source: "upload", SourceID: "authz"},
		[]library.Chapter{{Title: authzMarker, Paragraphs: []library.Paragraph{{{Text: "你好" + authzMarker}}}}})
	if err != nil {
		t.Fatal(err)
	}
	w.set("book", b.ID)
	book := "/api/library/books/" + strconv.FormatInt(b.ID, 10)
	w.ids["bm"] = id(ok(doJSON(t, http.MethodPost, w.url, book+"/bookmarks", w.bob, map[string]string{"position": "0:0", "label": authzMarker}), 201, "bookmark"), "id")
	w.ids["hl"] = id(ok(doJSON(t, http.MethodPost, w.url, book+"/highlights", w.bob,
		map[string]any{"chapter": 0, "paragraph": 0, "start": 0, "end": 2, "text": "你好", "note": authzMarker}), 201, "highlight"), "id")
	// A journal entry with its review, and a conversation.
	jb, _ := json.Marshal(map[string]any{"date": "2026-11-15", "title": authzMarker, "text": "我昨天去学校。", "source": "typed"})
	ok(doRaw(t, http.MethodPut, w.url, "/api/journal/entries/jb1"+wsQ, w.bob, string(jb)), 200, "journal entry")
	w.ids["jentry"] = "jb1"
	ok(doJSON(t, http.MethodPost, w.url, "/api/journal/review", w.bob, map[string]any{"workspaceId": ws, "entryId": "jb1"}), 200, "review")
	// A grammar point whose form the fake review's first correction (我昨 → 昨我)
	// introduces: bob's watch-out line of it names his entry (#375).
	installGrammarPack(t, w.db, `{"id":"zh-authz","name":"Authz","version":"1","type":"grammar","language":"zh","license":"CC-BY-4.0","attribution":"me","format":"json"}`,
		`{"levels": [{"id": "a1-1", "name": "A1"}], "lessons": [{"id": "point", "level": "a1-1", "title": "昨我", "summary": "s", "body": ["B"], "examples": [{"id": "p-1", "text": "x", "translation": "y"}]}]}`)
	w.ids["conv"] = id(ok(doJSON(t, http.MethodPost, w.url, "/api/journal/conversations"+wsQ, w.bob,
		map[string]any{"topic": authzMarker, "level": "beginner"}), 201, "conversation"), "id")
	// A journal photo.
	w.ids["photo"] = id(ok(w.multipart(t, "/api/journal/photos", w.bob, map[string]string{"workspace": strconv.FormatInt(ws, 10)},
		"file", "page.jpg", testJPEG(t, 40, 30)), 201, "photo"), "photoId")
	// A staged restore of bob's own backup (before the exercise's seeded card,
	// which a backup cannot read).
	w.bobExport = w.exportText(t, w.bob)
	var tk ticketReply
	decodeJSON(t, doJSON(t, http.MethodPost, w.url, "/api/account/export", w.bob, nil), &tk)
	status, _, archive := getRaw(t, w.url, tk.URL, "")
	if status != 200 {
		t.Fatalf("seed export download: %d", status)
	}
	req, _ := http.NewRequest(http.MethodPost, w.url+"/api/account/restore", bytes.NewReader(archive))
	req.Header.Set("Content-Type", "application/zip")
	req.Header.Set("Authorization", "Bearer "+w.bob)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	w.ids["restore"] = id(ok(resp, 202, "restore upload"), "token")
	select {
	case <-w.done:
	case <-time.After(20 * time.Second):
		t.Fatal("the restore stage did not finish")
	}
	// A translation exercise.
	be := journalEnv{url: w.url, token: w.bob, ws: ws, db: w.db}
	be.seedTatoeba(t, ws)
	if r, _ := be.exercise(t, exA, "tatoeba:101", "我是很好。"); r.StatusCode != 200 {
		t.Fatalf("seed exercise: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	w.ids["ex"] = exA
	// One of bob's own themes (#311), named with the marker.
	theme := mochaTheme("own-bobtheme")
	theme["name"] = authzMarker
	if r := doJSON(t, http.MethodPut, w.url, "/api/themes/own/own-bobtheme", w.bob, theme); r.StatusCode != 201 {
		t.Fatalf("seed theme: %d", r.StatusCode)
	}
	w.ids["theme"] = "own-bobtheme"
	// An own sentence with a translation, and an AI example draft.
	entry := "/api/entries/" + w.ids["entry"]
	w.ids["sent"] = id(ok(doJSON(t, http.MethodPost, w.url, entry+"/sentences", w.bob,
		map[string]any{"hanzi": "我学习" + authzMarker + "。", "translation": authzMarker}), 201, "sentence"), "id")
	gen := ok(doJSON(t, http.MethodPost, w.url, entry+"/examples", w.bob, map[string]any{"level": "elementary", "requestId": "authz1"}), 200, "examples")
	var g struct {
		Drafts []struct {
			ID int64 `json:"id"`
		} `json:"drafts"`
	}
	json.Unmarshal([]byte(gen), &g)
	if len(g.Drafts) == 0 {
		t.Fatalf("seed examples: no drafts in %s", gen)
	}
	w.set("draft", g.Drafts[0].ID)
	// bob's own patch of a shared dictionary entry, and a user-global row.
	ok(doJSON(t, http.MethodPut, w.url, entry, w.bob, map[string]any{"written": "学习" + authzMarker}), 200, "entry patch")
	ok(doRaw(t, http.MethodPut, w.url, "/api/rows/home-layout", w.bob, `{"id":"`+authzMarker+`"}`), 200, "user-global row")
	// A push subscription, a session, an access token.
	sub := map[string]any{"endpoint": "https://push.example.com/" + authzMarker,
		"keys": map[string]any{"p256dh": b64u(65, 4), "auth": b64u(16, 1)}, "label": authzMarker}
	w.ids["sub"] = id(ok(doJSON(t, http.MethodPost, w.url, "/api/push/subscriptions", w.bob, sub), 201, "push subscription"), "id")
	var sess struct {
		Sessions []struct {
			ID int64 `json:"id"`
		} `json:"sessions"`
	}
	json.Unmarshal([]byte(ok(doJSON(t, http.MethodGet, w.url, "/api/account/sessions", w.bob, nil), 200, "sessions")), &sess)
	if len(sess.Sessions) == 0 {
		t.Fatal("seed: bob has no session")
	}
	w.set("sess", sess.Sessions[0].ID)
	_, info, err := auth.CreateToken(context.Background(), w.db, w.bobID, auth.TokenRequest{Name: authzMarker, Scope: "write", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	w.set("tok", info.ID)
	// A passkey (#156): only its public key and label are stored.
	res, err := w.db.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at) VALUES (?, randomblob(32), x'a5', ?, 't')`, w.bobID, authzMarker)
	if err != nil {
		t.Fatal(err)
	}
	pk, _ := res.LastInsertId()
	w.set("pk", pk)
	// A linked sign-in account (#337): bob's link to a provider.
	if _, err := w.db.Exec(`INSERT INTO oidc_providers (slug, name, issuer, client_id, created_at, updated_at) VALUES ('authz', ?, 'https://id.example.org', 'c', 't', 't')`, authzMarker); err != nil {
		t.Fatal(err)
	}
	res, err = w.db.Exec(`INSERT INTO oidc_links (user_id, provider_id, subject, email, created_at) VALUES (?, (SELECT id FROM oidc_providers WHERE slug = 'authz'), ?, ?, 't')`, w.bobID, authzMarker, authzMarker)
	if err != nil {
		t.Fatal(err)
	}
	link, _ := res.LastInsertId()
	w.set("link", link)
}

// seedGroups (#313): grpB is bob's (he is its group admin; alice is not
// in it; it is the first group, so a wildcard "1" names it), grpA alice's
// (she is its group admin), grpC bob's with alice as a plain member. bob's
// group has an invite (invB) and a request to dora (a pending member).
func (w *authzWorld) seedGroups(t *testing.T) {
	t.Helper()
	mk := func(name, description string) string {
		t.Helper()
		var out struct {
			Group struct {
				ID int64 `json:"id"`
			} `json:"group"`
		}
		decodeJSON(t, doJSON(t, http.MethodPost, w.url, "/api/admin/groups", w.admin, map[string]any{"name": name, "description": description}), &out)
		if out.Group.ID == 0 {
			t.Fatalf("seed group %s", name)
		}
		return strconv.FormatInt(out.Group.ID, 10)
	}
	put := func(g string, user int64, role string) {
		t.Helper()
		body := map[string]any{"role": role}
		if role == "groupAdmin" {
			body["currentPassword"] = "Secret-pass-1-root"
		}
		r := doJSON(t, http.MethodPut, w.url, "/api/admin/groups/"+g+"/members/"+strconv.FormatInt(user, 10), w.admin, body)
		if r.StatusCode != 201 && r.StatusCode != 200 {
			t.Fatalf("seed member %s %d: %d %s", g, user, r.StatusCode, readAll(t, r))
		}
	}
	w.ids["grpB"] = mk(authzMarker, authzMarker+" club")
	w.ids["grpA"] = mk("alice's group", "")
	w.ids["grpC"] = mk("bob's class", "alice may read this")
	put(w.ids["grpB"], w.bobID, "groupAdmin")
	put(w.ids["grpA"], w.aliceID, "groupAdmin")
	put(w.ids["grpC"], w.bobID, "groupAdmin")
	put(w.ids["grpC"], w.aliceID, "member")
	w.set("bobID", w.bobID)
	var inv struct {
		Invite struct {
			ID int64 `json:"id"`
		} `json:"invite"`
	}
	decodeJSON(t, doJSON(t, http.MethodPost, w.url, "/api/groups/"+w.ids["grpB"]+"/invites", w.bob, map[string]any{"note": authzMarker}), &inv)
	if inv.Invite.ID == 0 {
		t.Fatal("seed group invite")
	}
	w.set("invB", inv.Invite.ID)
	registerUser(t, w.url, "dora", w.admin)
	if r := doJSON(t, http.MethodPost, w.url, "/api/groups/"+w.ids["grpB"]+"/members", w.bob, map[string]any{"username": "dora"}); r.StatusCode != 201 {
		t.Fatalf("seed request: %d %s", r.StatusCode, readAll(t, r))
	}
}

// seedAnnouncements (#320): annB is bob's group's own announcement (the
// first one, so a wildcard "1" names it), written by bob as its group
// admin; alice is not in that group.
func (w *authzWorld) seedAnnouncements(t *testing.T) {
	t.Helper()
	var out struct {
		Announcement struct {
			ID int64 `json:"id"`
		} `json:"announcement"`
	}
	decodeJSON(t, doJSON(t, http.MethodPost, w.url, "/api/groups/"+w.ids["grpB"]+"/announcements", w.bob,
		map[string]any{"severity": "important", "lang": "en", "title": authzMarker, "body": authzMarker + " body"}), &out)
	if out.Announcement.ID == 0 {
		t.Fatal("seed announcement")
	}
	w.set("annB", out.Announcement.ID)
}

// seedSafety (#329): repB is a report filed in bob's group (grpB) about
// dora, who was asked to join it; warnB is a warning to bob (the first of
// each, so a wildcard "1" names them). alice is not in grpB.
func (w *authzWorld) seedSafety(t *testing.T) {
	t.Helper()
	dora := userID(t, w.db, "dora")
	res, err := w.db.Exec(`INSERT INTO reports (target_id, content_kind, content_id, group_id, reason, note, created_at) VALUES (?, 'user', ?, ?, 'spam', ?, 't')`,
		dora, dora, w.ids["grpB"], authzMarker)
	if err != nil {
		t.Fatal(err)
	}
	rep, _ := res.LastInsertId()
	w.set("repB", rep)
	res, err = w.db.Exec(`INSERT INTO safety_warnings (user_id, source, reason, message, created_at) VALUES (?, 'server', 'spam', ?, 't')`, w.bobID, authzMarker)
	if err != nil {
		t.Fatal(err)
	}
	warn, _ := res.LastInsertId()
	w.set("warnB", warn)
}

// seedFriends (#236): frqB is dora's friend request to bob, nudgeB a nudge
// from dora to bob (the two are friends). alice is in neither.
func (w *authzWorld) seedFriends(t *testing.T) {
	t.Helper()
	dora := userID(t, w.db, "dora")
	res, err := w.db.Exec(`INSERT INTO friend_requests (user_id, target_id, label, created_at) VALUES (?, ?, 'bob', strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))`, dora, w.bobID)
	if err != nil {
		t.Fatal(err)
	}
	frq, _ := res.LastInsertId()
	w.set("frqB", frq)
	if _, err := w.db.Exec(`INSERT INTO friends (user_id, target_id, created_at) VALUES (?1, ?2, 't'), (?2, ?1, 't')`, dora, w.bobID); err != nil {
		t.Fatal(err)
	}
	res, err = w.db.Exec(`INSERT INTO friend_nudges (user_id, target_id, kind, created_at) VALUES (?, ?, 'keepGoing', 't')`, dora, w.bobID)
	if err != nil {
		t.Fatal(err)
	}
	nudge, _ := res.LastInsertId()
	w.set("nudgeB", nudge)
}

// seedChallenges (#334): chB is a challenge of bob's group (alice is not
// in it), chC one of bob's class (alice is a plain member there); bob joined
// chB with his workspace.
func (w *authzWorld) seedChallenges(t *testing.T) {
	t.Helper()
	for _, ch := range [][3]string{{"chB", w.ids["grpB"], authzMarker}, {"chC", w.ids["grpC"], "class challenge"}} {
		res, err := w.db.Exec(`INSERT INTO challenges (group_id, user_id, name, start_date, end_date, created_at) VALUES (?, ?, ?, '2026-01-01', '2099-01-31', 't')`, ch[1], w.bobID, ch[2])
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		w.set(ch[0], id)
	}
	if _, err := w.db.Exec(`INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES (?, ?, ?, 'reviews', 7, 't')`, w.ids["chB"], w.bobID, w.ids["wsB"]); err != nil {
		t.Fatal(err)
	}
}

// seedJournalShares (#59): shB is bob's share of his entry jb1 with dora,
// cmtB dora's comment on it. alice is in neither.
func (w *authzWorld) seedJournalShares(t *testing.T) {
	t.Helper()
	dora := userID(t, w.db, "dora")
	res, err := w.db.Exec(`INSERT INTO journal_shares (user_id, workspace_id, entry_id, created_at) VALUES (?, ?, 'jb1', 't')`, w.bobID, w.ids["wsB"])
	if err != nil {
		t.Fatal(err)
	}
	sh, _ := res.LastInsertId()
	w.set("shB", sh)
	if _, err := w.db.Exec(`INSERT INTO journal_share_targets (share_id, user_id, target_id, created_at) VALUES (?, ?, ?, 't')`, sh, w.bobID, dora); err != nil {
		t.Fatal(err)
	}
	res, err = w.db.Exec(`INSERT INTO journal_share_comments (share_id, user_id, kind, text, created_at, updated_at) VALUES (?, ?, 'comment', ?, 't', 't')`, sh, dora, authzMarker)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := res.LastInsertId()
	w.set("cmtB", c)
}

// seedLibraryShares (#322): bob shares his book with his group grpB, which
// alice is not in.
func (w *authzWorld) seedLibraryShares(t *testing.T) {
	t.Helper()
	if _, err := w.db.Exec(`INSERT INTO library_shares (user_id, book_id, group_id, highlights, created_at) VALUES (?, ?, ?, 1, 't')`,
		w.bobID, w.ids["book"], w.ids["grpB"]); err != nil {
		t.Fatal(err)
	}
}

// seedSharedNotes (#332): bob's note on an entry, published to his group
// grpB, which alice is not in.
func (w *authzWorld) seedSharedNotes(t *testing.T) {
	t.Helper()
	res, err := w.db.Exec(`INSERT INTO shared_notes (user_id, entry_id, group_id, language, text, created_at, updated_at) VALUES (?, 1, ?, 'en', 'bob', 't', 't')`,
		w.bobID, w.ids["grpB"])
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	w.set("noteB", id)
}

// seedCorrections (#333): bob's waiting suggestion for his group grpB,
// which alice is not in.
func (w *authzWorld) seedCorrections(t *testing.T) {
	t.Helper()
	res, err := w.db.Exec(`INSERT INTO dictionary_corrections (entry_id, group_id, user_id, kind, patch, reason, license, created_at)
		VALUES (1, ?, ?, 'example', '{"example":{"text":"bob","translation":""}}', 'bob', 'CC BY 4.0', 't')`, w.ids["grpB"], w.bobID)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	w.set("corrB", id)
}

func (w *authzWorld) multipart(t *testing.T, path, token string, fields map[string]string, file, name string, data []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	if file != "" {
		fw, _ := mw.CreateFormFile(file, name)
		fw.Write(data)
	}
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, w.url+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// authzProbe is one request alice sends at bob's data. Paths and bodies name
// bob's objects as {name} (authzWorld.ids). form sends the body's fields as
// multipart form fields instead of JSON. want is the answer (0: 404).
type authzProbe struct {
	path, body string
	form       map[string]string
	file       string // with form: "jpeg", "epub" or "wav" sends a valid file of that kind (the intake checks it first)
	want       int
}

// authzProbes are the requests that name another user's object or workspace,
// per route. Every "object" and "workspace" route of the table needs at least
// one; a route added without a probe fails the walk.
var authzProbes = map[string][]authzProbe{
	"DELETE /api/account/sessions/{id}":                            {{path: "/api/account/sessions/{sess}"}},
	"DELETE /api/account/tokens/{id}":                              {{path: "/api/account/tokens/{tok}"}},
	"PATCH /api/account/passkeys/{id}":                             {{path: "/api/account/passkeys/{pk}", body: `{"name":"stolen"}`}},
	"DELETE /api/account/passkeys/{id}":                            {{path: "/api/account/passkeys/{pk}", body: `{"password":"Secret-pass-1-alice"}`}},
	"DELETE /api/account/oidc/links/{id}":                          {{path: "/api/account/oidc/links/{link}", body: `{"password":"Secret-pass-1-alice"}`}},
	"GET /api/account/restore/{token}":                             {{path: "/api/account/restore/{restore}"}},
	"DELETE /api/account/restore/{token}":                          {{path: "/api/account/restore/{restore}"}},
	"POST /api/account/restore/{token}":                            {{path: "/api/account/restore/{restore}", body: `{"confirm":"alice","password":"Secret-pass-1-alice","unresolved":"drop"}`}},
	"DELETE /api/push/subscriptions/{id}":                          {{path: "/api/push/subscriptions/{sub}"}},
	"PUT /api/workspaces/{id}":                                     {{path: "/api/workspaces/{wsB}", body: `{"name":"taken"}`}},
	"DELETE /api/workspaces/{id}":                                  {{path: "/api/workspaces/{wsB}"}},
	"POST /api/entries/{id}/examples/{draftId}/keep":               {{path: "/api/entries/{entry}/examples/{draft}/keep"}},
	"DELETE /api/entries/{id}/examples/{draftId}":                  {{path: "/api/entries/{entry}/examples/{draft}"}},
	"DELETE /api/entries/{id}/sentences/{sentenceId}":              {{path: "/api/entries/{entry}/sentences/{sent}"}},
	"PUT /api/entries/{id}/sentences/{sentenceId}/translation":     {{path: "/api/entries/{entry}/sentences/{sent}/translation", body: `{"translation":"taken"}`}},
	"POST /api/entries/{id}/sentences/{sentenceId}/translation/ai": {{path: "/api/entries/{entry}/sentences/{sent}/translation/ai", body: `{"requestId":"authz-a"}`}},
	// The source of an own sentence must be one of the caller's books: 422,
	// as for a place outside a book, so the answer confirms nothing.
	"POST /api/entries/{id}/sentences": {{path: "/api/entries/{entry}/sentences",
		body: `{"hanzi":"我学习。","source":{"bookId":{book},"chapter":0,"paragraph":0,"start":0,"end":2}}`, want: 422}},

	"GET /api/journal/entries/{id}": {{path: "/api/journal/entries/{jentry}?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}?workspace={wsA}"}},
	"PUT /api/journal/entries/{id}": {{path: "/api/journal/entries/{jentry}?workspace={wsB}",
		body: `{"date":"2026-11-15","title":"taken","text":"我","source":"typed"}`}},
	"DELETE /api/journal/entries/{id}": {{path: "/api/journal/entries/{jentry}?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}?workspace={wsA}"}},
	// In alice's own workspace the id names no entry of hers: an empty review, the
	// same for any id.
	"GET /api/journal/entries/{id}/review":    {{path: "/api/journal/entries/{jentry}/review?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}/review?workspace={wsA}", want: 200}},
	"GET /api/journal/entries/{id}/followups": {{path: "/api/journal/entries/{jentry}/followups?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}/followups?workspace={wsA}"}},
	// #375: bob's workspace is a 404 whatever the point names.
	"GET /api/journal/watch-out/{pack}/{lesson}":          {{path: "/api/journal/watch-out/zh-authz/point?workspace={wsB}"}},
	"POST /api/journal/entries/{id}/followups/ask":        {{path: "/api/journal/entries/{jentry}/followups/ask?workspace={wsB}", body: followAsk}, {path: "/api/journal/entries/{jentry}/followups/ask?workspace={wsA}", body: followAsk}},
	"PUT /api/journal/entries/{id}/followups/marks":       {{path: "/api/journal/entries/{jentry}/followups/marks?workspace={wsB}", body: followMark}, {path: "/api/journal/entries/{jentry}/followups/marks?workspace={wsA}", body: followMark}},
	"GET /api/journal/photos/{id}":                        {{path: "/api/journal/photos/{photo}"}},
	"PUT /api/journal/photos/{id}/keepalive":              {{path: "/api/journal/photos/{photo}/keepalive"}},
	"DELETE /api/journal/photos/{id}":                     {{path: "/api/journal/photos/{photo}"}},
	"GET /api/journal/conversations/{id}":                 {{path: "/api/journal/conversations/{conv}?workspace={wsB}"}, {path: "/api/journal/conversations/{conv}?workspace={wsA}"}},
	"DELETE /api/journal/conversations/{id}":              {{path: "/api/journal/conversations/{conv}?workspace={wsB}"}, {path: "/api/journal/conversations/{conv}?workspace={wsA}"}},
	"POST /api/journal/conversations/{id}/turn":           {{path: "/api/journal/conversations/{conv}/turn?workspace={wsB}", body: `{"text":"你好","turnId":"authz-t"}`}, {path: "/api/journal/conversations/{conv}/turn?workspace={wsA}", body: `{"text":"你好","turnId":"authz-t"}`}},
	"POST /api/journal/conversations/{id}/save":           {{path: "/api/journal/conversations/{conv}/save?workspace={wsB}", body: `{}`}, {path: "/api/journal/conversations/{conv}/save?workspace={wsA}", body: `{}`}},
	"GET /api/journal/conversations/{id}/followups":       {{path: "/api/journal/conversations/{conv}/followups?workspace={wsB}"}, {path: "/api/journal/conversations/{conv}/followups?workspace={wsA}"}},
	"POST /api/journal/conversations/{id}/followups/ask":  {{path: "/api/journal/conversations/{conv}/followups/ask?workspace={wsB}", body: followAsk}, {path: "/api/journal/conversations/{conv}/followups/ask?workspace={wsA}", body: followAsk}},
	"PUT /api/journal/conversations/{id}/followups/marks": {{path: "/api/journal/conversations/{conv}/followups/marks?workspace={wsB}", body: followMark}, {path: "/api/journal/conversations/{conv}/followups/marks?workspace={wsA}", body: followMark}},
	"GET /api/translation/exercises/{id}":                 {{path: "/api/translation/exercises/{ex}?workspace={wsB}"}, {path: "/api/translation/exercises/{ex}?workspace={wsA}"}},
	// Your themes (#311). PUT is "self": its id is a key in the caller's own
	// themes, so alice's PUT of bob's id makes a theme of hers
	// (handlers_own_themes_test.go TestOwnThemesAccess).
	"DELETE /api/themes/own/{id}":                         {{path: "/api/themes/own/{theme}"}},
	"GET /api/themes/own/{id}/export":                     {{path: "/api/themes/own/{theme}/export?as=file"}},
	"DELETE /api/translation/exercises/{id}":              {{path: "/api/translation/exercises/{ex}?workspace={wsB}"}, {path: "/api/translation/exercises/{ex}?workspace={wsA}"}},
	"GET /api/translation/exercises/{id}/followups":       {{path: "/api/translation/exercises/{ex}/followups?workspace={wsB}"}, {path: "/api/translation/exercises/{ex}/followups?workspace={wsA}"}},
	"POST /api/translation/exercises/{id}/followups/ask":  {{path: "/api/translation/exercises/{ex}/followups/ask?workspace={wsB}", body: followAsk}, {path: "/api/translation/exercises/{ex}/followups/ask?workspace={wsA}", body: followAsk}},
	"PUT /api/translation/exercises/{id}/followups/marks": {{path: "/api/translation/exercises/{ex}/followups/marks?workspace={wsB}", body: followMark}, {path: "/api/translation/exercises/{ex}/followups/marks?workspace={wsA}", body: followMark}},

	"GET /api/library/books/{id}":                     {{path: "/api/library/books/{book}"}},
	"GET /api/library/books/{id}/chapters/{n}":        {{path: "/api/library/books/{book}/chapters/0"}},
	"PUT /api/library/books/{id}/position":            {{path: "/api/library/books/{book}/position", body: `{"position":"0:0"}`}},
	"DELETE /api/library/books/{id}":                  {{path: "/api/library/books/{book}"}},
	"GET /api/library/books/{id}/bookmarks":           {{path: "/api/library/books/{book}/bookmarks"}},
	"POST /api/library/books/{id}/bookmarks":          {{path: "/api/library/books/{book}/bookmarks", body: `{"position":"0:0","label":"taken"}`}},
	"PUT /api/library/books/{id}/bookmarks/{bid}":     {{path: "/api/library/books/{book}/bookmarks/{bm}", body: `{"label":"taken"}`}},
	"DELETE /api/library/books/{id}/bookmarks/{bid}":  {{path: "/api/library/books/{book}/bookmarks/{bm}"}},
	"GET /api/library/books/{id}/highlights":          {{path: "/api/library/books/{book}/highlights"}},
	"POST /api/library/books/{id}/highlights":         {{path: "/api/library/books/{book}/highlights", body: `{"chapter":0,"paragraph":0,"start":0,"end":2,"text":"你好"}`}},
	"PUT /api/library/books/{id}/highlights/{hid}":    {{path: "/api/library/books/{book}/highlights/{hl}", body: `{"note":"taken"}`}},
	"DELETE /api/library/books/{id}/highlights/{hid}": {{path: "/api/library/books/{book}/highlights/{hl}"}},

	// Workspace routes: bob's workspace, in the query or the body.
	"POST /api/account/tokens": {{path: "/api/account/tokens", body: `{"name":"taken","scope":"read","expiresInDays":1,"workspaceId":{wsB},"currentPassword":"Secret-pass-1-alice"}`}},
	"PUT /api/reminders/facts": {{path: "/api/reminders/facts", body: `{"workspace":{wsB},"dueNow":1,"dueBuckets":[],"goal":{},"streak":{},"vacation":[]}`}},
	// bob's cards in alice's own workspace are none of hers: 422, as for unknown ids.
	"POST /api/export/cards":                    {{path: "/api/export/cards", body: `{"workspaceId":{wsB},"format":"csv","cards":[{"id":"c1"}]}`}, {path: "/api/export/cards", body: `{"workspaceId":{wsA},"format":"csv","cards":[{"id":"c1"}]}`, want: 422}},
	"GET /api/search/own":                       {{path: "/api/search/own?workspace={wsB}&q=" + authzMarker}},
	"POST /api/sync/push":                       {{path: "/api/sync/push", body: `{"cards":[{"workspaceId":{wsB},"id":"c1","kind":"vocab","entryId":1,"written":null,"entryKind":null,"sentenceId":null,"skipKinds":[],"deckIds":[],"createdAt":"2026-11-14T10:00:00Z","extra":{},"updatedAt":"2026-11-14T10:00:00Z"}]}`}},
	"POST /api/events/batch":                    {{path: "/api/events/batch", body: `{"events":[{"id":"01J00000000000000000000099","workspaceId":{wsB},"device":"web","ts":"2026-11-14T10:00:00Z","type":"review","payload":{"cardId":"c"}}]}`}},
	"GET /api/events":                           {{path: "/api/events?workspace={wsB}"}},
	"DELETE /api/events/lookups":                {{path: "/api/events/lookups?workspace={wsB}"}},
	"GET /api/stats/activity":                   {{path: "/api/stats/activity?from=2026-11-01&to=2026-11-30&workspace={wsB}"}},
	"GET /api/journal/entries":                  {{path: "/api/journal/entries?workspace={wsB}"}},
	"GET /api/journal/suggestions":              {{path: "/api/journal/suggestions?workspace={wsB}"}},
	"GET /api/journal/settings":                 {{path: "/api/journal/settings?workspace={wsB}"}},
	"PUT /api/journal/settings":                 {{path: "/api/journal/settings?workspace={wsB}", body: `{"level":"beginner"}`}},
	"POST /api/journal/review":                  {{path: "/api/journal/review", body: `{"workspaceId":{wsB},"entryId":"{jentry}"}`}, {path: "/api/journal/review", body: `{"workspaceId":{wsA},"entryId":"{jentry}"}`}},
	"POST /api/journal/suggestions":             {{path: "/api/journal/suggestions", body: `{"workspaceId":{wsB}}`}},
	"GET /api/journal/capabilities":             {{path: "/api/journal/capabilities?workspace={wsB}"}},
	"POST /api/journal/transcribe":              {{path: "/api/journal/transcribe", body: `{"workspaceId":{wsB},"photoId":"{photo}","engine":"offline"}`}, {path: "/api/journal/transcribe", body: `{"workspaceId":{wsA},"photoId":"{photo}","engine":"offline"}`}},
	"POST /api/journal/photos":                  {{path: "/api/journal/photos", form: map[string]string{"workspace": "{wsB}"}, file: "jpeg"}},
	"GET /api/recognize":                        {{path: "/api/recognize?workspace={wsB}"}},
	"POST /api/recognize":                       {{path: "/api/recognize", form: map[string]string{"workspace": "{wsB}", "engine": "offline"}, file: "jpeg"}},
	"GET /api/hearing":                          {{path: "/api/hearing?workspace={wsB}"}},
	"POST /api/hearing":                         {{path: "/api/hearing", form: map[string]string{"workspace": "{wsB}", "text": "你好"}, file: "wav"}},
	"POST /api/hearing/transcribe":              {{path: "/api/hearing/transcribe", form: map[string]string{"workspace": "{wsB}"}, file: "wav"}},
	"POST /api/hearing/subtitles":               {{path: "/api/hearing/subtitles", form: map[string]string{"workspace": "{wsB}"}, file: "wav"}},
	"GET /api/journal/conversations":            {{path: "/api/journal/conversations?workspace={wsB}"}},
	"POST /api/journal/conversations":           {{path: "/api/journal/conversations?workspace={wsB}", body: `{"topic":"","level":"beginner"}`}},
	"GET /api/translation/prompts":              {{path: "/api/translation/prompts?source=tatoeba&workspace={wsB}"}},
	"GET /api/translation/prompts/ai":           {{path: "/api/translation/prompts/ai?workspace={wsB}"}},
	"POST /api/translation/prompts/ai":          {{path: "/api/translation/prompts/ai?workspace={wsB}", body: `{"level":"beginner"}`}},
	"GET /api/translation/exercises":            {{path: "/api/translation/exercises?workspace={wsB}"}},
	"GET /api/dictation/sentences":              {{path: "/api/dictation/sentences?workspace={wsB}"}},
	"POST /api/translation/exercises":           {{path: "/api/translation/exercises?workspace={wsB}", body: `{"id":"{ex}","promptKey":"tatoeba:101","answer":"好"}`}},
	"POST /api/library/upload":                  {{path: "/api/library/upload", form: map[string]string{"workspace": "{wsB}"}, file: "epub"}},
	"POST /api/library/import":                  {{path: "/api/library/import", form: map[string]string{"workspace": "{wsB}", "kind": "paste", "text": "你好。", "title": "taken"}}},
	"GET /api/library/books":                    {{path: "/api/library/books?workspace={wsB}"}},
	"GET /api/shared-notes":                     {{path: "/api/shared-notes?workspace={wsB}"}},
	"POST /api/library/sources/{source}/import": {{path: "/api/library/sources/stub/import", body: `{"sourceId":"x1","workspaceId":{wsB}}`}},
	"POST /api/library/read-next":               {{path: "/api/library/read-next", body: `{"workspace":{wsB},"known":[]}`}},
	"POST /api/library/feeds/import":            {{path: "/api/library/feeds/import", body: `{"workspaceId":{wsB},"url":"https://feed.example/rss","key":"0000000000000000000000000000000000000000000000000000000000000000"}`}},
	"POST /api/reader/story":                    {{path: "/api/reader/story", body: `{"workspaceId":{wsB},"level":"beginner","words":[{"written":"学校"},{"written":"老师"}]}`}},
	"GET /api/rows":                             {{path: "/api/rows?workspace={wsB}"}},
	"GET /api/rows/{key}":                       {{path: "/api/rows/known:1?workspace={wsB}"}},

	// Groups (#313): bob's group answers alice 404 on every group route; on
	// the group-admin routes, the group she is a plain member of answers 403.
	"GET /api/groups/{id}":          {{path: "/api/groups/{grpB}"}},
	"POST /api/groups/{id}/accept":  {{path: "/api/groups/{grpB}/accept"}},
	"POST /api/groups/{id}/leave":   {{path: "/api/groups/{grpB}/leave"}},
	"PATCH /api/groups/{id}":        {{path: "/api/groups/{grpB}", body: `{"locked":true}`}, {path: "/api/groups/{grpC}", body: `{"locked":true}`, want: 403}},
	"GET /api/groups/{id}/members":  {{path: "/api/groups/{grpB}/members"}, {path: "/api/groups/{grpC}/members", want: 403}},
	"POST /api/groups/{id}/members": {{path: "/api/groups/{grpB}/members", body: `{"username":"alice"}`}, {path: "/api/groups/{grpC}/members", body: `{"username":"root"}`, want: 403}},
	"DELETE /api/groups/{id}/members/{userId}": {{path: "/api/groups/{grpB}/members/{bobID}"}, {path: "/api/groups/{grpC}/members/{bobID}", want: 403},
		// alice's own group: bob is not in it, so his id names no member there.
		{path: "/api/groups/{grpA}/members/{bobID}"}},
	"GET /api/groups/{id}/invites":  {{path: "/api/groups/{grpB}/invites"}, {path: "/api/groups/{grpC}/invites", want: 403}},
	"POST /api/groups/{id}/invites": {{path: "/api/groups/{grpB}/invites", body: `{}`}, {path: "/api/groups/{grpC}/invites", body: `{}`, want: 403}},
	"DELETE /api/groups/{id}/invites/{inviteId}": {{path: "/api/groups/{grpB}/invites/{invB}"}, {path: "/api/groups/{grpC}/invites/{invB}", want: 403},
		// alice's own group: bob's invite is not one of its invites.
		{path: "/api/groups/{grpA}/invites/{invB}"}},
	// Announcements (#320): a group's announcement answers 404 to anyone not
	// in the group; under her own group, bob's group's announcement is none
	// of hers.
	"POST /api/announcements/{id}/dismiss": {{path: "/api/announcements/{annB}/dismiss"}},
	"GET /api/groups/{id}/announcements":   {{path: "/api/groups/{grpB}/announcements"}, {path: "/api/groups/{grpC}/announcements", want: 403}},
	"POST /api/groups/{id}/announcements": {{path: "/api/groups/{grpB}/announcements", body: `{"severity":"info","lang":"en","title":"t","body":"b"}`},
		{path: "/api/groups/{grpC}/announcements", body: `{"severity":"info","lang":"en","title":"t","body":"b"}`, want: 403}},
	"PATCH /api/groups/{id}/announcements/{announcementId}": {{path: "/api/groups/{grpB}/announcements/{annB}", body: `{"title":"taken"}`},
		{path: "/api/groups/{grpC}/announcements/{annB}", body: `{"title":"taken"}`, want: 403},
		{path: "/api/groups/{grpA}/announcements/{annB}", body: `{"title":"taken"}`}},
	"DELETE /api/groups/{id}/announcements/{announcementId}": {{path: "/api/groups/{grpB}/announcements/{annB}"},
		{path: "/api/groups/{grpC}/announcements/{annB}", want: 403}, {path: "/api/groups/{grpA}/announcements/{annB}"}},
	// Safety (#329): bob's warning is none of alice's; the reports of bob's
	// group answer her 404, the group she is a plain member of 403, and under
	// her own group bob's group's report is none.
	"POST /api/safety/warnings/{id}/seen": {{path: "/api/safety/warnings/{warnB}/seen"}},
	// Journal sharing (#59): bob's entry, share and dora's comment are none of alice's.
	"GET /api/journal/entries/{id}/share": {{path: "/api/journal/entries/{jentry}/share?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}/share?workspace={wsA}"}},
	"PUT /api/journal/entries/{id}/share": {{path: "/api/journal/entries/{jentry}/share?workspace={wsB}", body: `{"people":[],"groups":[]}`},
		{path: "/api/journal/entries/{jentry}/share?workspace={wsA}", body: `{"people":[],"groups":[]}`}},
	"DELETE /api/journal/entries/{id}/share":               {{path: "/api/journal/entries/{jentry}/share?workspace={wsB}"}, {path: "/api/journal/entries/{jentry}/share?workspace={wsA}"}},
	"GET /api/journal/shared/{id}":                         {{path: "/api/journal/shared/{shB}"}},
	"POST /api/journal/shared/{id}/comments":               {{path: "/api/journal/shared/{shB}/comments", body: `{"text":"x"}`}},
	"POST /api/journal/shared/{id}/corrections":            {{path: "/api/journal/shared/{shB}/corrections", body: `{"start":0,"end":1,"textHash":"x","correction":"y","explanation":"","kind":"mistake"}`}},
	"PUT /api/journal/shared/{id}/corrections/{commentId}": {{path: "/api/journal/shared/{shB}/corrections/{cmtB}", body: `{"status":"accepted"}`}},
	"DELETE /api/journal/shared/{id}/comments/{commentId}": {{path: "/api/journal/shared/{shB}/comments/{cmtB}"}},
	// The shared library (#322): bob's book, shared with his group, is none of alice's.
	"GET /api/library/books/{id}/share":             {{path: "/api/library/books/{book}/share"}},
	"PUT /api/library/books/{id}/share":             {{path: "/api/library/books/{book}/share", body: `{"groups":[]}`}},
	"DELETE /api/library/books/{id}/share":          {{path: "/api/library/books/{book}/share"}},
	"POST /api/library/shared/{id}/open":            {{path: "/api/library/shared/{book}/open", body: `{"workspace":{wsA}}`}},
	"GET /api/library/books/{id}/shared-highlights": {{path: "/api/library/books/{book}/shared-highlights"}},
	"PUT /api/library/books/{id}/shared-highlights": {{path: "/api/library/books/{book}/shared-highlights", body: `{"show":true}`}},
	// Classes (#187): bob's class grpB's assignment is none of alice's; she is
	// a plain member of grpC (403 on the teachers' routes), and under her own
	// group or grpC bob's assignment is none of theirs.
	"GET /api/groups/{id}/assignments": {{path: "/api/groups/{grpB}/assignments"}},
	"POST /api/groups/{id}/assignments": {{path: "/api/groups/{grpB}/assignments", body: `{"kind":"deck","target":"{shdB}"}`},
		{path: "/api/groups/{grpC}/assignments", body: `{"kind":"deck","target":"{shdB}"}`, want: 403}},
	"PATCH /api/groups/{id}/assignments/{assignmentId}": {{path: "/api/groups/{grpB}/assignments/{asgB}", body: `{"note":"taken"}`},
		{path: "/api/groups/{grpC}/assignments/{asgB}", body: `{"note":"taken"}`, want: 403},
		{path: "/api/groups/{grpA}/assignments/{asgB}", body: `{"note":"taken"}`}},
	"DELETE /api/groups/{id}/assignments/{assignmentId}": {{path: "/api/groups/{grpB}/assignments/{asgB}"},
		{path: "/api/groups/{grpC}/assignments/{asgB}", want: 403}, {path: "/api/groups/{grpA}/assignments/{asgB}"}},
	"PUT /api/groups/{id}/assignments/{assignmentId}/done": {{path: "/api/groups/{grpB}/assignments/{asgB}/done", body: `{"done":true}`},
		{path: "/api/groups/{grpC}/assignments/{asgB}/done", body: `{"done":true}`}},
	"GET /api/groups/{id}/assignments/progress": {{path: "/api/groups/{grpB}/assignments/progress"}, {path: "/api/groups/{grpC}/assignments/progress", want: 403}},
	// The activity feed (#335): bob's group alice is not in.
	"GET /api/groups/{id}/activity":                 {{path: "/api/groups/{grpB}/activity"}},
	"GET /api/groups/{id}/board":                    {{path: "/api/groups/{grpB}/board"}},
	"PUT /api/groups/{id}/board/me":                 {{path: "/api/groups/{grpB}/board/me", body: `{"on":true}`}},
	"GET /api/groups/{id}/activity/preview":         {{path: "/api/groups/{grpB}/activity/preview"}},
	"PUT /api/groups/{id}/activity/reaction":        {{path: "/api/groups/{grpB}/activity/reaction", body: `{"userId":{bobID},"item":"m:1:streak:7","reacted":true}`}},
	"DELETE /api/groups/{id}/shared-books/{bookId}": {{path: "/api/groups/{grpB}/shared-books/{book}"}, {path: "/api/groups/{grpC}/shared-books/{book}", want: 403}},
	// Dictionary corrections (#333): bob's suggestion and group are none of alice's.
	"DELETE /api/corrections/{id}":            {{path: "/api/corrections/{corrB}"}},
	"GET /api/groups/{id}/corrections":        {{path: "/api/groups/{grpB}/corrections"}, {path: "/api/groups/{grpC}/corrections", want: 403}},
	"GET /api/groups/{id}/corrections/export": {{path: "/api/groups/{grpB}/corrections/export"}, {path: "/api/groups/{grpC}/corrections/export", want: 403}},
	"POST /api/groups/{id}/corrections/{correctionId}/decision": {{path: "/api/groups/{grpB}/corrections/{corrB}/decision", body: `{"action":"reject"}`},
		{path: "/api/groups/{grpC}/corrections/{corrB}/decision", body: `{"action":"reject"}`, want: 403}},
	// Shared notes (#332): bob's group note is none of alice's.
	"PUT /api/shared-notes/{id}":      {{path: "/api/shared-notes/{noteB}", body: `{"text":"x","language":"en"}`}},
	"DELETE /api/shared-notes/{id}":   {{path: "/api/shared-notes/{noteB}"}},
	"PUT /api/shared-notes/{id}/vote": {{path: "/api/shared-notes/{noteB}/vote", body: `{"voted":true}`}},
	// Challenges (#334): bob's group's challenge answers alice 404; in the class she is a plain member of, she may
	// not delete bob's challenge (403) nor join it with bob's workspace (404).
	"GET /api/challenges/{id}":       {{path: "/api/challenges/{chB}"}},
	"DELETE /api/challenges/{id}":    {{path: "/api/challenges/{chB}"}, {path: "/api/challenges/{chC}", want: 403}},
	"PUT /api/challenges/{id}/me":    {{path: "/api/challenges/{chB}/me", body: `{"workspaceId":{wsA},"kind":"reviews","amount":1}`}, {path: "/api/challenges/{chC}/me", body: `{"workspaceId":{wsB},"kind":"reviews","amount":1}`}},
	"DELETE /api/challenges/{id}/me": {{path: "/api/challenges/{chB}/me"}},
	"POST /api/challenges/{id}/seen": {{path: "/api/challenges/{chB}/seen", body: `{"notice":"met"}`}},
	"POST /api/groups/{id}/challenges": {{path: "/api/groups/{grpB}/challenges", body: `{"name":"x","start":"2026-01-01","end":"2099-01-01"}`},
		{path: "/api/groups/{grpC}/challenges", body: `{"name":"x","start":"2026-01-01","end":"2099-01-01"}`, want: 403}},
	"PUT /api/groups/{id}/challenge-settings": {{path: "/api/groups/{grpB}/challenge-settings", body: `{"membersCreate":true}`},
		{path: "/api/groups/{grpC}/challenge-settings", body: `{"membersCreate":true}`, want: 403}},
	// Friends (#236): bob's request and nudge are none of alice's.
	"POST /api/friend-requests/{id}/accept": {{path: "/api/friend-requests/{frqB}/accept"}},
	"DELETE /api/friend-requests/{id}":      {{path: "/api/friend-requests/{frqB}"}},
	"POST /api/friends/nudges/{id}/seen":    {{path: "/api/friends/nudges/{nudgeB}/seen"}},
	"GET /api/groups/{id}/reports":          {{path: "/api/groups/{grpB}/reports"}, {path: "/api/groups/{grpC}/reports", want: 403}},
	"POST /api/groups/{id}/reports/{reportId}/actions": {{path: "/api/groups/{grpB}/reports/{repB}/actions", body: `{"action":"dismiss"}`},
		{path: "/api/groups/{grpC}/reports/{repB}/actions", body: `{"action":"dismiss"}`, want: 403},
		{path: "/api/groups/{grpA}/reports/{repB}/actions", body: `{"action":"dismiss"}`}},
	// Permissions per group (#319): group admins only, like the members list.
	"GET /api/groups/{id}/permissions": {{path: "/api/groups/{grpB}/permissions"}, {path: "/api/groups/{grpC}/permissions", want: 403}},
	// #315: a group admin of A gets 404 for B's members, a plain member 403.
	"GET /api/groups/{id}/overview":  {{path: "/api/groups/{grpB}/overview"}, {path: "/api/groups/{grpC}/overview", want: 403}},
	"GET /api/groups/{id}/dashboard": {{path: "/api/groups/{grpB}/dashboard"}, {path: "/api/groups/{grpC}/dashboard", want: 403}},
	"PUT /api/groups/{id}/permissions": {{path: "/api/groups/{grpB}/permissions", body: `{"narrowed":{"aiOwnKey":true}}`},
		{path: "/api/groups/{grpC}/permissions", body: `{"narrowed":{"aiOwnKey":true}}`, want: 403}},
	// Defaults (#314): group admins only, like the permissions; a deck grant
	// of bob's workspace is no grant of alice's.
	"GET /api/groups/{id}/defaults": {{path: "/api/groups/{grpB}/defaults"}, {path: "/api/groups/{grpC}/defaults", want: 403}},
	"PUT /api/groups/{id}/defaults": {{path: "/api/groups/{grpB}/defaults", body: `{"profile":{"version":1,"interfaceLanguage":"de"}}`},
		{path: "/api/groups/{grpC}/defaults", body: `{"profile":{"version":1,"interfaceLanguage":"de"}}`, want: 403}},
	"POST /api/groups/{id}/defaults/apply": {{path: "/api/groups/{grpB}/defaults/apply", body: `{"fields":["interfaceLanguage"]}`},
		{path: "/api/groups/{grpC}/defaults/apply", body: `{"fields":["interfaceLanguage"]}`, want: 403}},
	"POST /api/account/default-decks/done": {{path: "/api/account/default-decks/done", body: `{"workspaceId":{wsB},"key":"starter"}`}},
	"PUT /api/rows/{key}":                  {{path: "/api/rows/known:1?workspace={wsB}", body: `{"id":"taken"}`}},
	// Dictionaries (#318): bob's personal dictionary is none of alice's; the
	// group routes like the members list.
	"DELETE /api/account/dictionaries/{id}": {{path: "/api/account/dictionaries/{dictB}"}, {path: "/api/account/dictionaries/{gdictB}"}},
	// #455: bob's personal dictionary and his group's are 404 to alice, like an unknown id.
	"GET /api/offline/dictionaries/{id}/{revision}/{chunk}": {{path: "/api/offline/dictionaries/{dictB}/1/0"}, {path: "/api/offline/dictionaries/{gdictB}/1/0"}},
	"GET /api/groups/{id}/dictionaries":                     {{path: "/api/groups/{grpB}/dictionaries"}, {path: "/api/groups/{grpC}/dictionaries", want: 403}},
	"POST /api/groups/{id}/dictionaries":                    {{path: "/api/groups/{grpB}/dictionaries", body: `{}`}, {path: "/api/groups/{grpC}/dictionaries", body: `{}`, want: 403}},
	"POST /api/groups/{id}/dictionaries/check":              {{path: "/api/groups/{grpB}/dictionaries/check", body: `{}`}, {path: "/api/groups/{grpC}/dictionaries/check", body: `{}`, want: 403}},
	"DELETE /api/groups/{id}/dictionaries/{dictId}": {{path: "/api/groups/{grpB}/dictionaries/{gdictB}"}, {path: "/api/groups/{grpC}/dictionaries/{gdictB}", want: 403},
		{path: "/api/groups/{grpA}/dictionaries/{gdictB}"}, {path: "/api/groups/{grpA}/dictionaries/{dictB}"}},
	"DELETE /api/rows/{key}": {{path: "/api/rows/known:1?workspace={wsB}"}},

	// The Anki import (#60): bob's workspace, or a deck id alice does not have, is 404.
	"POST /api/import/anki/preview": {{path: "/api/import/anki/preview", form: map[string]string{"workspace": "{wsB}"}},
		{path: "/api/import/anki/preview", form: map[string]string{"workspace": "{wsA}", "deck": "d-bob"}}},
	"POST /api/import/anki": {{path: "/api/import/anki", form: map[string]string{"workspace": "{wsB}"}},
		{path: "/api/import/anki", form: map[string]string{"workspace": "{wsA}", "deck": "d-bob"}}},
}

// authzLeakPaths are reads whose answer would show bob's data if a per-user
// layer were not kept apart: shared entries with bob's patch and sentences,
// the dictionary search, and alice's own lists.
var authzLeakPaths = []string{
	"/api/safety/blocks",
	"/api/safety/warnings",
	"/api/friends",
	"/api/friends/nudges",
	"/api/challenges",
	"/api/journal/shared",
	"/api/library/shared",
	"/api/journal/shared/notices",
	"/api/announcements",
	"/api/announcements/public",
	"/api/assignments",
	"/api/groups/{grpC}/assignments",
	"/api/groups/{grpC}/activity",
	"/api/entries/{entry}",
	"/api/entries/{entry}/examples",
	"/api/search?q=学习",
	"/api/lookup?q=学习",
	"/api/segment/at?text=学习&at=0&language=zh",
	"/api/rows/home-layout",
	"/api/rows",
	"/api/rows?workspace={wsA}",
	"/api/sync/pull",
	"/api/sync/pull?v=2&tombstones=1",
	"/api/workspaces",
	"/api/library/books",
	"/api/events",
	"/api/features",
	"/api/account/sessions",
	"/api/account/tokens",
	"/api/push/subscriptions",
	"/api/images/reports",
	"/api/reminders/plan",
	"/api/ai/speech",
	"/api/auth/me",
	"/api/account/deletion-preview",
	"/api/search/own?workspace={wsA}&q=你好", // bob's book has 你好 next to the marker
	"/api/journal/entries?workspace={wsA}",
	"/api/journal/conversations?workspace={wsA}",
	"/api/translation/exercises?workspace={wsA}",
	"/api/dictation/sentences?workspace={wsA}",
}

const (
	followAsk  = `{"annotationId":"a1","text":"?","turnId":"authz-f"}`
	followMark = `{"annotationId":"a1","notMistake":true}`
)

// send performs one probe as token and returns the status, error code and body.
func (w *authzWorld) send(t *testing.T, method string, p authzProbe, token string) (int, string, string) {
	t.Helper()
	path := w.replacer.Replace(p.path)
	var resp *http.Response
	if p.form != nil {
		fields := map[string]string{}
		for k, v := range p.form {
			fields[k] = w.replacer.Replace(v)
		}
		name, data := "x.txt", []byte("你好。")
		switch p.file {
		case "jpeg":
			name, data = "page.jpg", testJPEG(t, 40, 30)
		case "epub":
			name, data = "book.epub", tinyEpub(t, "zh")
		case "wav":
			name, data = "take.wav", testWAV(1000)
		}
		resp = w.multipart(t, path, token, fields, "file", name, data)
	} else {
		resp = doRaw(t, method, w.url, path, token, w.replacer.Replace(p.body))
	}
	b := readAll(t, resp)
	var e struct {
		Error string `json:"error"`
	}
	json.Unmarshal([]byte(b), &e)
	return resp.StatusCode, e.Error, b
}

func TestAuthorizationMatrix(t *testing.T) {
	doc := readPermissions(t)
	w := newAuthzWorld(t)

	// The table and the server agree on the routes.
	table := map[string]string{}
	for _, r := range doc.Routes {
		table[r.Pattern] = r.Owner
	}
	served := api.RoutePatterns(w.db)
	for _, p := range served {
		if _, ok := table[p]; !ok {
			t.Errorf("%s is served but missing from %s (UPDATE_PERMISSIONS_FIXTURE=1)", p, permissionsPath)
		}
	}
	for p := range table {
		if !slices.Contains(served, p) {
			t.Errorf("%s is in %s but not served", p, permissionsPath)
		}
	}
	for p := range authzProbes {
		if _, ok := table[p]; !ok {
			t.Errorf("a probe for %s, which is not a route", p)
		}
	}

	// Ownership: alice reaches none of bob's objects, by id or by workspace,
	// with her session or her tokens.
	for _, r := range doc.Routes {
		probes := authzProbes[r.Pattern]
		if (r.Owner == "object" || r.Owner == "workspace" || r.Owner == "group") && len(probes) == 0 {
			t.Errorf("%s is %s-scoped and has no probe in authzProbes: add a request that names another user's %s", r.Pattern, r.Owner, r.Owner)
			continue
		}
		if r.Owner == "group" {
			// A group route needs a probe at a group alice is not in (404);
			// a group-admin route also one at a group she is a plain member of (403).
			var foreign, member bool
			for _, p := range probes {
				foreign = foreign || (strings.Contains(p.path, "{grpB}") && p.want == 0)
				member = member || (strings.Contains(p.path, "{grpC}") && p.want == http.StatusForbidden)
			}
			if !foreign {
				t.Errorf("%s: no probe at a group alice is not in ({grpB}, 404)", r.Pattern)
			}
			if r.Access == "group-admin" && !member {
				t.Errorf("%s: no probe as a plain member ({grpC}, 403)", r.Pattern)
			}
		}
		method, _, _ := strings.Cut(r.Pattern, " ")
		for _, p := range probes {
			want := p.want
			if want == 0 {
				want = http.StatusNotFound
			}
			if !patternRegexp(r.Pattern).MatchString(strings.SplitN(w.replacer.Replace(p.path), "?", 2)[0]) {
				t.Errorf("the probe %s does not match its route %s", p.path, r.Pattern)
			}
			status, code, body := w.send(t, method, p, w.alice)
			if os.Getenv("AUTHZ_TRACE") != "" {
				t.Logf("TRACE %s %s = %d %s", method, w.replacer.Replace(p.path), status, abbreviate(body))
			}
			if status != want {
				t.Errorf("%s %s as alice = %d %s, want %d", method, w.replacer.Replace(p.path), status, abbreviate(body), want)
			}
			if strings.Contains(body, authzMarker) {
				t.Errorf("%s %s as alice leaks bob's data: %s", method, w.replacer.Replace(p.path), abbreviate(body))
			}
			_ = code
			// An administrator is no owner of anybody's data on these routes.
			if status, _, body := w.send(t, method, p, w.admin); status < 400 || strings.Contains(body, authzMarker) {
				t.Errorf("%s %s as the admin = %d %s, want a refusal", method, w.replacer.Replace(p.path), status, abbreviate(body))
			}
			for who, tok := range map[string]string{"alice's read token": w.aliceR, "alice's write token": w.aliceW} {
				status, code, body := w.send(t, method, p, tok)
				refused := code == "token_not_allowed" || code == "token_read_only"
				if status != want && !refused {
					t.Errorf("%s %s with %s = %d %s, want %d or a token refusal", method, w.replacer.Replace(p.path), who, status, abbreviate(body), want)
				}
				if strings.Contains(body, authzMarker) {
					t.Errorf("%s %s with %s leaks bob's data: %s", method, w.replacer.Replace(p.path), who, abbreviate(body))
				}
			}
		}
	}

	// Shared objects that carry a per-user layer, and alice's own views,
	// read by alice, her tokens and an anonymous caller.
	for _, path := range authzLeakPaths {
		for who, tok := range map[string]string{"alice": w.alice, "alice's read token": w.aliceR, "anonymous": ""} {
			status, _, got := w.send(t, http.MethodGet, authzProbe{path: path}, tok)
			if tok != "" && status == http.StatusUnauthorized {
				t.Errorf("GET %s as %s = 401: the check is empty", w.replacer.Replace(path), who)
			}
			if strings.Contains(got, authzMarker) {
				t.Errorf("GET %s as %s leaks bob's data: %s", w.replacer.Replace(path), who, abbreviate(got))
			}
		}
	}

	// No answer to alice carries bob's data: every non-admin route, its
	// wildcards "1" (bob's first objects have id 1), once plain and once with
	// bob's workspace. Each route gets a fresh session of alice (a route may
	// end the session or delete her data); deletes go last.
	routes := slices.Clone(doc.Routes)
	slices.SortStableFunc(routes, func(a, b permissionRow) int {
		return boolInt(strings.HasPrefix(a.Pattern, "DELETE ")) - boolInt(strings.HasPrefix(b.Pattern, "DELETE "))
	})
	for _, r := range routes {
		if r.Owner == "admin" {
			continue
		}
		method, path, _ := strings.Cut(r.Pattern, " ")
		path = pathWildcard.ReplaceAllString(path, "1")
		for _, q := range []string{"", "?workspace={wsB}"} {
			body := "{}"
			if method == http.MethodGet {
				body = ""
			}
			session := w.session(t, w.aliceID)
			status, _, got := w.send(t, method, authzProbe{path: path + q, body: body}, session)
			if r.Access != "public" && status == http.StatusUnauthorized {
				t.Errorf("%s%s as alice = 401: the check is empty", r.Pattern, q)
			}
			if strings.Contains(got, authzMarker) {
				t.Errorf("%s%s as alice leaks bob's data: %s", r.Pattern, q, abbreviate(got))
			}
		}
	}

	// alice's personal backup holds none of bob's data; bob's holds it.
	if strings.Contains(w.exportText(t, w.session(t, w.aliceID)), authzMarker) {
		t.Error("alice's personal backup carries bob's data")
	}
	if !strings.Contains(w.bobExport, authzMarker) {
		t.Error("bob's personal backup lacks his own data: the check above is empty")
	}

	// Bob's objects are all still there and unchanged, and every probe that
	// only reads succeeds for bob: the seed is real, so the 404s above are
	// about ownership.
	for _, r := range doc.Routes {
		method, _, _ := strings.Cut(r.Pattern, " ")
		if method != http.MethodGet {
			continue
		}
		for _, p := range authzProbes[r.Pattern] {
			if p.want != 0 || strings.Contains(p.path, "{wsA}") {
				continue
			}
			if status, _, body := w.send(t, method, p, w.bob); status != 200 {
				t.Errorf("%s %s as bob = %d %s, want 200 (the seed is not real)", method, w.replacer.Replace(p.path), status, abbreviate(body))
			}
		}
	}
	for _, c := range []struct{ path, has string }{
		{"/api/library/books/{book}", authzMarker},
		{"/api/library/books/{book}/bookmarks", authzMarker},
		{"/api/library/books/{book}/highlights", authzMarker},
		{"/api/rows/known:1?workspace={wsB}", authzMarker},
		{"/api/journal/entries/{jentry}?workspace={wsB}", authzMarker},
		{"/api/journal/conversations/{conv}?workspace={wsB}", authzMarker},
		{"/api/journal/watch-out/zh-authz/point?workspace={wsB}", authzMarker},
		{"/api/translation/exercises/{ex}?workspace={wsB}", "{ex}"},
		{"/api/themes/own/{theme}/export?as=file", authzMarker},
		{"/api/workspaces", authzMarker},
		{"/api/account/sessions", `"id":{sess}`},
		{"/api/account/tokens", authzMarker},
		{"/api/account/passkeys", authzMarker},
		{"/api/push/subscriptions", authzMarker},
		{"/api/account/restore/{restore}", `"status"`},
		{"/api/entries/{entry}", authzMarker},
		{"/api/entries/{entry}/examples", `"id":{draft}`},
		{"/api/journal/photos/{photo}", ""},
		{"/api/groups/{grpB}", authzMarker},
		{"/api/groups/{grpB}/members", `"id":{bobID}`},
		{"/api/groups/{grpB}/invites", `"id":{invB},`},
		{"/api/groups/{grpB}/announcements", authzMarker},
		{"/api/groups/{grpB}/assignments", authzMarker},
		{"/api/groups/{grpB}/reports?status=open", authzMarker},
		{"/api/safety/warnings", authzMarker},
	} {
		status, _, body := w.send(t, http.MethodGet, authzProbe{path: c.path}, w.bob)
		if status != 200 || !strings.Contains(body, w.replacer.Replace(c.has)) {
			t.Errorf("bob's %s after the walk = %d %s, want 200 with %s", w.replacer.Replace(c.path), status, abbreviate(body), w.replacer.Replace(c.has))
		}
	}
}

// TestAuthorizationMatrixGroupsPositive: the refusals of the group probes
// are about standing: alice manages her own group, reads the group she is a
// plain member of, and her group admin role there reaches nothing else.
func TestAuthorizationMatrixGroupsPositive(t *testing.T) {
	w := newAuthzWorld(t)
	for _, c := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/groups/{grpA}/members", "", 200},
		{http.MethodPatch, "/api/groups/{grpA}", `{"description":"mine"}`, 200},
		{http.MethodGet, "/api/groups/{grpA}/invites", "", 200},
		{http.MethodGet, "/api/groups/{grpC}", "", 200},
		{http.MethodGet, "/api/groups/{grpC}/members", "", 403},
		{http.MethodGet, "/api/groups/{grpB}", "", 404},
		// A group admin is no server admin.
		{http.MethodGet, "/api/admin/groups", "", 403},
		{http.MethodGet, "/api/admin/groups/{grpA}", "", 403},
		{http.MethodPut, "/api/admin/groups/{grpA}/members/{bobID}", `{"role":"member"}`, 403},
		{http.MethodGet, "/api/admin/users", "", 403},
	} {
		status, _, body := w.send(t, c.method, authzProbe{path: c.path, body: c.body}, w.alice)
		if status != c.want {
			t.Errorf("%s %s as alice = %d %s, want %d", c.method, w.replacer.Replace(c.path), status, abbreviate(body), c.want)
		}
		if strings.Contains(body, authzMarker) {
			t.Errorf("%s %s as alice leaks bob's group: %s", c.method, w.replacer.Replace(c.path), abbreviate(body))
		}
	}
	// alice's list of her groups holds hers, never bob's.
	_, _, mine := w.send(t, http.MethodGet, authzProbe{path: "/api/groups"}, w.alice)
	if !strings.Contains(mine, `"id":`+w.ids["grpA"]+`,`) || !strings.Contains(mine, `"id":`+w.ids["grpC"]+`,`) || strings.Contains(mine, authzMarker) {
		t.Errorf("alice's groups: %s", abbreviate(mine))
	}
}

// exportText downloads a user's personal backup and returns all its files'
// contents (the archive is a zip, so the marker is only visible unpacked).
func (w *authzWorld) exportText(t *testing.T, token string) string {
	t.Helper()
	var tk ticketReply
	decodeJSON(t, doJSON(t, http.MethodPost, w.url, "/api/account/export", token, nil), &tk)
	status, _, archive := getRaw(t, w.url, tk.URL, "")
	if status != 200 {
		t.Fatalf("export download: %d", status)
	}
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		all.WriteString(f.Name + "\n")
		all.Write(b)
	}
	return all.String()
}

var pathWildcard = regexp.MustCompile(`\{[^}]+\}`)

// patternRegexp matches the paths a route pattern serves.
func patternRegexp(pattern string) *regexp.Regexp {
	_, path, _ := strings.Cut(pattern, " ")
	parts := pathWildcard.Split(path, -1)
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("^" + strings.Join(parts, "[^/]+") + "$")
}

// abbreviate (errors_walk_test.go) is internal; this is the external copy.
func abbreviate(s string) string {
	if len(s) > 200 {
		return s[:200] + "…"
	}
	return s
}
