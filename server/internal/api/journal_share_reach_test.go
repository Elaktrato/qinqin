package api_test

import (
	"strings"
	"testing"
)

// A journal share ends with the author's group membership and with the
// friendship it was made under (#424 review): nobody reads what the author
// writes after leaving or unfriending.
func TestJournalShareEndsWhenTheAuthorLeavesTheGroup(t *testing.T) {
	e := newGroupEnv(t)
	ws := e.writeEntry(e.ben) // ben is a plain member of Class 3B
	id := e.shareEntry(e.ben, ws, nil, []string{e.group}, 200).Share.ID
	e.sharedEntry(e.ann, id) // ann (group admin) reads it: expected while ben is a member
	// ben leaves the class, then writes something new in the entry.
	e.want("POST", "/api/groups/"+e.group+"/leave", e.ben, map[string]any{}, 204)
	e.want("PUT", "/api/journal/entries/e1?workspace="+ws, e.ben, map[string]any{"date": "2026-12-01", "title": "Kino", "text": "written after leaving the class", "source": "typed"}, 200)
	// ann still reads ben's live entry.
	got := e.want("GET", "/api/journal/shared/"+itoa(id), e.ann, nil, 404)
	if strings.Contains(got, "written after leaving the class") {
		t.Errorf("ann reads ben's entry written after he left the group: %s", got)
	}
}

func TestJournalShareEndsWhenTheAuthorUnfriends(t *testing.T) {
	e := newGroupEnv(t)
	ws := e.writeEntry(e.ann)
	e.befriend(e.ann, e.cat, "cat")
	id := e.shareEntry(e.ann, ws, []int64{e.catID}, nil, 200).Share.ID
	e.sharedEntry(e.cat, id)
	e.want("DELETE", "/api/friends/"+itoa(e.catID), e.ann, nil, 204)
	e.want("PUT", "/api/journal/entries/e1?workspace="+ws, e.ann, map[string]any{"date": "2026-12-01", "title": "Kino", "text": "written after unfriending cat", "source": "typed"}, 200)
	got := e.want("GET", "/api/journal/shared/"+itoa(id), e.cat, nil, 404)
	if strings.Contains(got, "written after unfriending cat") {
		t.Errorf("cat reads ann's entry written after she unfriended him: %s", got)
	}
}
