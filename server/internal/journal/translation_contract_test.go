package journal

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/ai"
)

// docs/contracts/translation/translation.json: the limits and constants, the
// prompt keys, what an answer accepts, and how the model's translations and
// AI prompts are stored (the server's part; the web decodes the rest).
func TestTranslationContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/translation/translation.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Constants struct {
			PromptCandidates int    `json:"promptCandidates"`
			MaxExercises     int    `json:"maxExercises"`
			PromptLanguage   string `json:"promptLanguage"`
		} `json:"constants"`
		Limits map[string]int `json:"limits"`
		Keys   []struct {
			Key    json.RawMessage `json:"key"`
			Source string          `json:"source"`
		} `json:"keys"`
		Answers []struct {
			Why    string   `json:"why"`
			Answer fxString `json:"answer"`
			Code   string   `json:"code"`
		} `json:"answers"`
		Translations []struct {
			Why      string     `json:"why"`
			Language string     `json:"language"`
			Raw      []fxString `json:"raw"`
			Expect   []string   `json:"expect"`
		} `json:"translations"`
		Drafts []struct {
			Why    string     `json:"why"`
			Raw    []fxString `json:"raw"`
			Expect []string   `json:"expect"`
		} `json:"drafts"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"answerRunes": MaxExerciseAnswerRunes, "promptRunes": MaxPromptRunes, "originalRunes": maxOriginalRunes,
		"translationRunes": MaxTranslationRunes, "translations": MaxTranslations, "summaryRunes": MaxSummaryRunes,
		"draftRunes": MaxDraftRunes, "drafts": ai.MaxTranslationPrompts}
	if !reflect.DeepEqual(fx.Limits, want) {
		t.Errorf("limits = %v, server %v", fx.Limits, want)
	}
	if fx.Constants.PromptCandidates != PromptCandidates || fx.Constants.MaxExercises != MaxExercises {
		t.Errorf("constants = %+v", fx.Constants)
	}
	if len(fx.Keys) < 10 || len(fx.Answers) < 5 || len(fx.Translations) < 3 || len(fx.Drafts) < 1 {
		t.Fatal("too few cases")
	}
	for _, c := range fx.Keys {
		var key string
		if json.Unmarshal(c.Key, &key) != nil {
			if c.Source != "" {
				t.Errorf("a key that is no string has a source")
			}
			continue
		}
		if got := PromptSource(key); got != c.Source {
			t.Errorf("PromptSource(%q) = %q, want %q", key, got, c.Source)
		}
	}
	for _, c := range fx.Answers {
		err := CheckAnswer(string(c.Answer))
		var inv *InvalidError
		got := ""
		switch {
		case errors.Is(err, ErrEmptyAnswer):
			got = "empty"
		case errors.Is(err, ErrAnswerTooLong):
			got = "too_long"
		case errors.As(err, &inv):
			got = "bad_request"
		}
		if got != c.Code {
			t.Errorf("answer (%s) = %q, want %q", c.Why, got, c.Code)
		}
	}
	strs := func(in []fxString) []string {
		out := []string{}
		for _, s := range in {
			out = append(out, string(s))
		}
		return out
	}
	for _, c := range fx.Translations {
		if got := CleanTranslations(c.Language, strs(c.Raw)); !slices.Equal(got, c.Expect) {
			t.Errorf("translations (%s) = %q, want %q", c.Why, got, c.Expect)
		}
	}
	for _, c := range fx.Drafts {
		if got := CleanDrafts(strs(c.Raw)); !slices.Equal(got, c.Expect) {
			t.Errorf("drafts (%s) = %q, want %q", c.Why, got, c.Expect)
		}
	}
}
