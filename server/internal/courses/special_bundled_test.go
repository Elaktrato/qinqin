package courses_test

import (
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"qinqin/internal/courses"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

// bundledSpecial is a shipped specialised course: its pack, the grammar pack its points name and its languages.
type bundledSpecial struct {
	id, language, grammarPack string
	languages                 []string
}

// nonLatin are the languages whose reading texts are written without Latin letters.
var nonLatin = map[string]bool{"ja": true, "zh": true, "ko": true, "ru": true}

var bundledSpecialList = []bundledSpecial{
	{id: "ja-keigo", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "ja-travel", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "ja-culture", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "ja-yakuwarigo", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "ja-kansai", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "ja-goroawase", language: "ja", grammarPack: "ja-grammar", languages: []string{"en"}},
	{id: "zh-travel", language: "zh", grammarPack: "zh-grammar", languages: []string{"en"}},
	{id: "zh-culture", language: "zh", grammarPack: "zh-grammar", languages: []string{"en"}},
	{id: "zh-business", language: "zh", grammarPack: "zh-grammar", languages: []string{"en"}},
	{id: "es-travel", language: "es", grammarPack: "es-grammar", languages: []string{"en", "de"}},
	{id: "es-culture", language: "es", grammarPack: "es-grammar", languages: []string{"en", "de"}},
	{id: "de-travel", language: "de", grammarPack: "de-grammar-hr", languages: []string{"en", "hr"}},
	{id: "de-culture", language: "de", grammarPack: "de-grammar-hr", languages: []string{"en", "hr"}},
	{id: "de-work", language: "de", grammarPack: "de-grammar-hr", languages: []string{"en", "hr"}},
	{id: "ko-travel", language: "ko", grammarPack: "ko-grammar", languages: []string{"en", "de"}},
	{id: "ko-culture", language: "ko", grammarPack: "ko-grammar", languages: []string{"en", "de"}},
	{id: "pt-travel", language: "pt", grammarPack: "pt-grammar", languages: []string{"en", "de"}},
	{id: "pt-culture", language: "pt", grammarPack: "pt-grammar", languages: []string{"en", "de"}},
	{id: "pt-paperwork", language: "pt", grammarPack: "pt-grammar", languages: []string{"en", "de"}},
	{id: "ru-travel", language: "ru", grammarPack: "ru-grammar", languages: []string{"en", "de"}},
	{id: "ru-culture", language: "ru", grammarPack: "ru-grammar", languages: []string{"en", "de"}},
	{id: "lt-travel", language: "lt", grammarPack: "lt-grammar", languages: []string{"en"}},
	{id: "lt-culture", language: "lt", grammarPack: "lt-grammar", languages: []string{"en"}},
	{id: "ms-travel", language: "ms", grammarPack: "ms-grammar", languages: []string{"en"}},
	{id: "ms-culture", language: "ms", grammarPack: "ms-grammar", languages: []string{"en"}},
	{id: "fr-travel", language: "fr", grammarPack: "fr-grammar", languages: []string{"en", "de"}},
	{id: "fr-culture", language: "fr", grammarPack: "fr-grammar", languages: []string{"en", "de"}},
	{id: "it-travel", language: "it", grammarPack: "it-grammar", languages: []string{"en", "de"}},
	{id: "it-culture", language: "it", grammarPack: "it-grammar", languages: []string{"en", "de"}},
	{id: "en-travel", language: "en", grammarPack: "en-grammar-de", languages: []string{"en", "de", "hr"}},
	{id: "en-culture", language: "en", grammarPack: "en-grammar-de", languages: []string{"en", "de", "hr"}},
}

// textLanguage is the language a course's reading texts must be translated into: English, or German for an English
// course (whose texts are English already).
func textLanguage(language string) string {
	if language == "en" {
		return "de"
	}
	return "en"
}

// TestBundledSpecialCourses checks the shipped specialised courses without a database: each loads and passes the
// import check, is a specialised course with an about line and a mark, is CC BY-SA 4.0 and credits the project and its
// review, names only lessons of the bundled grammar pack (each once), lists words in every unit, has a reading text
// with an English (an English course: German) translation in every unit and no Latin letters in a text of a language not written in them, and every title, note and
// translation in its languages. Its listed words are checked against a seeded database (TestSpecialCoursesRealFill).
func TestBundledSpecialCourses(t *testing.T) {
	for _, b := range bundledSpecialList {
		t.Run(b.id, func(t *testing.T) {
			p, err := pack.LoadPack(filepath.Join(bundled, b.id))
			if err != nil {
				t.Fatal(err)
			}
			m := p.Manifest
			if m.ID != b.id || m.Language != b.language || m.License != "CC-BY-SA-4.0" ||
				!strings.Contains(m.Attribution, "qinqin contributors, CC BY-SA 4.0") ||
				!strings.Contains(strings.ToLower(m.Attribution), "reviewed by agents") {
				t.Fatalf("manifest: %+v", m)
			}
			_, c, err := courses.CheckPack(p)
			if err != nil {
				t.Fatal(err)
			}
			if !c.IsSpecial() || c.About["en"] == "" || c.Mark == "" {
				t.Fatalf("kind %q, about %v, mark %q: want a specialised course with an about line and a mark", c.Kind, c.About, c.Mark)
			}
			for _, missing := range untranslated(c, b.languages) {
				t.Errorf("not in every language %v: %s", b.languages, missing)
			}
			data, err := grammar.ReadData(filepath.Join(bundled, b.grammarPack))
			if err != nil {
				t.Fatal(err)
			}
			lessons := map[string]bool{}
			for _, l := range data.Lessons {
				lessons[l.ID] = true
			}
			used := map[string]int{}
			for _, s := range c.Sections {
				for _, u := range s.Units {
					for _, g := range u.Grammar {
						packID, id, _ := strings.Cut(g, ":")
						if packID != b.grammarPack || !lessons[id] {
							t.Errorf("unit %s: grammar point %s is not a lesson of %s", u.ID, g, b.grammarPack)
						}
						if used[id]++; used[id] > 1 {
							t.Errorf("unit %s: grammar lesson %s again", u.ID, id)
						}
					}
					if len(u.Words) == 0 {
						t.Errorf("unit %s lists no words", u.ID)
					}
					if u.Text == nil || u.Text.Translation[textLanguage(b.language)] == "" {
						t.Errorf("unit %s: no reading text with a translation into %s", u.ID, textLanguage(b.language))
					} else if nonLatin[b.language] && strings.ContainsFunc(u.Text.Body+u.Text.Title, func(r rune) bool { return r < 0x80 && unicode.IsLetter(r) }) {
						t.Errorf("unit %s: the text has Latin letters", u.ID)
					}
				}
			}
		})
	}
}
