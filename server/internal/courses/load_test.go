package courses_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

// Load parses a course once per stored version: the same course is shared
// until a re-import stores other bytes, an uninstalled course is not found
// and a stored course this binary cannot parse is unreadable.
func TestLoadParsesEachVersionOnce(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	p := loadSample(t, "zh-course-mini")
	if _, err := courses.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	a, err := courses.Load(ctx, sqlDB, "zh-course-mini")
	if err != nil {
		t.Fatal(err)
	}
	b, err := courses.Load(ctx, sqlDB, "zh-course-mini")
	if err != nil || a != b {
		t.Fatalf("second Load = %p, %v; want the course parsed first (%p)", b, err, a)
	}

	// A new version of the course: other bytes, another title.
	dir := t.TempDir()
	for _, f := range []string{"manifest.json", courses.DataFile} {
		raw, err := os.ReadFile(filepath.Join(p.Dir, f))
		if err != nil {
			t.Fatal(err)
		}
		if f == courses.DataFile {
			raw = []byte(strings.Replace(string(raw), "Chinese mini course (sample)", "Chinese mini course, second edition", 1))
		}
		if err := os.WriteFile(filepath.Join(dir, f), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p2, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Import(ctx, sqlDB, p2); err != nil {
		t.Fatal(err)
	}
	c, err := courses.Load(ctx, sqlDB, "zh-course-mini")
	if err != nil || c.Title["en"] != "Chinese mini course, second edition" {
		t.Fatalf("Load after a re-import = %v, %v; want the new title", c, err)
	}
	list, err := courses.List(ctx, sqlDB, "zh")
	if err != nil || len(list) != 1 || list[0].Title["en"] != "Chinese mini course, second edition" {
		t.Fatalf("List after a re-import = %+v, %v", list, err)
	}

	// A course a newer binary wrote: List names it by its pack name.
	if _, err := sqlDB.Exec(`UPDATE course_packs SET course_json = '{"version":99}', content_hash = 'newer' WHERE pack_id = 'zh-course-mini'`); err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Load(ctx, sqlDB, "zh-course-mini"); !errors.Is(err, courses.ErrUnreadable) {
		t.Errorf("Load of an unreadable course: %v, want ErrUnreadable", err)
	}
	if list, err := courses.List(ctx, sqlDB, "zh"); err != nil || len(list) != 1 || list[0].Title["en"] != list[0].Name {
		t.Errorf("List of an unreadable course = %+v, %v; want its pack name as title", list, err)
	}

	if err := courses.Uninstall(ctx, sqlDB, "zh-course-mini"); err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Load(ctx, sqlDB, "zh-course-mini"); !errors.Is(err, courses.ErrNotFound) {
		t.Errorf("Load of an uninstalled course: %v, want ErrNotFound", err)
	}
}
