// Package kokoro holds the model side of the natural voice
// (docs/contracts/speech/kokoro.json): the token ids of a phoneme string,
// the style row of a voice, the quality guard over a synthesis, the silence
// trim and the WAV encoding. Nothing here logs, and no error carries the
// text or its characters.
package kokoro

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

const (
	// Pad is the id that wraps the ids on both sides ("$").
	Pad = 0
	// MaxTokens is the most ids a request may have, without the two pads
	// (api.json limits.maxTokens; Kokoro's own limit is 510).
	MaxTokens = 400
)

// ErrTooLong is speech_too_long: more than MaxTokens ids.
var ErrTooLong = errors.New("speech_too_long")

// ErrVocab is a tokenizer.json without a usable model.vocab.
var ErrVocab = errors.New("kokoro: tokenizer has no usable vocab")

// Vocab maps a phoneme character to its token id.
type Vocab map[rune]int

// ParseVocab reads model.vocab of a pack's tokenizer.json. Every entry is
// one character with an id 0–255 (the engine's range), and "$" is the pad.
func ParseVocab(tokenizerJSON []byte) (Vocab, error) {
	var doc struct {
		Model struct {
			Vocab map[string]int `json:"vocab"`
		} `json:"model"`
	}
	if err := json.Unmarshal(tokenizerJSON, &doc); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrVocab, err)
	}
	if pad, ok := doc.Model.Vocab["$"]; !ok || pad != Pad {
		return nil, ErrVocab
	}
	v := make(Vocab, len(doc.Model.Vocab))
	for s, id := range doc.Model.Vocab {
		r, size := utf8.DecodeRuneInString(s)
		if size == 0 || size != len(s) || r == utf8.RuneError || id < 0 || id > 255 {
			return nil, ErrVocab
		}
		v[r] = id
	}
	return v, nil
}

// Tokens looks the characters of phonemes up in vocab and wraps the ids in
// the pad. A character not in vocab is dropped and returned in dropped
// (count it in a log line, never print it).
func Tokens(phonemes string, vocab Vocab) (ids []int, dropped []rune) {
	ids = make([]int, 0, utf8.RuneCountInString(phonemes)+2)
	ids = append(ids, Pad)
	for _, r := range phonemes {
		if id, ok := vocab[r]; ok {
			ids = append(ids, id)
		} else {
			dropped = append(dropped, r)
		}
	}
	return append(ids, Pad), dropped
}

// CheckLength is ErrTooLong when ids (with the two pads) hold more than
// MaxTokens ids without them.
func CheckLength(ids []int) error {
	if len(ids)-2 > MaxTokens {
		return ErrTooLong
	}
	return nil
}
