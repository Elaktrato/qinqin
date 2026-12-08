package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Every Go package of the server module has a package doc comment (#415):
// "// Package <name> ..." for a library, "// Command <name> ..." for a
// command, directly above the package clause of one of its non-test files
// (a doc.go where no file is the natural home). A comment separated from the
// package clause by a blank line is not a doc comment.
func TestEveryPackageHasADocComment(t *testing.T) {
	root := "../.."              // server/
	docs := map[string]string{}  // directory -> doc text ("" when none yet)
	names := map[string]string{} // directory -> package name
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); path != root && (n == "testdata" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		names[dir] = f.Name.Name
		if _, seen := docs[dir]; !seen {
			docs[dir] = ""
		}
		if f.Doc != nil && docs[dir] == "" {
			docs[dir] = f.Doc.Text()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) < 50 {
		t.Fatalf("found only %d packages under %s", len(docs), root)
	}
	for dir, doc := range docs {
		want := "Package " + names[dir] + " "
		if names[dir] == "main" {
			want = "Command " + filepath.Base(dir) + " "
		}
		rel, _ := filepath.Rel(root, dir)
		switch {
		case doc == "":
			t.Errorf("%s has no package doc comment; add %q above the package clause (a doc.go)", rel, "// "+want+"...")
		case !strings.HasPrefix(doc, want):
			t.Errorf("%s: package doc starts %q, want %q", rel, firstLine(doc), want+"...")
		}
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
