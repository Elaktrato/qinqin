package grammar_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/grammar"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// withWords returns zh-mini's lessons with words set per lesson id.
func withWords(t *testing.T, words map[string][]string) string {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal([]byte(miniLessons(t)), &d); err != nil {
		t.Fatal(err)
	}
	for _, l := range d["lessons"].([]any) {
		lesson := l.(map[string]any)
		if w, ok := words[lesson["id"].(string)]; ok {
			lesson["words"] = w
		}
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func points(list []grammar.WordLesson) []string {
	out := []string{}
	for _, l := range list {
		out = append(out, l.Point)
	}
	return out
}

// wordDict imports a zh dictionary with the words the tests name, 地 as a
// word and as a character, and returns the entry ids of each written form
// in id order (the word first).
func wordDict(t *testing.T, sqlDB *sql.DB) map[string][]int64 {
	t.Helper()
	lang.Register(lang.Zh{})
	ctx := context.Background()
	dir := dbtest.WritePack(t, map[string]string{
		"id": "words-dict", "name": "words", "version": "1", "type": "dictionary",
		"language": "zh", "license": "CC0-1.0", "attribution": "qinqin tests", "format": "json",
	}, map[string]string{"dictionary.json": `{"entries": [
	{"written": "是", "kind": "word", "readings": [{"type": "pinyin", "value": "shì"}], "glosses": ["to be"]},
	{"written": "不", "kind": "word", "readings": [{"type": "pinyin", "value": "bù"}], "glosses": ["not"]},
	{"written": "没", "kind": "word", "readings": [{"type": "pinyin", "value": "méi"}], "glosses": ["not have"]},
	{"written": "个", "kind": "word", "readings": [{"type": "pinyin", "value": "gè"}], "glosses": ["measure word"]},
	{"written": "地", "kind": "word", "readings": [{"type": "pinyin", "value": "de"}], "glosses": ["adverbial particle"]},
	{"written": "地", "kind": "character", "readings": [{"type": "pinyin", "value": "dì"}], "glosses": ["ground"]}]}`})
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
		t.Fatal(err)
	}
	rows, err := sqlDB.QueryContext(ctx, `SELECT f.text, e.id FROM forms f JOIN entries e ON e.id = f.entry_id
		WHERE f.deleted_at IS NULL ORDER BY e.kind = 'character', e.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	ids := map[string][]int64{}
	for rows.Next() {
		var (
			text string
			id   int64
		)
		if err := rows.Scan(&text, &id); err != nil {
			t.Fatal(err)
		}
		ids[text] = append(ids[text], id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestLessonsNamingFollowsTheImportedWords(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	ids := wordDict(t, sqlDB)
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是"}, "bu": {"不", "没"}}))); err != nil {
		t.Fatal(err)
	}
	got, err := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["不"][0], []string{"不", "没", "不"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Point != "zh-grammar-mini:bu" || got[0].Pack != "zh-grammar-mini" || got[0].Lesson != "bu" || got[0].Title == "" || got[0].Level == "" {
		t.Fatalf("lessons naming 不 = %+v", got)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "ja", ids["是"][0], []string{"是"}); len(got) != 0 {
		t.Errorf("another language names %+v", got)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["是"][0], nil); got == nil || len(got) != 0 {
		t.Errorf("no forms = %#v, want an empty list", got)
	}
	// A key word names its best word entry only, not another entry spelt the
	// same (here the character 地; in Japanese, JMdict's homographs).
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是", "地"}}))); err != nil {
		t.Fatal(err)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["地"][0], []string{"地"}); len(got) != 1 {
		t.Errorf("the best 地 is named by %v, want the lesson", points(got))
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["地"][1], []string{"地"}); len(got) != 0 {
		t.Errorf("the character 地 is named by %v, want nothing", points(got))
	}
	if id, ok, err := grammar.KeyWordEntry(ctx, sqlDB, "zh", "地"); err != nil || !ok || id != ids["地"][0] {
		t.Errorf("KeyWordEntry(地) = %d, %v, %v; want %d", id, ok, err, ids["地"][0])
	}
	if _, ok, err := grammar.KeyWordEntry(ctx, sqlDB, "zh", "猫"); err != nil || ok {
		t.Errorf("KeyWordEntry(猫) = %v, %v; want not found", ok, err)
	}
	// A re-import with other words replaces them.
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是"}, "ge": {"个"}}))); err != nil {
		t.Fatal(err)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["不"][0], []string{"不"}); len(got) != 0 {
		t.Errorf("after the re-import 不 is named by %+v", points(got))
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["个"][0], []string{"个"}); !slices.Equal(points(got), []string{"zh-grammar-mini:ge"}) {
		t.Errorf("个 is named by %v", points(got))
	}
	// An uninstalled pack names nothing.
	if err := grammar.Uninstall(ctx, sqlDB, "zh-grammar-mini"); err != nil {
		t.Fatal(err)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", ids["是"][0], []string{"是"}); len(got) != 0 {
		t.Errorf("an uninstalled pack names %+v", got)
	}
}

func TestWordsAreValidated(t *testing.T) {
	for name, words := range map[string][]string{
		"blank":    {" "},
		"padded":   {" 是"},
		"twice":    {"是", "是"},
		"too long": {strings.Repeat("是", 21)},
		"too many": strings.Split("a b c d e f g h i j k l m", " "),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := grammar.Import(context.Background(), dbtest.Open(t), packWith(t, "", withWords(t, map[string][]string{"shi": words})))
			if err == nil || !strings.Contains(err.Error(), "words") {
				t.Fatalf("Import = %v, want a words error", err)
			}
		})
	}
}

func TestLearnedPointsAndWords(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是"}, "bu": {"不"}, "ge": {"个"}}))); err != nil {
		t.Fatal(err)
	}
	alice := dbtest.User(t, sqlDB, "alice")
	bob := dbtest.User(t, sqlDB, "bob")
	ws := dbtest.Workspace(t, sqlDB, alice, "zh")
	wsBob := dbtest.Workspace(t, sqlDB, bob, "zh")
	for i, ev := range []struct {
		user, ws int64
		payload  string
	}{
		{alice, ws, `{"point":"zh-grammar-mini:shi","mode":"lesson","score":4,"total":5}`}, // 80 %: learned
		{alice, ws, `{"point":"zh-grammar-mini:bu","mode":"lesson","score":3,"total":5}`},  // 60 %
		{alice, ws, `{"point":"zh-grammar-mini:bu","mode":"review","score":5,"total":5}`},  // a review never learns
		{alice, ws, `{"point":"zh-grammar-mini:ge","mode":"lesson","score":0,"total":0}`},  // no exercises
		{alice, ws, `{"point":"zh-grammar-mini:ge","mode":"lesson","score":6,"total":5}`},  // not a run
		{alice, ws, `{"point":"nope","mode":"lesson","score":5,"total":5}`},                // not a point
		{bob, wsBob, `{"point":"zh-grammar-mini:ge","mode":"lesson","score":5,"total":5}`}, // bob's
	} {
		if _, err := sqlDB.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
			VALUES (?, ?, ?, 'd', '2026-12-01T00:00:00Z', 'grammar', ?, '2026-12-01T00:00:00Z')`, "e"+string(rune('a'+i)), ev.user, ev.ws, ev.payload); err != nil {
			t.Fatal(err)
		}
	}
	learned, err := grammar.LearnedPoints(ctx, sqlDB, alice)
	if err != nil {
		t.Fatal(err)
	}
	if len(learned) != 1 || !learned["zh-grammar-mini:shi"] {
		t.Fatalf("alice learned %v, want only shi", learned)
	}
	words, err := grammar.LearnedWords(ctx, sqlDB, alice)
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 1 || len(words["zh"]) != 1 || !words["zh"]["是"] {
		t.Fatalf("alice's learned words = %v, want zh 是", words)
	}
	if words, _ := grammar.LearnedWords(ctx, sqlDB, bob); !words["zh"]["个"] || words["zh"]["是"] {
		t.Errorf("bob's learned words = %v, want zh 个", words)
	}
}
