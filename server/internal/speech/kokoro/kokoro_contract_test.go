package kokoro

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
)

// samples is a sample list of kokoro.json guard: written out ("NaN",
// "Inf", "-Inf" for the non-finite values) or {fill, length, nonFinite} /
// {fill, length, zero}.
type samples []float32

func (s *samples) UnmarshalJSON(b []byte) error {
	var compact struct {
		Fill      *float32 `json:"fill"`
		Length    int      `json:"length"`
		NonFinite []int    `json:"nonFinite"`
		Zero      []int    `json:"zero"`
	}
	if len(b) > 0 && b[0] == '{' {
		if err := json.Unmarshal(b, &compact); err != nil || compact.Fill == nil {
			return fmt.Errorf("compact samples: %v", err)
		}
		out := make([]float32, compact.Length)
		for i := range out {
			out[i] = *compact.Fill
		}
		for _, i := range compact.NonFinite {
			out[i] = float32(math.NaN())
		}
		for _, i := range compact.Zero {
			out[i] = 0
		}
		*s = out
		return nil
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	out := make([]float32, len(raw))
	for i, r := range raw {
		var name string
		if json.Unmarshal(r, &name) == nil {
			switch name {
			case "NaN":
				out[i] = float32(math.NaN())
			case "Inf":
				out[i] = float32(math.Inf(1))
			case "-Inf":
				out[i] = float32(math.Inf(-1))
			default:
				return fmt.Errorf("sample %q", name)
			}
			continue
		}
		if err := json.Unmarshal(r, &out[i]); err != nil {
			return err
		}
	}
	*s = out
	return nil
}

type kokoroFixture struct {
	Rule      string         `json:"rule"`
	Pad       int            `json:"pad"`
	JaVocab   map[string]int `json:"jaVocab"`
	ZhVocab   map[string]int `json:"zhVocab"`
	MaxTokens int            `json:"maxTokens"`
	TokenCap  []struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	} `json:"tokenCap"`
	Style struct {
		Rows       int `json:"rows"`
		Dim        int `json:"dim"`
		VoiceBytes int `json:"voiceBytes"`
		Cases      []struct {
			N     int       `json:"n"`
			Row   int       `json:"row"`
			First []float32 `json:"first"`
		} `json:"cases"`
	} `json:"style"`
	Guard struct {
		RMSMin            float64 `json:"rmsMin"`
		MaxNonFiniteShare float64 `json:"maxNonFiniteShare"`
		Cases             []struct {
			Name     string    `json:"name"`
			Attempts []samples `json:"attempts"`
			Expect   struct {
				Result  string  `json:"result"`
				Retried bool    `json:"retried"`
				Samples samples `json:"samples"`
			} `json:"expect"`
		} `json:"cases"`
	} `json:"guard"`
	Trim struct {
		Silence float64 `json:"silence"`
		Keep    int     `json:"keep"`
		Cases   []struct {
			Name                 string `json:"name"`
			Before, Sound, After int
			Expect               struct{ Before, Sound, After int } `json:"expect"`
		} `json:"cases"`
	} `json:"trim"`
	WAV struct {
		SampleRate    int       `json:"sampleRate"`
		Channels      int       `json:"channels"`
		BitsPerSample int       `json:"bitsPerSample"`
		Samples       []float32 `json:"samples"`
		PCM           []int16   `json:"pcm"`
		Hex           string    `json:"hex"`
	} `json:"wav"`
	Tokens []struct {
		Name     string   `json:"name"`
		Lang     string   `json:"lang"`
		Phonemes string   `json:"phonemes"`
		IDs      []int    `json:"ids"`
		Dropped  []string `json:"dropped"`
	} `json:"tokens"`
}

func readKokoro(t *testing.T) kokoroFixture {
	t.Helper()
	b, err := os.ReadFile("../../../../docs/contracts/speech/kokoro.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx kokoroFixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Rule != "speech/kokoro" {
		t.Fatalf("rule %q", fx.Rule)
	}
	return fx
}

// tokenizerJSON writes a tokenizer.json around a hand-written vocab subset.
func tokenizerJSON(t *testing.T, vocab map[string]int) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"version": "1.0", "model": map[string]any{"vocab": vocab}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestConstantsAreTheContracts(t *testing.T) {
	fx := readKokoro(t)
	if fx.Pad != Pad || fx.MaxTokens != MaxTokens {
		t.Errorf("pad %d, maxTokens %d", fx.Pad, fx.MaxTokens)
	}
	if fx.Style.Rows != StyleRows || fx.Style.Dim != StyleDim || fx.Style.VoiceBytes != VoiceBytes {
		t.Errorf("style %d x %d, %d bytes", fx.Style.Rows, fx.Style.Dim, fx.Style.VoiceBytes)
	}
	if fx.Guard.RMSMin != RMSMin || fx.Guard.MaxNonFiniteShare*100 != maxNonFinitePercent {
		t.Errorf("guard rmsMin %v, share %v", fx.Guard.RMSMin, fx.Guard.MaxNonFiniteShare)
	}
	if fx.Trim.Silence != SilenceLevel || fx.Trim.Keep != KeepSilence {
		t.Errorf("trim silence %v, keep %d", fx.Trim.Silence, fx.Trim.Keep)
	}
	if fx.WAV.SampleRate != SampleRate || fx.WAV.Channels != 1 || fx.WAV.BitsPerSample != 16 {
		t.Errorf("wav %+v", fx.WAV)
	}
}

func TestTokensContract(t *testing.T) {
	fx := readKokoro(t)
	vocabs := map[string]Vocab{}
	for lang, subset := range map[string]map[string]int{"ja": fx.JaVocab, "zh": fx.ZhVocab} {
		v, err := ParseVocab(tokenizerJSON(t, subset))
		if err != nil || len(v) != len(subset) {
			t.Fatalf("%s: ParseVocab: %d entries, %v", lang, len(v), err)
		}
		vocabs[lang] = v
	}
	for _, c := range fx.Tokens {
		t.Run(c.Name, func(t *testing.T) {
			ids, dropped := Tokens(c.Phonemes, vocabs[c.Lang])
			if !slices.Equal(ids, c.IDs) {
				t.Errorf("ids %v, want %v", ids, c.IDs)
			}
			got := make([]string, len(dropped))
			for i, r := range dropped {
				got[i] = string(r)
			}
			if !slices.Equal(got, c.Dropped) {
				t.Errorf("dropped %q, want %q", got, c.Dropped)
			}
		})
	}
}

func TestTokenCapContract(t *testing.T) {
	fx := readKokoro(t)
	for _, c := range fx.TokenCap {
		ids := make([]int, c.Count+2)
		err := CheckLength(ids)
		if c.OK != (err == nil) || (!c.OK && (!errors.Is(err, ErrTooLong) || err.Error() != c.Error)) {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
}

// The test voice of kokoro.json style: value(row, col) = row + col / 1000.
func testVoice() []byte {
	raw := make([]byte, VoiceBytes)
	for row := range StyleRows {
		for col := range StyleDim {
			v := float32(row) + float32(col)/1000
			binary.LittleEndian.PutUint32(raw[4*(row*StyleDim+col):], math.Float32bits(v))
		}
	}
	return raw
}

func TestStyleContract(t *testing.T) {
	fx := readKokoro(t)
	voice, err := ParseVoice(testVoice())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.Style.Cases {
		row := StyleRow(voice, c.N)
		if len(row) != StyleDim || !slices.Equal(row[:2], c.First) {
			t.Errorf("n %d: row starts %v, want row %d %v", c.N, row[:min(2, len(row))], c.Row, c.First)
		}
	}
	if _, err := ParseVoice(make([]byte, VoiceBytes-4)); !errors.Is(err, ErrVoice) {
		t.Errorf("a short voice: %v", err)
	}
	if StyleRow(voice[:StyleDim], 0) != nil {
		t.Error("StyleRow of a short voice is nil")
	}
	if row := StyleRow(voice, -3); row[0] != 0 {
		t.Errorf("a negative n takes row 0, got %v", row[0])
	}
}

func TestGuardContract(t *testing.T) {
	fx := readKokoro(t)
	for _, c := range fx.Guard.Cases {
		t.Run(c.Name, func(t *testing.T) {
			calls := 0
			got, retried, err := GuardWithRetry(func(retry bool) ([]float32, error) {
				if retry != (calls == 1) {
					t.Errorf("call %d: retry %v", calls, retry)
				}
				if calls >= len(c.Attempts) {
					t.Fatalf("synthesis %d, the fixture has %d", calls+1, len(c.Attempts))
				}
				calls++
				return c.Attempts[calls-1], nil
			})
			if retried != c.Expect.Retried || calls != len(c.Attempts) {
				t.Errorf("retried %v after %d syntheses, want %v after %d", retried, calls, c.Expect.Retried, len(c.Attempts))
			}
			switch c.Expect.Result {
			case "ok":
				if err != nil || !reflect.DeepEqual(got, []float32(c.Expect.Samples)) {
					t.Errorf("got %v, %v; want %v", got, err, c.Expect.Samples)
				}
			case "speech_failed":
				if !errors.Is(err, ErrFailed) || err.Error() != "speech_failed" || got != nil {
					t.Errorf("got %v, %v; want speech_failed", got, err)
				}
			default:
				t.Fatalf("result %q", c.Expect.Result)
			}
		})
	}
	boom := errors.New("engine")
	if _, _, err := GuardWithRetry(func(bool) ([]float32, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Errorf("an engine error is returned: %v", err)
	}
}

func TestGuardVerdicts(t *testing.T) {
	nan := float32(math.NaN())
	for _, c := range []struct {
		name string
		in   []float32
		want Verdict
	}{
		{"empty", nil, Silent},
		{"all NaN", []float32{nan, nan}, NonFinite},
		{"near silence", []float32{1e-5, -1e-5}, Silent},
		{"sound", []float32{0.1, -0.1}, OK},
	} {
		if v, out := Guard(c.in); v != c.want || (v == OK) != (out != nil) {
			t.Errorf("%s: %v (%s), want %v", c.name, v, v, c.want)
		}
	}
	in := []float32{0.1, -0.1}
	_, out := Guard(in)
	out[0] = 9
	if in[0] != 0.1 {
		t.Error("Guard changed its input")
	}
}

func TestTrimContract(t *testing.T) {
	fx := readKokoro(t)
	for _, c := range fx.Trim.Cases {
		in := make([]float32, 0, c.Before+c.Sound+c.After)
		for range c.Before {
			in = append(in, 0.0005)
		}
		for range c.Sound {
			in = append(in, 0.5)
		}
		for range c.After {
			in = append(in, -0.001)
		}
		out := TrimSilence(in)
		var before, sound, after int
		for _, x := range out {
			switch {
			case x == 0.5:
				sound++
			case sound == 0:
				before++
			default:
				after++
			}
		}
		if before != c.Expect.Before || sound != c.Expect.Sound || after != c.Expect.After {
			t.Errorf("%s: %d/%d/%d, want %+v", c.Name, before, sound, after, c.Expect)
		}
	}
	// Silence inside the clip stays.
	in := []float32{0.5, 0, 0, 0.5}
	if out := TrimSilence(in); len(out) != 4 {
		t.Errorf("inner silence cut: %v", out)
	}
}

func TestWAVContract(t *testing.T) {
	fx := readKokoro(t)
	got := WAV(fx.WAV.Samples, fx.WAV.SampleRate)
	if hex.EncodeToString(got) != fx.WAV.Hex {
		t.Errorf("WAV = %x, want %s", got, fx.WAV.Hex)
	}
	for i, want := range fx.WAV.PCM {
		if pcm := int16(binary.LittleEndian.Uint16(got[44+2*i:])); pcm != want {
			t.Errorf("sample %d: %d, want %d", i, pcm, want)
		}
	}
	// Rounding is half away from zero; non-finite samples are 0.
	w := WAV([]float32{0.5, -0.5, float32(math.NaN()), float32(math.Inf(1)), -2}, SampleRate)
	var pcm []int16
	for i := range 5 {
		pcm = append(pcm, int16(binary.LittleEndian.Uint16(w[44+2*i:])))
	}
	if !slices.Equal(pcm, []int16{16384, -16384, 0, 0, -32767}) {
		t.Errorf("pcm %v", pcm)
	}
}

func TestParseVocabRefuses(t *testing.T) {
	for name, raw := range map[string]string{
		"not JSON":            "{",
		"no vocab":            `{"model":{}}`,
		"no pad":              `{"model":{"vocab":{"a":1}}}`,
		"pad not 0":           `{"model":{"vocab":{"$":3,"a":1}}}`,
		"two characters":      `{"model":{"vocab":{"$":0,"ab":1}}}`,
		"an id out of 0..255": `{"model":{"vocab":{"$":0,"a":256}}}`,
	} {
		if _, err := ParseVocab([]byte(raw)); !errors.Is(err, ErrVocab) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Maintainer-only: QQ_KOKORO_JA_TOKENIZER and QQ_KOKORO_ZH_TOKENIZER name
// local copies of the packs' tokenizer.json (fetchpack's pinned files); the
// fixture's hand-written subsets carry the real ids.
func TestFixtureVocabIsTheReal(t *testing.T) {
	fx := readKokoro(t)
	for env, subset := range map[string]map[string]int{"QQ_KOKORO_JA_TOKENIZER": fx.JaVocab, "QQ_KOKORO_ZH_TOKENIZER": fx.ZhVocab} {
		p := os.Getenv(env)
		if p == "" {
			t.Skipf("%s not set", env)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		real, err := ParseVocab(raw)
		if err != nil {
			t.Fatal(err)
		}
		for s, id := range subset {
			if got, ok := real[[]rune(s)[0]]; !ok || got != id {
				t.Errorf("%s: %q is %d (%v) in the real vocab, %d in the fixture", env, s, got, ok, id)
			}
		}
	}
}
