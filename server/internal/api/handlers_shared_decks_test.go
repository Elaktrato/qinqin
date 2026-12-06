package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/lexicon"
	"qinqin/internal/shareddecks"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// Shared decks (#142) end to end: publish, browse, preview, import, the
// deck file, unpublish and takedown, groups, approval, blocks and the
// permission.

func init() {
	// #329's guard: each declared social route refuses across a block (ann
	// blocked ben; ben calls toward ann's deck).
	probe := func(method, suffix string, list bool) func(t *testing.T, e *groupEnv) {
		return func(t *testing.T, e *groupEnv) {
			id := seedSharedDeck(t, e.db, e.annID, nil, "ann's deck")
			if list {
				body := e.want("GET", "/api/shared-decks", e.ben, nil, 200)
				if strings.Contains(body, "ann's deck") {
					t.Errorf("ben lists the deck of ann, who blocked him: %s", body)
				}
				return
			}
			e.want(method, "/api/shared-decks/"+itoa(id)+suffix, e.ben, nil, 404)
		}
	}
	blockProbes["GET /api/shared-decks"] = probe("GET", "", true)
	blockProbes["GET /api/shared-decks/{id}"] = probe("GET", "", false)
	blockProbes["POST /api/shared-decks/{id}/import"] = probe("POST", "/import", false)
	blockProbes["GET /api/shared-decks/{id}/file"] = probe("GET", "/file", false)
	// The authorization matrix: alice publishes from no workspace of bob's
	// and unpublishes no deck of his.
	authzProbes["POST /api/shared-decks"] = []authzProbe{{path: "/api/shared-decks",
		body: `{"workspaceId":{wsB},"deckId":"general","name":"taken","licence":"CC0-1.0","author":"alice"}`}}
	authzProbes["DELETE /api/shared-decks/{id}"] = []authzProbe{{path: "/api/shared-decks/{shdB}"}}
}

// seedSharedDeck stores a published deck of user (in their first
// workspace, or 0) straight into the table.
func seedSharedDeck(t *testing.T, db *sql.DB, user int64, group *int64, name string) int64 {
	t.Helper()
	var id int64
	err := db.QueryRow(`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, group_id, name, language, licence, author,
		words, word_count, created_at, updated_at)
		VALUES (lower(hex(randomblob(16))), ?, COALESCE((SELECT MIN(id) FROM workspaces WHERE user_id = ?), 0), 'd-' || hex(randomblob(4)), ?, ?, 'zh', 'CC0-1.0', ?,
		'[{"written":"学习","reading":""}]', 1, 't', 't') RETURNING id`, user, user, group, name, name).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// seedSharedDecks (#142): shdB is bob's deck limited to his group, which
// alice is not in.
func (w *authzWorld) seedSharedDecks(t *testing.T) {
	t.Helper()
	var grp int64
	if err := w.db.QueryRow(`SELECT id FROM user_groups WHERE id = ?`, w.ids["grpB"]).Scan(&grp); err != nil {
		t.Fatal(err)
	}
	w.set("shdB", seedSharedDeck(t, w.db, w.bobID, &grp, authzMarker))
}

type deckEnv struct {
	*testing.T
	url, root, ann, ben, cat string
	annID, benID, catID      int64
	annWS                    int64
	db                       *sql.DB
}

// newDeckEnv: ann has a Japanese workspace with the deck d-1 (猫, 犬, 魚;
// the dictionary has 猫 and 犬) and the empty deck d-empty; ben is ann's
// classmate in group 3B; cat is in no group.
func newDeckEnv(t *testing.T) *deckEnv {
	ts, sqlDB := newLooseServer(t)
	e := &deckEnv{T: t, url: ts.URL, db: sqlDB}
	e.root = registerUser(t, ts.URL, "root", "")
	e.ann, e.ben, e.cat = registerUser(t, ts.URL, "ann", e.root), registerUser(t, ts.URL, "ben", e.root), registerUser(t, ts.URL, "cat", e.root)
	e.annID, e.benID, e.catID = userID(t, sqlDB, "ann"), userID(t, sqlDB, "ben"), userID(t, sqlDB, "cat")
	e.annWS = dbtest.Workspace(t, sqlDB, e.annID, "ja")
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	st := lexicon.Store{DB: sqlDB}
	ids := map[string]int64{}
	for _, w := range [][2]string{{"猫", "ねこ"}, {"犬", "いぬ"}} {
		id, err := st.Put(context.Background(), &lexicon.Entry{Language: "ja", Kind: "word", Key: "j:" + w[0], Forms: []lexicon.Form{{Text: w[0]}},
			Readings: []lexicon.Reading{{Type: "kana", Value: w[1], Plain: w[1]}}, Senses: []lexicon.Sense{{Glosses: []string{"g"}}}}, dict)
		if err != nil {
			t.Fatal(err)
		}
		ids[w[0]] = id
	}
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	put := func(r rows.Row) {
		r.M().WorkspaceID, r.M().UpdatedAt = e.annWS, now
		if err := study.Insert(context.Background(), sqlDB, e.annID, r); err != nil {
			t.Fatal(err)
		}
	}
	put(&rows.Deck{ID: "d-1", Name: "Animals", CreatedAt: "2026-12-01T00:00:00Z"})
	put(&rows.Deck{ID: "d-empty", Name: "Empty", CreatedAt: "2026-12-01T00:00:00Z"})
	for i, w := range []string{"猫", "犬", "魚"} {
		written := w
		entry := ids[w]
		if entry == 0 {
			entry = 999999
		}
		put(&rows.Card{ID: "c-vocab-" + itoa(entry), Kind: "vocab", EntryID: entry, Written: &written, DeckIDs: []string{"d-1"},
			CreatedAt: "2026-12-01T00:00:0" + itoa(int64(i)) + "Z"})
	}
	return e
}

func (e *deckEnv) call(method, path, token string, body any, status int) string {
	e.Helper()
	r := doJSON(e.T, method, e.url, path, token, body)
	b := readAll(e.T, r)
	if r.StatusCode != status {
		e.Errorf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

type deckAnswer struct {
	Deck struct {
		ID        int64    `json:"id"`
		SourceID  string   `json:"sourceId"`
		Version   int      `json:"version"`
		Status    string   `json:"status"`
		Mine      bool     `json:"mine"`
		Downloads *int     `json:"downloads"`
		WordCount int      `json:"wordCount"`
		CardTypes []string `json:"cardTypes"`
	} `json:"deck"`
	Words []struct {
		Written string `json:"written"`
		EntryID *int64 `json:"entryId"`
	} `json:"words"`
	Matched   int `json:"matched"`
	Unmatched int `json:"unmatched"`
}

func decodeDeck(t *testing.T, raw string) deckAnswer {
	t.Helper()
	var a deckAnswer
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	return a
}

func (e *deckEnv) publishBody(deck string) map[string]any {
	return map[string]any{"workspaceId": e.annWS, "deckId": deck, "name": "Animals", "description": "Week 1\nand 2", "level": "N5",
		"licence": "CC-BY-4.0", "author": "Ms Ann"}
}

func TestSharedDeckRoutesNeedASession(t *testing.T) {
	e := newDeckEnv(t)
	for _, c := range [][2]string{{"GET", "/api/shared-decks"}, {"POST", "/api/shared-decks"}, {"POST", "/api/shared-decks/file"},
		{"GET", "/api/shared-decks/1"}, {"POST", "/api/shared-decks/1/import"}, {"GET", "/api/shared-decks/1/file"},
		{"DELETE", "/api/shared-decks/1"}} {
		e.call(c[0], c[1], "", nil, 401)
	}
	// The admin routes answer 403 to anyone but a server admin (requireAdmin).
	for _, c := range [][2]string{{"GET", "/api/admin/shared-decks"}, {"PUT", "/api/admin/shared-decks/settings"},
		{"POST", "/api/admin/shared-decks/1/approve"}, {"DELETE", "/api/admin/shared-decks/1"}} {
		e.call(c[0], c[1], "", nil, 403)
	}
	// The admin routes refuse a learner.
	e.call("GET", "/api/admin/shared-decks", e.ann, nil, 403)
	e.call("DELETE", "/api/admin/shared-decks/1", e.ann, nil, 403)
}

func TestPublishBrowseImportAndTheDeckFile(t *testing.T) {
	e := newDeckEnv(t)
	first := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 201))
	if first.Deck.Version != 1 || first.Deck.WordCount != 3 || !first.Deck.Mine || first.Deck.Downloads == nil || first.Deck.Status != "published" {
		t.Fatalf("published %+v", first.Deck)
	}
	again := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 200))
	if again.Deck.ID != first.Deck.ID || again.Deck.SourceID != first.Deck.SourceID || again.Deck.Version != 2 {
		t.Errorf("update %+v", again.Deck)
	}
	e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-empty"), 422)
	e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-none"), 404)
	bad := e.publishBody("d-1")
	bad["licence"] = "all rights reserved"
	e.call("POST", "/api/shared-decks", e.ann, bad, 422)
	bad = e.publishBody("d-1")
	bad["extra"] = 1
	e.call("POST", "/api/shared-decks", e.ann, bad, 400)

	// cat browses (Japanese), previews, imports and downloads.
	list := e.call("GET", "/api/shared-decks?language=ja&q=anim", e.cat, nil, 200)
	if !strings.Contains(list, `"sourceId":"`+first.Deck.SourceID) || strings.Contains(list, `"downloads"`) {
		t.Errorf("cat's list %s", list)
	}
	if l := e.call("GET", "/api/shared-decks?language=zh", e.cat, nil, 200); strings.Contains(l, first.Deck.SourceID) {
		t.Errorf("a Chinese listing holds the Japanese deck: %s", l)
	}
	id := itoa(first.Deck.ID)
	pre := decodeDeck(t, e.call("GET", "/api/shared-decks/"+id, e.cat, nil, 200))
	if pre.Matched != 2 || pre.Unmatched != 1 || len(pre.Words) != 3 || pre.Words[2].Written != "魚" || pre.Words[2].EntryID != nil || pre.Deck.Mine {
		t.Errorf("preview %+v", pre)
	}
	e.call("POST", "/api/shared-decks/"+id+"/import", e.cat, nil, 200)
	if mine := decodeDeck(t, e.call("GET", "/api/shared-decks/"+id, e.ann, nil, 200)); mine.Deck.Downloads == nil || *mine.Deck.Downloads != 1 {
		t.Errorf("ann's downloads %+v", mine.Deck.Downloads)
	}
	r := doJSON(t, "GET", e.url, "/api/shared-decks/"+id+"/file", e.cat, nil)
	raw := readAll(t, r)
	if r.StatusCode != 200 || !strings.Contains(r.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("file %d %s", r.StatusCode, raw)
	}
	f, err := shareddecks.ParseFile([]byte(raw))
	if err != nil || f.SourceID != first.Deck.SourceID || f.Version != 2 || len(f.Words) != 3 || f.Author != "Ms Ann" || f.Words[0].Reading != "ねこ" {
		t.Fatalf("the file reads back as %+v %v", f, err)
	}
	// The file on (another) server resolves the same way; nothing is stored.
	var asJSON any
	json.Unmarshal([]byte(raw), &asJSON)
	fromFile := decodeDeck(t, e.call("POST", "/api/shared-decks/file", e.cat, asJSON, 200))
	if fromFile.Matched != 2 || fromFile.Deck.ID != 0 || fromFile.Deck.SourceID != first.Deck.SourceID {
		t.Errorf("from the file %+v", fromFile)
	}
	e.call("POST", "/api/shared-decks/file", e.cat, map[string]any{"format": "anki"}, 422)

	// Unpublish: only the author; a server admin takes any deck down.
	e.call("DELETE", "/api/shared-decks/"+id, e.cat, nil, 404)
	e.call("DELETE", "/api/shared-decks/"+id, e.ann, nil, 204)
	e.call("GET", "/api/shared-decks/"+id, e.cat, nil, 404)
	other := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 201))
	e.call("DELETE", "/api/admin/shared-decks/"+itoa(other.Deck.ID), e.root, proofOf("root"), 204)
	var audited int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'shared_deck_removed'`).Scan(&audited)
	if audited != 1 {
		t.Errorf("%d takedown audit rows", audited)
	}
}

func TestSharedDeckIsolationGroupsAndApproval(t *testing.T) {
	e := newDeckEnv(t)
	// ben cannot publish from ann's workspace.
	body := e.publishBody("d-1")
	e.call("POST", "/api/shared-decks", e.ben, body, 404)
	// A deck for class 3B: ann and ben are in it, cat is not.
	var grp struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	json.Unmarshal([]byte(e.call("POST", "/api/admin/groups", e.root, map[string]any{"name": "Class 3B"}, 201)), &grp)
	g := itoa(grp.Group.ID)
	body["groupId"] = grp.Group.ID
	e.call("POST", "/api/shared-decks", e.ann, body, 404) // not her group yet
	for _, u := range []int64{e.annID, e.benID} {
		e.call("PUT", "/api/admin/groups/"+g+"/members/"+itoa(u), e.root, map[string]any{"role": "member"}, 201)
	}
	d := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, body, 201))
	id := itoa(d.Deck.ID)
	e.call("GET", "/api/shared-decks/"+id, e.ben, nil, 200)
	e.call("GET", "/api/shared-decks/"+id, e.cat, nil, 404)
	e.call("POST", "/api/shared-decks/"+id+"/import", e.cat, nil, 404)
	if l := e.call("GET", "/api/shared-decks", e.cat, nil, 200); strings.Contains(l, d.Deck.SourceID) {
		t.Errorf("cat lists the group's deck: %s", l)
	}
	// Approval: off by default; on, an update waits until a server admin approves it.
	if s := e.call("GET", "/api/admin/shared-decks", e.root, nil, 200); !strings.Contains(s, `"requireApproval":false`) {
		t.Errorf("settings %s", s)
	}
	e.call("PUT", "/api/admin/shared-decks/settings", e.root, map[string]any{"requireApproval": true}, 200)
	e.call("PUT", "/api/admin/shared-decks/settings", e.root, map[string]any{}, 400)
	waiting := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, body, 200))
	wid := itoa(waiting.Deck.ID)
	if waiting.Deck.Status != "pending" || waiting.Deck.Version != 2 {
		t.Fatalf("status %s", waiting.Deck.Status)
	}
	e.call("GET", "/api/shared-decks/"+wid, e.ben, nil, 404)
	e.call("POST", "/api/shared-decks/"+wid+"/import", e.ann, nil, 409)
	if s := e.call("GET", "/api/admin/shared-decks", e.root, nil, 200); !strings.Contains(s, waiting.Deck.SourceID) {
		t.Errorf("the queue %s", s)
	}
	e.call("POST", "/api/admin/shared-decks/"+wid+"/approve", e.root, nil, 200)
	e.call("POST", "/api/admin/shared-decks/"+wid+"/approve", e.root, nil, 404)
	e.call("GET", "/api/shared-decks/"+wid, e.ben, nil, 200)
}

func TestPublishDecksPermissionAndBudget(t *testing.T) {
	e := newDeckEnv(t)
	e.call("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"publishDecks": false}}, 200)
	if b := e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 403); !strings.Contains(b, `"permission":"publishDecks"`) {
		t.Errorf("denied %s", b)
	}
	e.call("PUT", "/api/admin/permissions", e.root, map[string]any{"defaults": map[string]bool{"publishDecks": true}}, 200)
	// The social-publish budget: 10 a day.
	for i := 0; i < 10; i++ {
		e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), map[bool]int{true: 201, false: 200}[i == 0])
	}
	e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 429)
}
