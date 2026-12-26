package topics_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/topics"
)

// levelList reads a bundled levels pack's levels.json (entries are {form, reading} objects or bare forms).
func levelList(t *testing.T, path string) (map[string][][2]string, []string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Levels []struct {
			Name    string            `json:"name"`
			Entries []json.RawMessage `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string][][2]string{}
	var names []string
	for _, l := range doc.Levels {
		names = append(names, l.Name)
		for _, e := range l.Entries {
			var form string
			if json.Unmarshal(e, &form) == nil {
				out[l.Name] = append(out[l.Name], [2]string{form, ""})
				continue
			}
			var w struct{ Form, Reading string }
			if err := json.Unmarshal(e, &w); err != nil {
				t.Fatal(err)
			}
			out[l.Name] = append(out[l.Name], [2]string{w.Form, w.Reading})
		}
	}
	return out, names
}

// TestShippedFilesParse loads the embedded labels of every language that has them.
func TestShippedFilesParse(t *testing.T) {
	for _, language := range []string{"zh", "ja", "ru", "pt", "es", "ms", "ko", "lt", "en", "it", "fr"} {
		f, err := topics.Load(language)
		if err != nil {
			t.Fatalf("%s: %v", language, err)
		}
		if f == nil || f.Language != language || f.HumanReviewed {
			t.Fatalf("%s: %+v", language, f)
		}
	}
	if f, err := topics.Load("hr"); f != nil || err != nil {
		t.Fatalf("hr (no labels): %v %v", f, err)
	}
}

// TestCoverage is the coverage report's floor on the server's own lookup rule: the share of each level's words
// of the bundled hsk-words and (once #219 has bundled it) jlpt-words lists that have a topic.
func TestCoverage(t *testing.T) {
	floors := []struct {
		language, path string
		level          *regexp.Regexp
		floor          float64
	}{
		{"zh", "../../../plugins/data/hsk-words/levels.json", regexp.MustCompile(`^HSK [123]$`), 0.9},
		{"zh", "../../../plugins/data/hsk-words/levels.json", regexp.MustCompile(`^HSK 4$`), 0.9},
		{"ja", "../../../plugins/data/jlpt-words/levels.json", regexp.MustCompile(`^≈ N[345]$`), 0.85},
	}
	for _, c := range floors {
		f, err := topics.Load(c.language)
		if err != nil {
			t.Fatal(err)
		}
		levels, names := levelList(t, c.path)
		if levels == nil {
			t.Logf("%s: not bundled on this branch, skipped", c.path)
			continue
		}
		for _, name := range names {
			if !c.level.MatchString(name) {
				continue
			}
			words, labelled := 0, 0
			for _, w := range levels[name] {
				words++
				if len(f.TopicsFor(w[0], w[1])) > 0 {
					labelled++
				}
			}
			share := float64(labelled) / float64(words)
			t.Logf("%s %s: %d of %d words (%s%%)", c.language, name, labelled, words, strconv.FormatFloat(100*share, 'f', 1, 64))
			if share < c.floor {
				t.Errorf("%s %s: %.3f of the words have a topic, want at least %.2f", c.language, name, share, c.floor)
			}
		}
	}
}

// TestRussianLabels: the Russian labels (#723) are keyed to ru-words entries (`<stressed form>|<part of speech>`, the
// key the course fill passes to TopicsForKey), carry the stressed form as their reading, and label whole words.
func TestRussianLabels(t *testing.T) {
	f, err := topics.Load("ru")
	if err != nil || f == nil {
		t.Fatalf("ru: %v %v", f, err)
	}
	key := regexp.MustCompile(`^[^|]+\|(noun|verb|adjective|other)$`)
	for _, l := range f.Labels {
		if !key.MatchString(l.Key) || l.Reading == "" || l.Sense != 0 {
			t.Fatalf("label %+v: want a ru-words key, a stressed reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("хлеб|noun"); !slices.Contains(got, "food") {
		t.Errorf("хлеб: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("хлеб", "хлеб"); !slices.Contains(got, "food") {
		t.Errorf("хлеб by form and reading: %v", got)
	}
}

// TestPortugueseLabels: the Portuguese labels (#747) are keyed to pt-words entries (`<headword>|<part of speech>`, with
// `|<n>` for a numbered homograph: the key the course fill passes to TopicsForKey), carry no reading (pt-levels names
// none) and label whole words.
func TestPortugueseLabels(t *testing.T) {
	f, err := topics.Load("pt")
	if err != nil || f == nil {
		t.Fatalf("pt: %v %v", f, err)
	}
	key := regexp.MustCompile(`^[^|]+\|(noun|verb|adjective|adverb|pronoun|preposition|conjunction|determiner|article|numeral|interjection|contraction|phrase|particle)(\|[0-9]+)?$`)
	for _, l := range f.Labels {
		if !key.MatchString(l.Key) || l.Reading != "" || l.Sense != 0 || !strings.HasPrefix(l.Key, l.Form+"|") {
			t.Fatalf("label %+v: want a pt-words key of its form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("pão|noun"); !slices.Contains(got, "food") {
		t.Errorf("pão: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("autocarro", ""); !slices.Contains(got, "transport") {
		t.Errorf("autocarro by form: %v, want transport", got)
	}
}

// TestSpanishLabels: the Spanish labels (#207) are keyed to es-words entries (`<headword>|<part of speech>`, with `|<n>`
// for a numbered homograph: the key the course fill passes to TopicsForKey), carry no reading (es-levels names none) and
// label whole words, for the Spanish of Spain (coche, not carro).
func TestSpanishLabels(t *testing.T) {
	f, err := topics.Load("es")
	if err != nil || f == nil {
		t.Fatalf("es: %v %v", f, err)
	}
	key := regexp.MustCompile(`^[^|]+\|(noun|verb|adjective|adverb|pronoun|preposition|conjunction|determiner|article|numeral|interjection|contraction|phrase|particle|name)(\|[0-9]+)?$`)
	for _, l := range f.Labels {
		if !key.MatchString(l.Key) || l.Reading != "" || l.Sense != 0 || !strings.HasPrefix(l.Key, l.Form+"|") {
			t.Fatalf("label %+v: want an es-words key of its form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("pan|noun"); !slices.Contains(got, "food") {
		t.Errorf("pan: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("coche", ""); !slices.Contains(got, "transport") {
		t.Errorf("coche by form: %v, want transport", got)
	}
}

// TestMalayLabels: the Malay labels (#210) are keyed by the written word (the Malay dictionaries' key, which the course
// fill passes to TopicsForKey), carry no reading and label whole words.
func TestMalayLabels(t *testing.T) {
	f, err := topics.Load("ms")
	if err != nil || f == nil {
		t.Fatalf("ms: %v %v", f, err)
	}
	for _, l := range f.Labels {
		if l.Key != l.Form || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want the written word as key, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("nasi"); !slices.Contains(got, "food") {
		t.Errorf("nasi: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("bas", ""); !slices.Contains(got, "transport") {
		t.Errorf("bas by form: %v, want transport", got)
	}
}

// TestKoreanLabels: the Korean labels (#209) are keyed by the ko-words entry key (`krdict:<id>`, `krdict:<id>/<written>`
// for a phrase, the key the course fill passes to TopicsForKey), so homographs are labelled apart; they carry no reading and no sense rows, keep the
// Basic Korean Dictionary's licence, and are suggestions no teacher has reviewed yet.
func TestKoreanLabels(t *testing.T) {
	f, err := topics.Load("ko")
	if err != nil || f == nil {
		t.Fatalf("ko: %v %v", f, err)
	}
	if f.License != "CC-BY-SA-2.0-KR" || f.HumanReviewed {
		t.Fatalf("license %q, humanReviewed %v", f.License, f.HumanReviewed)
	}
	key := regexp.MustCompile(`^krdict:[0-9]+(/.+)?$`)
	for _, l := range f.Labels {
		if !key.MatchString(l.Key) || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want a krdict key, no reading and no sense", l)
		}
		if l.Review != "suggested" && l.Review != "confirmed" && l.Review != "changed" && l.Review != "adjudicated" {
			t.Fatalf("label %+v: review %q", l, l.Review)
		}
	}
	for _, c := range []struct{ key, form, topic string }{
		{"krdict:66371", "사과 (apple)", "food"},
		{"krdict:15830", "사과 (apology)", "greetings"},
		{"krdict:61117", "차 (tea)", "drink"},
		{"krdict:62525", "차 (car)", "transport"},
		{"krdict:73276", "학교", "school"},
	} {
		if got := f.TopicsForKey(c.key); !slices.Contains(got, c.topic) {
			t.Errorf("%s (%s): %v, want %s among its topics", c.form, c.key, got, c.topic)
		}
	}
	if got := f.TopicsForKey("krdict:66371"); slices.Contains(got, "greetings") {
		t.Errorf("사과 (apple) takes the apology's topics: %v", got)
	}
}

// TestLithuanianLabels: the Lithuanian labels (#206) are keyed by the lt-words entry ("<word>|<part of speech>", which the
// course fill passes to TopicsForKey), carry no reading and label whole words.
func TestLithuanianLabels(t *testing.T) {
	f, err := topics.Load("lt")
	if err != nil || f == nil {
		t.Fatalf("lt: %v %v", f, err)
	}
	for _, l := range f.Labels {
		word, _, ok := strings.Cut(l.Key, "|")
		if !ok || word != l.Form || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want the lt-words key of the form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("duona|noun"); !slices.Contains(got, "food") {
		t.Errorf("duona: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("autobusas", ""); !slices.Contains(got, "transport") {
		t.Errorf("autobusas by form: %v, want transport", got)
	}
}

// TestEnglishLabels: the English labels are keyed by the en-words entry ("<word>|<part of speech>", the entry the
// en-levels form resolves to, which the course fill passes to TopicsForKey), carry no reading and label whole words.
func TestEnglishLabels(t *testing.T) {
	f, err := topics.Load("en")
	if err != nil || f == nil {
		t.Fatalf("en: %v %v", f, err)
	}
	for _, l := range f.Labels {
		word, _, ok := strings.Cut(l.Key, "|")
		if !ok || word != l.Form || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want the en-words key of the form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("bread|noun"); !slices.Contains(got, "food") {
		t.Errorf("bread: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("bus", ""); !slices.Contains(got, "transport") {
		t.Errorf("bus by form: %v, want transport", got)
	}
}

// TestItalianLabels: the Italian labels are keyed by the it-words entry ("<word>|<part of speech>", the entry the
// it-levels form resolves to), carry no reading and label whole words.
func TestItalianLabels(t *testing.T) {
	f, err := topics.Load("it")
	if err != nil || f == nil {
		t.Fatalf("it: %v %v", f, err)
	}
	for _, l := range f.Labels {
		word, _, ok := strings.Cut(l.Key, "|")
		if !ok || word != l.Form || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want the it-words key of the form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("pane|noun"); !slices.Contains(got, "food") {
		t.Errorf("pane: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("treno", ""); !slices.Contains(got, "transport") {
		t.Errorf("treno by form: %v, want transport", got)
	}
	// A level row that names its entry is labelled under that key, the one the course fill reads (riso the rice, gelato
	// the noun), not under the first entry of its form.
	for key, topic := range map[string]string{"riso|noun|2": "food", "gelato|noun": "food", "e|conjunction": "function", "medico|noun": "health"} {
		if got := f.TopicsForKey(key); !slices.Contains(got, topic) {
			t.Errorf("%s: %v, want %s among its topics", key, got, topic)
		}
	}
}

// TestFrenchLabels: the French labels (scripts/topics/fr) are keyed by the fr-words entry ("<word>|<part of speech>",
// the entry the fr-levels form resolves to), carry no reading and label whole words.
func TestFrenchLabels(t *testing.T) {
	f, err := topics.Load("fr")
	if err != nil || f == nil {
		t.Fatalf("fr: %v %v", f, err)
	}
	for _, l := range f.Labels {
		word, _, ok := strings.Cut(l.Key, "|")
		if !ok || word != l.Form || l.Reading != "" || l.Sense != 0 {
			t.Fatalf("label %+v: want the fr-words key of the form, no reading and no sense", l)
		}
	}
	if got := f.TopicsForKey("pain|noun"); !slices.Contains(got, "food") {
		t.Errorf("pain: %v, want food among its topics", got)
	}
	if got := f.TopicsFor("train", ""); !slices.Contains(got, "transport") {
		t.Errorf("train by form: %v, want transport", got)
	}
	// A level row that names its entry (level-keys) is labelled under that key, the one the course fill reads.
	for key, topic := range map[string]string{"pas|adverb": "function", "la|determiner": "function", "dîner|noun": "food", "portable|noun": "technology"} {
		if got := f.TopicsForKey(key); !slices.Contains(got, topic) {
			t.Errorf("%s: %v, want %s among its topics", key, got, topic)
		}
	}
}
