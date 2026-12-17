package eligibility_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/eligibility"
	"qinqin/internal/grammar"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// A key word of a grammar point the viewer has learned makes no word salad
// (and no cloze) card; another viewer still gets one.
func TestLearnedGrammarKeyWordMakesNoWordSalad(t *testing.T) {
	lang.Register(lang.Zh{})
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	p, err := pack.LoadPack(dbtest.DictPack(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(ctx, sqlDB, &p); err != nil {
		t.Fatal(err)
	}
	gp := dbtest.WritePack(t, map[string]string{
		"id": "g", "name": "g", "version": "1", "type": "grammar", "language": "zh", "license": "CC0-1.0",
		"attribution": "qinqin tests", "format": "json",
	}, map[string]string{"lessons.json": `{"levels": [{"id": "l1", "name": "L1", "schemeLevels": []}],
		"lessons": [{"id": "xuexi", "level": "l1", "title": "学习", "summary": "s", "pattern": [], "body": ["b"],
		"examples": [{"id": "x1", "text": "我学习。", "reading": "", "translation": "I study.", "focus": "学习", "distractors": []}],
		"words": ["学习"]}]}`})
	gpk, err := pack.LoadPack(filepath.Clean(gp))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(ctx, sqlDB, gpk); err != nil {
		t.Fatal(err)
	}
	e, err := lexicon.Store{DB: sqlDB}.BestWord(ctx, "zh", "学习")
	if err != nil {
		t.Fatal(err)
	}
	alice := dbtest.User(t, sqlDB, "alice")
	bob := dbtest.User(t, sqlDB, "bob")
	ws := dbtest.Workspace(t, sqlDB, alice, "zh")
	for _, u := range []int64{alice, bob} {
		if _, err := sentences.AddUser(ctx, sqlDB, u, e.ID, model.Sentence{Hanzi: "我们学习中文。"}); err != nil {
			t.Fatal(err)
		}
	}
	noSeg := func(string) eligibility.SegmentFunc { return nil }
	kinds := func(user int64) []string {
		t.Helper()
		out, err := eligibility.ForEntries(ctx, sqlDB, noSeg, user, []int64{e.ID})
		if err != nil {
			t.Fatal(err)
		}
		return out[e.ID]
	}
	if k := kinds(alice); !slices.Contains(k, eligibility.Sentence) {
		t.Fatalf("before the lesson alice gets %v, want a sentence card", k)
	}
	if _, err := sqlDB.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES ('g1', ?, ?, 'd', '2026-12-01T00:00:00Z', 'grammar', '{"point":"g:xuexi","mode":"lesson","score":1,"total":1}', '2026-12-01T00:00:00Z')`, alice, ws); err != nil {
		t.Fatal(err)
	}
	k := kinds(alice)
	if slices.Contains(k, eligibility.Sentence) || slices.Contains(k, eligibility.Cloze) || !slices.Contains(k, eligibility.Reverse) {
		t.Errorf("after the lesson alice gets %v, want no sentence or cloze, the rest kept", k)
	}
	if k := kinds(bob); !slices.Contains(k, eligibility.Sentence) {
		t.Errorf("bob gets %v, want a sentence card", k)
	}
}
