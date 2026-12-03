package api_test

import (
	"strings"
	"testing"
)

// #330 review authz-2: the shared-deck comments leave out people the
// contact rule (directContact, safety.CanInteract) keeps apart, not only
// people across a block. ben and cat are plain members of a class whose
// directContact is denied: cat does not read ben's comment on the server
// admin's deck.
func TestSharedDeckCommentsFollowTheContactRule(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/permissions", e.root, map[string]any{"values": map[string]string{"directContact": "deny"}}, 200)
	rootID := userID(t, e.db, "root")
	ws := e.libraryWorkspace(e.root)
	res, err := e.db.Exec(`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, words, word_count, created_at, updated_at)
		VALUES ('src-sec', ?, ?, 'd1', 'Teacher deck', 'zh', 'CC0-1.0', 'root', '[{"written":"你好"}]', 1, 't', 't')`, rootID, ws)
	if err != nil {
		t.Fatal(err)
	}
	deck, _ := res.LastInsertId()
	if _, err := e.db.Exec(`INSERT INTO shared_deck_comments (deck_id, user_id, text, created_at, updated_at) VALUES (?, ?, 'ben was here', 't', 't')`, deck, e.benID); err != nil {
		t.Fatal(err)
	}
	if got := e.want("GET", "/api/shared-decks/"+itoa(deck)+"/comments", e.cat, nil, 200); strings.Contains(got, "ben was here") {
		t.Errorf("cat reads ben's comment across the contact rule: %s", got)
	}
	// The group admin reaches the member and reads it.
	if got := e.want("GET", "/api/shared-decks/"+itoa(deck)+"/comments", e.ann, nil, 200); !strings.Contains(got, "ben was here") {
		t.Errorf("the group admin does not read the member's comment: %s", got)
	}
}

// #330 review authz-2: GET /api/shared-decks leaves out a deck whose author
// the caller cannot reach (the contact rule), as GET /api/shared-decks/{id}
// answers 404 for it.
func TestSharedDeckListFollowsTheContactRule(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.group+"/permissions", e.root, map[string]any{"values": map[string]string{"directContact": "deny"}}, 200)
	ws := e.libraryWorkspace(e.ben)
	res, err := e.db.Exec(`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, words, word_count, created_at, updated_at)
		VALUES ('src-ben', ?, ?, 'd1', 'Ben deck', 'zh', 'CC0-1.0', 'ben', '[{"written":"你好"}]', 1, 't', 't')`, e.benID, ws)
	if err != nil {
		t.Fatal(err)
	}
	deck, _ := res.LastInsertId()
	e.want("GET", "/api/shared-decks/"+itoa(deck), e.cat, nil, 404) // cat is outside the class: the contact rule refuses
	if got := e.want("GET", "/api/shared-decks", e.cat, nil, 200); strings.Contains(got, "Ben deck") {
		t.Errorf("cat's list shows the restricted member's deck: %s", got)
	}
	if got := e.want("GET", "/api/shared-decks", e.ben, nil, 200); !strings.Contains(got, "Ben deck") {
		t.Errorf("ben's own deck is missing from his list: %s", got)
	}
	if got := e.want("GET", "/api/shared-decks", e.ann, nil, 200); !strings.Contains(got, "Ben deck") {
		t.Errorf("the group admin does not see the member's deck: %s", got)
	}
}
