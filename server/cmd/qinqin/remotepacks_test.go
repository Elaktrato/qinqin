package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/seedchoice"
)

func TestMissingRemotePacks(t *testing.T) {
	root := t.TempDir()
	if got := missingRemotePacks(root, seedchoice.Every); got != nil {
		t.Errorf("no list: %v", got)
	}
	list := "# id\tversion\tbytes\tsha256\turl\ncedict\t1\t1\tx\ty\njmdict\t1\t1\tx\ty\n../evil\t1\t1\tx\ty\n"
	if err := os.WriteFile(filepath.Join(root, remotePacksList), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "jmdict"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(missingRemotePacks(root, seedchoice.Every), ","); got != "cedict" {
		t.Errorf("missing = %q, want cedict", got)
	}
	if w := remotePacksWarning(root, seedchoice.Every); !strings.Contains(w, "cedict") || !strings.Contains(w, "make data") {
		t.Errorf("warning = %q", w)
	}
	os.Mkdir(filepath.Join(root, "cedict"), 0o755)
	if w := remotePacksWarning(root, seedchoice.Every); w != "" {
		t.Errorf("warning with every pack in place: %q", w)
	}
}

// A pin of a language the choice leaves out is not missed.
func TestMissingRemotePacksOfTheChoice(t *testing.T) {
	root := t.TempDir()
	list := "cedict\t1\t1\tx\ty\tzh\t-\nhandedict\t1\t1\tx\ty\tzh\tde\njmdict\t1\t1\tx\ty\tja\t-\nglyphs\t1\t1\tx\ty\t-\t-\n"
	if err := os.WriteFile(filepath.Join(root, remotePacksList), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	zh := seedchoice.Choice{Languages: []string{"zh"}}
	if got := strings.Join(missingRemotePacks(root, zh), ","); got != "cedict,glyphs" {
		t.Errorf("zh misses %q, want cedict,glyphs", got)
	}
	zh.Meanings = []string{"de"}
	if got := strings.Join(missingRemotePacks(root, zh), ","); got != "cedict,handedict,glyphs" {
		t.Errorf("zh with de misses %q", got)
	}
	if got := strings.Join(missingRemotePacks(root, seedchoice.Every), ","); got != "cedict,handedict,jmdict,glyphs" {
		t.Errorf("every pack: %q", got)
	}
}

// The repository's own list names packs a fetched checkout has.
func TestTheRepositoryListIsReadable(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	if _, err := os.Stat(filepath.Join(root, remotePacksList)); err != nil {
		t.Fatal(err)
	}
	if m := missingRemotePacks(root, seedchoice.Every); len(m) > 0 {
		t.Errorf("plugins/data lacks %v: run make data", m)
	}
}
