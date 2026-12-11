package packs_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// sha256Hex is the SHA-256 of body as the manifest writes it.
func sha256Hex(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// speechPack writes a tiny Japanese speech pack (no real model: the import
// checks sizes and hashes only), with the nine dictionary files.
func speechPack(t *testing.T) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	type file struct{ name, role, voice, body string }
	files := []file{
		{"model_quantized.onnx", "model", "", "not a model"},
		{"jf_alpha.bin", "voice", "female", "female voice"},
		{"jm_kumo.bin", "voice", "male", "male voice"},
		{"tokenizer.json", "tokenizer", "", `{"model":{"vocab":{}}}`},
		{"LICENSE", "licence", "", "Apache License 2.0 (test stand-in)\n"},
	}
	for _, d := range pack.SpeechDictFiles {
		files = append(files, file{pack.SpeechDictDir + "/" + d, "g2p-dict", "", "dictionary part " + d})
	}
	var list []pack.File
	for _, f := range files {
		path := filepath.Join(dir, filepath.FromSlash(f.name))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(f.body), 0o644); err != nil {
			t.Fatal(err)
		}
		list = append(list, pack.File{Name: f.name, Role: f.role, Voice: f.voice, Bytes: int64(len(f.body)), SHA256: sha256Hex(f.body)})
	}
	m := pack.Manifest{ID: "kokoro-ja", Name: "Kokoro Japanese voice", Version: "1.0", Type: pack.TypeSpeech, Language: "ja",
		License: "Apache-2.0 AND BSD-3-Clause", Attribution: "Qinqin test fixtures", Notice: "A notice.", Format: pack.FormatKokoroONNX, Files: list}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	return p
}

// editSpeechFiles rewrites the manifest's file list of the pack in dir.
func editSpeechFiles(edit func(dir string, files []pack.File) []pack.File) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		path := filepath.Join(dir, "manifest.json")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var m pack.Manifest
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		m.Files = edit(dir, m.Files)
		out, _ := json.Marshal(m)
		if err := os.WriteFile(path, out, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// writeSpeechFile writes a pack file and states it in the manifest
// (replacing the entry of that name, or adding one of role).
func writeSpeechFile(name, role, body string) func(t *testing.T, dir string) {
	return editSpeechFiles(func(dir string, files []pack.File) []pack.File {
		os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(body), 0o644)
		for i := range files {
			if files[i].Name == name {
				files[i].Bytes, files[i].SHA256 = int64(len(body)), sha256Hex(body)
				return files
			}
		}
		return append(files, pack.File{Name: name, Role: role, Bytes: int64(len(body)), SHA256: sha256Hex(body)})
	})
}

// withoutDict drops the g2p-dict files from the manifest (a zh pack has none).
var withoutDict = editSpeechFiles(func(_ string, files []pack.File) []pack.File {
	var out []pack.File
	for _, f := range files {
		if f.Role != pack.RoleG2PDict {
			out = append(out, f)
		}
	}
	return out
})

// A speech pack imports with its files kept under the speech store, lists,
// and its uninstall removes the files; without a store it is refused.
func TestSpeechPacks(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	store := filepath.Join(t.TempDir(), "packs", "speech")
	p := speechPack(t)
	if _, err := packs.Import(ctx, sqlDB, p); !errors.Is(err, packs.ErrNoSpeechStoreForTest) {
		t.Errorf("import without a store = %v", err)
	}
	line, err := packs.Import(ctx, sqlDB, p, packs.WithSpeechStore(store))
	if err != nil {
		t.Fatal(err)
	}
	if line != "14 files, 329 bytes" {
		t.Errorf("summary %q", line)
	}
	if _, err := os.Stat(filepath.Join(store, "kokoro-ja", "1.0", "naist-jdic", "dict.words")); err != nil {
		t.Errorf("the dictionary was not kept: %v", err)
	}
	got, err := packs.Find(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja")
	if err != nil || got.Language != "ja" || got.Name != "Kokoro Japanese voice" || got.License != "Apache-2.0 AND BSD-3-Clause" {
		t.Errorf("Find = %+v, %v", got, err)
	}
	texts, err := packs.Texts(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja")
	if err != nil || len(texts) != 1 || texts[0].Name != "LICENSE" {
		t.Errorf("licence texts %+v, %v", texts, err)
	}
	if err := packs.Uninstall(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja"); !errors.Is(err, packs.ErrNoSpeechStoreForTest) {
		t.Errorf("uninstall without a store = %v", err)
	}
	if err := packs.Uninstall(ctx, sqlDB, pack.TypeSpeech, "kokoro-ja", packs.WithSpeechStore(store)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store, "kokoro-ja")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("files after the uninstall: %v", err)
	}
	if list, _ := packs.List(ctx, sqlDB); len(list) != 0 {
		t.Errorf("list after the uninstall %+v", list)
	}
}

// The speech store is <data>/packs/speech, where installed packs are kept by
// type.
func TestSpeechStoreIsUnderPacks(t *testing.T) {
	if got := packs.SpeechStore("/data"); got != filepath.Join("/data", "packs", "speech") {
		t.Errorf("SpeechStore = %q", got)
	}
}
