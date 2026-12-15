package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingRemotePacks(t *testing.T) {
	root := t.TempDir()
	if got := missingRemotePacks(root); got != nil {
		t.Errorf("no list: %v", got)
	}
	list := "# id\tversion\tbytes\tsha256\turl\ncedict\t1\t1\tx\ty\njmdict\t1\t1\tx\ty\n../evil\t1\t1\tx\ty\n"
	if err := os.WriteFile(filepath.Join(root, remotePacksList), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "jmdict"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(missingRemotePacks(root), ","); got != "cedict" {
		t.Errorf("missing = %q, want cedict", got)
	}
	if w := remotePacksWarning(root); !strings.Contains(w, "cedict") || !strings.Contains(w, "make data") {
		t.Errorf("warning = %q", w)
	}
	os.Mkdir(filepath.Join(root, "cedict"), 0o755)
	if w := remotePacksWarning(root); w != "" {
		t.Errorf("warning with every pack in place: %q", w)
	}
}

// The repository's own list names packs a fetched checkout has.
func TestTheRepositoryListIsReadable(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	if _, err := os.Stat(filepath.Join(root, remotePacksList)); err != nil {
		t.Fatal(err)
	}
	if m := missingRemotePacks(root); len(m) > 0 {
		t.Errorf("plugins/data lacks %v: run make data", m)
	}
}
