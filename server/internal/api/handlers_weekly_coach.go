package api

import (
	"context"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
)

// The weekly coach's written version (docs/contracts/weekly/, "The coach"):
// the client derives next week's plan from the learner's study data and sends
// its points; the learner's own provider and key (or the server's, #342)
// write them up as a short note. Nothing is stored but the AI call's usage
// row.

// maxCoachBody bounds a body: ai.MaxCoachFacts points of ai.MaxCoachFactRunes
// (4 bytes a rune, escaped) and two language codes.
const maxCoachBody = 32 << 10

var (
	errCoachEmpty   = &apiError{"empty", "Send the plan's points."}
	errCoachTooLong = &apiError{"too_long", "The plan is too long."}
	errCoachTooMany = &apiError{"too_long", "The plan has too many points."}
)

// coachAnswer is POST /api/weekly/coach's answer.
type coachAnswer struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Text     string `json:"text"`
}

// cleanCoachText is the note as answered: control characters (line breaks
// included) become spaces, runs of white space one, trimmed and cut to
// ai.MaxCoachTextRunes; "" when nothing is left.
func cleanCoachText(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > ai.MaxCoachTextRunes {
		text = strings.TrimSpace(string(r[:ai.MaxCoachTextRunes]))
	}
	return text
}

// coachFacts checks the points: trimmed, empty ones dropped; 422 empty
// without any, too_long for more than ai.MaxCoachFacts or one over
// ai.MaxCoachFactRunes.
func coachFacts(w http.ResponseWriter, r *http.Request, in []string) ([]string, bool) {
	var out []string
	for _, f := range in {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if utf8.RuneCountInString(f) > ai.MaxCoachFactRunes {
			writeAIError(w, r, errCoachTooLong)
			return nil, false
		}
		out = append(out, f)
	}
	switch {
	case len(out) == 0:
		writeAIError(w, r, errCoachEmpty)
		return nil, false
	case len(out) > ai.MaxCoachFacts:
		writeAIError(w, r, errCoachTooMany)
		return nil, false
	}
	return out, true
}

// handleWeeklyCoach serves POST /api/weekly/coach {language, facts,
// explanationLanguage?}: the plan's points written up as a short note in the
// explanation language (English without one), with the provider and model
// that wrote it.
func (s *studyAPI) handleWeeklyCoach(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		Language            string   `json:"language"`
		Facts               []string `json:"facts"`
		ExplanationLanguage string   `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxCoachBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	if in.Language == "" || !validLanguageParam(in.Language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return
	}
	facts, ok := coachFacts(w, r, in.Facts)
	if !ok {
		return
	}
	var out coachAnswer
	run, err := s.runAI(r, u.ID, "coach", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.Coach(ctx, cr, ai.CoachRequest{Language: in.Language, ExplanationLanguage: in.ExplanationLanguage, Facts: facts})
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		text := cleanCoachText(reply.Text)
		if text == "" {
			return call, ai.ErrBadReply
		}
		out = coachAnswer{Model: firstNonEmpty(reply.Model, cr.Model), Text: text}
		return call, nil
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	out.Provider = run.Spec.ID
	writeJSON(w, http.StatusOK, out)
}
