package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"qinqin/internal/lang"
)

// The shared reading library (#322, docs/contracts/library-sharing/).
// groupEnv: ann leads Class 3B, ben is a member, cat is in no group.

var libraryShareRoutes = []struct{ method, path string }{
	{"GET", "/api/library/books/1/share"}, {"PUT", "/api/library/books/1/share"}, {"DELETE", "/api/library/books/1/share"},
	{"GET", "/api/library/shared"}, {"POST", "/api/library/shared/1/open"},
	{"GET", "/api/library/books/1/shared-highlights"}, {"PUT", "/api/library/books/1/shared-highlights"},
	{"DELETE", "/api/groups/1/shared-books/1"},
}

func TestLibraryShareRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range libraryShareRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

// libraryWorkspace is token's Chinese workspace (made once).
func (e *groupEnv) libraryWorkspace(token string) int64 {
	e.t.Helper()
	for _, w := range listWorkspaces(e.t, e.url, token) {
		if w.Language == "zh" {
			return w.ID
		}
	}
	lang.Register(lang.Zh{})
	return newWorkspace(e.t, e.url, token, "zh", "Chinesisch")
}

// importBook pastes a two-chapter text into token's Chinese workspace.
func (e *groupEnv) importBook(token, title string) libBook {
	e.t.Helper()
	ws := e.libraryWorkspace(token)
	r := importText(e.t, e.url, token, map[string]string{"workspace": itoa(ws), "kind": "paste", "title": title}, "paste.txt",
		[]byte("第一章\n\n花果山上有一只猴子。\n\n第二章\n\n他去了海边。"))
	if r.StatusCode != 201 {
		e.t.Fatalf("import = %d", r.StatusCode)
	}
	var b libBook
	decodeJSON(e.t, r, &b)
	return b
}

func (e *groupEnv) shareBook(token string, book int64, groups []map[string]any, status int) string {
	e.t.Helper()
	return e.want("PUT", "/api/library/books/"+itoa(book)+"/share", token, map[string]any{"groups": groups}, status)
}

type sharedList struct {
	WithMe []struct {
		BookID int64  `json:"bookId"`
		Title  string `json:"title"`
		Owner  struct {
			Username string `json:"username"`
		} `json:"owner"`
		Copies []struct {
			ID int64 `json:"id"`
		} `json:"copies"`
	} `json:"withMe"`
	Mine []struct {
		BookID int64 `json:"bookId"`
	} `json:"mine"`
}

func (e *groupEnv) sharedBooks(token string) sharedList {
	e.t.Helper()
	var out sharedList
	if err := json.Unmarshal([]byte(e.want("GET", "/api/library/shared", token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (e *groupEnv) openShared(token string, book int64, status int) libBook {
	e.t.Helper()
	var b libBook
	got := e.want("POST", "/api/library/shared/"+itoa(book)+"/open", token, map[string]any{"workspace": e.libraryWorkspace(token)}, status)
	if status < 300 {
		if err := json.Unmarshal([]byte(got), &b); err != nil {
			e.t.Fatal(err)
		}
	}
	return b
}

func TestSharingABookWithTheGroupKeepsReadingPrivate(t *testing.T) {
	e := newGroupEnv(t)
	book := e.importBook(e.ann, "猴子")
	if got := e.want("GET", "/api/library/books/"+itoa(book.ID)+"/share", e.ann, nil, 200); !strings.Contains(got, `"share":null`) {
		t.Errorf("before sharing: %s", got)
	}
	got := e.shareBook(e.ann, book.ID, []map[string]any{{"id": shareAtoi(t, e.group)}}, 200)
	if !strings.Contains(got, `"name":"Class 3B"`) || !strings.Contains(got, `"highlights":false`) {
		t.Fatalf("share = %s", got)
	}
	// Visibility per group: ben (a member) sees it, cat (in no group) does not.
	if l := e.sharedBooks(e.ben); len(l.WithMe) != 1 || l.WithMe[0].Title != "猴子" || l.WithMe[0].Owner.Username != "ann" {
		t.Fatalf("ben's shared list = %+v", l)
	}
	if l := e.sharedBooks(e.cat); len(l.WithMe) != 0 {
		t.Errorf("cat's shared list = %+v", l)
	}
	if l := e.sharedBooks(e.ann); len(l.Mine) != 1 || l.Mine[0].BookID != book.ID {
		t.Errorf("ann's own shares = %+v", l)
	}
	e.openShared(e.cat, book.ID, 404)
	e.want("GET", "/api/library/books/"+itoa(book.ID)+"/share", e.cat, nil, 404)
	e.shareBook(e.cat, book.ID, []map[string]any{}, 404)

	// ben reads through his own copy; his progress is his own.
	cp := e.openShared(e.ben, book.ID, 201)
	if cp.Source != "shared" || cp.Title != "猴子" || cp.ChapterCount != book.ChapterCount {
		t.Fatalf("ben's copy = %+v", cp)
	}
	if again := e.openShared(e.ben, book.ID, 200); again.ID != cp.ID {
		t.Errorf("a second copy: %+v", again)
	}
	if got := e.want("GET", "/api/library/books/"+itoa(cp.ID)+"/chapters/0", e.ben, nil, 200); !strings.Contains(got, "花果山") {
		t.Errorf("ben's chapter = %s", got)
	}
	e.want("PUT", "/api/library/books/"+itoa(cp.ID)+"/position", e.ben, map[string]any{"position": "1:0"}, 204)
	if got := e.want("GET", "/api/library/books/"+itoa(book.ID), e.ann, nil, 200); strings.Contains(got, `"position":"1:0"`) {
		t.Errorf("ben's position reached ann's book: %s", got)
	}
	// Group highlights are off by default.
	if got := e.want("GET", "/api/library/books/"+itoa(cp.ID)+"/shared-highlights", e.ben, nil, 200); !strings.Contains(got, `"enabled":false`) {
		t.Errorf("highlights default = %s", got)
	}

	// Revoking: ben's copy goes, its text is gone.
	e.want("DELETE", "/api/library/books/"+itoa(book.ID)+"/share", e.ann, nil, 204)
	e.want("GET", "/api/library/books/"+itoa(cp.ID)+"/chapters/0", e.ben, nil, 404)
	if got := e.want("GET", "/api/library/books", e.ben, nil, 200); strings.Contains(got, "猴子") {
		t.Errorf("ben's library after the revoke: %s", got)
	}
}

func TestGroupHighlightsNeedTheSharerAndTheReader(t *testing.T) {
	e := newGroupEnv(t)
	book := e.importBook(e.ann, "猴子")
	e.shareBook(e.ann, book.ID, []map[string]any{{"id": shareAtoi(t, e.group), "highlights": true}}, 200)
	cp := e.openShared(e.ben, book.ID, 201)
	e.want("POST", "/api/library/books/"+itoa(cp.ID)+"/highlights", e.ben,
		map[string]any{"chapter": 0, "paragraph": 0, "start": 0, "end": 3, "text": "花果山", "color": "green", "note": "山"}, 201)
	path := "/api/library/books/" + itoa(book.ID) + "/shared-highlights"
	if got := e.want("GET", path, e.ann, nil, 200); !strings.Contains(got, `"enabled":true`) || strings.Contains(got, "花果山") {
		t.Errorf("before ben shows his: %s", got)
	}
	e.want("PUT", "/api/library/books/"+itoa(cp.ID)+"/shared-highlights", e.ben, map[string]any{"show": true}, 200)
	if got := e.want("GET", path, e.ann, nil, 200); !strings.Contains(got, "花果山") || !strings.Contains(got, `"username":"ben"`) {
		t.Errorf("after ben shows his: %s", got)
	}
	e.want("PUT", "/api/library/books/"+itoa(book.ID)+"/shared-highlights", e.cat, map[string]any{"show": true}, 404)
}

func TestAGroupAdminRemovesABookFromTheirGroup(t *testing.T) {
	e := newGroupEnv(t)
	book := e.importBook(e.ben, "海边")
	e.shareBook(e.ben, book.ID, []map[string]any{{"id": shareAtoi(t, e.group)}}, 200)
	e.want("DELETE", "/api/groups/"+e.group+"/shared-books/"+itoa(book.ID), e.ben, nil, 403)
	e.want("DELETE", "/api/groups/"+e.group+"/shared-books/"+itoa(book.ID), e.cat, nil, 404)
	e.want("DELETE", "/api/groups/"+e.group+"/shared-books/"+itoa(book.ID), e.ann, nil, 204)
	if l := e.sharedBooks(e.ann); len(l.WithMe) != 0 {
		t.Errorf("still shared after the removal: %+v", l)
	}
	e.want("DELETE", "/api/groups/"+e.group+"/shared-books/"+itoa(book.ID), e.ann, nil, 404)
	// The removal is audited once (#583): the group admin, the book's owner, the group and the book by id.
	wantAudit(t, e.db, "group_book_removed", auditRow{Actor: "ann", Target: "ben",
		Detail: `{"bookId":` + itoa(book.ID) + `,"groupId":` + e.group + `}`})
}

func TestShareTextsDeniedEndsReadingAndSharing(t *testing.T) {
	e := newGroupEnv(t)
	book := e.importBook(e.ann, "猴子")
	e.shareBook(e.ann, book.ID, []map[string]any{{"id": shareAtoi(t, e.group)}}, 200)
	cp := e.openShared(e.ben, book.ID, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/permissions", e.root, map[string]any{"values": map[string]string{"shareTexts": "deny"}}, 200)
	e.want("GET", "/api/library/shared", e.ben, nil, 403)
	e.want("GET", "/api/library/books/"+itoa(cp.ID)+"/chapters/0", e.ben, nil, 404)
}

// The block probes of the shared library (handlers_safety_test.go
// blockProbes): ann has blocked ben. annShares lifts the block, makes sure
// ann's book is shared with the class (ben is a member) and puts it back.
func init() {
	books := map[*groupEnv]int64{}
	annShares := func(t *testing.T, e *groupEnv) int64 {
		if id, ok := books[e]; ok {
			return id
		}
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		b := e.importBook(e.ann, "猴子")
		e.shareBook(e.ann, b.ID, []map[string]any{{"id": shareAtoi(t, e.group), "highlights": true}}, 200)
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		books[e] = b.ID
		return b.ID
	}
	blockProbes["PUT /api/library/books/{id}/share"] = func(t *testing.T, e *groupEnv) {
		// Sharing with a group never reaches a blocked member: ben, blocked by ann, does not see her new share.
		id := annShares(t, e)
		e.shareBook(e.ann, id, []map[string]any{{"id": shareAtoi(t, e.group)}}, 200)
		if l := e.sharedBooks(e.ben); len(l.WithMe) != 0 {
			t.Errorf("ann's share listed for ben across the block: %+v", l)
		}
	}
	blockProbes["GET /api/library/shared"] = func(t *testing.T, e *groupEnv) {
		annShares(t, e)
		if l := e.sharedBooks(e.ben); len(l.WithMe) != 0 {
			t.Errorf("ann's share listed across the block: %+v", l)
		}
	}
	blockProbes["POST /api/library/shared/{id}/open"] = func(t *testing.T, e *groupEnv) {
		e.openShared(e.ben, annShares(t, e), 404)
	}
	blockProbes["GET /api/library/books/{id}/shared-highlights"] = func(t *testing.T, e *groupEnv) {
		id := annShares(t, e)
		e.want("DELETE", "/api/safety/blocks/"+itoa(e.benID), e.ann, nil, 204)
		cp := e.openShared(e.ben, id, 201)
		e.want("POST", "/api/library/books/"+itoa(cp.ID)+"/highlights", e.ben,
			map[string]any{"chapter": 0, "paragraph": 0, "start": 0, "end": 3, "text": "花果山", "color": "green"}, 201)
		e.want("PUT", "/api/library/books/"+itoa(cp.ID)+"/shared-highlights", e.ben, map[string]any{"show": true}, 200)
		e.want("POST", "/api/safety/blocks", e.ann, map[string]any{"userId": e.benID}, 204)
		if got := e.want("GET", "/api/library/books/"+itoa(id)+"/shared-highlights", e.ann, nil, 200); strings.Contains(got, "花果山") {
			t.Errorf("ben's highlight crossed the block: %s", got)
		}
	}
}
