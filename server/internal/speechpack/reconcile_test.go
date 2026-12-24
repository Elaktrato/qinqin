package speechpack_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/speechpack"
)

// The start-up reconcile marks a pack whose files are gone (a restored
// backup leaves packs/speech/ out) or changed in size, leaves an intact one
// ready, and never puts a marked pack back: only an install does.
func TestReconcileMarksMissingFiles(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	store := t.TempDir()
	if _, err := speechpack.Import(ctx, sqlDB, writePack(t, t.TempDir(), "1", zhFiles), store); err != nil {
		t.Fatal(err)
	}

	// Intact: nothing changes.
	if marked, err := speechpack.Reconcile(ctx, sqlDB, store); err != nil || len(marked) != 0 {
		t.Fatalf("intact pack: %v %v", marked, err)
	}
	ready, err := speechpack.ReadyPacks(ctx, sqlDB)
	if err != nil || !reflect.DeepEqual(ready, []speechpack.Ready{{PackID: "kokoro-zh", Language: "zh", Version: "1",
		License: "Apache-2.0", Attribution: "Qinqin test fixtures", Voices: []string{"female", "male"}}}) {
		t.Fatalf("ReadyPacks = %+v %v", ready, err)
	}

	// A file of another size counts as missing.
	voice := filepath.Join(store, "kokoro-zh", "1", "zf_001.bin")
	if err := os.WriteFile(voice, []byte("short"), 0o644); err != nil {
		t.Fatal(err)
	}
	if marked, err := speechpack.Reconcile(ctx, sqlDB, store); err != nil || !slices.Equal(marked, []string{"kokoro-zh"}) {
		t.Fatalf("changed file: %v %v", marked, err)
	}
	if st, _ := speechpack.State(ctx, sqlDB, "kokoro-zh"); st != speechpack.StateFilesMissing {
		t.Errorf("state %q, want files-missing", st)
	}
	if ready, _ := speechpack.ReadyPacks(ctx, sqlDB); len(ready) != 0 {
		t.Errorf("a pack with missing files is ready: %+v", ready)
	}

	// The whole folder gone (a restored backup): still files-missing, and
	// nothing marks it again or back.
	if err := os.RemoveAll(filepath.Join(store, "kokoro-zh")); err != nil {
		t.Fatal(err)
	}
	if marked, err := speechpack.Reconcile(ctx, sqlDB, store); err != nil || len(marked) != 0 {
		t.Fatalf("second run: %v %v", marked, err)
	}
	if st, _ := speechpack.State(ctx, sqlDB, "kokoro-zh"); st != speechpack.StateFilesMissing {
		t.Errorf("state %q, want files-missing", st)
	}

	// A reinstall makes it ready again.
	if _, err := speechpack.Import(ctx, sqlDB, writePack(t, t.TempDir(), "1", zhFiles), store); err != nil {
		t.Fatal(err)
	}
	if st, _ := speechpack.State(ctx, sqlDB, "kokoro-zh"); st != speechpack.StateReady {
		t.Errorf("after the reinstall: %q", st)
	}
}

// A file replaced by a link is not the pack's file.
func TestReconcileFollowsNoLink(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	store := t.TempDir()
	if _, err := speechpack.Import(ctx, sqlDB, writePack(t, t.TempDir(), "1", zhFiles), store); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(store, "kokoro-zh", "1", "model_quantized.onnx")
	elsewhere := filepath.Join(t.TempDir(), "model")
	if err := os.Rename(model, elsewhere); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, model); err != nil {
		t.Fatal(err)
	}
	if marked, err := speechpack.Reconcile(ctx, sqlDB, store); err != nil || !slices.Equal(marked, []string{"kokoro-zh"}) {
		t.Fatalf("a link: %v %v", marked, err)
	}
}
