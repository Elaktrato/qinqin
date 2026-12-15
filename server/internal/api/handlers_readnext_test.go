package api_test

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/library"
	"qinqin/internal/pack"
)

type readNextAnswer struct {
	Candidates []struct {
		Key     string `json:"key"`
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Tokens  int    `json:"tokens"`
		Known   int    `json:"known"`
		Percent *int   `json:"percent"`
		Book    *struct {
			ID      int64 `json:"id"`
			Chapter int   `json:"chapter"`
		} `json:"book"`
	} `json:"candidates"`
	Pending    int `json:"pending"`
	RetryAfter int `json:"retryAfter"`
}

func readNextUser(t *testing.T, sqlDB *sql.DB, name string) int64 {
	t.Helper()
	var id int64
	if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// TestReadNext: POST /api/library/read-next needs a signed-in session, a workspace of the caller and a known list;
// it counts the caller's own books with the server's segmenter and sums them against the posted known entries; another
// user's workspace and books stay out of reach.
func TestReadNext(t *testing.T) {
	lang.Register(lang.Zh{})
	// Every text is counted in this one request, however slow the machine (the race detector, a busy runner): the
	// budget and the pending answer are readnext's own tests (TestBudget).
	ts, sqlDB, dataDir := newSourcesServerWith(t, nil, api.WithReadNextBudget(time.Hour))
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-test", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "CC-CEDICT", Format: "cedict",
	}, "dictionary.txt", lookupCedict)
	words, err := lexicon.Store{DB: sqlDB}.ByForm(context.Background(), "zh", []string{"学习"})
	if err != nil || len(words["学习"]) != 1 {
		t.Fatalf("ByForm: %v %v", words, err)
	}
	study := words["学习"][0].ID

	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	bobZh := newWorkspace(t, ts.URL, bob, "zh", "")
	es := newWorkspace(t, ts.URL, alice, "es", "")
	books := library.Store{DB: sqlDB, Dir: filepath.Join(dataDir, "books")}
	mine, err := books.Create(context.Background(), library.Book{UserID: readNextUser(t, sqlDB, "alice"), WorkspaceID: zh,
		Language: "zh", Title: "Mine", Source: "upload", SourceID: "m"},
		[]library.Chapter{{Title: "One", Paragraphs: []library.Paragraph{{{Text: "我学习。"}}, {{Text: "学习！"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := books.Create(context.Background(), library.Book{UserID: readNextUser(t, sqlDB, "bob"), WorkspaceID: bobZh,
		Language: "zh", Title: "Theirs", Source: "upload", SourceID: "t"},
		[]library.Chapter{{Title: "One", Paragraphs: []library.Paragraph{{{Text: "学习"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	const path = "/api/library/read-next"
	body := func(ws int64, known ...int64) map[string]any {
		if known == nil {
			known = []int64{}
		}
		return map[string]any{"workspace": ws, "known": known}
	}

	if resp := doJSON(t, http.MethodPost, ts.URL, path, "", body(zh)); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no session: %d, want 401", resp.StatusCode)
	}
	for name, b := range map[string]any{
		"no known":         map[string]any{"workspace": zh},
		"no workspace":     map[string]any{"known": []int64{}},
		"a negative id":    body(zh, -1),
		"a zero workspace": body(0),
	} {
		if resp := doJSON(t, http.MethodPost, ts.URL, path, alice, b); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("%s: %d, want 422", name, resp.StatusCode)
		}
	}
	if resp := doJSON(t, http.MethodPost, ts.URL, path, alice, map[string]any{"workspace": zh, "known": []int64{}, "extra": 1}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("an unknown member: %d, want 400", resp.StatusCode)
	}
	if resp := doJSON(t, http.MethodPost, ts.URL, path, alice, body(bobZh)); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("bob's workspace: %d, want 404", resp.StatusCode)
	}

	resp := doJSON(t, http.MethodPost, ts.URL, path, alice, body(zh, study, study))
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, cache %q: %s", resp.StatusCode, resp.Header.Get("Cache-Control"), bodyOf(t, resp))
	}
	var ans readNextAnswer
	decodeJSON(t, resp, &ans)
	var found bool
	for _, c := range ans.Candidates {
		if c.Kind == "book" && c.Book != nil && c.Book.ID == theirs.ID {
			t.Fatalf("bob's book in alice's answer: %+v", c)
		}
		if c.Key == "book:"+strconv.FormatInt(mine.ID, 10)+":0" {
			found = true
			if c.Title != "Mine" || c.Tokens != 2 || c.Known != 2 || c.Percent == nil || *c.Percent != 100 {
				t.Fatalf("mine %+v", c)
			}
		}
	}
	if !found || ans.Pending != 0 {
		t.Fatalf("answer %+v", ans)
	}

	// Nothing known: the same text, counted once, summed again.
	resp = doJSON(t, http.MethodPost, ts.URL, path, alice, body(zh))
	decodeJSON(t, resp, &ans)
	for _, c := range ans.Candidates {
		if c.Key == "book:"+strconv.FormatInt(mine.ID, 10)+":0" && (c.Known != 0 || *c.Percent != 0) {
			t.Fatalf("mine with nothing known %+v", c)
		}
	}

	// A language without a segmenter: no candidates.
	resp = doJSON(t, http.MethodPost, ts.URL, path, alice, body(es))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("es: %d", resp.StatusCode)
	}
	decodeJSON(t, resp, &ans)
	if len(ans.Candidates) != 0 || ans.Pending != 0 {
		t.Fatalf("es answer %+v", ans)
	}
}
