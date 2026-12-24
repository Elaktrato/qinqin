// Package piper is the server's front end for Piper voices
// (docs/contracts/speech/piper.json): it reads a voice's config
// (.onnx.json), turns the clauses espeak-ng gives for a text (the speech
// engine's phonemize) into sentences of phonemes, and those into the ids the
// voice's VITS model takes. It follows Piper's own Python code
// (OHF-Voice/piper1-gpl, piper_tts/phonemize_espeak.py and
// phoneme_ids.py, GPL-3.0-or-later) step for step.
package piper

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// The special phonemes of every Piper id map.
const (
	Pad = "_"
	BOS = "^"
	EOS = "$"
)

// SentenceSilenceMs is the silence between two sentences of one clip.
const SentenceSilenceMs = 200

// MaxConfigBytes bounds the config read (a Piper config is a few KB; the
// phoneme counts of newer voices make it at most tens of KB).
const MaxConfigBytes = 1 << 20

// Config is what the server needs of a voice's .onnx.json.
type Config struct {
	// Voice is the espeak-ng voice (espeak.voice), e.g. de or en-gb-x-rp.
	Voice string
	// SampleRate is the model's output rate (audio.sample_rate).
	SampleRate int
	// IDMap maps a phoneme (one code point, or a merged vowel cluster) to
	// its ids (phoneme_id_map).
	IDMap map[string][]int
	// Clusters are the vowel clusters merged into one phoneme
	// (vowel_clusters), longest first.
	Clusters [][]string
	// Scales are noise_scale, length_scale and noise_w (inference).
	Scales [3]float64
}

// ErrConfig is a config the server cannot use.
var ErrConfig = errors.New("piper: unusable voice config")

// espeakVoice is an espeak-ng voice name the speech engine accepts.
var espeakVoice = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

// ParseConfig reads a voice's .onnx.json: an espeak phoneme type, one
// speaker, a voice name the engine accepts, an id map with the pad, BOS and
// EOS and every id within 0..255, and scales within the engine's ranges.
// Missing inference values take Piper's defaults (0.667, 1, 0.8).
func ParseConfig(raw []byte) (Config, error) {
	if len(raw) > MaxConfigBytes {
		return Config{}, fmt.Errorf("%w: larger than %d bytes", ErrConfig, MaxConfigBytes)
	}
	var c struct {
		Audio struct {
			SampleRate int `json:"sample_rate"`
		} `json:"audio"`
		Espeak struct {
			Voice string `json:"voice"`
		} `json:"espeak"`
		PhonemeType string           `json:"phoneme_type"`
		NumSpeakers int              `json:"num_speakers"`
		IDMap       map[string][]int `json:"phoneme_id_map"`
		Clusters    [][]string       `json:"vowel_clusters"`
		Inference   struct {
			NoiseScale  *float64 `json:"noise_scale"`
			LengthScale *float64 `json:"length_scale"`
			NoiseW      *float64 `json:"noise_w"`
		} `json:"inference"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, fmt.Errorf("%w: %v", ErrConfig, err)
	}
	if c.PhonemeType != "" && c.PhonemeType != "espeak" {
		return Config{}, fmt.Errorf("%w: phoneme_type %q (only espeak voices are served)", ErrConfig, c.PhonemeType)
	}
	if c.NumSpeakers > 1 {
		return Config{}, fmt.Errorf("%w: %d speakers (only single-speaker voices are served)", ErrConfig, c.NumSpeakers)
	}
	if !espeakVoice.MatchString(c.Espeak.Voice) {
		return Config{}, fmt.Errorf("%w: espeak.voice %q", ErrConfig, c.Espeak.Voice)
	}
	if c.Audio.SampleRate < 8000 || c.Audio.SampleRate > 48000 {
		return Config{}, fmt.Errorf("%w: sample rate %d", ErrConfig, c.Audio.SampleRate)
	}
	for _, special := range []string{Pad, BOS, EOS} {
		if len(c.IDMap[special]) == 0 {
			return Config{}, fmt.Errorf("%w: the id map lacks %q", ErrConfig, special)
		}
	}
	for ph, ids := range c.IDMap {
		for _, id := range ids {
			if id < 0 || id > 255 {
				return Config{}, fmt.Errorf("%w: %q has id %d outside 0..255", ErrConfig, ph, id)
			}
		}
	}
	out := Config{Voice: c.Espeak.Voice, SampleRate: c.Audio.SampleRate, IDMap: c.IDMap, Scales: [3]float64{0.667, 1, 0.8}}
	for i, v := range []*float64{c.Inference.NoiseScale, c.Inference.LengthScale, c.Inference.NoiseW} {
		if v != nil {
			out.Scales[i] = *v
		}
	}
	if !(out.Scales[0] >= 0 && out.Scales[0] <= 2 && out.Scales[1] >= 0.25 && out.Scales[1] <= 4 && out.Scales[2] >= 0 && out.Scales[2] <= 2) {
		return Config{}, fmt.Errorf("%w: inference scales out of range", ErrConfig)
	}
	for _, cl := range c.Clusters {
		if len(cl) < 2 {
			return Config{}, fmt.Errorf("%w: a vowel cluster of %d phonemes", ErrConfig, len(cl))
		}
		out.Clusters = append(out.Clusters, cl)
	}
	return out, nil
}

// Clause is one clause as the speech engine's phonemize answers it.
type Clause struct {
	Phonemes   string
	Terminator string
	Sentence   bool
}

// langFlag is espeak-ng's mark around a word of another language, "(en)".
var langFlag = regexp.MustCompile(`\([^)]+\)`)

// Sentences groups the clauses into sentences of phonemes, as Piper's
// EspeakPhonemizer does: the language-switch flags are dropped, each
// clause keeps its terminator and, when it does not end a sentence, a
// space; the text is decomposed (NFD) into code points, one phoneme each;
// at each sentence end the vowel clusters are merged. A text without a
// final sentence end still gives its last sentence; empty sentences are
// dropped.
func (c Config) Sentences(clauses []Clause) [][]string {
	var out [][]string
	var cur []string
	finish := func() {
		cur = mergeClusters(cur, c.Clusters)
		if len(cur) > 0 {
			out = append(out, cur)
		}
		cur = nil
	}
	for _, cl := range clauses {
		s := langFlag.ReplaceAllString(cl.Phonemes, "") + cl.Terminator
		if !cl.Sentence {
			s += " "
		}
		for _, r := range norm.NFD.String(s) {
			cur = append(cur, string(r))
		}
		if cl.Sentence {
			finish()
		}
	}
	if len(cur) > 0 {
		finish()
	}
	return out
}

// mergeClusters merges adjacent phonemes that form a cluster, longest
// match first (Piper's _merge_known_vowel_clusters).
func mergeClusters(phones []string, clusters [][]string) []string {
	if len(clusters) == 0 {
		return phones
	}
	known := map[string]bool{}
	maxLen := 0
	for _, cl := range clusters {
		known[strings.Join(cl, "\x00")] = true
		maxLen = max(maxLen, len(cl))
	}
	out := make([]string, 0, len(phones))
	for i := 0; i < len(phones); {
		n := 0
		for k := min(maxLen, len(phones)-i); k > 1; k-- {
			if known[strings.Join(phones[i:i+k], "\x00")] {
				n = k
				break
			}
		}
		if n > 0 {
			out = append(out, strings.Join(phones[i:i+n], ""))
			i += n
			continue
		}
		out = append(out, phones[i])
		i++
	}
	return out
}

// IDs is the ids of one sentence, as Piper's phonemes_to_ids makes them:
// BOS, a pad, then each phoneme's ids followed by a pad, and EOS. A
// phoneme the map lacks is dropped (and counted).
func (c Config) IDs(phonemes []string) (ids []int, dropped int) {
	ids = append(ids, c.IDMap[BOS]...)
	ids = append(ids, c.IDMap[Pad]...)
	for _, ph := range phonemes {
		m, ok := c.IDMap[ph]
		if !ok {
			dropped++
			continue
		}
		ids = append(ids, m...)
		ids = append(ids, c.IDMap[Pad]...)
	}
	ids = append(ids, c.IDMap[EOS]...)
	return ids, dropped
}

// Normalize scales one sentence's samples to a peak of 1, as piper-tts does by default (normalize_audio): a voice's
// raw output peaks well below 1 and differs from sentence to sentence. Silence (a peak below 1e-8) becomes zeros.
// Non-finite samples are left for the quality guard and do not count toward the peak. It works in place.
func Normalize(samples []float32) []float32 {
	peak := 0.0
	for _, v := range samples {
		if a := math.Abs(float64(v)); !math.IsNaN(a) && !math.IsInf(a, 0) && a > peak {
			peak = a
		}
	}
	for i, v := range samples {
		if peak < 1e-8 {
			if !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) {
				samples[i] = 0
			}
			continue
		}
		samples[i] = float32(float64(v) / peak)
	}
	return samples
}
