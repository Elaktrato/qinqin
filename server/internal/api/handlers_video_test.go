package api_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/model"
)

// videoBook is a book as the library routes answer it, with its video (#470).
type videoBook struct {
	libBook
	Video *struct {
		Name       string `json:"name"`
		DurationMs int64  `json:"durationMs"`
	} `json:"video"`
}

const videoSRT = "1\n00:00:01,000 --> 00:00:02,500\n你好\n\n2\n00:00:03,000 --> 00:00:04,000\n再见\n"

// A subtitle file imported with its video's name and length (#470) is a video
// text: source video, the video kept with the book, the cues in its chapters.
func TestImportVideoText(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	fields := map[string]string{"workspace": ws(zh), "kind": "file", "videoName": "第一集.mkv", "videoMs": "1440500"}
	r := importText(t, ts.URL, alice, fields, "第一集.zh.srt", []byte(videoSRT))
	var b videoBook
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Source != "video" || b.Video == nil || b.Video.Name != "第一集.mkv" || b.Video.DurationMs != 1440500 {
		t.Fatalf("video text: %d %+v %+v", r.StatusCode, b, b.Video)
	}
	ch := getJSON(t, ts.URL, fmt.Sprintf("/api/library/books/%d/chapters/0", b.ID), alice).(map[string]any)
	if got := fmt.Sprint(ch["cues"]); got != "[map[end:2500 start:1000] map[end:4000 start:3000]]" {
		t.Errorf("cues %s", got)
	}
	// The same subtitle file as a plain text is another book; as a video text again it is the same one.
	if r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "file"}, "第一集.zh.srt", []byte(videoSRT)); r.StatusCode != 201 {
		t.Errorf("as a plain text: %d", r.StatusCode)
	}
	if r := importText(t, ts.URL, alice, fields, "第一集.zh.srt", []byte(videoSRT)); r.StatusCode != 409 {
		t.Errorf("the same video text again: %d", r.StatusCode)
	}
	list := getJSON(t, ts.URL, "/api/library/books", alice).([]any)
	videos := 0
	for _, x := range list {
		if v, ok := x.(map[string]any)["video"]; !ok {
			t.Errorf("a book without the video key: %v", x)
		} else if v != nil {
			videos++
		}
	}
	if len(list) != 2 || videos != 1 {
		t.Errorf("list %v", list)
	}
}

func TestImportVideoTextRefusals(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	cases := []struct {
		name     string
		fields   map[string]string
		filename string
		content  string
		status   int
	}{
		{"a text file is no subtitle file", map[string]string{"videoName": "a.mp4", "videoMs": "1000"}, "a.txt", "你好。", 415},
		{"a paste", map[string]string{"kind": "paste", "videoName": "a.mp4", "videoMs": "1000"}, "p.txt", "你好。", 400},
		{"a name without a length", map[string]string{"videoName": "a.mp4"}, "a.srt", videoSRT, 400},
		{"a length without a name", map[string]string{"videoMs": "1000"}, "a.srt", videoSRT, 400},
		{"a blank name", map[string]string{"videoName": " \t", "videoMs": "1000"}, "a.srt", videoSRT, 400},
		{"a name too long", map[string]string{"videoName": strings.Repeat("长", 256), "videoMs": "1000"}, "a.srt", videoSRT, 400},
		{"a length of 0", map[string]string{"videoName": "a.mp4", "videoMs": "0"}, "a.srt", videoSRT, 400},
		{"a negative length", map[string]string{"videoName": "a.mp4", "videoMs": "-5"}, "a.srt", videoSRT, 400},
		{"a length of 100 hours", map[string]string{"videoName": "a.mp4", "videoMs": "360000000"}, "a.srt", videoSRT, 400},
		{"a fraction", map[string]string{"videoName": "a.mp4", "videoMs": "1.5"}, "a.srt", videoSRT, 400},
	}
	for _, c := range cases {
		f := map[string]string{"workspace": ws(zh), "kind": "file"}
		for k, v := range c.fields {
			f[k] = v
		}
		if r := importText(t, ts.URL, alice, f, c.filename, []byte(c.content)); r.StatusCode != c.status {
			t.Errorf("%s: %d, want %d", c.name, r.StatusCode, c.status)
		}
	}
	if list := getJSON(t, ts.URL, "/api/library/books", alice).([]any); len(list) != 0 {
		t.Errorf("stored %v", list)
	}
}

// The video name is cleaned like a title: control and bidi characters go.
func TestImportVideoNameIsCleaned(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	f := map[string]string{"workspace": ws(zh), "kind": "file", "videoName": "ep\u202e01\n.mkv", "videoMs": "5000"}
	r := importText(t, ts.URL, alice, f, "a.srt", []byte(videoSRT))
	var b videoBook
	decodeJSON(t, r, &b)
	if r.StatusCode != 201 || b.Video == nil || b.Video.Name != "ep01 .mkv" {
		t.Fatalf("%d %+v", r.StatusCode, b.Video)
	}
}

// A video text survives a personal backup with its video and cues.
func TestVideoTextRoundTripsThroughABackup(t *testing.T) {
	e := newBackupEnv(t)
	alice := registerUser(t, e.ts.URL, "alice", "")
	zh := newWorkspace(t, e.ts.URL, alice, "zh", "")
	fields := map[string]string{"workspace": ws(zh), "kind": "file", "videoName": "ep.webm", "videoMs": "8000"}
	if r := importText(t, e.ts.URL, alice, fields, "ep.srt", []byte(videoSRT)); r.StatusCode != 201 {
		t.Fatalf("import: %d", r.StatusCode)
	}
	snapshot := func() string {
		var out []string
		for _, x := range getJSON(t, e.ts.URL, "/api/library/books", alice).([]any) {
			m := x.(map[string]any)
			ch := getJSON(t, e.ts.URL, fmt.Sprintf("/api/library/books/%d/chapters/0", int64(m["id"].(float64))), alice)
			out = append(out, fmt.Sprintln(m["title"], m["source"], m["video"], ch))
		}
		return strings.Join(out, "\n")
	}
	before := snapshot()
	if !strings.Contains(before, "map[durationMs:8000 name:ep.webm]") || !strings.Contains(before, "cues") {
		t.Fatalf("snapshot %s", before)
	}
	archive := e.export(t, alice)
	for _, x := range getJSON(t, e.ts.URL, "/api/library/books", alice).([]any) {
		doJSON(t, "DELETE", e.ts.URL, fmt.Sprintf("/api/library/books/%d", int64(x.(map[string]any)["id"].(float64))), alice, nil)
	}
	code, rt, _ := e.upload(t, alice, archive)
	if code != 202 {
		t.Fatalf("upload %d", code)
	}
	e.wait(t)
	if c, eb := e.apply(t, alice, rt, map[string]any{"confirm": "alice", "password": "Secret-pass-1-alice"}); c != 202 {
		t.Fatalf("apply %d %+v", c, eb)
	}
	e.wait(t)
	if after := snapshot(); after != before {
		t.Errorf("after the restore:\n%s\nbefore:\n%s", after, before)
	}
	uid := userID(t, e.db, "alice")
	if ents, _ := os.ReadDir(filepath.Join(e.data, "books", fmt.Sprint(uid))); len(ents) != 1 {
		t.Errorf("book files %d", len(ents))
	}
}

// A sentence saved from the video page (#470) keeps its line's time; a time
// is refused in a book without a video.
func TestSentenceFromAVideoKeepsTheTime(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	importSchemeCedict(t, sqlDB)
	nihao := lexID(t, sqlDB, "zh", "word", "你好")
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	var video, plain videoBook
	decodeJSON(t, importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "file",
		"videoName": "ep.webm", "videoMs": "8000"}, "ep.srt", []byte(videoSRT)), &video)
	decodeJSON(t, importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "paste"}, "p.txt",
		[]byte("你好。")), &plain)
	path := "/api/entries/" + strconv.FormatInt(nihao, 10) + "/sentences"
	src := func(book int64) map[string]any {
		return map[string]any{"bookId": book, "chapter": 0, "paragraph": 0, "start": 0, "end": 2, "time": 1000}
	}
	resp := doJSON(t, http.MethodPost, ts.URL, path, alice, map[string]any{"hanzi": "你好", "source": src(video.ID)})
	var s model.Sentence
	decodeJSON(t, resp, &s)
	if resp.StatusCode != http.StatusCreated || s.Source == nil || s.Source.Time == nil || *s.Source.Time != 1000 {
		t.Fatalf("POST from the video = %d %+v", resp.StatusCode, s.Source)
	}
	resp = doJSON(t, http.MethodPost, ts.URL, path, alice, map[string]any{"hanzi": "你好。", "source": src(plain.ID)})
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("a time in a plain text = %d, want 422", resp.StatusCode)
	}
}

// A video's second subtitle (#554): lines=1 reads a subtitle file in any language into its lines through the same
// import and stores nothing.
func TestImportSubtitleLines(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	zh := newWorkspace(t, ts.URL, alice, "zh", "")
	en := "1\n00:00:00,500 --> 00:00:02,500\n<b>Hello,</b> China!\n\n2\n00:00:03,000 --> 00:00:05,000\nI study Chinese.\n"
	r := importText(t, ts.URL, alice, map[string]string{"workspace": ws(zh), "kind": "file", "lines": "1"}, "ep.en.srt", []byte(en))
	var got struct {
		Format   string `json:"format"`
		Encoding string `json:"encoding"`
		Lines    []struct {
			Start int64  `json:"start"`
			End   int64  `json:"end"`
			Text  string `json:"text"`
		} `json:"lines"`
	}
	cache := r.Header.Get("Cache-Control")
	decodeJSON(t, r, &got)
	if r.StatusCode != 200 || got.Format != "srt" || got.Encoding != "UTF-8" || len(got.Lines) != 2 ||
		got.Lines[0].Text != "Hello, China!" || got.Lines[0].Start != 500 || got.Lines[1].End != 5000 {
		t.Fatalf("lines: %d %+v", r.StatusCode, got)
	}
	if cache != "no-store" {
		t.Errorf("Cache-Control %q", cache)
	}
	cases := []struct {
		name     string
		fields   map[string]string
		filename string
		content  string
		status   int
	}{
		{"a paste", map[string]string{"kind": "paste"}, "p.txt", en, 400},
		{"with a video", map[string]string{"videoName": "a.mp4", "videoMs": "1000"}, "a.srt", en, 400},
		{"with preview", map[string]string{"preview": "1"}, "a.srt", en, 400},
		{"another value", map[string]string{"lines": "yes"}, "a.srt", en, 400},
		{"a text file", nil, "a.txt", "Hello.", 415},
		{"no cue", nil, "a.vtt", "WEBVTT\n", 422},
	}
	for _, c := range cases {
		f := map[string]string{"workspace": ws(zh), "kind": "file", "lines": "1"}
		for k, v := range c.fields {
			f[k] = v
		}
		if r := importText(t, ts.URL, alice, f, c.filename, []byte(c.content)); r.StatusCode != c.status {
			t.Errorf("%s: %d, want %d", c.name, r.StatusCode, c.status)
		}
	}
	if list := getJSON(t, ts.URL, "/api/library/books", alice).([]any); len(list) != 0 {
		t.Errorf("stored %v", list)
	}
}
