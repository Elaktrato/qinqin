package lexicon_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lexicon"
)

// A failing query names the operation and the language, never the text the
// learner typed: error strings end up in the server log.
func TestErrorsLeaveOutTypedText(t *testing.T) {
	sqlDB := dbtest.Open(t)
	sqlDB.Close()
	s := lexicon.Store{DB: sqlDB}
	ctx := context.Background()
	const typed = "typed-text-marker"
	for name, call := range map[string]func() error{
		"Best":              func() error { _, err := s.Best(ctx, "zh", "word", typed); return err },
		"BestWord":          func() error { _, err := s.BestWord(ctx, "zh", typed); return err },
		"BestWordReadingID": func() error { _, err := s.BestWordReadingID(ctx, "ja", typed, typed); return err },
		"KanaOnlyWordID":    func() error { _, err := s.KanaOnlyWordID(ctx, "ja", typed); return err },
		"Search":            func() error { _, err := s.Search(ctx, lexicon.SearchQuery{Text: typed, Lang: "zh"}); return err },
		"CompoundCandidates": func() error {
			_, err := s.CompoundCandidates(ctx, "zh", "隱"+typed, "", 0)
			return err
		},
		"Put": func() error {
			_, err := s.Put(ctx, &lexicon.Entry{Language: "zh", Kind: "word", Key: typed}, 1)
			return err
		},
	} {
		err := call()
		if err == nil {
			t.Errorf("%s: no error on a closed database", name)
			continue
		}
		if strings.Contains(err.Error(), typed) {
			t.Errorf("%s: error %q carries the typed text", name, err)
		}
	}
}
