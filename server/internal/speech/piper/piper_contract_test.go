package piper

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type fixture struct {
	SentenceSilenceMs int `json:"sentenceSilenceMs"`
	Maps              map[string]struct {
		EspeakVoice   string             `json:"espeakVoice"`
		SampleRate    int                `json:"sampleRate"`
		VowelClusters [][]string         `json:"vowelClusters"`
		Inference     map[string]float64 `json:"inference"`
		IDMap         map[string][]int   `json:"idMap"`
	} `json:"maps"`
	Cases []struct {
		Name    string `json:"name"`
		Voice   string `json:"voice"`
		Clauses []struct {
			Phonemes   string `json:"phonemes"`
			Terminator string `json:"terminator"`
			Sentence   bool   `json:"sentence"`
		} `json:"clauses"`
		Sentences []struct {
			Phonemes []string `json:"phonemes"`
			IDs      []int    `json:"ids"`
			Dropped  int      `json:"dropped"`
		} `json:"sentences"`
	} `json:"cases"`
}

func readFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../../docs/contracts/speech/piper.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

// configOf builds the config of a fixture voice through ParseConfig, as
// the server reads a voice's .onnx.json.
func configOf(t *testing.T, fx fixture, voice string) Config {
	t.Helper()
	m, ok := fx.Maps[voice]
	if !ok {
		t.Fatalf("no map for %s", voice)
	}
	raw, _ := json.Marshal(map[string]any{
		"audio": map[string]any{"sample_rate": m.SampleRate}, "espeak": map[string]any{"voice": m.EspeakVoice},
		"phoneme_type": "espeak", "num_speakers": 1, "phoneme_id_map": m.IDMap, "vowel_clusters": m.VowelClusters,
		"inference": m.Inference,
	})
	c, err := ParseConfig(raw)
	if err != nil {
		t.Fatalf("%s: %v", voice, err)
	}
	want := [3]float64{m.Inference["noise_scale"], m.Inference["length_scale"], m.Inference["noise_w"]}
	if c.Scales != want || c.SampleRate != m.SampleRate || c.Voice != m.EspeakVoice {
		t.Errorf("%s: scales %v rate %d voice %q", voice, c.Scales, c.SampleRate, c.Voice)
	}
	return c
}

// The clauses of each case give the fixture's sentences, phonemes and ids.
func TestPiperFrontEndFollowsTheContract(t *testing.T) {
	fx := readFixture(t)
	if fx.SentenceSilenceMs != SentenceSilenceMs {
		t.Errorf("sentenceSilenceMs %d, the front end %d", fx.SentenceSilenceMs, SentenceSilenceMs)
	}
	for _, c := range fx.Cases {
		cfg := configOf(t, fx, c.Voice)
		var clauses []Clause
		for _, cl := range c.Clauses {
			clauses = append(clauses, Clause{Phonemes: cl.Phonemes, Terminator: cl.Terminator, Sentence: cl.Sentence})
		}
		got := cfg.Sentences(clauses)
		if len(got) != len(c.Sentences) {
			t.Errorf("%s: %d sentences, want %d: %q", c.Name, len(got), len(c.Sentences), got)
			continue
		}
		for i, want := range c.Sentences {
			if !slices.Equal(got[i], want.Phonemes) {
				t.Errorf("%s: sentence %d phonemes %q, want %q", c.Name, i, got[i], want.Phonemes)
			}
			ids, dropped := cfg.IDs(got[i])
			if !slices.Equal(ids, want.IDs) || dropped != want.Dropped {
				t.Errorf("%s: sentence %d ids %v (dropped %d), want %v (%d)", c.Name, i, ids, dropped, want.IDs, want.Dropped)
			}
		}
	}
}
