package grammar_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/grammar"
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

func TestLessonsNamingFollowsTheImportedWords(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是"}, "bu": {"不", "没"}}))); err != nil {
		t.Fatal(err)
	}
	got, err := grammar.LessonsNaming(ctx, sqlDB, "zh", []string{"不", "没", "不"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Point != "zh-grammar-mini:bu" || got[0].Pack != "zh-grammar-mini" || got[0].Lesson != "bu" || got[0].Title == "" || got[0].Level == "" {
		t.Fatalf("lessons naming 不 = %+v", got)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "ja", []string{"是"}); len(got) != 0 {
		t.Errorf("another language names %+v", got)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", nil); got == nil || len(got) != 0 {
		t.Errorf("no forms = %#v, want an empty list", got)
	}
	// A re-import with other words replaces them.
	if _, err := grammar.Import(ctx, sqlDB, packWith(t, "", withWords(t, map[string][]string{"shi": {"是"}, "ge": {"个"}}))); err != nil {
		t.Fatal(err)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", []string{"不"}); len(got) != 0 {
		t.Errorf("after the re-import 不 is named by %+v", points(got))
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", []string{"个", "是"}); !slices.Equal(points(got), []string{"zh-grammar-mini:shi", "zh-grammar-mini:ge"}) {
		t.Errorf("个 and 是 are named by %v, want the pack's lesson order", points(got))
	}
	// An uninstalled pack names nothing.
	if err := grammar.Uninstall(ctx, sqlDB, "zh-grammar-mini"); err != nil {
		t.Fatal(err)
	}
	if got, _ := grammar.LessonsNaming(ctx, sqlDB, "zh", []string{"是"}); len(got) != 0 {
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
