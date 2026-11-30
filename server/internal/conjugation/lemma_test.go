package conjugation_test

import (
	"slices"
	"strings"
	"testing"

	"qinqin/internal/lemma"
)

// lemmaClasses are the reader lemmatizer's word classes (server/internal/
// lemma/tables/ja.json "classes") that reach a word of an engine class;
// none for な-adjectives (the lemmatizer has no copula rules). A class
// with its own table class (v5aru, v5u-s, vs-s) is reached by it or by the
// general one whose tags it shares (v5, vs); the engine's adj-ix 良い is
// JMdict's adj-i 良い, so its kanji forms reach it through adj-i (#351).
func lemmaClasses(class string) []string {
	switch {
	case class == "v1" || class == "v1-s":
		return []string{"v1"}
	case class == "v5aru" || class == "v5u-s":
		return []string{"v5", class}
	case strings.HasPrefix(class, "v5"):
		return []string{"v5"}
	case class == "vk":
		return []string{"vk"}
	case class == "vs-i":
		return []string{"vs"}
	case class == "vs-s":
		return []string{"vs", "vs-s"}
	case class == "adj-i":
		return []string{"adj-i"}
	case class == "adj-ix":
		return []string{"adj-ix", "adj-i"}
	}
	return nil
}

// TestFormsDeinflect is the shared rule with the reader (#165): every form
// the engine's fixture expects, written and read, lemmatizes back to its
// word through the Japanese rule table, unless the fixture lists it in
// lemmaGaps ("<word> <form>"); and every listed gap really is one, so the list stays honest.
func TestFormsDeinflect(t *testing.T) {
	fx := loadForms(t)
	table := lemma.For("ja")
	reaches := func(surface string, words []string, classes []string) bool {
		if slices.Contains(words, surface) {
			return true
		}
		return slices.ContainsFunc(table.Deinflect(surface), func(c lemma.Candidate) bool {
			return slices.Contains(words, c.Form) && slices.Contains(classes, c.Class)
		})
	}
	gaps := map[string]bool{}
	for _, g := range fx.LemmaGaps {
		gaps[g] = true
	}
	seen := map[string]bool{}
	for _, c := range fx.Conjugate {
		class := lemmaClasses(c.Class)
		if class == nil {
			continue
		}
		written := append([]string{c.Written}, c.Spellings...)
		for id, f := range c.Forms {
			for _, side := range []struct {
				surfaces, words []string
			}{{f.Written, written}, {f.Reading, []string{c.Reading}}} {
				for _, surface := range side.surfaces {
					ok := reaches(surface, side.words, class)
					key := side.words[0] + " " + surface
					switch {
					case gaps[key]:
						seen[key] = true
						if ok {
							t.Errorf("%s %s: %s lemmatizes to %v now; remove it from lemmaGaps", c.Name, id, surface, side.words)
						}
					case !ok:
						t.Errorf("%s %s: %s does not lemmatize to %v (%s); fix the table or list it in lemmaGaps", c.Name, id, surface, side.words, class)
					}
				}
			}
		}
	}
	for _, g := range fx.LemmaGaps {
		if !seen[g] {
			t.Errorf("lemmaGaps lists %s, which no case has", g)
		}
	}
}
