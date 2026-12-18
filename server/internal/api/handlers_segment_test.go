package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// seedSegmentWords imports a CC-CEDICT holding zh 学 (character) and
// 学习 (word), returning the word's id.
func seedSegmentWords(t *testing.T) (tsURL string, wordID int64) {
	t.Helper()
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-test", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "CC-CEDICT", Format: "cedict",
	}, "dictionary.txt", lookupCedict)
	words, err := lexicon.Store{DB: sqlDB}.ByForm(context.Background(), "zh", []string{"学习"})
	if err != nil || len(words["学习"]) != 1 {
		t.Fatalf("ByForm(学习) = %v, %v, want one word", words, err)
	}
	return ts.URL, words["学习"][0].ID
}

type segmentMatchBody struct {
	Surface string `json:"surface"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Lemma   string `json:"lemma"`
	Reason  string `json:"reason"`
	Entries []struct {
		ID   int64  `json:"id"`
		Kind string `json:"kind"`
	} `json:"entries"`
}

func segmentAtPath(language, text, offset string) string {
	q := url.Values{"lang": {language}, "text": {text}, "offset": {offset}}
	return "/api/segment/at?" + q.Encode()
}

func TestSegmentAt(t *testing.T) {
	tsURL, wordID := seedSegmentWords(t)
	resp := doJSON(t, http.MethodGet, tsURL, segmentAtPath("zh", "我学习", "1"), readerToken(t, tsURL), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body struct {
		Match *segmentMatchBody `json:"match"`
	}
	decodeJSON(t, resp, &body)
	m := body.Match
	if m == nil || m.Surface != "学习" || m.Start != 1 || m.End != 3 || m.Lemma != "学习" || m.Reason != "" {
		t.Fatalf("match = %+v, want 学习 1..3", m)
	}
	if len(m.Entries) != 1 || m.Entries[0].ID != wordID || m.Entries[0].Kind != "word" {
		t.Errorf("entries = %+v, want the word %d", m.Entries, wordID)
	}
}

func TestSegmentAtNoMatch(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	resp := doJSON(t, http.MethodGet, tsURL, segmentAtPath("zh", "，学", "0"), readerToken(t, tsURL), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	if got := strings.TrimSpace(string(raw)); got != `{"match":null}` {
		t.Errorf("body = %s, want {\"match\":null}", got)
	}
}

func TestSegmentAtBadOffset(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	for _, path := range []string{
		segmentAtPath("zh", "学", "x"),
		segmentAtPath("zh", "学", ""),
		segmentAtPath("", "学", "0"),
		segmentAtPath("zh", "", "0"),
	} {
		resp := doJSON(t, http.MethodGet, tsURL, path, readerToken(t, tsURL), nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", path, resp.StatusCode)
		}
	}
}

func TestSegmentBatch(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	tok := registerUser(t, tsURL, "reader", "")
	resp := doJSON(t, http.MethodPost, tsURL, "/api/segment", tok,
		map[string]string{"lang": "zh", "text": "我学习学"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body struct {
		Matches []segmentMatchBody `json:"matches"`
	}
	decodeJSON(t, resp, &body)
	if len(body.Matches) != 2 || body.Matches[0].Surface != "学习" || body.Matches[0].Start != 1 ||
		body.Matches[1].Surface != "学" || body.Matches[1].Start != 3 {
		t.Errorf("matches = %+v, want 学习@1 then 学@3", body.Matches)
	}

	resp = doJSON(t, http.MethodPost, tsURL, "/api/segment", tok, map[string]string{"lang": "zh", "text": "。"})
	raw, _ := io.ReadAll(resp.Body)
	if got := strings.TrimSpace(string(raw)); got != `{"matches":[]}` {
		t.Errorf("empty body = %s, want {\"matches\":[]}", got)
	}

	resp = doJSON(t, http.MethodPost, tsURL, "/api/segment", tok, map[string]string{"text": "学"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("missing lang = %d, want 400", resp.StatusCode)
	}
}

func TestSegmentBatchRequiresUser(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	resp := doJSON(t, http.MethodPost, tsURL, "/api/segment", "",
		map[string]string{"lang": "zh", "text": "学习"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("anonymous POST /api/segment = %d, want 401", resp.StatusCode)
	}
}

func TestSegmentBatchTooLarge(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	tok := registerUser(t, tsURL, "reader", "")
	resp := doJSON(t, http.MethodPost, tsURL, "/api/segment", tok,
		map[string]string{"lang": "zh", "text": strings.Repeat("学", 256<<10)})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", resp.StatusCode)
	}
}

func TestSegmentTextRuneCaps(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	tok := registerUser(t, tsURL, "reader", "")
	post := func(n int) int {
		resp := doJSON(t, http.MethodPost, tsURL, "/api/segment", tok,
			map[string]string{"lang": "zh", "text": strings.Repeat("学", n)})
		return resp.StatusCode
	}
	if got := post(5000); got != http.StatusOK {
		t.Errorf("5000 runes = %d, want 200", got)
	}
	if got := post(5001); got != http.StatusRequestEntityTooLarge {
		t.Errorf("5001 runes = %d, want 413", got)
	}
	resp := doJSON(t, http.MethodGet, tsURL, segmentAtPath("zh", strings.Repeat("学", 64), "0"), tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET at 64 runes = %d, want 200", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, tsURL, segmentAtPath("zh", strings.Repeat("学", 65), "0"), tok, nil)
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("GET at 65 runes = %d, want 413", resp.StatusCode)
	}
}

func TestSegmentUnsupportedLanguage(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	tok := registerUser(t, tsURL, "reader", "")
	resp := doJSON(t, http.MethodGet, tsURL, segmentAtPath("xx", "学", "0"), readerToken(t, tsURL), nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("GET at unknown lang = %d, want 400", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodPost, tsURL, "/api/segment", tok, map[string]string{"lang": "xx", "text": "学"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("POST unknown lang = %d, want 400", resp.StatusCode)
	}
}

func TestSegmentAtOutOfRangeOffset(t *testing.T) {
	tsURL, _ := seedSegmentWords(t)
	for _, off := range []string{"-1", "5"} {
		resp := doJSON(t, http.MethodGet, tsURL, segmentAtPath("zh", "学", off), readerToken(t, tsURL), nil)
		raw, _ := io.ReadAll(resp.Body)
		if got := strings.TrimSpace(string(raw)); resp.StatusCode != http.StatusOK || got != `{"match":null}` {
			t.Errorf("offset %s = %d %s, want 200 {\"match\":null}", off, resp.StatusCode, got)
		}
	}
}

type segmentReadingBody struct {
	Surface string `json:"surface"`
	Reading *struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"reading"`
}

func segmentReadings(t *testing.T, tsURL, token string, body map[string]any) (int, string, []segmentReadingBody) {
	t.Helper()
	resp := doJSON(t, http.MethodPost, tsURL, "/api/segment", token, body)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var out struct {
		Matches []segmentReadingBody `json:"matches"`
	}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, string(raw), out.Matches
}

func TestSegmentReadings(t *testing.T) {
	tsURL, wordID := seedSegmentWords(t)
	alice := registerUser(t, tsURL, "alice", "")
	bob := registerUser(t, tsURL, "bob", alice)

	// Without the flag the body carries no reading at all.
	_, raw, _ := segmentReadings(t, tsURL, alice, map[string]any{"lang": "zh", "text": "学习"})
	if strings.Contains(raw, "reading") {
		t.Errorf("no flag: %s, want no reading key", raw)
	}
	body := map[string]any{"lang": "zh", "text": "学习", "readings": true}
	if _, _, ms := segmentReadings(t, tsURL, bob, body); len(ms) != 1 || ms[0].Reading == nil ||
		ms[0].Reading.Type != "pinyin" || ms[0].Reading.Value != "xué xí" {
		t.Fatalf("shared reading = %+v, want pinyin xué xí", ms)
	}

	// Alice's overlay replaces the reading for her only.
	put := doJSON(t, http.MethodPut, tsURL, "/api/entries/"+strconv.FormatInt(wordID, 10), alice, map[string]any{
		"readings": []map[string]string{{"type": "pinyin", "value": "xue9 xi9"}},
	})
	if put.StatusCode != http.StatusOK {
		t.Fatalf("PUT overlay = %d", put.StatusCode)
	}
	if _, _, ms := segmentReadings(t, tsURL, alice, body); len(ms) != 1 || ms[0].Reading == nil || ms[0].Reading.Value != "xue9 xi9" {
		t.Errorf("alice = %+v, want her overlay xue9 xi9", ms)
	}
	if _, _, ms := segmentReadings(t, tsURL, bob, body); len(ms) != 1 || ms[0].Reading == nil || ms[0].Reading.Value != "xué xí" {
		t.Errorf("bob = %+v, want the shared reading", ms)
	}

	// Authorization is unchanged.
	if code, _, _ := segmentReadings(t, tsURL, "", body); code != http.StatusUnauthorized {
		t.Errorf("anonymous = %d, want 401", code)
	}
	long := map[string]any{"lang": "zh", "text": strings.Repeat("学", 5001), "readings": true}
	if code, _, _ := segmentReadings(t, tsURL, alice, long); code != http.StatusRequestEntityTooLarge {
		t.Errorf("5001 runes = %d, want 413", code)
	}
}
