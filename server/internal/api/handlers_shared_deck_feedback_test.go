package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// Ratings and comments on shared decks (#336) end to end: only importers
// rate and comment, one rating each, the author's reply, sorting, groups,
// blocks, moderation and the authorization matrix.

func init() {
	// #329's guard (ann blocked ben): ben reaches nothing of ann's deck, and
	// ann's comment on cat's deck is left out of ben's list.
	towardAnn := func(method, suffix string, body any) func(t *testing.T, e *groupEnv) {
		return func(t *testing.T, e *groupEnv) {
			id := seedSharedDeck(t, e.db, e.annID, nil, "ann's rated deck")
			e.db.Exec(`INSERT INTO shared_deck_imports (deck_id, user_id, created_at) VALUES (?, ?, 't')`, id, e.benID)
			e.want(method, "/api/shared-decks/"+itoa(id)+suffix, e.ben, body, 404)
		}
	}
	blockProbes["PUT /api/shared-decks/{id}/rating"] = towardAnn("PUT", "/rating", map[string]any{"stars": 5})
	blockProbes["POST /api/shared-decks/{id}/comments"] = towardAnn("POST", "/comments", map[string]any{"text": "hi"})
	blockProbes["PUT /api/shared-decks/{id}/comments/{commentId}"] = towardAnn("PUT", "/comments/1", map[string]any{"text": "hi"})
	blockProbes["GET /api/shared-decks/{id}/comments"] = func(t *testing.T, e *groupEnv) {
		id := seedSharedDeck(t, e.db, e.catID, nil, "cat's commented deck")
		e.db.Exec(`INSERT INTO shared_deck_comments (deck_id, user_id, text, created_at, updated_at) VALUES (?, ?, 'ann was here', 't', 't')`, id, e.annID)
		if body := e.want("GET", "/api/shared-decks/"+itoa(id)+"/comments", e.ben, nil, 200); strings.Contains(body, "ann was here") {
			t.Errorf("ben lists the comment of ann, who blocked him: %s", body)
		}
	}
	// The authorization matrix: alice edits and removes no comment of bob's.
	authzProbes["PUT /api/shared-decks/{id}/comments/{commentId}"] = []authzProbe{{path: "/api/shared-decks/{shdB}/comments/{shcB}", body: `{"text":"taken"}`}}
	authzProbes["DELETE /api/shared-decks/{id}/comments/{commentId}"] = []authzProbe{{path: "/api/shared-decks/{shdB}/comments/{shcB}"}}
}

// seedSharedDeckComments (#336): shcB is bob's comment on his deck shdB.
func (w *authzWorld) seedSharedDeckComments(t *testing.T) {
	t.Helper()
	var id int64
	if err := w.db.QueryRow(`INSERT INTO shared_deck_comments (deck_id, user_id, text, created_at, updated_at) VALUES (?, ?, ?, 't', 't') RETURNING id`,
		w.ids["shdB"], w.bobID, authzMarker).Scan(&id); err != nil {
		t.Fatal(err)
	}
	w.set("shcB", id)
}

type feedbackAnswer struct {
	Deck struct {
		ID      int64 `json:"id"`
		Imports int   `json:"imports"`
		Rating  struct {
			Average float64 `json:"average"`
			Count   int     `json:"count"`
		} `json:"rating"`
	} `json:"deck"`
	MyRating *int `json:"myRating"`
	Imported bool `json:"imported"`
}

type deckCommentDTO struct {
	ID       int64            `json:"id"`
	Username string           `json:"username"`
	Text     string           `json:"text"`
	Hidden   bool             `json:"hidden"`
	Replies  []deckCommentDTO `json:"replies"`
}

func (e *deckEnv) comments(token, id string) []deckCommentDTO {
	e.Helper()
	var out struct {
		Comments []deckCommentDTO `json:"comments"`
	}
	json.Unmarshal([]byte(e.call("GET", "/api/shared-decks/"+id+"/comments", token, nil, 200)), &out)
	return out.Comments
}

func TestDeckFeedbackRoutesNeedASession(t *testing.T) {
	e := newDeckEnv(t)
	for _, c := range [][2]string{{"PUT", "/api/shared-decks/1/rating"}, {"DELETE", "/api/shared-decks/1/rating"},
		{"GET", "/api/shared-decks/1/comments"}, {"POST", "/api/shared-decks/1/comments"},
		{"PUT", "/api/shared-decks/1/comments/1"}, {"DELETE", "/api/shared-decks/1/comments/1"}} {
		e.call(c[0], c[1], "", nil, 401)
	}
}

func TestOnlyImportersRateAndComment(t *testing.T) {
	e := newDeckEnv(t)
	d := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, e.publishBody("d-1"), 201))
	id := itoa(d.Deck.ID)
	// Before an import: 403 for rating and commenting.
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ben, map[string]any{"stars": 4}, 403)
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": "nice"}, 403)
	var a feedbackAnswer
	json.Unmarshal([]byte(e.call("POST", "/api/shared-decks/"+id+"/import", e.ben, nil, 200)), &a)
	if !a.Imported || a.MyRating != nil || a.Deck.Imports != 1 {
		t.Fatalf("after the import %+v", a)
	}
	e.call("POST", "/api/shared-decks/"+id+"/import", e.ben, nil, 200) // once per person
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ben, map[string]any{"stars": 6}, 422)
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ben, map[string]any{}, 400)
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ben, map[string]any{"stars": 2}, 200)
	if got := e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ben, map[string]any{"stars": 4}, 200); !strings.Contains(got, `"count":1`) || !strings.Contains(got, `"myRating":4`) {
		t.Errorf("a second rating replaces the first: %s", got)
	}
	// The author imports but never rates their own deck.
	e.call("POST", "/api/shared-decks/"+id+"/import", e.ann, nil, 200)
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.ann, map[string]any{"stars": 5}, 422)
	json.Unmarshal([]byte(e.call("GET", "/api/shared-decks/"+id, e.cat, nil, 200)), &a)
	if a.Deck.Rating.Count != 1 || a.Deck.Rating.Average != 4 || a.Deck.Imports != 2 || a.Imported || a.MyRating != nil {
		t.Errorf("cat's view %+v", a)
	}
	if l := e.call("GET", "/api/shared-decks?sort=rating", e.cat, nil, 200); !strings.Contains(l, `"rating":{"average":4,"count":1}`) {
		t.Errorf("the listing %s", l)
	}
	e.call("GET", "/api/shared-decks?sort=stars", e.cat, nil, 400)
	if got := e.call("DELETE", "/api/shared-decks/"+id+"/rating", e.ben, nil, 200); !strings.Contains(got, `"count":0`) {
		t.Errorf("after removing %s", got)
	}

	// Comments: ben's comment, ann's reply, cat (no import) cannot.
	var c struct {
		Comment deckCommentDTO `json:"comment"`
	}
	json.Unmarshal([]byte(e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": "Great\ndeck"}, 201)), &c)
	cid := itoa(c.Comment.ID)
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.cat, map[string]any{"text": "me too"}, 403)
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": ""}, 422)
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": "x", "replyTo": c.Comment.ID}, 422)
	e.call("POST", "/api/shared-decks/"+id+"/comments", e.ann, map[string]any{"text": "Thanks", "replyTo": c.Comment.ID}, 201)
	list := e.comments(e.cat, id)
	if len(list) != 1 || list[0].Text != "Great\ndeck" || len(list[0].Replies) != 1 || list[0].Replies[0].Username != "ann" {
		t.Fatalf("comments %+v", list)
	}
	// Edited and removed by the writer only.
	e.call("PUT", "/api/shared-decks/"+id+"/comments/"+cid, e.ann, map[string]any{"text": "edited by ann"}, 404)
	e.call("PUT", "/api/shared-decks/"+id+"/comments/"+cid, e.ben, map[string]any{"text": "Very great"}, 200)
	e.call("DELETE", "/api/shared-decks/"+id+"/comments/"+cid, e.ann, nil, 404)
	e.call("DELETE", "/api/shared-decks/"+id+"/comments/"+cid, e.ben, nil, 204)
	if list := e.comments(e.cat, id); len(list) != 0 {
		t.Errorf("after removing %+v", list)
	}
}

func TestDeckCommentsInGroupsAndModeration(t *testing.T) {
	e := newDeckEnv(t)
	var grp struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	json.Unmarshal([]byte(e.call("POST", "/api/admin/groups", e.root, map[string]any{"name": "Class 3B"}, 201)), &grp)
	g := itoa(grp.Group.ID)
	for _, u := range []int64{e.annID, e.benID} {
		e.call("PUT", "/api/admin/groups/"+g+"/members/"+itoa(u), e.root, map[string]any{"role": "member"}, 201)
	}
	body := e.publishBody("d-1")
	body["groupId"] = grp.Group.ID
	d := decodeDeck(t, e.call("POST", "/api/shared-decks", e.ann, body, 201))
	id := itoa(d.Deck.ID)
	e.call("POST", "/api/shared-decks/"+id+"/import", e.ben, nil, 200)
	var c struct {
		Comment deckCommentDTO `json:"comment"`
	}
	json.Unmarshal([]byte(e.call("POST", "/api/shared-decks/"+id+"/comments", e.ben, map[string]any{"text": "spam spam"}, 201)), &c)
	// cat is not in the group: the deck and everything on it is 404.
	e.call("GET", "/api/shared-decks/"+id+"/comments", e.cat, nil, 404)
	e.call("PUT", "/api/shared-decks/"+id+"/rating", e.cat, map[string]any{"stars": 1}, 404)
	e.call("DELETE", "/api/shared-decks/"+id+"/rating", e.cat, nil, 404)
	// ann reports ben's comment; the server admin hides it: gone for ann, kept (marked) for ben.
	e.call("POST", "/api/safety/reports", e.ann, map[string]any{"target": map[string]any{"kind": "deckComment", "id": c.Comment.ID}, "reason": "spam"}, 202)
	var reports struct {
		Reports []struct {
			ID int64 `json:"id"`
		} `json:"reports"`
	}
	json.Unmarshal([]byte(e.call("GET", "/api/admin/reports?status=open", e.root, nil, 200)), &reports)
	if len(reports.Reports) != 1 {
		t.Fatalf("reports %+v", reports)
	}
	e.call("POST", "/api/admin/reports/"+itoa(reports.Reports[0].ID)+"/actions", e.root, map[string]any{"action": "hide"}, 200)
	if l := e.comments(e.ann, id); len(l) != 0 {
		t.Errorf("ann sees a hidden comment %+v", l)
	}
	if l := e.comments(e.ben, id); len(l) != 1 || !l[0].Hidden {
		t.Errorf("ben's own hidden comment %+v", l)
	}
}
