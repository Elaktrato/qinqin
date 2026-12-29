package courses

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	_ "modernc.org/sqlite"

	"qinqin/internal/freq"
	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lemmapack"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/segment"
)

// bundledCourses are the shipped course packs (plugins/data).
var bundledCourses = []string{"zh-course", "ja-course", "ru-course", "de-course", "pt-course", "es-course", "ms-course", "lt-course", "ko-course", "en-course", "it-course", "fr-course"}

// specialCourses are the bundled specialised courses: their words are their own, each must be in the dictionary.
var specialCourses = []string{"ja-keigo", "ja-travel", "ja-culture", "ja-yakuwarigo", "ja-goroawase", "ja-kansai", "zh-travel", "zh-culture", "zh-business", "es-travel", "es-culture", "de-travel", "de-culture", "de-work", "ko-travel", "ko-culture", "pt-travel", "pt-culture", "pt-paperwork", "ru-travel", "ru-culture", "lt-travel", "lt-culture", "ms-travel", "ms-culture", "fr-travel", "fr-culture", "it-travel", "it-culture", "en-travel", "en-culture"}

// maxNewWords is how many words a unit's reading text may have that the learner has not reached by then: words the
// segmenter finds whose entry is not among the words of this unit and the units before it (plan #223, ruling 12).
const maxNewWords = 4

// grammarPOS are the parts of speech (first sense, JMdict tags) of the grammar words a text may use without the level
// list: particles, the copula and auxiliaries, which the grammar lessons teach (plan #223, ruling 12).
var grammarPOS = map[string]bool{"prt": true, "cop": true, "aux": true, "aux-v": true, "aux-adj": true}

// grammarWords are the words of a language a text may use without the level list because the grammar lessons teach
// them and the dictionaries have no entry of their own for them: German's contractions of a preposition and an article
// (de-grammar-hr a1-time-prepositions, a1-place-in-nach-zu, a2-dative-prepositions) and the parts of English
// contractions.
var grammarWords = map[string]map[string]bool{
	"de": {"am": true, "im": true, "ins": true, "zum": true, "zur": true, "beim": true, "vom": true, "ans": true, "aufs": true},
	// Italian: the elided articles, articulated prepositions and pronouns the grammar lessons teach (it-grammar
	// a1-definite-articles, a1-indefinite-articles, a1-articulated-prepositions, a1-ce-ci-sono, a1-ne-ci-basics), which a text writes with an
	// apostrophe and the lookup reads apart (l'acqua: l, acqua; c'è: c, è), and the article un.
	"it": {"l": true, "un": true, "all": true, "dell": true, "nell": true, "sull": true, "dall": true, "quest": true,
		"quell": true, "c": true, "d": true, "n": true, "m": true, "t": true, "s": true, "v": true},
	// French: the elided articles, pronouns, ne, de and que the grammar lessons teach (fr-grammar sounds-elision,
	// a1-definite-articles, a1-negation), which a text writes with an apostrophe and the lookup reads apart (l'eau: l,
	// eau; j'ai: j, ai; qu'il: qu, il); aujourd'hui, quelqu'un and d'accord stay whole.
	"fr": {"l": true, "j": true, "d": true, "m": true, "t": true, "s": true, "n": true, "c": true, "qu": true,
		"jusqu": true, "lorsqu": true, "puisqu": true},
	// English: the pieces of the contractions the grammar lessons teach (a1-be, a1-present-simple-questions, a2-will …),
	// which a text writes with an apostrophe and this check reads apart at it (don't: don, t).
	"en": {"s": true, "t": true, "m": true, "re": true, "ve": true, "ll": true, "d": true, "don": true, "doesn": true,
		"didn": true, "isn": true, "aren": true, "wasn": true, "weren": true, "haven": true, "hasn": true, "hadn": true,
		"couldn": true, "wouldn": true, "shouldn": true, "mustn": true, "won": true, "shan": true, "needn": true},
}

// TestBundledCoursesRealFill fills the shipped courses from a database seeded with the bundled packs
// (`qinqin seed --packs plugins/data`; for Russian, with the packs a local russianpacks build wrote, #725), when
// QINQIN_COURSE_DB names its qinqin.db, and checks that the fill places
// the words, that every grammar point is installed, and that every reading text stays within the words reached by
// its unit (at most maxNewWords others, which the reading lesson shows with a reading and a gloss). It logs the
// counts per section and each text's new words. QINQIN_COURSE_PACKS overrides the packs' root (a draft) and
// QINQIN_COURSE_DUMP names a directory for the filled courses and the texts' segmentation (for review). Skipped
// without the variable: the dictionaries and level lists are not in the test's reach otherwise.
func TestBundledCoursesRealFill(t *testing.T) {
	path := os.Getenv("QINQIN_COURSE_DB")
	if path == "" {
		t.Skip("QINQIN_COURSE_DB is not set")
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
	// Russian is looked up through its form index (lemma-forms packs), live once loaded (#716).
	if err := lemmaforms.Reload(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	// Portuguese takes attached pronouns off a verb (chamo-me) and German finds a word's dictionary form by its
	// lemma-rules pack, as the reader does (#741).
	if err := lemmapack.Reload(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	root := os.Getenv("QINQIN_COURSE_PACKS")
	if root == "" {
		root = filepath.Join("..", "..", "..", "plugins", "data")
	}
	dump := os.Getenv("QINQIN_COURSE_DUMP")
	ctx := context.Background()
	seg := segment.Service{Lookup: lookup.Service{Lexicon: lexicon.Store{DB: db}, Freq: freq.Store{DB: db}, DB: db}, WithReadings: true}
	for _, id := range bundledCourses {
		t.Run(id, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, id, DataFile))
			if err != nil {
				t.Fatal(err)
			}
			c, err := Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			g, err := gather(ctx, db, Pack{}, c)
			if err != nil {
				t.Fatal(err)
			}
			if g.in.Levels == nil {
				t.Fatalf("the level scheme %s is not installed", c.Levels.Scheme)
			}
			f := Fill(c, g.in)
			t.Logf("%s: %d candidates, %d placed (%d by topic), %d unplaced", id, f.Counts.Candidates, f.Counts.Placed, f.Counts.ByTopic, f.Counts.Unplaced)
			unplacedBy := map[int]int{}
			for _, u := range f.Unplaced {
				unplacedBy[u.Level]++
			}
			for _, s := range f.Sections {
				if s.Level == nil {
					continue
				}
				n, smallest, largest := 0, -1, 0
				for _, u := range s.Units {
					n += len(u.Words)
					if smallest < 0 || len(u.Words) < smallest {
						smallest = len(u.Words)
					}
					largest = max(largest, len(u.Words))
				}
				t.Logf("  %s (%s): %d units, %d placed, %d unplaced, %d–%d words a unit", s.ID, *s.LevelName, len(s.Units), n, unplacedBy[*s.Level], smallest, largest)
			}
			// The words of a level all have a unit: a few unplaced (a character introduced late) are a skeleton bug.
			if f.Counts.Unplaced > 0 {
				forms := []string{}
				for _, u := range f.Unplaced {
					forms = append(forms, u.Form)
				}
				t.Errorf("%d words unplaced: %s", f.Counts.Unplaced, strings.Join(forms, " "))
			}
			for _, s := range f.Sections {
				for _, u := range s.Units {
					for _, l := range u.Lessons {
						if l.Kind == KindGrammar && !l.Available {
							t.Errorf("unit %s: grammar point %s is not installed", u.ID, l.Point)
						}
					}
				}
			}
			report := checkTexts(ctx, t, seg, c.Language, f)
			if dump != "" {
				out, _ := json.MarshalIndent(map[string]any{"filled": f, "texts": report}, "", " ")
				if err := os.WriteFile(filepath.Join(dump, id+".json"), out, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// textReport is one reading text checked against the words reached by its unit.
type textReport struct {
	Unit    string `json:"unit"`
	Reached int    `json:"reached"`
	// Reading is the text read with the fewest new words (plan #223, ruling 12): each token a dictionary
	// match, marked * when new, + when a grammar word.
	Reading []string `json:"reading"`
	New     []string `json:"new"`
	// Reader is the reading lesson's own segmentation (the server's segmenter); Shown its tokens that get a reading
	// because their entry is not a reached word's: what the learner sees marked.
	Reader []string `json:"reader"`
	Shown  []string `json:"shown"`
}

// checkTexts checks each unit's text against the words the learner has reached by the end of the unit (the words of
// this unit and every unit before it): read with the fewest new words, using every dictionary match at every position
// (the greedy segmenter of the reading lesson can split a text against its words), at most maxNewWords new words. A
// match is known when its entry is a reached word, or its text, dictionary form or compound stem is a reached word's
// form (another entry of the same word), or it is a grammar word (grammarPOS). A set phrase among the reached words
// (a word of several words, bom dia, faz favor) counts as met where it stands whole in the text, every word of it,
// although the reading lesson's segmenter reads it a word at a time (the client's readingText.ts reachedPhrases). It
// also records the reading lesson's own segmentation, for review.
func checkTexts(ctx context.Context, t *testing.T, seg segment.Service, language string, f Filled) []textReport {
	t.Helper()
	reached := map[int64]bool{}
	forms := map[string]bool{}
	var phrases []string
	var out []textReport
	for _, s := range f.Sections {
		for _, u := range s.Units {
			for _, w := range u.Words {
				reached[w.EntryID] = true
				forms[w.Form] = true
				if p := strings.TrimSpace(w.Form); strings.ContainsFunc(p, unicode.IsSpace) {
					phrases = append(phrases, strings.ToLower(p))
				}
				// An inflected form of a reached word (bin, gefahren, Bücher) is not a new word: German entries keep
				// their tables as attrs (docs/contracts/inflection).
				for _, f := range tableForms(ctx, t, seg.Lookup.Lexicon, w.EntryID) {
					forms[f] = true
				}
			}
			if u.Text == nil {
				continue
			}
			r := textReport{Unit: u.ID, Reached: len(reached)}
			r.Reading, r.New = bestReading(ctx, t, seg.Lookup, language, u.Text.Body, reached, forms, grammarWords[language], phrases)
			matches, err := seg.Segment(ctx, language, u.Text.Body)
			if err != nil {
				t.Fatal(err)
			}
			spans := phraseSpans([]rune(u.Text.Body), phrases)
			for _, m := range matches {
				if len(m.Entries) == 0 {
					continue
				}
				if reached[m.Entries[0].ID] || slices.ContainsFunc(spans, func(s [2]int) bool { return m.Start >= s[0] && m.End <= s[1] }) {
					r.Reader = append(r.Reader, m.Surface)
					continue
				}
				r.Reader = append(r.Reader, m.Surface+"*")
				r.Shown = append(r.Shown, m.Surface)
			}
			t.Logf("  text %s: %d new: %s (the reading lesson marks %d: %s)", u.ID, len(r.New), strings.Join(r.New, ", "), len(r.Shown), strings.Join(r.Shown, " "))
			if len(r.New) > maxNewWords {
				t.Errorf("unit %s: the text has %d new words, at most %d: %s", u.ID, len(r.New), maxNewWords, strings.Join(r.New, ", "))
			}
			out = append(out, r)
		}
	}
	return out
}

// bestReading reads text with the fewest new words (then the fewest tokens) over every dictionary match at every
// position, and returns its tokens and its distinct new words.
func bestReading(ctx context.Context, t *testing.T, ls lookup.Service, language, text string, reached map[int64]bool, forms, grammar map[string]bool, phrases []string) ([]string, []string) {
	t.Helper()
	type step struct {
		cost, tokens, prev int
		token, mark        string
		entry              int64
	}
	runes := []rune(text)
	spaced := lang.ProfileOf(language).Segmentation == "spaces"
	best := make([]*step, len(runes)+1)
	best[0] = &step{prev: -1}
	relax := func(to int, from int, add int, token, mark string, entry int64) {
		b := best[from]
		c := &step{cost: b.cost + add, tokens: b.tokens, prev: from, token: token, mark: mark, entry: entry}
		if token != "" {
			c.tokens++
		}
		if o := best[to]; o == nil || c.cost < o.cost || (c.cost == o.cost && c.tokens < o.tokens) {
			best[to] = c
		}
	}
	starts := map[int][]int{}
	for _, s := range phraseSpans(runes, phrases) {
		starts[s[0]] = append(starts[s[0]], s[1])
	}
	for i := range runes {
		if best[i] == nil {
			continue
		}
		if !unicode.IsLetter(runes[i]) {
			relax(i+1, i, 0, "", "", 0)
			continue
		}
		for _, end := range starts[i] {
			relax(end, i, 0, string(runes[i:end]), "", -1)
		}
		l := lookup.LangOf(language)
		l.Budget = lookup.NewBudget(lookup.MaxRequestWork)
		results, err := ls.LookupIn(ctx, l, text, i, nil)
		if err != nil {
			t.Fatal(err)
		}
		relax(i+1, i, 1, string(runes[i]), "*", -1)
		// In a language written with spaces (Russian), a word the dictionary does not know (a name) is one new word,
		// not one per letter.
		if spaced && (i == 0 || !unicode.IsLetter(runes[i-1])) {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || runes[j] == '-' && j+1 < len(runes) && unicode.IsLetter(runes[j+1])) {
				j++
			}
			word := string(runes[i:j])
			switch {
			case grammar[strings.ToLower(word)]:
				relax(j, i, 0, word, "+", -1)
			case forms[strings.ToLower(word)] || forms[word]:
				// a reached form the lookup does not find as written (a capital at the start of a sentence)
				relax(j, i, 0, word, "", -1)
			default:
				relax(j, i, 1, word, "*", -1)
			}
		}
		for _, res := range results {
			switch {
			case reached[res.EntryID] || forms[res.Matched] || forms[res.Lemma] || (res.Stem != "" && forms[res.Stem]) ||
				(spaced && forms[strings.ToLower(res.Matched)]):
				relax(res.End, i, 0, res.Matched, "", res.EntryID)
			case len(res.Senses) > 0 && slices.ContainsFunc(res.Senses[0].POS, func(p string) bool { return grammarPOS[p] }):
				relax(res.End, i, 0, res.Matched, "+", res.EntryID)
			default:
				relax(res.End, i, 1, res.Matched, "*", res.EntryID)
			}
		}
	}
	var tokens, news []string
	seen := map[string]bool{}
	for at := len(runes); at > 0; at = best[at].prev {
		st := best[at]
		if st.token == "" {
			continue
		}
		tokens = append(tokens, st.token+st.mark)
		keys := []string{st.token}
		if st.entry > 0 {
			keys[0] = fmt.Sprint(st.entry)
		}
		if spaced {
			// A capital at the start of a sentence is the same word (Вы, вы).
			keys = append(keys, strings.ToLower(st.token))
		}
		if st.mark == "*" && !slices.ContainsFunc(keys, func(k string) bool { return seen[k] }) {
			for _, k := range keys {
				seen[k] = true
			}
			news = append(news, st.token)
		}
	}
	slices.Reverse(tokens)
	slices.Reverse(news)
	return tokens, news
}

// phraseSpans returns where the phrases (lower case) stand in runes as whole words, case aside: [start, end) in code
// points.
func phraseSpans(runes []rune, phrases []string) [][2]int {
	lower := []rune(strings.ToLower(string(runes)))
	if len(lower) != len(runes) {
		return nil
	}
	letter := func(i int) bool {
		return i >= 0 && i < len(lower) && (unicode.IsLetter(lower[i]) || unicode.Is(unicode.Mn, lower[i]))
	}
	var out [][2]int
	for _, p := range phrases {
		want := []rune(p)
		for i := 0; i+len(want) <= len(lower); i++ {
			if !letter(i-1) && !letter(i+len(want)) && slices.Equal(lower[i:i+len(want)], want) {
				out = append(out, [2]int{i, i + len(want)})
			}
		}
	}
	return out
}

// tableForms returns the words of an entry's inflection tables (attrs declension, conjugation, comparison): each cell's
// last word, without the article or pronoun ("die Häuser" → Häuser, "ich bin" → bin), and a participle's.
func tableForms(ctx context.Context, t *testing.T, lx lexicon.Store, id int64) []string {
	t.Helper()
	e, err := lx.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			for _, w := range strings.Fields(x) {
				w = strings.Trim(w, ",;()!.")
				if w != "" {
					out = append(out, w)
				}
			}
		case []any:
			for _, y := range x {
				walk(y)
			}
		case map[string]any:
			for _, y := range x {
				walk(y)
			}
		}
	}
	for _, k := range []string{"declension", "conjugation", "comparison"} {
		var v any
		if raw := e.Attrs[k]; raw != "" && json.Unmarshal([]byte(raw), &v) == nil {
			walk(v)
		}
	}
	return out
}

// TestSpecialCoursesRealFill fills the bundled specialised courses from a seeded database (QINQIN_COURSE_DB, as
// TestBundledCoursesRealFill): every word a unit lists is in the dictionary, no unit lists a word another took first,
// and every grammar point is installed (a course whose language the database lacks is skipped). The texts are logged with their unmet words for review, not judged: a
// specialised course is taken after the base course, whose words it does not list.
func TestSpecialCoursesRealFill(t *testing.T) {
	path := os.Getenv("QINQIN_COURSE_DB")
	if path == "" {
		t.Skip("QINQIN_COURSE_DB is not set")
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
	root := os.Getenv("QINQIN_COURSE_PACKS")
	if root == "" {
		root = filepath.Join("..", "..", "..", "plugins", "data")
	}
	ctx := context.Background()
	for _, id := range specialCourses {
		t.Run(id, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, id, DataFile))
			if err != nil {
				t.Fatal(err)
			}
			c, err := Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			var n int
			if err := db.QueryRowContext(ctx, "SELECT count(*) FROM entries WHERE language = ?", c.Language).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n == 0 {
				t.Skipf("the database has no %s dictionary", c.Language)
			}
			g, err := gather(ctx, db, Pack{}, c)
			if err != nil {
				t.Fatal(err)
			}
			f := Fill(c, g.in)
			if os.Getenv("QINQIN_COURSE_GLOSSES") != "" {
				logGlosses(t, ctx, db, c, g.in.Listed)
			}
			t.Logf("%s: %d listed, %d placed, %d unplaced", id, f.Counts.Candidates, f.Counts.Placed, f.Counts.Unplaced)
			for _, u := range f.Unplaced {
				t.Errorf("not in the dictionary: %s %s", u.Form, u.Reading)
			}
			if f.Counts.Placed+f.Counts.Unplaced != f.Counts.Candidates {
				t.Errorf("%d listed words are taught twice", f.Counts.Candidates-f.Counts.Placed-f.Counts.Unplaced)
			}
			for _, s := range f.Sections {
				for _, u := range s.Units {
					forms := []string{}
					for _, w := range u.Words {
						forms = append(forms, w.Form+"【"+w.Reading+"】")
					}
					t.Logf("  %s: %s", u.ID, strings.Join(forms, " "))
					for _, l := range u.Lessons {
						if l.Kind == KindGrammar && !l.Available {
							t.Errorf("unit %s: grammar point %s is not installed", u.ID, l.Point)
						}
					}
				}
			}
		})
	}
}

// logGlosses logs each listed word with the first English gloss of the entry it resolved to (QINQIN_COURSE_GLOSSES),
// so a reviewer can see that a spelling with several entries (Korean 약: medicine or anger) became the word meant.
func logGlosses(t *testing.T, ctx context.Context, db *sql.DB, c *Course, listed map[string]ListWord) {
	t.Helper()
	ids := []int64{}
	for _, w := range listed {
		ids = append(ids, w.EntryID)
	}
	es, err := entries(ctx, lexicon.Store{DB: db}, ids)
	if err != nil {
		t.Fatal(err)
	}
	gloss := map[int64]string{}
	for _, e := range es {
		for _, s := range e.Senses {
			if len(s.Glosses) > 0 && (s.GlossLanguage == "" || s.GlossLanguage == "en") {
				gloss[e.ID] = strings.Join(s.Glosses, "; ")
				break
			}
		}
	}
	for _, s := range c.Sections {
		for _, u := range s.Units {
			for _, w := range u.Words {
				if lw, ok := listed[w.Spelling]; ok {
					shown := gloss[lw.EntryID]
					if w.Meaning != nil {
						shown = "[course] " + w.Meaning["en"]
					}
					t.Logf("gloss %s\t%s\t%s", u.ID, w.Spelling, shown)
				}
			}
		}
	}
}
