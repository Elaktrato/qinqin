package courses_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"qinqin/internal/courses"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

const bundled = "../../../plugins/data"

// bundledCourse is what a shipped course must be: its pack, grammar pack, level schemes and the sections that carry a
// reading text in every unit (the fully written levels; plan #223, ruling 1).
type bundledCourse struct {
	id, language, grammarPack, wordScheme, charScheme string
	charLevels                                        int
	written                                           []string
	// languages are the interface languages every title, note and translation of the course is written in (§9.3 of
	// the Russian plan: English and German); empty: English only is required.
	languages []string
	// latin is whether the course's language is written in Latin letters (its texts may have them).
	latin bool
	// grammarLevels is how many levels of the grammar pack one section may hold (default 1): Korean puts ko-grammar's
	// four levels in ko-levels' two.
	grammarLevels int
}

var bundledCourseList = []bundledCourse{
	{id: "zh-course", language: "zh", grammarPack: "zh-grammar", wordScheme: "hsk-words", charScheme: "hsk-chars", charLevels: 4,
		written: []string{"hsk1", "hsk2"}},
	{id: "ja-course", language: "ja", grammarPack: "ja-grammar", wordScheme: "jlpt-words", charScheme: "jlpt-kanji", charLevels: 3,
		written: []string{"n5", "n4"}},
	// Russian (#725): no characters; titles, notes and translations in English and German.
	{id: "ru-course", language: "ru", grammarPack: "ru-grammar", wordScheme: "ru-levels", written: []string{"a1", "a2"},
		languages: []string{"en", "de"}},
	// German, explained in Croatian: titles, notes and translations in English and Croatian.
	{id: "de-course", language: "de", grammarPack: "de-grammar-hr", wordScheme: "de-levels", written: []string{"a1", "a2"},
		languages: []string{"en", "hr"}, latin: true},
	// European Portuguese (#749): as Russian, in Latin letters; the start section opens pt-grammar's sounds lessons, and
	// ≈ B1 has its reading texts too.
	{id: "pt-course", language: "pt", grammarPack: "pt-grammar", wordScheme: "pt-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en", "de"}, latin: true},
	// Spanish of Spain (#207): as Portuguese, a sounds-and-spelling start that opens es-grammar's sounds lessons and a
	// reading text in every unit of ≈ A1–B1.
	{id: "es-course", language: "es", grammarPack: "es-grammar", wordScheme: "es-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en", "de"}, latin: true},
	// Standard Italian: as Spanish, a sounds-and-spelling start that opens it-grammar's sounds lessons and a reading text
	// in every unit of ≈ A1–B1.
	{id: "it-course", language: "it", grammarPack: "it-grammar", wordScheme: "it-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en", "de"}, latin: true},
	// The French of France: as Italian, a sounds-and-spelling start that opens fr-grammar's sounds lessons and a
	// reading text in every unit of ≈ A1–B1 (placeholders in the first draft, plugins/data/fr-course/REVIEW.md).
	{id: "fr-course", language: "fr", grammarPack: "fr-grammar", wordScheme: "fr-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en", "de"}, latin: true},
	// Malay (#210): English only, in Latin letters; the start section opens ms-grammar's sounds lessons.
	{id: "ms-course", language: "ms", grammarPack: "ms-grammar", wordScheme: "ms-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en"}, latin: true},
	// Lithuanian (#206): English only, in Latin letters; the start section opens lt-grammar's letters and accents
	// lessons, and every unit of ≈ A1–B1 has a reading text.
	{id: "lt-course", language: "lt", grammarPack: "lt-grammar", wordScheme: "lt-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en"}, latin: true},
	// Korean (#209): in Hangul only, titles, notes and translations in English and German; the start section opens the
	// Hangul trainer, and each level section holds two levels of ko-grammar.
	{id: "ko-course", language: "ko", grammarPack: "ko-grammar", wordScheme: "ko-levels", written: []string{"beginner", "intermediate"},
		languages: []string{"en", "de"}, grammarLevels: 2},
	// British English: titles and notes in English, German and Croatian; its texts and examples translated into German
	// and Croatian only (an English course has no English translation); the start section opens en-grammar-de's sounds
	// lessons, and every unit of ≈ A1–B1 has a reading text.
	{id: "en-course", language: "en", grammarPack: "en-grammar-de", wordScheme: "en-levels", written: []string{"a1", "a2", "b1"},
		languages: []string{"en", "de", "hr"}, latin: true},
}

// TestBundledCourses checks the shipped course packs without a database: each loads and passes the import check, is
// CC BY-SA 4.0 and credits the project, names a bundled level scheme, references only lessons of the bundled grammar
// pack and every lesson of a level its section covers once, introduces only characters of the bundled character
// list, and has a reading text with an English translation in every unit of its fully written sections and none
// elsewhere, and, where the course names them, every title, note and translation in each of its languages. The real
// fill and the texts' words are checked against a seeded database (TestBundledCoursesRealFill).
func TestBundledCourses(t *testing.T) {
	for _, b := range bundledCourseList {
		t.Run(b.id, func(t *testing.T) {
			dir := filepath.Join(bundled, b.id)
			p, err := pack.LoadPack(dir)
			if err != nil {
				t.Fatal(err)
			}
			if p.Manifest.ID != b.id || p.Manifest.Language != b.language || p.Manifest.License != "CC-BY-SA-4.0" ||
				!strings.Contains(p.Manifest.Attribution, "qinqin contributors, CC BY-SA 4.0") ||
				!strings.Contains(strings.ToLower(p.Manifest.Attribution), "reviewed by agents") {
				t.Fatalf("manifest: %+v", p.Manifest)
			}
			for _, f := range []string{"LICENSE", "ATTRIBUTION.md", "REVIEW.md"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Error(err)
				}
			}
			_, c, err := courses.CheckPack(p)
			if err != nil {
				t.Fatal(err)
			}
			if c.Levels == nil || c.Levels.Scheme != b.wordScheme {
				t.Fatalf("levels: %+v, want the scheme %s", c.Levels, b.wordScheme)
			}
			if b.charScheme != "" {
				if _, err := os.Stat(filepath.Join(bundled, b.wordScheme, "manifest.json")); err != nil {
					t.Fatalf("the scheme %s is not bundled: %v", b.wordScheme, err)
				}
			} else if !remotePack(t, b.wordScheme) {
				// ru-levels is a remote pack (#421): listed in remote-packs.tsv once the owner pins it.
				t.Logf("the scheme %s is neither bundled nor pinned yet", b.wordScheme)
			}
			for _, missing := range untranslated(c, b.languages) {
				t.Errorf("not in every language %v: %s", b.languages, missing)
			}

			data, err := grammar.ReadData(filepath.Join(bundled, b.grammarPack))
			if err != nil {
				t.Fatal(err)
			}
			levelOf := map[string]string{}
			for _, l := range data.Lessons {
				levelOf[l.ID] = l.Level
			}
			chars := map[string]bool{}
			if b.charScheme != "" {
				chars = characterList(t, b.charScheme, b.charLevels)
			}
			written := map[string]bool{}
			for _, s := range b.written {
				written[s] = true
			}
			used := map[string]int{}
			for _, s := range c.Sections {
				levels := map[string]bool{}
				for _, u := range s.Units {
					for _, g := range u.Grammar {
						packID, id, _ := strings.Cut(g, ":")
						if packID != b.grammarPack || levelOf[id] == "" {
							t.Errorf("unit %s: grammar point %s is not a lesson of %s", u.ID, g, b.grammarPack)
							continue
						}
						used[id]++
						levels[levelOf[id]] = true
					}
					for _, ch := range u.Characters {
						if !chars[ch] {
							t.Errorf("unit %s: %s is not in %s levels 1–%d", u.ID, ch, b.charScheme, b.charLevels)
						}
					}
					hasText := u.Text != nil && (u.Text.Translation["en"] != "" || c.Language == "en" && len(u.Text.Translation) > 0)
					if b.charScheme == "" && len(u.Characters) > 0 {
						t.Errorf("unit %s: characters in a course without a character list", u.ID)
					}
					if written[s.ID] != hasText {
						t.Errorf("unit %s: reading text with a translation %v, want %v", u.ID, hasText, written[s.ID])
					}
					if !b.latin && u.Text != nil && strings.ContainsFunc(u.Text.Body, func(r rune) bool { return r < 0x80 && unicode.IsLetter(r) }) {
						t.Errorf("unit %s: the text has Latin letters", u.ID)
					}
				}
				// A section's grammar is one level of the grammar pack (or as many as the course allows), every lesson of
				// it once.
				if len(levels) > max(1, b.grammarLevels) {
					t.Errorf("section %s: grammar from several levels %v", s.ID, levels)
				}
				for id, l := range levelOf {
					if levels[l] && used[id] != 1 {
						t.Errorf("section %s: lesson %s used %d times, want once", s.ID, id, used[id])
					}
				}
			}
		})
	}
}

// characterList is the set of characters of a bundled character level pack, levels 1..n.
func characterList(t *testing.T, scheme string, n int) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(bundled, scheme, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Levels []struct {
			Entries []json.RawMessage `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, l := range list.Levels[:n] {
		for _, e := range l.Entries {
			var s string
			if json.Unmarshal(e, &s) == nil {
				out[s] = true
			}
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s has no characters", scheme)
	}
	return out
}

// remotePack reports whether remote-packs.tsv lists the pack id.
func remotePack(t *testing.T, id string) bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(bundled, "remote-packs.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if f := strings.Split(line, "\t"); f[0] == id {
			return true
		}
	}
	return false
}

// untranslated lists the course's texts the learner reads in the interface language that lack one of languages:
// section and unit titles, notes (titles, pages, examples' translations, checks) and the reading texts' translations.
func untranslated(c *courses.Course, languages []string) []string {
	var out []string
	need := func(where string, t courses.Title) {
		for _, l := range languages {
			if t[l] == "" {
				out = append(out, where+" ("+l+")")
			}
		}
	}
	// an English course translates its texts and examples into the other languages only
	lines := languages
	if c.Language == "en" {
		lines = slices.DeleteFunc(slices.Clone(languages), func(l string) bool { return l == "en" })
	}
	needLine := func(where string, t courses.Title) {
		for _, l := range lines {
			if t[l] == "" {
				out = append(out, where+" ("+l+")")
			}
		}
	}
	need("course title", c.Title)
	for _, s := range c.Sections {
		need("section "+s.ID, s.Title)
		for _, u := range s.Units {
			need("unit "+u.ID, u.Title)
			if u.Text != nil {
				needLine("unit "+u.ID+" text", u.Text.Translation)
			}
			for _, n := range u.Notes {
				w := "unit " + u.ID + " note " + n.ID
				need(w, n.Title)
				for _, p := range n.Pages {
					need(w+" page", p.Body)
					for _, e := range p.Examples {
						needLine(w+" example "+e.Text, e.Translation)
					}
				}
				for _, ch := range n.Checks {
					need(w+" check", ch.Prompt)
					need(w+" check answer", ch.Answer)
					for _, wr := range ch.Wrong {
						need(w+" check wrong answer", wr)
					}
				}
			}
		}
	}
	return out
}
