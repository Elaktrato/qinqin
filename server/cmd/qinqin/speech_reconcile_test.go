package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/config"
	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/speech"
	"qinqin/internal/speechpack"
)

// At start, a speech pack whose files are gone (a restored backup leaves
// packs/speech/ out) is marked files-missing, without any fetch: the step
// has no fetcher at all and the pack stays as the backup left it until an
// administrator reinstalls it. Clip files without a row and rows without a
// file go, and the one clip cache gets QINQIN_SPEECH_CACHE_MB.
func TestReconcileSpeechAtStart(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	data := t.TempDir()

	// A tiny zh speech pack, installed, then its folder removed.
	src := t.TempDir()
	var files []pack.File
	for _, f := range []struct{ name, role, voice, body string }{
		{"model_quantized.onnx", "model", "", "not a model"},
		{"zf_001.bin", "voice", "female", "female voice"},
		{"zm_010.bin", "voice", "male", "male voice"},
		{"tokenizer.json", "tokenizer", "", `{"model":{"vocab":{}}}`},
		{"LICENSE", "licence", "", "Apache License 2.0 (test)"},
	} {
		if err := os.WriteFile(filepath.Join(src, f.name), []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(f.body))
		files = append(files, pack.File{Name: f.name, Role: f.role, Voice: f.voice, Bytes: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])})
	}
	m := pack.Manifest{ID: "kokoro-zh", Name: "Kokoro Chinese voice", Version: "1", Type: pack.TypeSpeech, Language: "zh",
		License: "Apache-2.0", Attribution: "test", Format: pack.FormatKokoroONNX, Files: files}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(src, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := pack.LoadPack(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := speechpack.Import(ctx, sqlDB, p, packs.SpeechStore(data)); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(packs.SpeechStore(data)); err != nil {
		t.Fatal(err)
	}

	// A clip row whose file is gone and a file without a row.
	gone := strings.Repeat("a", 64)
	sha := strings.Repeat("0", 64)
	if _, err := sqlDB.Exec(`INSERT INTO speech_clips (key, bytes, seconds, model_sha, voice_sha, created_at, used_at) VALUES (?, 4, 1, ?, ?, 't', 't')`, gone, sha, sha); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(data, speech.CacheDir, "bb", strings.Repeat("b", 64)+".wav")
	if err := os.MkdirAll(filepath.Dir(orphan), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(orphan, []byte("RIFF"), 0o600); err != nil {
		t.Fatal(err)
	}

	var cfg config.Config
	cfg.Speech.CacheMB = 7
	in := &instance{cfg: cfg, data: data, db: sqlDB}
	in.reconcileSpeech(ctx)

	if st, err := speechpack.State(ctx, sqlDB, "kokoro-zh"); err != nil || st != speechpack.StateFilesMissing {
		t.Errorf("the pack's state: %q %v, want files-missing", st, err)
	}
	if _, err := os.Stat(packs.SpeechStore(data)); !os.IsNotExist(err) {
		t.Errorf("something put the pack's files back: %v", err)
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Errorf("the orphan clip stays: %v", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM speech_clips`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d rows, %v; want the row without a file dropped", n, err)
	}
	if in.speechCache == nil || in.speechCache.Cap != 7_000_000 || in.speechCache.Dir != filepath.Join(data, speech.CacheDir) {
		t.Errorf("the clip cache: %+v", in.speechCache)
	}
}
