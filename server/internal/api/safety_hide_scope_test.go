package api_test

import (
	"encoding/json"
	"testing"
)

type scopedReport struct {
	ID         int64 `json:"id"`
	Hidden     bool  `json:"hidden"`
	HiddenHere bool  `json:"hiddenHere"`
}

func scopedReports(t *testing.T, raw string) []scopedReport {
	t.Helper()
	var out struct {
		Reports []scopedReport `json:"reports"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	return out.Reports
}

// #330 review authz-3: a hide belongs to the scope that made it. A server
// admin hides a book shared with groups G and H; cat, group admin of H only,
// cannot lift it from H's queue (403), and G's members still do not see the
// book. cat's own hide in H is his to lift; the server admin lifts any.
func TestAGroupAdminCannotLiftAServerAdminsHide(t *testing.T) {
	e := newGroupEnv(t) // G: ann group admin, ben member
	var h struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	if err := json.Unmarshal([]byte(e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "H"}, 201)), &h); err != nil {
		t.Fatal(err)
	}
	hid := itoa(h.Group.ID)
	e.want("PUT", "/api/admin/groups/"+hid+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+hid+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-root"}, 201)

	book := e.importBook(e.ben, "猴子")
	e.shareBook(e.ben, book.ID, []map[string]any{{"id": json.Number(e.group)}, {"id": json.Number(hid)}}, 200)
	if n := len(e.sharedBooks(e.ann).WithMe); n != 1 {
		t.Fatalf("ann sees %d shared books before the hide", n)
	}

	// cat files a report while the book is visible: it waits in H's queue.
	e.want("POST", "/api/safety/reports", e.cat, map[string]any{"target": map[string]any{"kind": "book", "id": book.ID}, "reason": "other"}, 202)
	e.want("POST", "/api/safety/reports", e.ann, map[string]any{"target": map[string]any{"kind": "book", "id": book.ID}, "reason": "spam"}, 202)
	server := scopedReports(t, e.want("GET", "/api/admin/reports?status=open", e.root, nil, 200))
	if len(server) != 2 {
		t.Fatalf("server queue %v", server)
	}
	e.want("POST", "/api/admin/reports/"+itoa(server[0].ID)+"/actions", e.root, map[string]any{"action": "hide"}, 200)
	if n := len(e.sharedBooks(e.ann).WithMe); n != 0 {
		t.Fatalf("ann still sees %d shared books after the server admin's hide", n)
	}

	hq := scopedReports(t, e.want("GET", "/api/groups/"+hid+"/reports?status=open", e.cat, nil, 200))
	if len(hq) != 1 {
		t.Fatalf("H's queue %v", hq)
	}
	if !hq[0].Hidden || hq[0].HiddenHere {
		t.Errorf("H's queue shows the server admin's hide as %+v, want hidden but not hiddenHere", hq[0])
	}
	e.want("POST", "/api/groups/"+hid+"/reports/"+itoa(hq[0].ID)+"/actions", e.cat, map[string]any{"action": "unhide"}, 403)
	if n := len(e.sharedBooks(e.ann).WithMe); n != 0 {
		t.Errorf("a group admin of another group lifted the server admin's hide: ann (group G) sees the book again")
	}

	// cat hides it in H too, then lifts his own hide: the server's stays.
	e.want("POST", "/api/groups/"+hid+"/reports/"+itoa(hq[0].ID)+"/actions", e.cat, map[string]any{"action": "hide"}, 200)
	hq = scopedReports(t, e.want("GET", "/api/groups/"+hid+"/reports?status=closed", e.cat, nil, 200))
	if len(hq) != 1 || !hq[0].HiddenHere {
		t.Fatalf("H's own hide not shown as hiddenHere: %+v", hq)
	}
	e.want("POST", "/api/groups/"+hid+"/reports/"+itoa(hq[0].ID)+"/actions", e.cat, map[string]any{"action": "unhide"}, 200)
	if n := len(e.sharedBooks(e.ann).WithMe); n != 0 {
		t.Errorf("lifting H's hide lifted the server admin's too")
	}

	// The server admin lifts every hide.
	e.want("POST", "/api/admin/reports/"+itoa(server[0].ID)+"/actions", e.root, map[string]any{"action": "unhide"}, 200)
	if n := len(e.sharedBooks(e.ann).WithMe); n != 1 {
		t.Errorf("ann sees %d shared books after the server admin's unhide, want 1", n)
	}
}
