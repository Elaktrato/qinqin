package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The profile's Shared part (#364 part 2, docs/contracts/profiles/): the decks
// and named mnemonics a person shared, behind its own audience (only me by
// default), and only what the viewer already sees elsewhere.

type sharedItemsDTO struct {
	Decks []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"decks"`
	Notes []struct {
		ID       int64  `json:"id"`
		Headword string `json:"headword"`
	} `json:"notes"`
	NoteCount int `json:"noteCount"`
}

func (e *groupEnv) sharedItems(token, path string) *sharedItemsDTO {
	e.t.Helper()
	var out struct {
		Profile struct {
			SharedItems *sharedItemsDTO `json:"sharedItems"`
		} `json:"profile"`
	}
	if err := json.Unmarshal([]byte(e.want("GET", path, token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out.Profile.SharedItems
}

func (e *groupEnv) benDeck(name string, group string) {
	e.t.Helper()
	ws := e.libraryWorkspace(e.ben)
	var g any
	if group != "" {
		g = group
	}
	if _, err := e.db.Exec(`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, group_id, name, language, licence, author, words, word_count, created_at, updated_at)
		VALUES ('src-'||?, ?, ?, ?, ?, ?, 'zh', 'CC0-1.0', 'ben', '[{"written":"你好"}]', 1, 't', 't')`, name, e.benID, ws, name, g, name); err != nil {
		e.t.Fatal(err)
	}
}

func privacyWithShared(shared string) map[string]any {
	b := privacyBody("me", "me", "me", "me", "me", true)
	b["shared"] = shared
	return b
}

func TestProfileSharedPartFollowsItsAudience(t *testing.T) {
	e := newGroupEnv(t)
	e.benDeck("Server deck", "")
	e.benDeck("Class deck", e.group)
	e.publishNote(e.ben, map[string]any{"text": "server mnemonic", "language": "en", "anonymous": false}, 201)
	gid, _ := json.Number(e.group).Int64()
	e.publishNote(e.ben, map[string]any{"text": "class mnemonic", "language": "en", "anonymous": false, "groupId": gid}, 201)
	e.publishNote(e.ben, map[string]any{"text": "anonymous mnemonic", "language": "en", "anonymous": true}, 201)

	// Only me by default: ann, who leads ben's group, sees no Shared part.
	if got := e.sharedItems(e.ann, "/api/people/"+itoa(e.benID)); got != nil {
		t.Fatalf("ann sees ben's shared items by default: %+v", got)
	}
	if p := e.profile(e.ben, "/api/profile", 200).Privacy; p["shared"] != "me" {
		t.Errorf("default shared audience %v", p["shared"])
	}
	// Ben sees his own: both decks, the two named mnemonics (never the anonymous one).
	own := e.sharedItems(e.ben, "/api/profile")
	if own == nil || len(own.Decks) != 2 || own.NoteCount != 2 || len(own.Notes) != 2 || own.Notes[0].Headword == "" {
		t.Fatalf("ben's own shared items %+v", own)
	}

	// Friends and groups: ann sees both decks and both named mnemonics (she is in the class).
	e.want("PUT", "/api/profile/privacy", e.ben, privacyWithShared("groups"), 200)
	got := e.sharedItems(e.ann, "/api/people/"+itoa(e.benID))
	if got == nil || len(got.Decks) != 2 || got.NoteCount != 2 {
		t.Fatalf("ann with shared groups %+v", got)
	}
	// A privacy table without shared (an older client) keeps it.
	e.want("PUT", "/api/profile/privacy", e.ben, privacyBody("me", "me", "me", "me", "me", true), 200)
	if p := e.profile(e.ben, "/api/profile", 200).Privacy; p["shared"] != "groups" {
		t.Errorf("shared after a PUT without it: %v", p["shared"])
	}
	e.want("PUT", "/api/profile/privacy", e.ben, privacyWithShared("all"), 422)

	// cat, a friend outside the class, sees only what she sees elsewhere: the server deck and the server mnemonic.
	e.befriend(e.cat, e.ben, "ben")
	got = e.sharedItems(e.cat, "/api/people/"+itoa(e.benID))
	if got == nil || len(got.Decks) != 1 || got.Decks[0].Name != "Server deck" || got.NoteCount != 1 {
		t.Fatalf("cat as a friend %+v", got)
	}
	// The preview shows only what everyone who can open the page sees: the server-wide items.
	pv := e.sharedItems(e.ben, "/api/profile/preview?as=friend")
	if pv == nil || len(pv.Decks) != 1 || pv.NoteCount != 1 {
		t.Errorf("preview as a friend %+v", pv)
	}
	if pv := e.sharedItems(e.ben, "/api/profile/preview?as=requester"); pv != nil {
		t.Errorf("preview as a requester shows the groups-only part: %+v", pv)
	}
	// A hidden deck leaves the profile.
	if _, err := e.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) SELECT 'deck', id, 't' FROM shared_decks WHERE name = 'Server deck'`); err != nil {
		t.Fatal(err)
	}
	if got := e.sharedItems(e.cat, "/api/people/"+itoa(e.benID)); got == nil || len(got.Decks) != 0 {
		t.Errorf("a hidden deck still on the profile: %+v", got)
	}
}

func TestNotesForYourWords(t *testing.T) {
	e := newGroupEnv(t)
	entry := e.noteEntry()
	ws := e.libraryWorkspace(e.ann)
	if _, err := e.db.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, created_at, version, updated_at, modified_at)
		VALUES (?, ?, 'c1', 'vocab', ?, '好', 't', 1, 't', 't')`, e.annID, ws, entry); err != nil {
		t.Fatal(err)
	}
	e.publishNote(e.ben, map[string]any{"text": "ben's mnemonic", "language": "en", "anonymous": false}, 201)
	e.publishNote(e.ann, map[string]any{"text": "ann's own", "language": "en", "anonymous": false}, 201)
	got := e.want("GET", "/api/shared-notes?workspace="+itoa(ws), e.ann, nil, 200)
	if !strings.Contains(got, "ben's mnemonic") || strings.Contains(got, "ann's own") || !strings.Contains(got, `"headword":"好"`) {
		t.Errorf("notes for ann's words: %s", got)
	}
	// Another person's workspace, a missing or bad one: refused.
	e.want("GET", "/api/shared-notes?workspace="+itoa(e.libraryWorkspace(e.ben)), e.ann, nil, 404)
	e.want("GET", "/api/shared-notes", e.ann, nil, 400)
	e.want("GET", "/api/shared-notes?workspace=x", e.ann, nil, 400)
	e.want("GET", "/api/shared-notes?workspace="+itoa(ws), "", nil, 401)
}

func init() {
	// ann has blocked ben: his mnemonic on ann's word is not listed for her.
	blockProbes["GET /api/shared-notes"] = func(t *testing.T, e *groupEnv) {
		entry := e.noteEntry()
		ws := e.libraryWorkspace(e.ann)
		_, _ = e.db.Exec(`INSERT OR IGNORE INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, created_at, version, updated_at, modified_at)
			VALUES (?, ?, 'probe', 'vocab', ?, '好', 't', 1, 't', 't')`, e.annID, ws, entry)
		e.db.Exec(`INSERT INTO shared_notes (user_id, entry_id, language, text, created_at, updated_at) VALUES (?, ?, 'en', 'ben across the block', 't', 't')`, e.benID, entry)
		if got := e.want("GET", "/api/shared-notes?workspace="+itoa(ws), e.ann, nil, 200); strings.Contains(got, "ben across the block") {
			t.Errorf("ben's mnemonic listed for ann across the block: %s", got)
		}
	}
}
