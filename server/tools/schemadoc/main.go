// Command schemadoc writes the wiki's database schema page,
// docs/wiki/Database-schema.md, from the real migrations: it replays them
// into a new SQLite database in a temporary folder with the server's own
// migrator and describes the result (#413).
//
//	go run ./tools/schemadoc          (from server/) rewrite the page
//	go run ./tools/schemadoc --check  write nothing; exit 1 when the page is stale
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// page is the generated page, relative to the repository root.
const page = "docs/wiki/Database-schema.md"

func main() {
	check := flag.Bool("check", false, "write nothing; exit 1 when the committed page is stale")
	root := flag.String("root", "", "repository root (default: found from the working directory)")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "schemadoc:", err)
		os.Exit(1)
	}
}

func run(root string, check bool) error {
	if root == "" {
		var err error
		if root, err = findRoot(); err != nil {
			return err
		}
	}
	text, err := generate()
	if err != nil {
		return err
	}
	path := filepath.Join(root, page)
	if check {
		return checkPage(path, text)
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// generate builds the schema in a temporary folder and renders the page.
func generate() (string, error) {
	dir, err := os.MkdirTemp("", "qinqin-schemadoc-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	objs, versions, err := build(dir)
	if err != nil {
		return "", err
	}
	return render(objs, versions), nil
}

var errStale = errors.New("stale")

// checkPage reports whether the page at path is exactly want; a missing page
// is stale too.
func checkPage(path, want string) error {
	have, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if string(have) != want {
		return fmt.Errorf("%w: %s (run `go run ./tools/schemadoc` from server/)", errStale, page)
	}
	return nil
}

// findRoot walks up from the working directory to the folder holding the wiki.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "docs/wiki/_Sidebar.md")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no docs/wiki/_Sidebar.md above the working directory; pass -root")
		}
		dir = parent
	}
}
