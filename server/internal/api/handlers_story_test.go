package api_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/ai"
)

func storyBody(ws int64, words ...string) map[string]any {
	list := []map[string]string{}
	for _, w := range words {
		list = append(list, map[string]string{"written": w})
	}
	return map[string]any{"workspaceId": ws, "level": "beginner", "words": list, "explanationLanguage": "de"}
}

// A story from the due words is written with the learner's key and kept as a book of the workspace.
func TestStoryBecomesABook(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	body := storyBody(e.ws, "学校", " 老师 ", "学校", "", "朋友")
	body["words"] = append(body["words"].([]map[string]string), map[string]string{"written": "认识", "reading": "rèn shi"})
	r := e.post(t, "/api/reader/story", body)
	if r.StatusCode != 201 {
		t.Fatalf("story: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got struct {
		Book struct {
			ID                              int64
			WorkspaceID                     int64 `json:"workspaceId"`
			Language, Title, Author, Source string
			Attribution                     string
			ChapterCount                    int `json:"chapterCount"`
		}
		Used, Missed    []string
		Provider, Model string
	}
	decodeJSON(t, r, &got)
	// The fake writes a paragraph per word but the last, which it claims with a form the story lacks.
	if got.Book.Source != "story" || got.Book.WorkspaceID != e.ws || got.Book.Language != "zh" || got.Book.Title != "Fake story" ||
		got.Book.Author != "Fake story (de)" || got.Book.Attribution != "学校 · 老师 · 朋友 · 认识" || got.Book.ChapterCount != 1 {
		t.Fatalf("book = %+v", got.Book)
	}
	if strings.Join(got.Used, ",") != "学校,老师,朋友" || strings.Join(got.Missed, ",") != "认识" || got.Provider == "" {
		t.Fatalf("answer = %+v", got)
	}
	ch := doJSON(t, http.MethodGet, e.url, fmt.Sprintf("/api/library/books/%d/chapters/0", got.Book.ID), e.token, nil)
	if ch.StatusCode != 200 {
		t.Fatalf("chapter: %d", ch.StatusCode)
	}
	var chapter struct {
		Title      string
		Paragraphs [][]struct{ Text string }
	}
	decodeJSON(t, ch, &chapter)
	if chapter.Title != "Fake story" || len(chapter.Paragraphs) != 4 || chapter.Paragraphs[0][0].Text != "Fake: 学校." {
		t.Fatalf("chapter = %+v", chapter)
	}
}

func TestStoryRefusals(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	status := func(body map[string]any) int {
		return e.post(t, "/api/reader/story", body).StatusCode
	}
	bad := storyBody(e.ws, "学校", "老师")
	bad["level"] = "expert"
	long := storyBody(e.ws, "学校", strings.Repeat("长", ai.MaxStoryWordRunes+1))
	topic := storyBody(e.ws, "学校", "老师")
	topic["topic"] = strings.Repeat("题", ai.MaxStoryTopicRunes+1)
	expl := storyBody(e.ws, "学校", "老师")
	expl["explanationLanguage"] = "xx"
	for name, c := range map[string]struct {
		body map[string]any
		want int
	}{
		"unknown level":       {bad, 400},
		"long word":           {long, 400},
		"long topic":          {topic, 400},
		"no workspace":        {storyBody(0, "学校", "老师"), 400},
		"unlisted language":   {expl, 400},
		"one word":            {storyBody(e.ws, "学校", "学校", " "), 422},
		"someone's workspace": {storyBody(e.ws+1000, "学校", "老师"), 404},
	} {
		if st := status(c.body); st != c.want {
			t.Errorf("%s = %d, want %d", name, st, c.want)
		}
	}
	many := make([]string, ai.MaxStoryWords+1)
	for i := range many {
		many[i] = fmt.Sprintf("词%d", i)
	}
	if st := status(storyBody(e.ws, many...)); st != 413 {
		t.Errorf("too many words = %d", st)
	}
	empty := storyBody(e.ws, "学校", "老师")
	empty["topic"] = "[[fake:empty]]"
	if st := status(empty); st != 422 {
		t.Errorf("a story without paragraphs = %d", st)
	}
	// The fake misses its last word: one of two used is half, which passes.
	if st := status(storyBody(e.ws, "学校", "老师")); st != 201 {
		t.Errorf("half of the words = %d", st)
	}
	r := doJSON(t, http.MethodGet, e.url, fmt.Sprintf("/api/library/books?workspace=%d", e.ws), e.token, nil)
	var books []struct{ Source string }
	decodeJSON(t, r, &books)
	if len(books) != 1 {
		t.Errorf("refused stories left %d books", len(books))
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/reader/story", "", storyBody(e.ws, "学校", "老师")); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
}

// Nothing is written without a key.
func TestStoryNeedsAKey(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, false)
	if r := e.post(t, "/api/reader/story", storyBody(e.ws, "学校", "老师")); r.StatusCode == 201 {
		t.Fatalf("without a key: %d", r.StatusCode)
	}
}

// A learner without room for the longest story is refused before the provider is called: a paid story is never lost.
func TestStoryQuotaIsCheckedBeforeTheCall(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, books_bytes, updated_at)
		SELECT id, 2000, 't' FROM users WHERE username = 'root'`); err != nil {
		t.Fatal(err)
	}
	r := e.post(t, "/api/reader/story", storyBody(e.ws, "学校", "老师"))
	if r.StatusCode != 413 {
		t.Fatalf("over the quota = %d", r.StatusCode)
	}
	var calls int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM ai_calls WHERE kind = 'story'`).Scan(&calls); err != nil || calls != 0 {
		t.Fatalf("provider calls = %d, %v", calls, err)
	}
}
