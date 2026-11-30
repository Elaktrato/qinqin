package courses_test

import (
	"context"
	"testing"

	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
)

// TestReadingTexts: the unit texts of the live courses of a language, in course and path order, with the pack's hash
// (#183 counts them); an uninstalled course has none.
func TestReadingTexts(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for _, name := range []string{"zh-course-mini", "ja-course-mini"} {
		if _, err := courses.Import(ctx, sqlDB, loadSample(t, name)); err != nil {
			t.Fatal(err)
		}
	}
	texts, err := courses.ReadingTexts(ctx, sqlDB, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) != 1 {
		t.Fatalf("texts = %+v", texts)
	}
	got := texts[0]
	if got.Course != "zh-course-mini" || got.Unit != "hello" || got.Title != "你好" || got.Body != "你好！谢谢！" ||
		got.UnitTitle["en"] == "" || len(got.Hash) != 64 {
		t.Fatalf("text = %+v", got)
	}
	if err := courses.Uninstall(ctx, sqlDB, "zh-course-mini"); err != nil {
		t.Fatal(err)
	}
	if texts, err := courses.ReadingTexts(ctx, sqlDB, "zh"); err != nil || len(texts) != 0 {
		t.Fatalf("after uninstall: %+v %v", texts, err)
	}
}
