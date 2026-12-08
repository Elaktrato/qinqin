package db

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// migrationName is the shape of a migration file: three digits, an
// underscore and a lower-case name. Versions are compared as strings, so a
// fourth digit would sort 1000_x before 101_y.
var migrationName = regexp.MustCompile(`^migrations/([0-9]{3})_[a-z0-9_]+\.sql$`)

// knownGaps are the numbers below the newest migration that no file has
// (migrations/README.md). They stay empty for good: a file given one of them
// would run after later migrations on an upgraded database but before them on
// a new one.
var knownGaps = []int{66, 68, 70, 75, 77, 78, 86, 93, 104, 106, 108, 109, 110, 112, 113, 114, 115}

// Migration numbers only go up (#415): every file is NNN_name.sql, no number
// is used twice, and a new migration takes a number above the newest one,
// never an old gap.
func TestMigrationNumbersOnlyGoUp(t *testing.T) {
	names, err := fs.Glob(migrationsFS, "migrations/*")
	if err != nil {
		t.Fatal(err)
	}
	used := map[int]string{}
	newest := 0
	for _, name := range names {
		m := migrationName.FindStringSubmatch(name)
		if m == nil {
			t.Errorf("%s is not named NNN_name.sql (three digits, lower case)", name)
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if other, dup := used[n]; dup {
			t.Errorf("number %03d is used by %s and %s", n, other, name)
		}
		used[n] = name
		newest = max(newest, n)
	}
	if used[1] == "" {
		t.Fatal("no migration 001")
	}
	var gaps []int
	for n := 1; n < newest; n++ {
		if used[n] == "" {
			gaps = append(gaps, n)
		}
	}
	for _, n := range gaps {
		if !slices.Contains(knownGaps, n) {
			t.Errorf("%03d is a new gap below the newest migration %03d: a migration was removed or renumbered (never do either once it shipped)", n, newest)
		}
	}
	for _, n := range knownGaps {
		if used[n] != "" {
			t.Errorf("%s fills the old gap %03d: number it above %03d instead", used[n], n, newest)
		}
	}
	readme, err := os.ReadFile("migrations/README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range knownGaps {
		if !strings.Contains(string(readme), fmt.Sprintf("%03d", n)) {
			t.Errorf("migrations/README.md does not name the gap %03d", n)
		}
	}
}
