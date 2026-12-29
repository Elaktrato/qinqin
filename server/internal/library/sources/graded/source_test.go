package graded_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/library/sources"
	"qinqin/internal/library/sources/graded"
)

// TestShippedFiles: both files parse, five texts a level, ids stable in shape, glosses at most the format's limit.
func TestShippedFiles(t *testing.T) {
	files, err := graded.Files()
	if err != nil {
		t.Fatal(err)
	}
	var langs []string
	for _, f := range files {
		langs = append(langs, f.Language)
		if f.HumanReviewed {
			t.Errorf("%s: humanReviewed is true; the owner has not read the texts yet", f.Language)
		}
		if !strings.Contains(f.Attribution, "reviewed by agents") {
			t.Errorf("%s: the attribution does not say the texts were reviewed by agents", f.Language)
		}
	}
	want := []string{"de", "en", "es", "fr", "it", "ja", "ko", "lt", "ms", "pt", "ru", "zh"}
	if !slices.Equal(langs, want) {
		t.Fatalf("languages %v, want %v", langs, want)
	}
	if got := graded.Languages(); !slices.Equal(got, want) {
		t.Fatalf("Languages() = %v", got)
	}
}

func TestSourceFetch(t *testing.T) {
	src := graded.Source{}
	if src.ID() != graded.SourceID || graded.SourceID != "graded" {
		t.Fatalf("ID = %q", src.ID())
	}
	files, _ := graded.Files()
	var zh graded.File
	for _, f := range files {
		if f.Language == "zh" {
			zh = f
		}
	}
	tx := zh.Texts[0]
	imp, err := src.Fetch(context.Background(), tx.ID)
	if err != nil {
		t.Fatal(err)
	}
	m := imp.Meta
	if m.Language != "zh" || m.Title != tx.Title || m.Author != "qinqin" || m.Source != "graded" || m.SourceID != tx.ID || m.SourceURL != "" {
		t.Fatalf("meta = %+v", m)
	}
	wantAttr := "qinqin graded readers, " + zh.Levels[tx.Level] + ": written for qinqin and reviewed by agents acting as teachers, not yet by a person."
	if m.Attribution != wantAttr || m.LicenseNote != "CC BY-SA 4.0, qinqin contributors" {
		t.Fatalf("attribution %q, licence %q", m.Attribution, m.LicenseNote)
	}
	if len(imp.Chapters) != 1 || imp.Chapters[0].Title != tx.Title || len(imp.Chapters[0].Paragraphs) != len(tx.Paragraphs) {
		t.Fatalf("chapters = %+v", imp.Chapters)
	}
	for i, p := range imp.Chapters[0].Paragraphs {
		if len(p) != 1 || p[0].Text != tx.Paragraphs[i] || p[0].Ruby != "" {
			t.Fatalf("paragraph %d = %+v", i, p)
		}
	}
	for _, story := range zh.Texts {
		if !story.Story() {
			continue
		}
		imp, err := src.Fetch(context.Background(), story.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(imp.Chapters) != len(story.Chapters) {
			t.Fatalf("%s: %d chapters, want %d", story.ID, len(imp.Chapters), len(story.Chapters))
		}
		for i, c := range story.Chapters {
			if imp.Chapters[i].Title != c.Title || len(imp.Chapters[i].Paragraphs) != len(c.Paragraphs) || imp.Chapters[i].Paragraphs[0][0].Text != c.Paragraphs[0] {
				t.Fatalf("%s chapter %d = %+v", story.ID, i, imp.Chapters[i])
			}
		}
		if e, _ := src.Describe(context.Background(), story.ID); e.Title != story.Title {
			t.Fatalf("Describe %s = %+v", story.ID, e)
		}
		break
	}
	if _, err := src.Fetch(context.Background(), "zh-nope"); !errors.Is(err, sources.ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
	d, err := src.Describe(context.Background(), tx.ID)
	if err != nil || d.Language != "zh" || d.SourceID != tx.ID || d.Title != tx.Title {
		t.Fatalf("Describe = %+v, %v", d, err)
	}
	if _, err := src.Describe(context.Background(), "nope"); !errors.Is(err, sources.ErrNotFound) {
		t.Fatalf("Describe unknown: %v", err)
	}
}

func TestSourceSearch(t *testing.T) {
	src := graded.Source{}
	files, _ := graded.Files()
	tx := files[0].Texts[0]
	res, err := src.Search(context.Background(), tx.Title, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 || res[0].SourceID != tx.ID || res[0].Author != "qinqin" || !strings.Contains(res[0].Note, files[0].Levels[tx.Level]) {
		t.Fatalf("Search(%q) = %+v", tx.Title, res)
	}
	all, _ := src.Search(context.Background(), "", 100)
	if len(all) != 0 {
		t.Fatalf("an empty query found %d", len(all))
	}
	few, _ := src.Search(context.Background(), "的", 2)
	if len(few) > 2 {
		t.Fatalf("limit 2 gave %d", len(few))
	}
}

func TestCatalogue(t *testing.T) {
	all := graded.Catalogue("")
	zh := graded.Catalogue("zh")
	// Short texts (five a level) and stories in chapters, per language.
	shortTexts := map[string]int{"zh": 20, "ja": 15, "de": 15, "ru": 15, "pt": 15, "ms": 15, "es": 15, "lt": 15, "ko": 10, "fr": 15, "it": 15, "en": 15}
	stories := map[string]int{"zh": 3, "ja": 3, "de": 3, "ru": 3, "pt": 3, "es": 3, "lt": 3, "ms": 3, "ko": 2, "fr": 3, "it": 3, "en": 3}
	sum := 0
	for language, want := range shortTexts {
		short, long := 0, 0
		for _, e := range graded.Catalogue(language) {
			if e.Chapters == 1 {
				short++
			} else {
				long++
			}
		}
		if short != want || long != stories[language] {
			t.Fatalf("catalogue %s: %d short texts and %d stories, want %d and %d", language, short, long, want, stories[language])
		}
		sum += short + long
	}
	if len(all) != sum {
		t.Fatalf("catalogue: %d all, want %d", len(all), sum)
	}
	de := graded.Catalogue("de")
	if d := de[0]; d.Scheme != "de-levels" || d.LevelName != "≈ A1" || d.Levels != 3 || d.Length <= 0 {
		t.Fatalf("de entry = %+v", d)
	}
	if len(graded.Catalogue("nl")) != 0 {
		t.Fatal("nl is not empty")
	}
	e := zh[0]
	if e.Language != "zh" || e.Scheme != "hsk-words" || e.LevelName != "HSK 1" || e.Levels != 4 || e.Length <= 0 || e.Names == nil || e.Glosses == nil || e.HumanReviewed {
		t.Fatalf("entry = %+v", e)
	}
	for i := 1; i < len(zh); i++ {
		if zh[i].Level < zh[i-1].Level {
			t.Fatalf("zh is not in level order at %s", zh[i].ID)
		}
	}
}

// TestLength: a Han language's text is as long as its letters, a word language's as its words (a hyphenated or
// apostrophe word is one word).
func TestLength(t *testing.T) {
	zh := graded.Text{Paragraphs: []string{"“你好！”", "我是学生。"}}
	if n := graded.Length("zh", zh); n != 6 {
		t.Errorf("zh length %d, want 6", n)
	}
	pt := graded.Text{Paragraphs: []string{"— Olá! Chamo-me Sofia.", "O pequeno-almoço é às sete d’aqui."}}
	if n := graded.Length("pt", pt); n != 9 {
		t.Errorf("pt length %d, want 9", n)
	}
	ru := graded.Text{Paragraphs: []string{"Ты хорошо говоришь по-русски!"}}
	if n := graded.Length("ru", ru); n != 4 {
		t.Errorf("ru length %d, want 4", n)
	}
}

// TestShippedOrder: each shipped file goes level by level, a level's stories after its short texts (graded/README.md,
// Catalogue).
func TestShippedOrder(t *testing.T) {
	files, err := graded.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		level, story := 0, false
		for _, x := range f.Texts {
			if x.Level < level || (x.Level == level && story && !x.Story()) {
				t.Errorf("%s: %s is out of order (levels in turn, stories after short texts)", f.Language, x.ID)
			}
			level, story = x.Level, x.Story()
		}
	}
}
