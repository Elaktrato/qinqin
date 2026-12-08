package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/db"
)

// The schema is replayed once per test binary; every test reads this page.
var built struct {
	text string
	err  error
}

func generated(t *testing.T) string {
	t.Helper()
	if built.text == "" && built.err == nil {
		built.text, built.err = generate()
	}
	if built.err != nil {
		t.Fatal(built.err)
	}
	return built.text
}

func TestCommittedPageIsCurrent(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkPage(filepath.Join(root, page), generated(t)); err != nil {
		t.Fatal(err)
	}
}

func TestCheckFindsAStalePage(t *testing.T) {
	text := generated(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "Database-schema.md")
	if err := checkPage(path, text); !errors.Is(err, errStale) {
		t.Errorf("missing page: err = %v, want stale", err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(text, "| id |", "| ident |", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkPage(path, text); !errors.Is(err, errStale) {
		t.Errorf("edited page: err = %v, want stale", err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkPage(path, text); err != nil {
		t.Errorf("current page: %v", err)
	}
}

func TestRunWritesThenChecks(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs/wiki"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := run(root, true); !errors.Is(err, errStale) {
		t.Fatalf("check before writing: err = %v, want stale", err)
	}
	if err := run(root, false); err != nil {
		t.Fatal(err)
	}
	if err := run(root, true); err != nil {
		t.Fatalf("check after writing: %v", err)
	}
}

func TestOutputIsDeterministic(t *testing.T) {
	again, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	if again != generated(t) {
		t.Fatal("two runs gave different pages")
	}
}

func TestPageCoversTheSchema(t *testing.T) {
	text := generated(t)
	versions := db.Migrations()
	last := versions[len(versions)-1]
	if !strings.Contains(text, "all "+strconv.Itoa(len(versions))+" migrations") || !strings.Contains(text, "`"+last+"`") {
		t.Errorf("page does not name the %d migrations up to %s", len(versions), last)
	}
	for _, want := range []string{
		"### users\n",
		"### schema_migrations\n",
		"### search_fts\n",               // the FTS5 virtual table
		"USING fts5(",                    // shown with its module
		"`search_docs_ai`: after insert", // a trigger, under its table
		"→ [users](#users).id",           // a foreign key, linked
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(text, "### search_fts_data") {
		t.Error("FTS5 shadow tables are listed")
	}
	// Sections are sorted by name.
	var names []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "## ") {
			names = nil
		}
		if name, ok := strings.CutPrefix(line, "### "); ok {
			if len(names) > 0 && names[len(names)-1] >= name {
				t.Errorf("%s after %s", name, names[len(names)-1])
			}
			names = append(names, name)
		}
	}
}
