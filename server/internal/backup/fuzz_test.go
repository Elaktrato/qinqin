package backup

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzOpen: a whole personal backup archive (#324). Nothing panics;
// anything refused is an *InvalidError, never another error.
func FuzzOpen(f *testing.F) {
	if b, err := os.ReadFile(writeZip(f, sampleFiles(f), zopts{})); err == nil {
		f.Add(b)
	}
	f.Add([]byte("PK\x05\x06" + string(make([]byte, 18))))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := filepath.Join(t.TempDir(), "b.zip")
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		a, err := Open(p)
		if err != nil {
			if _, ok := err.(*InvalidError); !ok {
				t.Fatalf("Open returned %T %v, want *InvalidError", err, err)
			}
			return
		}
		a.Close()
	})
}
