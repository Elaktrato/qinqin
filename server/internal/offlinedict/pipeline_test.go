package offlinedict

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

// A chunk the packer cannot create fails the build: a later line or finish answers the error, and nothing hangs.
func TestPackingErrorFailsTheBuild(t *testing.T) {
	for _, end := range []string{"finish", "abort"} {
		t.Run(end, func(t *testing.T) {
			cw := newChunkWriter(filepath.Join(t.TempDir(), "missing"), dictionarySubject(1), 64)
			var err error
			for i := 0; i < 20000 && err == nil; i++ {
				err = cw.line(i, "a line long enough to fill batches soon")
			}
			if end == "abort" {
				cw.abort()
				return
			}
			if _, _, _, ferr := cw.finish(); err == nil {
				err = ferr
			}
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("error %v, want the missing directory's", err)
			}
		})
	}
}

// A panic of a stage comes back as the build's error instead of ending the process.
func TestStagePanicFailsTheBuild(t *testing.T) {
	cw := newChunkWriter(t.TempDir(), dictionarySubject(1), 64)
	cw.device = nil // the estimator panics on its first batch
	for i := 0; i < 5000; i++ {
		if err := cw.line(i, "a line long enough to fill batches soon"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, _, err := cw.finish(); err == nil {
		t.Fatal("finish after a stage panic answered no error")
	}
}
