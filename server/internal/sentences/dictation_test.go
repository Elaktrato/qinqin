package sentences_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/model"
	"qinqin/internal/sentences"
)

// The dictation list is the caller's own saved sentences of the language:
// one item per text (the lowest id, every entry it was saved for), newest
// first; AI-written, deleted, other users' and pack sentences are left out.
func TestSavedForDictation(t *testing.T) {
	lang.Register(lang.Zh{})
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	nihao, xiexie := seedWords(t, sqlDB)
	if _, err := sqlDB.Exec(`INSERT INTO users (id, username, hash, updated_at) VALUES (1, 'u', 'x', '2026-01-01T00:00:00Z'), (2, 'v', 'x', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sentences.ImportPack(ctx, sqlDB, buildPack(t, "mini", `{"entries":[{"word":"你好","sentences":[{"hanzi":"你好，世界。","translation":"Hello, world."}]}]}`)); err != nil {
		t.Fatal(err)
	}
	add := func(user, entry int64, text, translation string) int64 {
		t.Helper()
		id, err := sentences.AddUser(ctx, sqlDB, user, entry, model.Sentence{Hanzi: text, Translation: translation})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := add(1, nihao, "你好，谢谢。", "")
	add(1, xiexie, " 你好，谢谢。\n", "Hello, thanks.") // the same text, saved for a second word
	gone := add(1, xiexie, "谢谢你。", "")
	newest := add(1, xiexie, "谢谢老师。", "")
	add(2, nihao, "别人的句子。", "")
	ai := add(1, nihao, "你好吗？", "")
	if _, err := sqlDB.Exec(`UPDATE sentences SET ai_provider = 'openai', ai_model = 'm' WHERE id = ?`, ai); err != nil {
		t.Fatal(err)
	}
	if err := sentences.DeleteOwn(ctx, sqlDB, 1, xiexie, gone, ""); err != nil {
		t.Fatal(err)
	}

	list, err := sentences.SavedForDictation(ctx, sqlDB, 1, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list = %+v", list)
	}
	if list[0].ID != newest || list[0].Text != "谢谢老师。" {
		t.Errorf("newest first: %+v", list[0])
	}
	got := list[1]
	if got.ID != first || got.Text != "你好，谢谢。" || len(got.EntryIDs) != 2 ||
		got.EntryIDs[0] != nihao || got.EntryIDs[1] != xiexie || got.Translation != "Hello, thanks." {
		t.Errorf("one item per text: %+v", got)
	}
	if other, err := sentences.SavedForDictation(ctx, sqlDB, 1, "ja"); err != nil || len(other) != 0 || other == nil {
		t.Errorf("another language: %v %v", other, err)
	}
}
