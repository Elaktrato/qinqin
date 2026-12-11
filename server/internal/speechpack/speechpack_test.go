package speechpack_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/speechpack"
)

// file is one pack file and its role.
type file struct{ name, role, voice, body string }

// zhFiles are the files of a tiny Chinese speech pack (no real model: the
// import checks sizes and hashes, it never reads a model).
var zhFiles = []file{
	{"model_quantized.onnx", "model", "", "not a model"},
	{"zf_001.bin", "voice", "female", "female voice"},
	{"zm_010.bin", "voice", "male", "male voice"},
	{"tokenizer.json", "tokenizer", "", `{"model":{"vocab":{}}}`},
	{"LICENSE", "licence", "", "Apache License 2.0 (test)"},
}

// writePack writes the files and their manifest into dir and loads it.
func writePack(t *testing.T, dir, version string, files []file) pack.Pack {
	t.Helper()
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
	m := pack.Manifest{ID: "kokoro-zh", Name: "Kokoro Chinese voice", Version: version, Type: pack.TypeSpeech, Language: "zh",
		License: "Apache-2.0", Attribution: "Qinqin test fixtures", Format: pack.FormatKokoroONNX, Files: list}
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
	return p
}

func TestImportKeepsTheCheckedFilesAndTheRow(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	store := t.TempDir()
	p := writePack(t, t.TempDir(), "1", zhFiles)
	res, err := speechpack.Import(ctx, sqlDB, p, store)
	if err != nil {
		t.Fatal(err)
	}
	if res.Files != len(zhFiles) || res.Bytes <= 0 {
		t.Errorf("result %+v", res)
	}
	dest := filepath.Join(store, "kokoro-zh", "1")
	for _, f := range zhFiles {
		got, err := os.ReadFile(filepath.Join(dest, f.name))
		if err != nil || string(got) != f.body {
			t.Errorf("%s: %q, %v", f.name, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "manifest.json")); err != nil {
		t.Errorf("no manifest beside the files: %v", err)
	}
	var lang, files, licences, state string
	if err := sqlDB.QueryRow(`SELECT language, files, license_files, state FROM speech_packs WHERE pack_id = 'kokoro-zh' AND deleted_at IS NULL`).
		Scan(&lang, &files, &licences, &state); err != nil {
		t.Fatal(err)
	}
	if lang != "zh" || !strings.Contains(files, `"role":"model"`) || licences != `["LICENSE"]` || state != speechpack.StateReady {
		t.Errorf("row %q %q %q %q", lang, files, licences, state)
	}

	// Unchanged: nothing is copied again.
	before, _ := os.Stat(filepath.Join(dest, "zf_001.bin"))
	if _, err := speechpack.Import(ctx, sqlDB, p, store); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filepath.Join(dest, "zf_001.bin"))
	if err != nil || !os.SameFile(before, after) {
		t.Error("an unchanged re-import copied the files again")
	}

	// The pack's own directory imports in place.
	inPlace, err := pack.LoadPack(dest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := speechpack.Import(ctx, sqlDB, inPlace, store); err != nil {
		t.Fatalf("import from the installed directory: %v", err)
	}

	// A new version replaces the old one's directory.
	p2 := writePack(t, t.TempDir(), "2", zhFiles)
	if _, err := speechpack.Import(ctx, sqlDB, p2, store); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Join(store, "kokoro-zh"))
	if len(entries) != 1 || entries[0].Name() != "2" {
		t.Errorf("after version 2: %v", entries)
	}

	if err := speechpack.Uninstall(ctx, sqlDB, "kokoro-zh", store); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store, "kokoro-zh")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("files after the uninstall: %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM speech_packs WHERE deleted_at IS NULL`).Scan(&n)
	if n != 0 {
		t.Errorf("%d live rows after the uninstall", n)
	}
	if err := speechpack.Uninstall(ctx, sqlDB, "kokoro-zh", store); !errors.Is(err, pack.ErrNotFound) {
		t.Errorf("second uninstall = %v, want a pack.ErrNotFound", err)
	}
}

// A file that is not what the manifest says stops the import: nothing is
// kept and no row is written.
func TestImportRefusesAFileThatDiffers(t *testing.T) {
	ctx := context.Background()
	for name, edit := range map[string]func(t *testing.T, dir string){
		"another body, the same size": func(t *testing.T, dir string) {
			os.WriteFile(filepath.Join(dir, "zf_001.bin"), []byte("FEMALE VOICE"), 0o644)
		},
		"a longer file": func(t *testing.T, dir string) {
			os.WriteFile(filepath.Join(dir, "zf_001.bin"), []byte("female voice and more"), 0o644)
		},
		"a missing file": func(t *testing.T, dir string) { os.Remove(filepath.Join(dir, "tokenizer.json")) },
		"a link": func(t *testing.T, dir string) {
			target := filepath.Join(t.TempDir(), "voice")
			os.WriteFile(target, []byte("female voice"), 0o644)
			os.Remove(filepath.Join(dir, "zf_001.bin"))
			if err := os.Symlink(target, filepath.Join(dir, "zf_001.bin")); err != nil {
				t.Skip("no symlinks here")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			sqlDB := dbtest.Open(t)
			store := t.TempDir()
			dir := t.TempDir()
			p := writePack(t, dir, "1", zhFiles)
			edit(t, dir)
			if _, err := speechpack.Import(ctx, sqlDB, p, store); !errors.Is(err, pack.ErrInvalidPack) {
				t.Fatalf("Import = %v, want ErrInvalidPack", err)
			}
			entries, _ := os.ReadDir(filepath.Join(store, "kokoro-zh"))
			if len(entries) != 0 {
				t.Errorf("left behind: %v", entries)
			}
			var n int
			sqlDB.QueryRow(`SELECT COUNT(*) FROM speech_packs`).Scan(&n)
			if n != 0 {
				t.Errorf("%d rows written", n)
			}
		})
	}
}

// A changed file under the same version replaces the installed copy.
func TestImportReplacesAChangedCopy(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	store := t.TempDir()
	if _, err := speechpack.Import(ctx, sqlDB, writePack(t, t.TempDir(), "1", zhFiles), store); err != nil {
		t.Fatal(err)
	}
	changed := append([]file(nil), zhFiles...)
	changed[1].body = "another female voice"
	if _, err := speechpack.Import(ctx, sqlDB, writePack(t, t.TempDir(), "1", changed), store); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(store, "kokoro-zh", "1", "zf_001.bin"))
	if string(got) != "another female voice" {
		t.Errorf("installed %q", got)
	}
	entries, _ := os.ReadDir(filepath.Join(store, "kokoro-zh"))
	if len(entries) != 1 {
		t.Errorf("left beside the pack: %v", entries)
	}
}

func TestDirTakesPlainNamesOnly(t *testing.T) {
	if d, err := speechpack.Dir("/s", "kokoro-ja", "1.0-1939ad2a"); err != nil || d != filepath.Join("/s", "kokoro-ja", "1.0-1939ad2a") {
		t.Errorf("Dir = %q, %v", d, err)
	}
	for _, c := range [][2]string{{"..", "1"}, {"a/b", "1"}, {"a", ".."}, {"a", ""}, {".hidden", "1"}} {
		if _, err := speechpack.Dir("/s", c[0], c[1]); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("Dir(%q, %q) = %v", c[0], c[1], err)
		}
	}
}
