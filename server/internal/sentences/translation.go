package sentences

// The translation of an own sentence (#184, Read the sentence,
// docs/contracts/cards/read-sentence.json): typed by the learner or written
// by AI with their own key, marked by translation_ai_provider and
// translation_ai_model (migration 060). Only the owner writes it; pack
// sentences keep their pack's translation.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
)

// MaxTranslationRunes caps a translation, in code points after cleaning
// (the contract's limits.translationRunes; the AI examples' cap).
const MaxTranslationRunes = MaxExampleTranslationRunes

// ErrTranslationTooLong is a translation over MaxTranslationRunes.
var ErrTranslationTooLong = errors.New("sentences: the translation is too long")

// CleanTranslation applies the contract's rule: control characters and
// U+FFFD go, every white-space run is one space, the ends are trimmed (the
// examples' cleaning); "" clears the translation.
func CleanTranslation(s string) (string, error) {
	out := cleanText(s)
	if utf8.RuneCountInString(out) > MaxTranslationRunes {
		return "", ErrTranslationTooLong
	}
	return out, nil
}

// SetTranslation stores the cleaned translation text of the caller's own
// live sentence sentenceID on entryID, with mark (nil for a typed
// translation, which clears an AI mark), moves its updated_at so the pull
// ships it, and answers the sentence as stored. Anything that is not such a
// sentence (a pack sentence, another user's, another entry's, a deleted one)
// is ErrSentenceNotFound. The caller cleaned text with CleanTranslation.
func SetTranslation(ctx context.Context, sqlDB *sql.DB, userID, entryID, sentenceID int64, text string, mark *model.SentenceAI) (model.Sentence, error) {
	provider, modelID := "", ""
	if mark != nil && text != "" {
		provider, modelID = mark.Provider, mark.Model
	}
	res, err := sqlDB.ExecContext(ctx, `
		UPDATE sentences SET translation = ?, translation_ai_provider = ?, translation_ai_model = ?, updated_at = ?
		WHERE id = ? AND entry_id = ? AND user_id = ? AND deleted_at IS NULL`,
		text, provider, modelID, pack.Now(), sentenceID, entryID, userID)
	if err != nil {
		return model.Sentence{}, fmt.Errorf("translation of sentence %d: %w", sentenceID, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return model.Sentence{}, fmt.Errorf("translation of sentence %d: %w", sentenceID, err)
	} else if n == 0 {
		return model.Sentence{}, ErrSentenceNotFound
	}
	return Get(ctx, sqlDB, sentenceID, userID)
}

// OwnOnEntry is the caller's own live sentence sentenceID on entryID, or
// ErrSentenceNotFound (the AI translation reads it before the call).
func OwnOnEntry(ctx context.Context, sqlDB *sql.DB, userID, entryID, sentenceID int64) (model.Sentence, error) {
	s, err := Get(ctx, sqlDB, sentenceID, userID)
	if err != nil {
		return model.Sentence{}, err
	}
	if s.UserID == nil || *s.UserID != userID || s.EntryID != entryID {
		return model.Sentence{}, ErrSentenceNotFound
	}
	return s, nil
}

// TranslateRequestFor is the AI request for the sentence text saved on e:
// the word and its glosses as the examples send them (RequestFor,
// glossLanguage first; the handler passes "en", as the prompt asks for an
// English translation).
func TranslateRequestFor(e lexicon.Entry, text, glossLanguage string) ai.TranslateRequest {
	ex := RequestFor(e, nil, "beginner", false, glossLanguage)
	return ai.TranslateRequest{Language: e.Language, Sentence: text, Word: ex.Word, Glosses: ex.Glosses}
}
