package api_test

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/library"
	"qinqin/internal/library/sources"
)

// An epub upload takes the user's one import slot, shared with the other
// imports: while a source import of the same user runs it is 429
// import_busy, another user's upload goes on, and the slot is free again
// once the import has finished.
func TestLibraryUploadTakesTheImportSlot(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	fake := &fakeSource{id: "fake"}
	fake.fetchHook = func(ctx context.Context, id string) (sources.Imported, error) {
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
			return sources.Imported{}, ctx.Err()
		}
		return sources.Imported{
			Meta:     library.Book{Language: "zh", Title: "T" + id, Source: "fake", SourceID: id},
			Chapters: []library.Chapter{{Title: "c", Paragraphs: []library.Paragraph{{{Text: "x"}}}}},
		}, nil
	}
	ts, _, _ := newSourcesServer(t, fake)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	bobZh := newWorkspace(t, ts.URL, bob, "zh", "")
	book := tinyEpub(t, "zh")

	first := make(chan int, 1)
	go func() {
		body := fmt.Sprintf(`{"sourceId":"1","workspaceId":%d}`, zh)
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/library/sources/fake/import", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+alice)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			first <- -1
			return
		}
		resp.Body.Close()
		first <- resp.StatusCode
	}()
	<-started

	resp := uploadBook(t, ts.URL, alice, book, "", zh)
	if body := bodyOf(t, resp); resp.StatusCode != http.StatusTooManyRequests || !strings.Contains(body, `"import_busy"`) {
		t.Errorf("upload during an import: status = %d %s, want 429 import_busy", resp.StatusCode, body)
	}
	// The text import (an epub, a text or a PDF file, a paste) takes the same slot.
	resp = importText(t, ts.URL, alice, map[string]string{"workspace": strconv.FormatInt(zh, 10), "kind": "file"}, "book.epub", book)
	if body := bodyOf(t, resp); resp.StatusCode != http.StatusTooManyRequests || !strings.Contains(body, `"import_busy"`) {
		t.Errorf("text import during an import: status = %d %s, want 429 import_busy", resp.StatusCode, body)
	}
	if resp := uploadBook(t, ts.URL, bob, book, "", bobZh); resp.StatusCode != http.StatusCreated {
		t.Errorf("another user's upload: status = %d, want 201", resp.StatusCode)
	}
	close(release)
	if got := <-first; got != http.StatusCreated {
		t.Errorf("source import: status = %d, want 201", got)
	}
	if resp := uploadBook(t, ts.URL, alice, book, "", zh); resp.StatusCode != http.StatusCreated {
		t.Errorf("upload after the import: status = %d, want 201", resp.StatusCode)
	}
}
