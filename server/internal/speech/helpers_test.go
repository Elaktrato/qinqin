package speech

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/secretbox"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speechpack"
)

// contract reads a fixture of docs/contracts/speech/.
func contract(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "speech", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// testSealer is a sealer of a fixed test secret (cache.json's secretHex).
func testSealer(t *testing.T) *secretbox.Sealer {
	t.Helper()
	var fx struct {
		SecretHex string `json:"secretHex"`
	}
	contract(t, "cache.json", &fx)
	secret, err := hex.DecodeString(fx.SecretHex)
	if err != nil {
		t.Fatal(err)
	}
	return secretbox.NewSealer(secret)
}

// jaTokenizer is kokoro.json's ja vocab subset (the real ids), which
// covers the phonemes of 学校.
func jaTokenizer(t *testing.T) string {
	t.Helper()
	var fx struct {
		JaVocab map[string]int `json:"jaVocab"`
	}
	contract(t, "kokoro.json", &fx)
	return tokenizerJSON(t, fx.JaVocab)
}

// zhTokenizer gives every character the Chinese front end writes an id:
// ZH_MAP's values, the punctuation, R and the tone digits.
func zhTokenizer(t *testing.T) string {
	t.Helper()
	var fx struct {
		ZhMap       map[string]string `json:"zhMap"`
		Punctuation map[string]string `json:"punctuation"`
	}
	contract(t, "zh-g2p.json", &fx)
	chars := map[rune]bool{}
	for _, m := range []map[string]string{fx.ZhMap, fx.Punctuation} {
		for _, v := range m {
			for _, r := range v {
				chars[r] = true
			}
		}
	}
	for _, r := range "R12345" {
		chars[r] = true
	}
	var list []string
	for r := range chars {
		list = append(list, string(r))
	}
	sort.Strings(list)
	vocab := map[string]int{"$": 0}
	for i, c := range list {
		vocab[c] = i + 1
	}
	return tokenizerJSON(t, vocab)
}

func tokenizerJSON(t *testing.T, vocab map[string]int) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"model": map[string]any{"vocab": vocab}})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// installPack installs a tiny speech pack of lang (no real model: the fake
// engines never read one) into dataDir's speech store.
func installPack(t *testing.T, sqlDB *sql.DB, dataDir, lang string) {
	t.Helper()
	type file struct{ name, role, voice, body string }
	files := []file{
		{"model_quantized.onnx", "model", "", "not a model (" + lang + ")"},
		{"female.bin", "voice", "female", "female voice (" + lang + ")"},
		{"male.bin", "voice", "male", "male voice (" + lang + ")"},
		{"LICENSE", "licence", "", "Apache License 2.0 (test)"},
	}
	if lang == "ja" {
		files = append(files, file{"tokenizer.json", "tokenizer", "", jaTokenizer(t)})
		for _, name := range pack.SpeechDictFiles {
			files = append(files, file{pack.SpeechDictDir + "/" + name, "g2p-dict", "", "dict " + name})
		}
	} else {
		files = append(files, file{"tokenizer.json", "tokenizer", "", zhTokenizer(t)})
	}
	dir := t.TempDir()
	var list []pack.File
	for _, f := range files {
		path := filepath.Join(dir, filepath.FromSlash(f.name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(f.body))
		list = append(list, pack.File{Name: f.name, Role: f.role, Voice: f.voice, Bytes: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])})
	}
	licence := "Apache-2.0"
	if lang == "ja" {
		licence = "Apache-2.0 AND BSD-3-Clause"
	}
	m := pack.Manifest{ID: "kokoro-" + lang, Name: "Kokoro " + lang, Version: "1", Type: pack.TypeSpeech, Language: lang,
		License: licence, Attribution: "qinqin test fixtures", Format: pack.FormatKokoroONNX, Files: list}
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

// fakeEngine is an in-process Engine: a 0.5 s cosine for every synthesis
// (no silence to trim), the NJD lines of 学校 for every text.
type fakeEngine struct {
	mu      sync.Mutex
	synths  int
	ids     [][]int
	njds    []string
	nan     int           // the first nan syntheses answer only NaN
	err     error         // every synthesis fails with it
	block   chan struct{} // when set, a synthesis waits for it to close
	started chan struct{} // when set, gets a value as each synthesis starts
	// njdBlock, when set, makes an njd wait for it to close (or its ctx).
	njdBlock chan struct{}
	off      bool
	// noPiper: the engine has no espeak-ng (no Piper voice is served).
	noPiper bool
	// phonemized are the texts of the phonemize calls, vits the Piper
	// packs (their model's name) of the Piper syntheses.
	phonemized []string
	vits       []string
}

func (f *fakeEngine) Piper() bool { return !f.off && !f.noPiper }

// Phonemize answers a clause per sentence (the text cut after each '.'),
// read as its lowercase ASCII letters and spaces.
func (f *fakeEngine) Phonemize(ctx context.Context, lang string, pk engine.Pack, voice, text string) ([]engine.Clause, error) {
	f.mu.Lock()
	f.phonemized = append(f.phonemized, text)
	f.mu.Unlock()
	var out []engine.Clause
	for _, part := range strings.SplitAfter(text, ".") {
		var b strings.Builder
		for _, r := range strings.ToLower(part) {
			if r >= 'a' && r <= 'z' || r == ' ' {
				b.WriteRune(r)
			}
		}
		if strings.TrimSpace(b.String()) == "" && !strings.HasSuffix(part, ".") {
			continue
		}
		term := ""
		if strings.HasSuffix(part, ".") {
			term = "."
		}
		out = append(out, engine.Clause{Phonemes: strings.TrimSpace(b.String()), Terminator: term, Sentence: true})
	}
	return out, nil
}

// SynthVITS answers a 0.5 s cosine at 22.05 kHz.
func (f *fakeEngine) SynthVITS(ctx context.Context, lang string, pk engine.Pack, ids []int, scales [3]float64) (engine.Samples, error) {
	f.mu.Lock()
	f.synths++
	f.ids = append(f.ids, append([]int(nil), ids...))
	f.vits = append(f.vits, pk.Vits)
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return engine.Samples{}, err
	}
	out := make([]float32, 11025)
	for i := range out {
		out[i] = float32(0.5 * math.Cos(2*math.Pi*220*float64(i)/22050))
	}
	return engine.Samples{Values: out}, nil
}

func (f *fakeEngine) Available() bool { return !f.off }

func (f *fakeEngine) Synth(ctx context.Context, lang string, pk engine.Pack, voice string, ids []int, speed float64) (engine.Samples, error) {
	f.mu.Lock()
	f.synths++
	n := f.synths
	f.ids = append(f.ids, append([]int(nil), ids...))
	block, started, err := f.block, f.started, f.err
	f.mu.Unlock()
	if started != nil {
		started <- struct{}{}
	}
	if block != nil {
		<-block
	}
	if err != nil {
		return engine.Samples{}, err
	}
	out := make([]float32, 12000)
	for i := range out {
		if n <= f.nan {
			out[i] = float32(math.NaN())
			continue
		}
		out[i] = float32(0.5 * math.Cos(2*math.Pi*220*float64(i)/24000))
	}
	return engine.Samples{Values: out}, nil
}

func (f *fakeEngine) NJD(ctx context.Context, lang string, pk engine.Pack, text string) ([]string, error) {
	f.mu.Lock()
	f.njds = append(f.njds, text)
	block := f.njdBlock
	f.mu.Unlock()
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return []string{"学校,名詞,一般,*,*,*,*,学校,ガッコウ,ガッコー,0/4,C2,-1"}, nil
}

func (f *fakeEngine) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.synths
}

// piperConfig is a tiny Piper config: espeak voice, the id map of the
// letters a-z (14..39 after Piper's specials), space and '.', and scales.
func piperConfig(voice string) string {
	ids := map[string][]int{"_": {0}, "^": {1}, "$": {2}, " ": {3}, ".": {10}}
	for i, r := range "abcdefghijklmnopqrstuvwxyz" {
		ids[string(r)] = []int{14 + i}
	}
	raw, _ := json.Marshal(map[string]any{"audio": map[string]any{"sample_rate": 22050}, "espeak": map[string]any{"voice": voice},
		"phoneme_type": "espeak", "num_speakers": 1, "phoneme_id_map": ids,
		"inference": map[string]any{"noise_scale": 0.5, "length_scale": 1, "noise_w": 0.333}})
	return string(raw)
}

// installPiperPack installs a tiny Piper voice id of lang speaking voice
// (no real model).
func installPiperPack(t *testing.T, sqlDB *sql.DB, dataDir, id, lang, voice string) {
	t.Helper()
	espeak := map[string]string{"de": "de", "en": "en-gb-x-rp"}[lang]
	files := []struct{ name, role, voice, body string }{
		{id + ".onnx", "model", voice, "not a model (" + id + ")"},
		{id + ".onnx.json", "config", "", piperConfig(espeak)},
		{"ATTRIBUTION-MODEL_CARD.md", "licence", "", "model card (test)"},
	}
	dir := t.TempDir()
	var list []pack.File
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f.name), []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(f.body))
		list = append(list, pack.File{Name: f.name, Role: f.role, Voice: f.voice, Bytes: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])})
	}
	m := pack.Manifest{ID: id, Name: "Piper " + id, Version: "1", Type: pack.TypeSpeech, Language: lang,
		License: "CC0-1.0", Attribution: "qinqin test fixtures", Format: pack.FormatPiperONNX, Files: list}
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

// fixture is a service on a fresh database with both packs installed.
type fixture struct {
	db      *sql.DB
	dbPath  string
	dataDir string
	eng     *fakeEngine
	svc     *Service
	logs    *logLines
}

// logLines collects log lines.
type logLines struct {
	mu    sync.Mutex
	lines []string
}

func (l *logLines) logf(format string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, a...))
}

func (l *logLines) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

func newFixture(t *testing.T, lim Limits) *fixture {
	t.Helper()
	sqlDB, path := dbtest.OpenPath(t)
	f := &fixture{db: sqlDB, dbPath: path, dataDir: t.TempDir(), eng: &fakeEngine{}, logs: &logLines{}}
	installPack(t, sqlDB, f.dataDir, "zh")
	installPack(t, sqlDB, f.dataDir, "ja")
	f.svc = NewService(Options{DB: sqlDB, DataDir: f.dataDir, Engine: f.eng, Sealer: testSealer(t), Limits: lim, Logf: f.logs.logf})
	return f
}

func str(s string) *string { return &s }
func id64(n int64) *int64  { return &n }

// rows is the number of speech_clips rows.
func (f *fixture) rows(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM speech_clips`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
