package piper

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func config(edit func(m map[string]any)) []byte {
	m := map[string]any{
		"audio": map[string]any{"sample_rate": 22050}, "espeak": map[string]any{"voice": "de"},
		"phoneme_type": "espeak", "num_speakers": 1,
		"phoneme_id_map": map[string][]int{"_": {0}, "^": {1}, "$": {2}, "a": {14}},
		"inference":      map[string]any{"noise_scale": 0.5, "length_scale": 1, "noise_w": 0.333},
	}
	if edit != nil {
		edit(m)
	}
	b, _ := json.Marshal(m)
	return b
}

func TestParseConfig(t *testing.T) {
	c, err := ParseConfig(config(nil))
	if err != nil || c.Voice != "de" || c.SampleRate != 22050 || c.Scales != [3]float64{0.5, 1, 0.333} {
		t.Fatalf("%+v %v", c, err)
	}
	// Without inference values, Piper's defaults.
	c, err = ParseConfig(config(func(m map[string]any) { delete(m, "inference") }))
	if err != nil || c.Scales != [3]float64{0.667, 1, 0.8} {
		t.Fatalf("defaults: %+v %v", c.Scales, err)
	}
	for name, edit := range map[string]func(m map[string]any){
		"not JSON":            nil,
		"several speakers":    func(m map[string]any) { m["num_speakers"] = 2 },
		"another phonemizer":  func(m map[string]any) { m["phoneme_type"] = "pinyin" },
		"a voice with a path": func(m map[string]any) { m["espeak"] = map[string]any{"voice": "../de"} },
		"no voice":            func(m map[string]any) { m["espeak"] = map[string]any{} },
		"no pad":              func(m map[string]any) { m["phoneme_id_map"] = map[string][]int{"^": {1}, "$": {2}} },
		"an id above 255": func(m map[string]any) {
			m["phoneme_id_map"] = map[string][]int{"_": {0}, "^": {1}, "$": {2}, "a": {300}}
		},
		"a length scale of 9": func(m map[string]any) { m["inference"] = map[string]any{"length_scale": 9} },
		"no sample rate":      func(m map[string]any) { m["audio"] = map[string]any{} },
		"a cluster of one":    func(m map[string]any) { m["vowel_clusters"] = [][]string{{"a"}} },
	} {
		raw := config(edit)
		if edit == nil {
			raw = []byte("{")
		}
		if _, err := ParseConfig(raw); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := ParseConfig([]byte(strings.Repeat(" ", MaxConfigBytes+1))); !errors.Is(err, ErrConfig) {
		t.Errorf("too large: %v", err)
	}
}

func TestClustersMergeLongestFirst(t *testing.T) {
	got := mergeClusters([]string{"a", "ɪ", "x", "a", "ʊ", "ə", "a"}, [][]string{{"a", "ɪ"}, {"a", "ʊ"}, {"a", "ʊ", "ə"}})
	want := []string{"aɪ", "x", "aʊə", "a"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%q, want %q", got, want)
	}
}
