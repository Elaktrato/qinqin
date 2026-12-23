package api

import (
	"context"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/sentences"
)

// Leech rescue's memory hook (docs/contracts/study/README.md, "Leech
// rescue"): the learner's own provider and key (or the server's, #342) write
// a short mnemonic for a dictionary entry the learner keeps forgetting. The
// server reads the word, its reading and meanings from the entry itself;
// nothing is stored but the AI call's usage row (the client keeps the hook as
// the learner's note when asked).

// maxMnemonicBody bounds a body: one language code.
const maxMnemonicBody = 1 << 10

// mnemonicAnswer is POST /api/entries/{id}/mnemonic's answer.
type mnemonicAnswer struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Text     string `json:"text"`
}

// cleanMnemonicText is the hook as answered: control characters (line breaks
// included) become spaces, runs of white space one, trimmed and cut to
// ai.MaxMnemonicTextRunes; "" when nothing is left.
func cleanMnemonicText(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > ai.MaxMnemonicTextRunes {
		text = strings.TrimSpace(string(r[:ai.MaxMnemonicTextRunes]))
	}
	return text
}

// handleEntryMnemonic serves POST /api/entries/{id}/mnemonic
// {explanationLanguage?}: a memory hook for the entry written in the
// explanation language (English without one), with the provider and model
// that wrote it. Nothing is stored.
func (s *dictAPI) handleEntryMnemonic(w http.ResponseWriter, r *http.Request) {
	u, e, ok := s.examplesScope(w, r)
	if !ok {
		return
	}
	var in struct {
		ExplanationLanguage string `json:"explanationLanguage,omitempty"`
	}
	if !decodeBody(w, r, &in, maxMnemonicBody, true) || !explanationLanguageOK(w, in.ExplanationLanguage) {
		return
	}
	// The meanings in the explanation language where the entry has them,
	// else in its first one (docs/contracts/senses, "Server lists").
	gloss := in.ExplanationLanguage
	if gloss == "" {
		gloss = "en"
	}
	word := sentences.RequestFor(*e, nil, "", false, gloss)
	req := ai.MnemonicRequest{Language: e.Language, ExplanationLanguage: in.ExplanationLanguage,
		Word: word.Word, Reading: word.Reading, Glosses: word.Glosses}
	var out mnemonicAnswer
	run, err := s.runAI(r, u.ID, "mnemonic", func(ctx context.Context, p ai.Provider, spec ai.ProviderSpec, cr ai.Credentials) (ai.CallResult, error) {
		reply, err := p.Mnemonic(ctx, cr, req)
		call := ai.CallResult{Model: reply.Model, Usage: reply.Usage, Calls: reply.Calls}
		if err != nil {
			return call, err
		}
		text := cleanMnemonicText(reply.Text)
		if text == "" {
			return call, ai.ErrBadReply
		}
		out = mnemonicAnswer{Model: firstNonEmpty(reply.Model, cr.Model), Text: text}
		return call, nil
	})
	if err != nil {
		writeAIError(w, r, err)
		return
	}
	out.Provider = run.Spec.ID
	writeJSON(w, http.StatusOK, out)
}
