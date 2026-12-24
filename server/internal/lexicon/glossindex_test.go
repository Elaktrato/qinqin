package lexicon_test

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
)

// checkGlossIndex indexes the queued senses, then fails the test unless
// the gloss index matches the senses table exactly (FTS5's integrity
// check, which compares an external-content index with its content).
func checkGlossIndex(t *testing.T, st lexicon.Store) {
	t.Helper()
	ctx := context.Background()
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := lexicon.IndexGlosses(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`INSERT INTO sense_glosses_fts (sense_glosses_fts, rank) VALUES ('integrity-check', 1)`); err != nil {
		t.Fatalf("gloss index out of step with senses: %v", err)
	}
}

// queued is the number of senses waiting for the gloss index.
func queued(t *testing.T, st lexicon.Store) int {
	t.Helper()
	var n int
	if err := st.DB.QueryRow(`SELECT COUNT(*) FROM sense_glosses_pending`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// glossIDs is the ids of the gloss-tier hits of text in language en.
func glossIDs(t *testing.T, st lexicon.Store, text string) []int64 {
	t.Helper()
	var ids []int64
	for _, h := range mustSearch(t, st, lexicon.SearchQuery{Text: text, Lang: "en", Limit: 200}) {
		if h.Source == "gloss" {
			ids = append(ids, h.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

func enWord(key string, glosses ...string) *lexicon.Entry {
	return &lexicon.Entry{
		Language: "en", Kind: "word", Key: key, Forms: []lexicon.Form{{Text: "_" + key}},
		Senses: []lexicon.Sense{{Glosses: glosses}},
	}
}

// Every write of senses reaches the index: an insert, a change of glosses,
// a delete, and a sense replaced by a later Put.
func TestGlossIndexFollowsEveryWrite(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "d")
	water := mustPut(t, st, enWord("water", "water", "to irrigate"), d)
	fire := mustPut(t, st, enWord("fire", "fire"), d)
	checkGlossIndex(t, st)
	if got := glossIDs(t, st, "WATER"); !slices.Equal(got, []int64{water}) {
		t.Fatalf("water = %v, want [%d]", got, water)
	}

	if _, err := st.DB.Exec(`UPDATE senses SET glosses = '["blaze"]' WHERE entry_id = ?`, fire); err != nil {
		t.Fatal(err)
	}
	checkGlossIndex(t, st)
	if got := glossIDs(t, st, "fire"); len(got) != 0 {
		t.Errorf("fire after its gloss changed = %v, want none", got)
	}
	if got := glossIDs(t, st, "blaze"); !slices.Equal(got, []int64{fire}) {
		t.Errorf("blaze = %v, want [%d]", got, fire)
	}

	mustPut(t, st, enWord("water", "aqua"), d) // retires the old sense, adds one
	checkGlossIndex(t, st)
	if got := glossIDs(t, st, "irrigate"); len(got) != 0 {
		t.Errorf("irrigate after the sense was replaced = %v, want none", got)
	}
	if got := glossIDs(t, st, "aqua"); !slices.Equal(got, []int64{water}) {
		t.Errorf("aqua = %v, want [%d]", got, water)
	}

	if _, err := st.DB.Exec(`DELETE FROM senses WHERE entry_id = ?`, fire); err != nil {
		t.Fatal(err)
	}
	checkGlossIndex(t, st)
	if got := glossIDs(t, st, "blaze"); len(got) != 0 {
		t.Errorf("blaze after the delete = %v, want none", got)
	}
}

// Senses written without IndexGlosses wait in the queue and are found
// from there; changing or deleting a queued sense touches only the queue,
// and IndexGlosses indexes what is left.
func TestGlossIndexQueue(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "d")
	before := mustPut(t, st, enWord("before", "kept before"), d)
	if n := queued(t, st); n != 0 {
		t.Fatalf("Put left %d senses queued", n)
	}
	ctx := context.Background()
	tx, err := st.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var ids []int64
	for _, k := range []string{"one", "two", "three"} {
		id, err := st.PutTx(ctx, tx, enWord(k, "queued "+k), d)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := queued(t, st); n != 3 {
		t.Fatalf("queued after PutTx: %d, want 3", n)
	}
	if got := glossIDs(t, st, "queued"); !slices.Equal(got, ids) {
		t.Errorf("queued senses found = %v, want %v", got, ids)
	}
	// A queued sense changed, a queued one deleted, an indexed one changed.
	for _, q := range []string{
		`UPDATE senses SET glosses = '["queued changed"]' WHERE entry_id = ` + itoa(ids[0]),
		`DELETE FROM senses WHERE entry_id = ` + itoa(ids[1]),
		`UPDATE senses SET glosses = '["changed before"]' WHERE entry_id = ` + itoa(before),
	} {
		if _, err := st.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if n := queued(t, st); n != 3 {
		t.Errorf("queued after the changes: %d, want 3 (two queued, the changed indexed one)", n)
	}
	if got := glossIDs(t, st, "kept before"); len(got) != 0 {
		t.Errorf("a changed indexed sense still matches its old gloss: %v", got)
	}
	checkGlossIndex(t, st)
	if n := queued(t, st); n != 0 {
		t.Errorf("queued after IndexGlosses: %d, want 0", n)
	}
	if got := glossIDs(t, st, "queued"); !slices.Equal(got, []int64{ids[0], ids[2]}) {
		t.Errorf("queued = %v, want [%d %d]", got, ids[0], ids[2])
	}
	if got := glossIDs(t, st, "changed before"); !slices.Equal(got, []int64{before}) {
		t.Errorf("changed before = %v, want [%d]", got, before)
	}
}

// The index only narrows: the hits are exactly the entries with a gloss
// holding the text (ASCII case folded, as SQLite's LIKE), for texts with
// LIKE wildcards, JSON escapes and non-ASCII letters, long and short,
// before and after the queue is indexed (a short text of caseless letters
// finds its senses through the index's terms).
func TestGlossSearchMatchesSubstrings(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "d")
	glosses := [][]string{
		{"water", "Watercolour"}, {"50% off", "a_c"}, {`say "hi"`, `back\slash`}, {"R&D", "<tag>"},
		{"Éclair", "éclair"}, {"abc", "xyz"}, {"to be", "be on"}, {"日本語"}, {"ab", "c"},
		{"see 好人[hao3 ren2]"}, {"사람", "the 好"}, {"のア"}, {"日"},
	}
	type sense struct {
		id      int64
		glosses []string
	}
	var all []sense
	for i, g := range glosses {
		all = append(all, sense{mustPut(t, st, enWord(string(rune('a'+i)), g...), d), g})
	}
	fold := func(s string) string { // ASCII only, as LIKE
		return strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' {
				return r + 'a' - 'A'
			}
			return r
		}, s)
	}
	texts := []string{
		"water", "WATERC", "% o", "50%", "a_c", "_", "%%%", `"hi"`, `k\s`, `\`, "r&d", "<ta", "Écl", "écl", "ÉCL",
		"abc", "ab", "b", "o b", "e o", "日本", "日本語", "b\",\"c", "zzqx",
		"日", "本", "語", "本語", "好", "好人", "人", "사", "람", "사람", "の", "ア", "のア", "猫", "é", "É",
	}
	for _, indexed := range []bool{false, true} {
		if indexed {
			checkGlossIndex(t, st)
		}
		for _, text := range texts {
			var want []int64
			for _, s := range all {
				for _, g := range s.glosses {
					if strings.Contains(fold(g), fold(text)) {
						want = append(want, s.id)
						break
					}
				}
			}
			slices.Sort(want)
			if got := glossIDs(t, st, text); !slices.Equal(got, want) {
				t.Errorf("indexed=%v %q = %v, want %v", indexed, text, got, want)
			}
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// A long search text of distinct characters stays quick (its index query
// takes a bounded number of trigrams) and still finds a gloss holding it.
func TestGlossSearchLongText(t *testing.T) {
	st := newStore(t)
	d := addDictionary(t, st, "d")
	var b strings.Builder
	for i := range 15000 { // within SQLite's 50,000-byte LIKE pattern limit
		b.WriteRune(rune(0x4e00 + i))
	}
	long := b.String()
	id := mustPut(t, st, enWord("long", "x"+long+"y"), d)
	mustPut(t, st, enWord("other", long[:len(long)/2]), d)
	if got := glossIDs(t, st, long); !slices.Equal(got, []int64{id}) {
		t.Errorf("the long text = %v, want [%d]", got, id)
	}
}
