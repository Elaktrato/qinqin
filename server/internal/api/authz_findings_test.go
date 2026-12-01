package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// Regression tests of the findings of the authorization matrix (#323,
// docs/superpowers/plans/2026-12-01-323-authz-matrix.md, "Findings").

// Finding 1: event ids are one key space for the whole server. Posting
// another user's event id answered {"duplicates":1}, which confirmed that the
// id exists. A collision with another user's event now answers like a fresh
// id, and the other user's event stays as it was.
func TestEventBatchDoesNotConfirmAnotherUsersEventID(t *testing.T) {
	w := newAuthzWorld(t)
	batch := func(id, ws string) string {
		return `{"events":[{"id":"` + id + `","workspaceId":` + ws + `,"device":"web","ts":"2026-11-14T10:00:00Z","type":"review","payload":{"cardId":"alice"}}]}`
	}
	fresh := readAll(t, doRaw(t, http.MethodPost, w.url, "/api/events/batch", w.alice, batch(eventID(78), w.ids["wsA"])))
	foreign := readAll(t, doRaw(t, http.MethodPost, w.url, "/api/events/batch", w.alice, batch(eventID(77), w.ids["wsA"])))
	if foreign != fresh {
		t.Errorf("bob's event id as alice = %s, a fresh id = %s: the answers must not differ", foreign, fresh)
	}
	// Her own retry is still a duplicate.
	if again := readAll(t, doRaw(t, http.MethodPost, w.url, "/api/events/batch", w.alice, batch(eventID(78), w.ids["wsA"]))); !strings.Contains(again, `"duplicates":1`) {
		t.Errorf("alice's own retry = %s, want a duplicate", again)
	}
	// bob's event is untouched.
	var owner int64
	var payload string
	if err := w.db.QueryRow(`SELECT user_id, payload FROM study_events WHERE id = ?`, eventID(77)).Scan(&owner, &payload); err != nil {
		t.Fatal(err)
	}
	if owner != w.bobID || !strings.Contains(payload, authzMarker) {
		t.Errorf("bob's event after alice's post: user %d, payload %s", owner, payload)
	}
}
