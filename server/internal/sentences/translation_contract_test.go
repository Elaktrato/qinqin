package sentences_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"qinqin/internal/model"
	"qinqin/internal/sentences"
)

// translationFixture is the `translation` part of
// docs/contracts/cards/read-sentence.json (#184): the cleaning and the limit
// of a translation the learner types or an AI writes.
type translationFixture struct {
	Limits struct {
		TranslationRunes int `json:"translationRunes"`
	} `json:"limits"`
	Translation []struct {
		Name  string `json:"name"`
		In    string `json:"in"`
		Out   string `json:"out"`
		Error string `json:"error"`
	} `json:"translation"`
}

func loadTranslationFixture(t *testing.T) translationFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/cards/read-sentence.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx translationFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Translation) == 0 {
		t.Fatal("no translation cases")
	}
	return fx
}

func TestTranslationContract(t *testing.T) {
	fx := loadTranslationFixture(t)
	if fx.Limits.TranslationRunes != sentences.MaxTranslationRunes {
		t.Fatalf("limit %d, fixture %d", sentences.MaxTranslationRunes, fx.Limits.TranslationRunes)
	}
	for _, c := range fx.Translation {
		t.Run(c.Name, func(t *testing.T) {
			got, err := sentences.CleanTranslation(c.In)
			if c.Error != "" {
				if c.Error != "too_long" || !errors.Is(err, sentences.ErrTranslationTooLong) {
					t.Fatalf("CleanTranslation = %q, %v; want %s", got, err, c.Error)
				}
				return
			}
			if err != nil || got != c.Out {
				t.Fatalf("CleanTranslation = %q, %v; want %q", got, err, c.Out)
			}
		})
	}
}

// TestSetTranslationOnOwnSentencesOnly: the learner's own sentence takes a
// translation (typed: no mark; AI: the mark); a pack sentence, another
// user's, another entry's or a deleted one is ErrSentenceNotFound and
// nothing changes; every write moves updated_at.
func TestSetTranslationOnOwnSentencesOnly(t *testing.T) {
	e := newExamplesEnv(t)
	own, err := sentences.AddUser(e.ctx, e.db, e.alice, e.xuexi, model.Sentence{Hanzi: "我喜欢学习。"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`UPDATE sentences SET updated_at = '2026-01-01T00:00:00Z' WHERE id = ?`, own); err != nil {
		t.Fatal(err)
	}
	s, err := sentences.SetTranslation(e.ctx, e.db, e.alice, e.xuexi, own, "I like studying.", nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Translation != "I like studying." || s.TranslationAI != nil || !s.UpdatedAt.After(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("typed: %+v", s)
	}
	mark := &model.SentenceAI{Provider: "anthropic", Model: "m1"}
	s, err = sentences.SetTranslation(e.ctx, e.db, e.alice, e.xuexi, own, "I love to study.", mark)
	if err != nil || s.Translation != "I love to study." || s.TranslationAI == nil || *s.TranslationAI != *mark {
		t.Fatalf("AI: %+v %v", s, err)
	}
	got, err := sentences.Get(e.ctx, e.db, own, e.alice)
	if err != nil || got.TranslationAI == nil || got.TranslationAI.Model != "m1" {
		t.Fatalf("read back: %+v %v", got, err)
	}
	// A typed one clears the mark; an empty one clears the translation.
	s, err = sentences.SetTranslation(e.ctx, e.db, e.alice, e.xuexi, own, "", nil)
	if err != nil || s.Translation != "" || s.TranslationAI != nil {
		t.Fatalf("cleared: %+v %v", s, err)
	}

	var pack int64
	if err := e.db.QueryRow(`SELECT id FROM sentences WHERE user_id IS NULL`).Scan(&pack); err != nil {
		t.Fatal(err)
	}
	bobs, err := sentences.AddUser(e.ctx, e.db, e.bob, e.xuexi, model.Sentence{Hanzi: "他在学习。"})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := sentences.AddUser(e.ctx, e.db, e.alice, e.xuexi, model.Sentence{Hanzi: "删掉。"})
	if err != nil {
		t.Fatal(err)
	}
	if err := sentences.DeleteOwn(e.ctx, e.db, e.alice, e.xuexi, gone, ""); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ user, entry, id int64 }{
		"a pack sentence":     {e.alice, e.xuexi, pack},
		"another user's":      {e.alice, e.xuexi, bobs},
		"on another entry":    {e.alice, e.nihao, own},
		"a deleted sentence":  {e.alice, e.xuexi, gone},
		"an unknown sentence": {e.alice, e.xuexi, 999999},
	} {
		if _, err := sentences.SetTranslation(e.ctx, e.db, c.user, c.entry, c.id, "x", nil); !errors.Is(err, sentences.ErrSentenceNotFound) {
			t.Errorf("%s: %v, want ErrSentenceNotFound", name, err)
		}
	}
	var packTr string
	if err := e.db.QueryRow(`SELECT translation FROM sentences WHERE id = ?`, pack).Scan(&packTr); err != nil || packTr != "I am studying." {
		t.Fatalf("pack sentence changed: %q %v", packTr, err)
	}
}
