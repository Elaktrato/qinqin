package engine

import (
	"context"
	"fmt"
	"regexp"
)

// MaxVITSIDs is the most ids one Piper synth takes (engine.json): Piper
// puts a pad after every phoneme, so a sentence of the longest text fits.
const MaxVITSIDs = 2048

// espeakVoice is an espeak-ng voice name as the sidecar accepts it.
var espeakVoice = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

// Phonemize reads text with the espeak-ng voice of a Piper pack and
// returns espeak-ng's clauses. It runs on the voice's sidecar and needs no
// model: a running sidecar answers whatever it has loaded, and one started
// for it loads nothing (a cache hit needs no synthesis).
func (m *Manager) Phonemize(ctx context.Context, lang string, pk Pack, voice, text string) ([]Clause, error) {
	if !m.st.Piper() {
		return nil, ErrUnavailable
	}
	if pk.Vits == "" {
		return nil, fmt.Errorf("%w: phonemize is for Piper packs", ErrBadRequest)
	}
	if !espeakVoice.MatchString(voice) {
		return nil, fmt.Errorf("%w: not an espeak-ng voice name", ErrBadRequest)
	}
	if len(text) < 1 || len(text) > 1024 {
		return nil, fmt.Errorf("%w: the text is 1 to 1024 bytes", ErrBadRequest)
	}
	full, err := pk.load(m.opt.Threads)
	if err != nil {
		return nil, err
	}
	a, _, err := m.call(ctx, lang, loads{full: full, bare: true, voice: pk.ID}, phonemizeRequest{Type: "phonemize", Voice: voice, Text: text}, "phonemes")
	if err != nil {
		return nil, err
	}
	return a.Clauses, nil
}

// SynthVITS runs a Piper pack's model on phoneme ids (BOS, pads and EOS
// included) with scales [noise_scale, length_scale, noise_w].
func (m *Manager) SynthVITS(ctx context.Context, lang string, pk Pack, ids []int, scales [3]float64) (Samples, error) {
	if !m.st.Piper() {
		return Samples{}, ErrUnavailable
	}
	if pk.Vits == "" {
		return Samples{}, fmt.Errorf("%w: scales are for Piper packs", ErrBadRequest)
	}
	if len(ids) < 2 || len(ids) > MaxVITSIDs {
		return Samples{}, fmt.Errorf("%w: 2 to %d ids", ErrBadRequest, MaxVITSIDs)
	}
	for _, id := range ids {
		if id < 0 || id > 255 {
			return Samples{}, fmt.Errorf("%w: an id outside 0..255", ErrBadRequest)
		}
	}
	if !(scales[0] >= 0 && scales[0] <= 2 && scales[1] >= 0.25 && scales[1] <= 4 && scales[2] >= 0 && scales[2] <= 2) {
		return Samples{}, fmt.Errorf("%w: scales out of range", ErrBadRequest)
	}
	full, err := pk.load(m.opt.Threads)
	if err != nil {
		return Samples{}, err
	}
	a, payload, err := m.call(ctx, lang, loads{full: full, voice: pk.ID}, vitsSynthRequest{Type: "synth", IDs: ids, Scales: scales}, "samples")
	if err != nil {
		return Samples{}, err
	}
	values, err := float32s(payload, a.Samples)
	if err != nil {
		return Samples{}, fmt.Errorf("%w: %v", ErrFailed, err)
	}
	return Samples{Values: values, NonFinite: a.NonFinite}, nil
}

// Piper reports whether the engine can serve Piper voices (espeak-ng
// loaded).
func (m *Manager) Piper() bool { return m != nil && m.st.Piper() }
