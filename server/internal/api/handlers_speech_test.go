package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/backup"
	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/secheaders"
	"qinqin/internal/secretbox"
	"qinqin/internal/speech"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speechpack"
)

// The natural voice's routes (docs/contracts/speech/api.json, task C7).

const speechContractPath = "../../../docs/contracts/speech/"

// speechAPIContract is the part of api.json these tests compare with.
type speechAPIContract struct {
	Limits struct {
		MaxTextRunes int `json:"maxTextRunes"`
		MaxBodyBytes int `json:"maxBodyBytes"`
	} `json:"limits"`
	Status struct {
		Keys         []string `json:"keys"`
		LanguageKeys []string `json:"languageKeys"`
		PackKeys     []string `json:"packKeys"`
		Answers      []struct {
			Name   string          `json:"name"`
			Answer json.RawMessage `json:"answer"`
		} `json:"answers"`
	} `json:"status"`
	Speak struct {
		AnswerKeys  []string `json:"answerKeys"`
		ClipPattern string   `json:"clipPattern"`
		Valid       []struct {
			Name   string         `json:"name"`
			Body   map[string]any `json:"body"`
			Answer *struct {
				Clip    string  `json:"clip"`
				Seconds float64 `json:"seconds"`
			} `json:"answer"`
		} `json:"valid"`
		Invalid []struct {
			Name   string         `json:"name"`
			Body   map[string]any `json:"body"`
			Status int            `json:"status"`
			Error  string         `json:"error"`
		} `json:"invalid"`
	} `json:"speak"`
	Clip struct {
		KeyPattern string            `json:"keyPattern"`
		Headers    map[string]string `json:"headers"`
		Invalid    []struct {
			Name   string `json:"name"`
			Path   string `json:"path"`
			Status int    `json:"status"`
			Error  string `json:"error"`
		} `json:"invalid"`
	} `json:"clip"`
}

func readSpeechContract(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(speechContractPath + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// speechFakeEngine is a detected engine in process: a 0.5 s cosine for
// every synthesis (api.json: "seconds 0.5 is the fake engine's sine"; no
// silence to trim) and the NJD lines of 学校 for every text. It keeps
// nothing of what it is sent.
type speechFakeEngine struct {
	mu     sync.Mutex
	synths int
}

func (e *speechFakeEngine) Status() engine.Status {
	return engine.Status{Available: true, Protocol: 2, ORTVersion: "1.24.1", JPreprocess: "0.17.0", Espeak: "1.52.0"}
}
func (e *speechFakeEngine) Running(string) bool { return false }
func (e *speechFakeEngine) Available() bool     { return true }

func (e *speechFakeEngine) Synth(ctx context.Context, lang string, pk engine.Pack, voice string, ids []int, speed float64) (engine.Samples, error) {
	e.mu.Lock()
	e.synths++
	e.mu.Unlock()
	out := make([]float32, 12000)
	for i := range out {
		out[i] = float32(0.5 * math.Cos(2*math.Pi*220*float64(i)/24000))
	}
	return engine.Samples{Values: out}, nil
}

func (e *speechFakeEngine) NJD(ctx context.Context, lang string, pk engine.Pack, text string) ([]string, error) {
	return []string{"学校,名詞,一般,*,*,*,*,学校,ガッコウ,ガッコー,0/4,C2,-1"}, nil
}

func (e *speechFakeEngine) Piper() bool { return true }

func (e *speechFakeEngine) Phonemize(ctx context.Context, lang string, pk engine.Pack, voice, text string) ([]engine.Clause, error) {
	return []engine.Clause{{Phonemes: "hˈʊnt", Sentence: true}}, nil
}

// SynthVITS answers a 0.5 s cosine at 22.05 kHz.
func (e *speechFakeEngine) SynthVITS(ctx context.Context, lang string, pk engine.Pack, ids []int, scales [3]float64) (engine.Samples, error) {
	e.mu.Lock()
	e.synths++
	e.mu.Unlock()
	out := make([]float32, 11025)
	for i := range out {
		out[i] = float32(0.5 * math.Cos(2*math.Pi*220*float64(i)/22050))
	}
	return engine.Samples{Values: out}, nil
}

func (e *speechFakeEngine) count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.synths
}

// speechTestSealer is the sealer of cache.json's test secret.
func speechTestSealer(t *testing.T) *secretbox.Sealer {
	t.Helper()
	var fx struct {
		SecretHex string `json:"secretHex"`
	}
	readSpeechContract(t, "cache.json", &fx)
	secret, err := hex.DecodeString(fx.SecretHex)
	if err != nil {
		t.Fatal(err)
	}
	return secretbox.NewSealer(secret)
}

// speechTokenizer is a tokenizer.json whose vocab gives every character the
// front ends write an id: kokoro.json's Japanese subset, and for Chinese
// ZH_MAP's values, the punctuation, R and the tone digits (zh-g2p.json).
func speechTokenizer(t *testing.T, lang string) string {
	t.Helper()
	vocab := map[string]int{"$": 0}
	if lang == "ja" {
		var fx struct {
			JaVocab map[string]int `json:"jaVocab"`
		}
		readSpeechContract(t, "kokoro.json", &fx)
		vocab = fx.JaVocab
	} else {
		var fx struct {
			ZhMap       map[string]string `json:"zhMap"`
			Punctuation map[string]string `json:"punctuation"`
		}
		readSpeechContract(t, "zh-g2p.json", &fx)
		chars := map[string]bool{}
		for _, m := range []map[string]string{fx.ZhMap, fx.Punctuation} {
			for _, v := range m {
				for _, r := range v {
					chars[string(r)] = true
				}
			}
		}
		for _, r := range "R12345" {
			chars[string(r)] = true
		}
		var list []string
		for c := range chars {
			list = append(list, c)
		}
		sort.Strings(list)
		for i, c := range list {
			vocab[c] = i + 1
		}
	}
	raw, err := json.Marshal(map[string]any{"model": map[string]any{"vocab": vocab}})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// installSpeechPack installs a tiny speech pack of lang (no real model: the
// fake engine reads none) under the contract's id, version, licence and
// attribution, so GET /api/speech answers api.json's answer exactly.
func installSpeechPack(t *testing.T, sqlDB *sql.DB, dataDir, lang string) {
	t.Helper()
	type file struct{ name, role, voice, body string }
	files := []file{
		{"model_quantized.onnx", "model", "", "not a model (" + lang + ")"},
		{"female.bin", "voice", "female", "female voice (" + lang + ")"},
		{"male.bin", "voice", "male", "male voice (" + lang + ")"},
		{"tokenizer.json", "tokenizer", "", speechTokenizer(t, lang)},
		{"LICENSE", "licence", "", "Apache License 2.0 (test)"},
	}
	m := pack.Manifest{ID: "kokoro-zh", Name: "Kokoro Chinese voice", Version: "1.1-zh-6cc0f0d2", Type: pack.TypeSpeech, Language: "zh",
		License: "Apache-2.0", Attribution: "Kokoro-82M v1.1-zh by hexgrad (ONNX: onnx-community); Chinese data by LongMaoData", Format: pack.FormatKokoroONNX}
	if lang == "ja" {
		for _, name := range pack.SpeechDictFiles {
			files = append(files, file{pack.SpeechDictDir + "/" + name, "g2p-dict", "", "dict " + name})
		}
		m = pack.Manifest{ID: "kokoro-ja", Name: "Kokoro Japanese voice", Version: "1.0-1939ad2a", Type: pack.TypeSpeech, Language: "ja",
			License: "Apache-2.0 AND BSD-3-Clause", Attribution: "Kokoro-82M v1.0 by hexgrad (ONNX: onnx-community); naist-jdic (NAIST) via jpreprocess", Format: pack.FormatKokoroONNX}
	}
	dir := t.TempDir()
	for _, f := range files {
		path := filepath.Join(dir, filepath.FromSlash(f.name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(f.body))
		m.Files = append(m.Files, pack.File{Name: f.name, Role: f.role, Voice: f.voice, Bytes: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])})
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := speechpack.Import(context.Background(), sqlDB, p, packs.SpeechStore(dataDir)); err != nil {
		t.Fatal(err)
	}
}

// voiceEnv is a server with the natural voice: the fake engine (unless
// noEngine), the test secret, the one clip cache, both packs installed and
// the entry 学校 (xuéxiào) from a small CC-CEDICT.
type voiceEnv struct {
	url        string
	db         *sql.DB
	dataDir    string
	cache      *speech.Cache
	eng        *speechFakeEngine
	admin, ann string
	annID      int64
	entry      int64 // 学校
}

type voiceEnvOpts struct {
	noEngine, noSecret, noPacks bool
}

func newVoiceEnv(t *testing.T, o voiceEnvOpts) *voiceEnv {
	t.Helper()
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
	sqlDB := dbtest.Open(t)
	e := &voiceEnv{db: sqlDB, dataDir: t.TempDir(), eng: &speechFakeEngine{}}
	e.cache = speech.NewCache(sqlDB, e.dataDir, 0)
	opts := []api.Option{api.WithSpeechCache(e.cache)}
	if !o.noSecret {
		opts = append(opts, api.WithSecrets(speechTestSealer(t), nil))
	}
	if !o.noEngine {
		opts = append(opts, api.WithSpeechEngine(e.eng))
	}
	ts := newTestServer(sqlDB, api.New(sqlDB, e.dataDir, nil, opts...))
	t.Cleanup(ts.Close)
	e.url = ts.URL
	e.admin = registerUser(t, e.url, "admin", "")
	e.ann = registerUser(t, e.url, "ann", e.admin)
	e.annID = userID(t, sqlDB, "ann")
	lookupImport(t, sqlDB, pack.Manifest{ID: "cedict-speech", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "cedict"}, "dictionary.txt", "學校 学校 [xue2 xiao4] /school/\n")
	e.entry = lexID(t, sqlDB, "zh", "word", "学校")
	if !o.noPacks {
		installSpeechPack(t, sqlDB, e.dataDir, "ja")
		installSpeechPack(t, sqlDB, e.dataDir, "zh")
	}
	return e
}

// speechBody is a contract body with "$repeat:" expanded and entry id 1
// replaced by the seeded 学校's id.
func (e *voiceEnv) speechBody(t *testing.T, body map[string]any) string {
	t.Helper()
	out := map[string]any{}
	for k, v := range body {
		if s, ok := v.(string); ok && strings.HasPrefix(s, "$repeat:") {
			rest := strings.TrimPrefix(s, "$repeat:")
			i := strings.LastIndex(rest, ":")
			n, _ := strconv.Atoi(rest[i+1:])
			v = strings.Repeat(rest[:i], n)
		}
		if k == "entryId" && v == float64(1) {
			v = e.entry
		}
		out[k] = v
	}
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// speak POSTs body as token and answers the status, the error code and the
// clip answer.
func (e *voiceEnv) speak(t *testing.T, token, body string) (int, string, speakAnswer, http.Header) {
	t.Helper()
	resp := doRaw(t, http.MethodPost, e.url, "/api/speech", token, body)
	raw := readAll(t, resp)
	var a speakAnswer
	var er struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal([]byte(raw), &a)
	_ = json.Unmarshal([]byte(raw), &er)
	a.raw = raw
	return resp.StatusCode, er.Error, a, resp.Header
}

type speakAnswer struct {
	Clip    string  `json:"clip"`
	Seconds float64 `json:"seconds"`
	raw     string
}

func TestSpeechStatusContract(t *testing.T) {
	var c speechAPIContract
	readSpeechContract(t, "api.json", &c)
	answer := func(name string) json.RawMessage {
		for _, a := range c.Status.Answers {
			if a.Name == name {
				return a.Answer
			}
		}
		t.Fatalf("no answer %q", name)
		return nil
	}
	on, off := answer("both packs installed and switched on"), answer("switched off, or no engine, or no pack: nothing is offered")
	status := func(t *testing.T, e *voiceEnv, token string) (int, string) {
		t.Helper()
		resp := doRaw(t, http.MethodGet, e.url, "/api/speech", token, "")
		return resp.StatusCode, readAll(t, resp)
	}

	e := newVoiceEnv(t, voiceEnvOpts{})
	code, got := status(t, e, e.ann)
	if code != http.StatusOK || !sameJSONText(t, got, string(on)) {
		t.Errorf("both packs: %d %s, want %s", code, got, on)
	}
	var keys map[string]json.RawMessage
	json.Unmarshal([]byte(got), &keys)
	if len(keys) != len(c.Status.Keys) {
		t.Errorf("keys %v, want %v", keys, c.Status.Keys)
	}
	// A read token reads it; no session is 401.
	if code, _ := status(t, e, speechToken(t, e.db, e.annID, "read")); code != http.StatusOK {
		t.Errorf("a read token: %d", code)
	}
	if code, _ := status(t, e, ""); code != http.StatusUnauthorized {
		t.Errorf("no session: %d", code)
	}
	// The administrator's switch off.
	if r := doJSON(t, http.MethodPut, e.url, "/api/admin/speech", e.admin, map[string]any{"enabled": false}); r.StatusCode != http.StatusOK {
		t.Fatalf("switch off: %d %s", r.StatusCode, readAll(t, r))
	}
	if code, got := status(t, e, e.ann); code != http.StatusOK || !sameJSONText(t, got, string(off)) {
		t.Errorf("switched off: %d %s", code, got)
	}
	if code, er, _, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学校","voice":"female"}`); code != http.StatusNotFound || er != "speech_unavailable" {
		t.Errorf("speak while switched off: %d %s", code, er)
	}

	for name, o := range map[string]voiceEnvOpts{
		"no engine": {noEngine: true},
		"no secret": {noSecret: true},
		"no pack":   {noPacks: true},
	} {
		t.Run(name, func(t *testing.T) {
			e := newVoiceEnv(t, o)
			if code, got := status(t, e, e.ann); code != http.StatusOK || !sameJSONText(t, got, string(off)) {
				t.Errorf("%d %s, want %s", code, got, off)
			}
			if code, er, _, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学校","voice":"female"}`); code != http.StatusNotFound || er != "speech_unavailable" {
				t.Errorf("speak: %d %s", code, er)
			}
		})
	}

	// A pack whose files went missing (a restored backup): not offered.
	e2 := newVoiceEnv(t, voiceEnvOpts{})
	if err := os.RemoveAll(filepath.Join(packs.SpeechStore(e2.dataDir), "kokoro-zh")); err != nil {
		t.Fatal(err)
	}
	if marked, err := speechpack.Reconcile(context.Background(), e2.db, packs.SpeechStore(e2.dataDir)); err != nil || len(marked) != 1 {
		t.Fatalf("reconcile: %v %v", marked, err)
	}
	_, got = status(t, e2, e2.ann)
	if strings.Contains(got, `"zh"`) || !strings.Contains(got, `"ja"`) {
		t.Errorf("with the zh files missing: %s", got)
	}
	if code, er, _, _ := e2.speak(t, e2.ann, `{"lang":"zh","text":"学校","voice":"female"}`); code != http.StatusNotFound || er != "speech_unavailable" {
		t.Errorf("speak zh with its files missing: %d %s", code, er)
	}
}

// sameJSONText reports whether a and b are the same JSON value.
func sameJSONText(t *testing.T, a, b string) bool {
	t.Helper()
	var va, vb any
	if json.Unmarshal([]byte(a), &va) != nil || json.Unmarshal([]byte(b), &vb) != nil {
		return false
	}
	ja, _ := json.Marshal(va)
	jb, _ := json.Marshal(vb)
	return string(ja) == string(jb)
}

func speechToken(t *testing.T, sqlDB *sql.DB, user int64, scope string) string {
	t.Helper()
	tok, _, err := auth.CreateToken(context.Background(), sqlDB, user, auth.TokenRequest{Name: "speech " + scope, Scope: scope, ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestSpeakContract(t *testing.T) {
	var c speechAPIContract
	readSpeechContract(t, "api.json", &c)
	e := newVoiceEnv(t, voiceEnvOpts{})
	clipRe := regexp.MustCompile(c.Speak.ClipPattern)
	clips := map[string]string{}
	for _, v := range c.Speak.Valid {
		body := e.speechBody(t, v.Body)
		code, er, a, _ := e.speak(t, e.ann, body)
		if code != http.StatusOK {
			t.Errorf("%s: %d %s %s", v.Name, code, er, a.raw)
			continue
		}
		var keys map[string]json.RawMessage
		json.Unmarshal([]byte(a.raw), &keys)
		if len(keys) != len(c.Speak.AnswerKeys) || !clipRe.MatchString(a.Clip) {
			t.Errorf("%s: answer %s", v.Name, a.raw)
		}
		if v.Answer != nil && a.Seconds != v.Answer.Seconds {
			t.Errorf("%s: seconds %v, want %v", v.Name, a.Seconds, v.Answer.Seconds)
		}
		// The same body is the same clip.
		if _, _, again, _ := e.speak(t, e.ann, body); again.Clip != a.Clip {
			t.Errorf("%s: the same body gave %s, then %s", v.Name, a.Clip, again.Clip)
		}
		clips[v.Name] = a.Clip
	}
	// The entry reads its written form and first reading: the text's clip.
	if clips["a word with its card reading"] != clips["an entry id: the server reads the written form and the first reading"] {
		t.Errorf("the entry's clip %s, the text's %s", clips["an entry id: the server reads the written form and the first reading"], clips["a word with its card reading"])
	}
	// Another voice is another clip.
	_, _, male, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学校","reading":"xuéxiào","voice":"male"}`)
	if male.Clip == "" || male.Clip == clips["a word with its card reading"] {
		t.Errorf("the male voice gave %q", male.Clip)
	}
	for _, v := range c.Speak.Invalid {
		code, er, a, _ := e.speak(t, e.ann, e.speechBody(t, v.Body))
		if code != v.Status || er != v.Error {
			t.Errorf("%s: %d %s %s, want %d %s", v.Name, code, er, a.raw, v.Status, v.Error)
		}
	}
	// Over 4 KiB: 413 too_large. Malformed JSON: 400 bad_request.
	big := `{"lang":"ja","text":"` + strings.Repeat("あ", c.Limits.MaxBodyBytes) + `","voice":"female"}`
	if code, er, _, _ := e.speak(t, e.ann, big); code != http.StatusRequestEntityTooLarge || er != "too_large" {
		t.Errorf("a body over the cap: %d %s", code, er)
	}
	if code, er, _, _ := e.speak(t, e.ann, `{"lang":`); code != http.StatusBadRequest || er != "bad_request" {
		t.Errorf("malformed: %d %s", code, er)
	}
}

func TestSpeakAccess(t *testing.T) {
	e := newVoiceEnv(t, voiceEnvOpts{})
	body := `{"lang":"zh","text":"学校","reading":"xuéxiào","voice":"female"}`
	if code, er, _, _ := e.speak(t, "", body); code != http.StatusUnauthorized || er != "unauthorized" {
		t.Errorf("no session: %d %s", code, er)
	}
	for _, scope := range []string{"read", "write"} {
		if code, er, _, _ := e.speak(t, speechToken(t, e.db, e.annID, scope), body); code != http.StatusForbidden || er != "token_not_allowed" {
			t.Errorf("a %s token: %d %s", scope, code, er)
		}
	}
	code, _, a, _ := e.speak(t, e.ann, body)
	if code != http.StatusOK {
		t.Fatalf("a session: %d %s", code, a.raw)
	}
	// The clip: no session is 401; a read token may fetch it.
	if r := doRaw(t, http.MethodGet, e.url, a.Clip, "", ""); r.StatusCode != http.StatusUnauthorized {
		t.Errorf("the clip without a session: %d", r.StatusCode)
	}
	if r := doRaw(t, http.MethodGet, e.url, a.Clip, speechToken(t, e.db, e.annID, "read"), ""); r.StatusCode != http.StatusOK {
		t.Errorf("the clip with a read token: %d %s", r.StatusCode, readAll(t, r))
	}
}

func TestSpeechClipContract(t *testing.T) {
	var c speechAPIContract
	readSpeechContract(t, "api.json", &c)
	e := newVoiceEnv(t, voiceEnvOpts{})
	_, _, a, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学校","reading":"xuéxiào","voice":"female"}`)
	key := strings.TrimSuffix(strings.TrimPrefix(a.Clip, speech.ClipPrefix), ".wav")
	if !regexp.MustCompile(c.Clip.KeyPattern).MatchString(key) {
		t.Fatalf("clip %q", a.Clip)
	}
	get := func(path string, header ...string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, e.url+path, nil)
		req.Header.Set("Authorization", "Bearer "+e.ann)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}
	resp := get(a.Clip)
	wav, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !bytes.HasPrefix(wav, []byte("RIFF")) || len(wav) != 44+2*12000 {
		t.Fatalf("the clip: %d, %d bytes", resp.StatusCode, len(wav))
	}
	for name, want := range c.Clip.Headers {
		want = strings.ReplaceAll(want, "<key>", key)
		if got := resp.Header.Get(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	// If-None-Match with the ETag: 304. A range: 206.
	if r := get(a.Clip, "If-None-Match", `"`+key+`"`); r.StatusCode != http.StatusNotModified {
		t.Errorf("If-None-Match: %d", r.StatusCode)
	}
	r := get(a.Clip, "Range", "bytes=0-3")
	part, _ := io.ReadAll(r.Body)
	if r.StatusCode != http.StatusPartialContent || string(part) != "RIFF" || r.Header.Get("Content-Range") != "bytes 0-3/"+strconv.Itoa(len(wav)) {
		t.Errorf("Range: %d %q %q", r.StatusCode, part, r.Header.Get("Content-Range"))
	}
	if r := get(a.Clip, "Range", "bytes=99999999-"); r.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("a range outside the file: %d", r.StatusCode)
	}
	for _, v := range c.Clip.Invalid {
		r := get(v.Path)
		var er struct {
			Error string `json:"error"`
		}
		json.Unmarshal([]byte(readAll(t, r)), &er)
		if r.StatusCode != v.Status || er.Error != v.Error {
			t.Errorf("%s: %d %s, want %d %s", v.Name, r.StatusCode, er.Error, v.Status, v.Error)
		}
	}

	// One cache (decided for C7): the routes filled the cache serve hands
	// over, Server admin → Speech reports it, and emptying it there evicts
	// the clip: 404 speech_clip_gone, and a POST makes it again.
	if n, err := e.cache.Bytes(context.Background()); err != nil || n != int64(len(wav)) {
		t.Errorf("the cache serve passed holds %d bytes, %v; want %d", n, err, len(wav))
	}
	var admin struct {
		CacheBytes int64 `json:"cacheBytes"`
	}
	ar := doRaw(t, http.MethodGet, e.url, "/api/admin/speech", e.admin, "")
	json.Unmarshal([]byte(readAll(t, ar)), &admin)
	if admin.CacheBytes != int64(len(wav)) {
		t.Errorf("Server admin → Speech: %d bytes, want %d", admin.CacheBytes, len(wav))
	}
	if r := doRaw(t, http.MethodDelete, e.url, "/api/admin/speech/cache", e.admin, ""); r.StatusCode != http.StatusNoContent {
		t.Fatalf("empty the cache: %d", r.StatusCode)
	}
	gone := get(a.Clip)
	var er struct {
		Error string `json:"error"`
	}
	json.Unmarshal([]byte(readAll(t, gone)), &er)
	if gone.StatusCode != http.StatusNotFound || er.Error != "speech_clip_gone" {
		t.Errorf("an evicted clip: %d %s", gone.StatusCode, er.Error)
	}
	before := e.eng.count()
	if _, _, again, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学校","reading":"xuéxiào","voice":"female"}`); again.Clip != a.Clip || e.eng.count() != before+1 {
		t.Errorf("asked again: %s (%d syntheses, want %d)", again.Clip, e.eng.count(), before+1)
	}
	if r := get(a.Clip); r.StatusCode != http.StatusOK {
		t.Errorf("the clip made again: %d", r.StatusCode)
	}
}

// With an entry id the voice speaks what the caller sees on the entry page:
// their own patch of the written form and the readings, never another
// user's; another user's personal dictionary entry is 404, as on GET
// /api/entries/{id}.
func TestSpeakEntryAsTheCallerSeesIt(t *testing.T) {
	e := newVoiceEnv(t, voiceEnvOpts{})
	ben := registerUser(t, e.url, "ben", e.admin)
	byEntry := `{"lang":"zh","entryId":` + strconv.FormatInt(e.entry, 10) + `,"voice":"female"}`
	_, _, shared, _ := e.speak(t, ben, byEntry)
	if r := doRaw(t, http.MethodPut, e.url, "/api/entries/"+strconv.FormatInt(e.entry, 10), e.ann,
		`{"written":"学院","readings":[{"type":"pinyin","value":"xuéyuàn"}]}`); r.StatusCode != http.StatusOK {
		t.Fatalf("ann's patch: %d %s", r.StatusCode, readAll(t, r))
	}
	_, _, annEntry, _ := e.speak(t, e.ann, byEntry)
	_, _, annText, _ := e.speak(t, e.ann, `{"lang":"zh","text":"学院","reading":"xuéyuàn","voice":"female"}`)
	if annEntry.Clip == "" || annEntry.Clip != annText.Clip || annEntry.Clip == shared.Clip {
		t.Errorf("ann's entry %q, her patched text %q, the shared %q", annEntry.Clip, annText.Clip, shared.Clip)
	}
	if _, _, again, _ := e.speak(t, ben, byEntry); again.Clip != shared.Clip {
		t.Errorf("ben hears ann's patch: %q, want %q", again.Clip, shared.Clip)
	}

	// cat's personal dictionary (a Yomitan pack, Japanese).
	cat := registerUser(t, e.url, "cat", e.admin)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("language", "ja")
	part, _ := mw.CreateFormFile("pack", "dict.zip")
	part.Write(yomitanZip(t, nil))
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.url+"/api/account/dictionaries", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+cat)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("cat's import: %d %s", resp.StatusCode, b)
	}
	var private int64
	if err := e.db.QueryRow(`SELECT e.id FROM entries e JOIN senses s ON s.entry_id = e.id JOIN dictionaries d ON d.id = s.dictionary_id
		WHERE e.ext_key LIKE 'y:%猫又%' AND d.scope = 'personal' AND e.deleted_at IS NULL`).Scan(&private); err != nil {
		t.Fatal(err)
	}
	privateBody := `{"lang":"ja","entryId":` + strconv.FormatInt(private, 10) + `,"voice":"female"}`
	if code, er, a, _ := e.speak(t, e.ann, privateBody); code != http.StatusNotFound || er != "not_found" {
		t.Errorf("ann asks for cat's private entry: %d %s %s", code, er, a.raw)
	}
	if code, _, a, _ := e.speak(t, cat, privateBody); code != http.StatusOK {
		t.Errorf("cat asks for her own entry: %d %s", code, a.raw)
	}
}

// The text leaves no trace through the API either: no log line (the
// standard logger, which the API's request handling and the speech service
// write to), no answer, no header, no clip URL and no row holds it,
// whether the request succeeds or fails.
func TestSpeakLeavesNoTraceOfTheText(t *testing.T) {
	const marker = "PRIVACY-MARKER-語"
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	e := newVoiceEnv(t, voiceEnvOpts{})
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	var seen []string
	for _, body := range []string{
		`{"lang":"ja","text":` + q(marker) + `,"voice":"female"}`,
		`{"lang":"ja","text":` + q(marker) + `,"reading":` + q(marker) + `,"voice":"male"}`,
		`{"lang":"zh","text":` + q(marker) + `,"voice":"female"}`,
		`{"lang":"zh","text":` + q("学校") + `,"reading":` + q(marker) + `,"voice":"female"}`,
		`{"lang":"ja","text":` + q(strings.Repeat(marker, 20)) + `,"voice":"female"}`,
		`{"lang":` + q(marker) + `,"text":` + q(marker) + `,"voice":"female"}`,
		`{"lang":"zh","text":` + q(marker) + `,"voice":` + q(marker) + `}`,
		`{"lang":"zh","text":` + q(marker) + `,"voice":"female","` + marker + `":1}`,
		`{"lang":"zh","text":` + q(marker),
	} {
		code, er, a, h := e.speak(t, e.ann, body)
		seen = append(seen, strconv.Itoa(code)+" "+er+" "+a.raw+" "+a.Clip)
		for k, vs := range h {
			seen = append(seen, k+": "+strings.Join(vs, ","))
		}
		if a.Clip != "" {
			r := doRaw(t, http.MethodGet, e.url, a.Clip, e.ann, "")
			readAll(t, r)
			for k, vs := range r.Header {
				seen = append(seen, k+": "+strings.Join(vs, ","))
			}
		}
	}
	if !strings.Contains(strings.Join(seen, "\n"), "200 ") {
		t.Fatal("no request succeeded: the check is empty")
	}
	rows, err := e.db.Query(`SELECT key, bytes, seconds, model_sha, voice_sha, created_at, used_at FROM speech_clips`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var cols [7]string
		if err := rows.Scan(&cols[0], &cols[1], &cols[2], &cols[3], &cols[4], &cols[5], &cols[6]); err != nil {
			t.Fatal(err)
		}
		seen = append(seen, strings.Join(cols[:], "|"))
	}
	rows.Close()
	all := logs.String() + "\n" + strings.Join(seen, "\n")
	for _, needle := range []string{"PRIVACY-MARKER", "MARKER", "語"} {
		if strings.Contains(all, needle) {
			t.Errorf("%q is in a log line, an answer, a header or a row:\n%s", needle, all)
		}
	}
	err = filepath.WalkDir(e.dataDir, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.Contains(p, "MARKER") {
			t.Errorf("a file is named after the text: %s", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The content security policy is not touched by the natural voice: no
// engine runs in the browser.
func TestSpeechLeavesTheAppPolicyAlone(t *testing.T) {
	p := secheaders.AppPolicy(nil)
	if strings.Contains(p, "wasm-unsafe-eval") || strings.Contains(p, "unsafe-eval") {
		t.Errorf("AppPolicy allows eval: %s", p)
	}
}

// The backup leaves out the speech packs' folder, which is packs.SpeechStore.
func TestBackupSkipsTheSpeechStore(t *testing.T) {
	data := t.TempDir()
	if got := filepath.Join(data, "packs", backup.SpeechPacksDir); got != packs.SpeechStore(data) {
		t.Errorf("backup skips %s, the speech packs are in %s", got, packs.SpeechStore(data))
	}
	if got := filepath.Join(data, speech.CacheDir); got != speech.NewCache(nil, data, 0).Dir {
		t.Errorf("the clip cache is in %s", got)
	}
}
