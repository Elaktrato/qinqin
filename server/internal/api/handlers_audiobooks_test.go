package api_test

import (
	"net/http"
	"testing"

	"qinqin/internal/library/sources"
	"qinqin/internal/library/sources/librivox"
)

// TestAudiobooksShelf: the shelf and a book's timings need a signed-in session; the shelf answers every language or
// one, a language without books an empty list; an unknown book's timings and recordings are 404.
func TestAudiobooksShelf(t *testing.T) {
	ts, _, _ := newSourcesServer(t, librivox.New(sources.NewHTTPClient(t.TempDir(), "ua")))
	for _, path := range []string{"/api/library/audiobooks", "/api/library/audiobooks/x/timing", "/api/library/audiobooks/x/chapters/0/audio"} {
		if resp := doJSON(t, http.MethodGet, ts.URL, path, "", nil); resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s without a session: status = %d, want 401", path, resp.StatusCode)
		}
	}
	alice := registerUser(t, ts.URL, "alice", "")
	get := func(query string) []librivox.Audiobook {
		t.Helper()
		resp := doJSON(t, http.MethodGet, ts.URL, "/api/library/audiobooks"+query, alice, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status = %d", query, resp.StatusCode)
		}
		var out struct {
			Books []librivox.Audiobook `json:"books"`
		}
		decodeJSON(t, resp, &out)
		return out.Books
	}
	all := get("")
	if len(all) == 0 || len(all) != len(librivox.Catalogue("")) {
		t.Fatalf("all: %d books", len(all))
	}
	first := all[0]
	if one := get("?language=" + first.Language); len(one) == 0 || one[0].Language != first.Language {
		t.Fatalf("one language: %+v", one)
	}
	if none := get("?language=ko"); none == nil || len(none) != 0 {
		t.Fatalf("ko: %+v", none)
	}
	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/library/audiobooks?language=Z!", alice, nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad language: status = %d, want 400", resp.StatusCode)
	}

	resp := doJSON(t, http.MethodGet, ts.URL, "/api/library/audiobooks/"+first.ID+"/timing", alice, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("timing: status = %d", resp.StatusCode)
	}
	var tm librivox.AudiobookTiming
	decodeJSON(t, resp, &tm)
	if tm.ID != first.ID || len(tm.Chapters) != len(first.Chapters) || len(tm.Chapters[0].Words) == 0 {
		t.Fatalf("timing = %+v", tm)
	}
	for _, path := range []string{
		"/api/library/audiobooks/xx-none/timing",
		"/api/library/audiobooks/xx-none/chapters/0/audio",
		"/api/library/audiobooks/" + first.ID + "/chapters/99/audio",
		"/api/library/audiobooks/" + first.ID + "/chapters/x/audio",
	} {
		if resp := doJSON(t, http.MethodGet, ts.URL, path, alice, nil); resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: status = %d, want 404", path, resp.StatusCode)
		}
	}
}

// TestAudiobookImport: a shelf book goes into a workspace of its language as a library book with the LibriVox
// attribution, one chapter per recording; another language's workspace is refused.
func TestAudiobookImport(t *testing.T) {
	ts, _, _ := newSourcesServer(t, librivox.New(sources.NewHTTPClient(t.TempDir(), "ua")))
	alice := registerUser(t, ts.URL, "alice", "")
	b := librivox.Catalogue("")[0]
	ws := newWorkspace(t, ts.URL, alice, b.Language, "")
	other := newWorkspace(t, ts.URL, alice, "ja", "")
	path := "/api/library/sources/librivox/import"
	resp := doJSON(t, http.MethodPost, ts.URL, path, alice, importBody(b.ID, ws))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d: %s", resp.StatusCode, bodyOf(t, resp))
	}
	var got struct {
		libBook
		Attribution string `json:"attribution"`
		LicenseNote string `json:"licenseNote"`
	}
	decodeJSON(t, resp, &got)
	if got.Source != "librivox" || got.SourceID != b.ID || got.ChapterCount != len(b.Chapters) || got.Attribution == "" || got.LicenseNote == "" {
		t.Fatalf("book = %+v", got)
	}
	if resp := doJSON(t, http.MethodPost, ts.URL, path, alice, importBody(b.ID, other)); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("ja workspace: status = %d, want 422", resp.StatusCode)
	}
}
