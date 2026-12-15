package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/api"
	"qinqin/internal/journal"
)

// recognizeForm posts one photo to POST /api/recognize.
func (e journalEnv) recognize(t *testing.T, token string, ws int64, file []byte, engine, layout string) (*http.Response, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("workspace", strconv.FormatInt(ws, 10))
	mw.WriteField("engine", engine)
	if layout != "" {
		mw.WriteField("layout", layout)
	}
	fw, _ := mw.CreateFormFile("file", "sign.jpg")
	fw.Write(file)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+"/api/recognize", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

// dataFiles lists every file the server wrote under its data directory.
func dataFiles(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	return files
}

func TestRecognizeOffline(t *testing.T) {
	ocr := newOCR()
	ocr.text = "禁止 吸 烟\n\n出口\n"
	e := newJournalEnvOpts(t, ai.Fake{}, true, api.WithOCR(ocr))
	before := len(dataFiles(t, e.dataDir))
	resp, out := e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "offline", "")
	if resp.StatusCode != 200 || out["text"] != "禁止吸烟\n出口" || out["engine"] != "offline" || out["model"] != "" ||
		out["unreadable"] != false || out["truncated"] != false || len(out) != 5 {
		t.Fatalf("offline: %d %v", resp.StatusCode, out)
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control %q", resp.Header.Get("Cache-Control"))
	}
	if got := ocr.last.Load(); got != "chi_sim+chi_tra" {
		t.Errorf("models %v", got)
	}
	// The photo is never kept: no file in the data directory, no journal photo row.
	if after := len(dataFiles(t, e.dataDir)); after != before {
		t.Errorf("%d files written by a read", after-before)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM journal_photos`).Scan(&n)
	if n != 0 {
		t.Errorf("%d journal photos stored by a read", n)
	}

	ocr.text = "  \n "
	if _, out = e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "offline", ""); out["unreadable"] != true || out["text"] != "" {
		t.Errorf("empty read: %v", out)
	}
}

func TestRecognizeAI(t *testing.T) {
	ocr := newOCR()
	e := newJournalEnvOpts(t, ai.Fake{}, true, api.WithOCR(ocr))
	resp, out := e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "ai", "")
	if resp.StatusCode != 200 || out["text"] != "fake transcription" || out["engine"] != "ai" || out["model"] == "" {
		t.Fatalf("ai: %d %v", resp.StatusCode, out)
	}
	if ocr.calls.Load() != 0 {
		t.Fatal("the ai engine must not run offline OCR")
	}
	// No key: no silent fallback to the offline engine.
	e = newJournalEnvOpts(t, ai.Fake{}, false, api.WithOCR(ocr))
	if resp, out = e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "ai", ""); resp.StatusCode != 409 || out["error"] != "no_key" {
		t.Fatalf("no key: %d %v", resp.StatusCode, out)
	}
	if ocr.calls.Load() != 0 {
		t.Fatal("no silent fallback to offline OCR")
	}
}

func TestRecognizeRefusals(t *testing.T) {
	ocr := newOCR()
	ocr.langs["jpn_vert"] = true
	e := newJournalEnvOpts(t, ai.Fake{}, true, api.WithOCR(ocr))
	jpg := testJPEG(t, 40, 30)
	ja := createWorkspace(t, e.url, e.token, "ja", "")
	for _, c := range []struct {
		name           string
		token          string
		ws             int64
		file           []byte
		engine, layout string
		status         int
		code           string
	}{
		{"anonymous", "", e.ws, jpg, "offline", "", 401, ""},
		{"unknown engine", e.token, e.ws, jpg, "telepathy", "", 400, "bad_request"},
		{"vertical Chinese", e.token, e.ws, jpg, "offline", "vertical", 400, "bad_request"},
		{"vertical by AI", e.token, ja, jpg, "ai", "vertical", 400, "bad_request"},
		{"not a picture", e.token, e.ws, []byte("hello, this is text"), "offline", "", 415, "unsupported_image"},
		{"a broken picture", e.token, e.ws, append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 64)...), "offline", "", 415, "unsupported_image"},
		{"too large", e.token, e.ws, append(jpg, make([]byte, 10<<20)...), "offline", "", 413, "photo_too_large"},
		{"unknown workspace", e.token, 999999, jpg, "offline", "", 404, "workspace_not_found"},
	} {
		resp, out := e.recognize(t, c.token, c.ws, c.file, c.engine, c.layout)
		if resp.StatusCode != c.status || (c.code != "" && out["error"] != c.code) {
			t.Errorf("%s: %d %v, want %d %s", c.name, resp.StatusCode, out, c.status, c.code)
		}
	}
	// Another user's workspace is 404, like one that does not exist.
	other := registerUser(t, e.url, "mallory", e.token)
	if resp, _ := e.recognize(t, other, e.ws, jpg, "offline", ""); resp.StatusCode != 404 {
		t.Errorf("foreign workspace: %d", resp.StatusCode)
	}
	// Vertical Japanese reads with jpn_vert alone.
	if resp, _ := e.recognize(t, e.token, ja, jpg, "offline", "vertical"); resp.StatusCode != 200 || ocr.last.Load() != "jpn_vert" {
		t.Errorf("vertical: %d %v", resp.StatusCode, ocr.last.Load())
	}
	// The broken picture and the refusals before it ran no read.
	if ocr.calls.Load() != 1 {
		t.Errorf("OCR ran %d times", ocr.calls.Load())
	}
}

func TestRecognizeOfflineErrors(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true) // no OCR configured
	if resp, out := e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "offline", ""); resp.StatusCode != 409 || out["error"] != "ocr_unavailable" {
		t.Fatalf("no OCR: %d %v", resp.StatusCode, out)
	}
	ocr := newOCR()
	e = newJournalEnvOpts(t, ai.Fake{}, true, api.WithOCR(ocr))
	ko := createWorkspace(t, e.url, e.token, "ko", "")
	if resp, out := e.recognize(t, e.token, ko, testJPEG(t, 40, 30), "offline", ""); resp.StatusCode != 409 || out["error"] != "ocr_language_missing" {
		t.Fatalf("ko: %d %v", resp.StatusCode, out)
	}
	ocr.err = journal.ErrOCRBusy
	if resp, _ := e.recognize(t, e.token, e.ws, testJPEG(t, 40, 30), "offline", ""); resp.StatusCode != 503 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("busy: %d", resp.StatusCode)
	}
}

// Offline reads share the journal's hourly limit (#467: a lookup read counts
// against the per-person OCR limit); a read that was refused before it ran
// (busy) is given back.
func TestRecognizeSharesTheOfflineLimit(t *testing.T) {
	ocr := newOCR()
	e := newJournalEnvOpts(t, ai.Fake{}, false, api.WithOCR(ocr))
	photo := e.uploadOK(t, e.token, e.ws)
	for i := 0; i < 59; i++ {
		if status, _ := e.transcribe(t, e.token, e.ws, photo, "offline"); status != 200 {
			t.Fatalf("journal read %d: %d", i, status)
		}
	}
	jpg := testJPEG(t, 40, 30)
	if resp, _ := e.recognize(t, e.token, e.ws, jpg, "offline", ""); resp.StatusCode != 200 {
		t.Fatalf("60th read: %d", resp.StatusCode)
	}
	resp, out := e.recognize(t, e.token, e.ws, jpg, "offline", "")
	if resp.StatusCode != 429 || out["error"] != "rate_limited" || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("61st read: %d %v", resp.StatusCode, out)
	}
	if status, _ := e.transcribe(t, e.token, e.ws, photo, "offline"); status != 429 {
		t.Fatalf("the journal after 60 reads: %d", status)
	}
}

func TestRecognizeCapabilities(t *testing.T) {
	e := newJournalEnvOpts(t, ai.Fake{}, true, api.WithOCR(newOCR()))
	ja := createWorkspace(t, e.url, e.token, "ja", "")
	var c struct {
		AI  map[string]any `json:"ai"`
		OCR struct {
			Available     bool   `json:"available"`
			LanguageReady bool   `json:"languageReady"`
			VerticalReady bool   `json:"verticalReady"`
			Language      string `json:"language"`
		} `json:"ocr"`
	}
	decodeJSON(t, doJSON(t, http.MethodGet, e.url, "/api/recognize?workspace="+strconv.FormatInt(ja, 10), e.token, nil), &c)
	if !c.OCR.Available || !c.OCR.LanguageReady || c.OCR.VerticalReady || c.OCR.Language != "ja" || c.AI == nil {
		t.Errorf("ja: %+v", c)
	}
	if resp := doJSON(t, http.MethodGet, e.url, "/api/recognize?workspace=x", e.token, nil); resp.StatusCode != 400 {
		t.Errorf("bad workspace: %d", resp.StatusCode)
	}
	if resp := doJSON(t, http.MethodGet, e.url, "/api/recognize?workspace=999999", e.token, nil); resp.StatusCode != 404 {
		t.Errorf("unknown workspace: %d", resp.StatusCode)
	}
}
