package hearing

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"qinqin/internal/ai"
	"qinqin/internal/intake"
)

type fixture struct {
	Limits struct {
		SampleRate      int `json:"sampleRate"`
		Channels        int `json:"channels"`
		BitsPerSample   int `json:"bitsPerSample"`
		MinMillis       int `json:"minMillis"`
		MaxMillis       int `json:"maxMillis"`
		MaxBytes        int `json:"maxBytes"`
		MaxTextRunes    int `json:"maxTextRunes"`
		MaxReadingRunes int `json:"maxReadingRunes"`
		MaxHeardRunes   int `json:"maxHeardRunes"`
		MaxSpokenMillis int `json:"maxSpokenMillis"`
		MaxSpokenBytes  int `json:"maxSpokenBytes"`
		MaxSpokenRunes  int `json:"maxSpokenRunes"`
		HearPerHour     int `json:"hearPerHour"`
	} `json:"limits"`
	Subtitles struct {
		PieceMaxMillis int `json:"pieceMaxMillis"`
		PieceMaxBytes  int `json:"pieceMaxBytes"`
		MaxPieceRunes  int `json:"maxPieceRunes"`
		PiecesPerHour  int `json:"piecesPerHour"`
	} `json:"subtitles"`
	Statuses   []Status     `json:"statuses"`
	Understood []Understood `json:"understood"`
	HintKinds  []string     `json:"hintKinds"`
	Tips       []string     `json:"tips"`
	Compare    struct {
		Cases []struct {
			Name          string `json:"name"`
			Lang          string `json:"lang"`
			Target        string `json:"target"`
			TargetReading string `json:"targetReading"`
			Heard         string `json:"heard"`
			HeardReading  string `json:"heardReading"`
			Want          Result `json:"want"`
		} `json:"cases"`
	} `json:"compare"`
	Clean []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	} `json:"clean"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/hearing/hearing.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestContractLimits(t *testing.T) {
	l := loadFixture(t).Limits
	got := []int{SampleRate, Channels, BitsPerSample, MinMillis, MaxMillis, MaxBytes, MaxTextRunes, MaxReadingRunes, MaxHeardRunes, MaxSpokenMillis, MaxSpokenBytes, MaxSpokenRunes, ai.HearingHourlyLimit}
	want := []int{l.SampleRate, l.Channels, l.BitsPerSample, l.MinMillis, l.MaxMillis, l.MaxBytes, l.MaxTextRunes, l.MaxReadingRunes, l.MaxHeardRunes, l.MaxSpokenMillis, l.MaxSpokenBytes, l.MaxSpokenRunes, l.HearPerHour}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("limits = %v, fixture %v", got, want)
	}
	sub := loadFixture(t).Subtitles
	got = []int{PieceMaxMillis, PieceMaxBytes, MaxPieceRunes, ai.SubtitlesHourlyLimit}
	want = []int{sub.PieceMaxMillis, sub.PieceMaxBytes, sub.MaxPieceRunes, sub.PiecesPerHour}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("subtitles = %v, fixture %v", got, want)
	}
}

func TestContractCompare(t *testing.T) {
	f := loadFixture(t)
	statuses := map[Status]bool{}
	for _, s := range f.Statuses {
		statuses[s] = true
	}
	kinds, tips := map[string]bool{}, map[string]bool{"": true}
	for _, k := range f.HintKinds {
		kinds[k] = true
	}
	for _, k := range f.Tips {
		tips[k] = true
	}
	for _, c := range f.Compare.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got := Compare(c.Lang, Text{Written: c.Target, Reading: c.TargetReading}, Text{Written: c.Heard, Reading: c.HeardReading})
			if !reflect.DeepEqual(got, c.Want) {
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(c.Want)
				t.Errorf("got  %s\nwant %s", g, w)
			}
			for _, u := range got.Units {
				if !statuses[u.Status] {
					t.Errorf("status %q not in the fixture", u.Status)
				}
				for _, h := range u.Hints {
					if !kinds[h.Kind] || !tips[h.Tip] {
						t.Errorf("hint %+v not in the fixture's kinds or tips", h)
					}
				}
			}
		})
	}
}

func TestContractClean(t *testing.T) {
	for _, c := range loadFixture(t).Clean {
		if got := Clean(c.In); got != c.Out {
			t.Errorf("Clean(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
}

// wav builds a WAV of ms milliseconds with the given format.
func wav(ms int, rate uint32, channels, bits uint16) []byte {
	data := ms * int(rate) / 1000 * int(channels) * int(bits) / 8
	b := make([]byte, 44+data)
	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+data))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], channels)
	binary.LittleEndian.PutUint32(b[24:], rate)
	binary.LittleEndian.PutUint32(b[28:], rate*uint32(channels)*uint32(bits)/8)
	binary.LittleEndian.PutUint16(b[32:], channels*bits/8)
	binary.LittleEndian.PutUint16(b[34:], bits)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(data))
	return b
}

func TestCheckWAV(t *testing.T) {
	if ms, err := CheckWAV(wav(1500, 16000, 1, 16)); err != nil || ms != 1500 {
		t.Errorf("1.5 s = %d %v", ms, err)
	}
	if _, err := CheckWAV(wav(MaxMillis, 16000, 1, 16)); err != nil {
		t.Errorf("the longest: %v", err)
	}
	cases := []struct {
		name string
		b    []byte
		want error
	}{
		{"too short", wav(MinMillis-10, 16000, 1, 16), ErrTooShort},
		{"stereo", wav(1000, 16000, 2, 16), ErrBadAudio},
		{"44.1 kHz", wav(1000, 44100, 1, 16), ErrBadAudio},
		{"8-bit", wav(1000, 16000, 1, 8), ErrBadAudio},
		{"not RIFF", append([]byte("OggS"), wav(1000, 16000, 1, 16)[4:]...), ErrBadAudio},
		{"cut", wav(1000, 16000, 1, 16)[:1000], ErrBadAudio},
		{"empty", nil, ErrBadAudio},
	}
	for _, c := range cases {
		if _, err := CheckWAV(c.b); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	long := wav(MaxMillis+100, 16000, 1, 16)
	if _, err := CheckWAV(long); !errors.Is(err, ErrBadAudio) {
		t.Errorf("over MaxBytes: %v", err) // larger than MaxBytes: refused before it is read
	}
}

func TestReadingOf(t *testing.T) {
	dict := map[string]string{"学生": "xué shēng", "学": "xué", "生": "shēng", "我": "wǒ",
		"学校": "がっこう", "食": "しょく", "行": "こう"}
	lookup := func(forms []string) (map[string]string, error) {
		out := map[string]string{}
		for _, f := range forms {
			if v, ok := dict[f]; ok {
				out[f] = v
			}
		}
		return out, nil
	}
	cases := []struct {
		lang, text, want string
		ok               bool
	}{
		{"zh", "我学生。", "wǒ xué shēng", true},
		{"zh", "我们", "", false},      // 们 unread
		{"zh", "我 OK", "", false},    // Latin in Chinese
		{"ja", "学校へ", "がっこうへ", true}, // a word and a particle
		{"ja", "食べる", "", false},     // one Han character before kana: conjugated
		{"ja", "コーヒー", "コーヒー", true}, // kana alone
		{"ko", "안녕", "", false},
	}
	for _, c := range cases {
		got, ok := ReadingOf(c.lang, c.text, lookup)
		if got != c.want || ok != c.ok {
			t.Errorf("ReadingOf(%s, %q) = %q %v, want %q %v", c.lang, c.text, got, ok, c.want, c.ok)
		}
	}
}

// The upload rule caps the body at the largest WAV CheckWAV takes.
func TestIntakeRuleMatches(t *testing.T) {
	if intake.Hearing.MaxBytes != MaxBytes {
		t.Errorf("intake.Hearing.MaxBytes = %d, hearing.MaxBytes = %d", intake.Hearing.MaxBytes, MaxBytes)
	}
	if intake.Transcribe.MaxBytes != MaxSpokenBytes {
		t.Errorf("intake.Transcribe.MaxBytes = %d, hearing.MaxSpokenBytes = %d", intake.Transcribe.MaxBytes, MaxSpokenBytes)
	}
}

// A plain transcription takes the same WAV up to a minute.
func TestCheckSpokenWAV(t *testing.T) {
	if ms, err := CheckSpokenWAV(wav(MaxMillis+5000, 16000, 1, 16)); err != nil || ms != MaxMillis+5000 {
		t.Errorf("20 s = %d %v", ms, err)
	}
	if _, err := CheckSpokenWAV(wav(MaxSpokenMillis, 16000, 1, 16)); err != nil {
		t.Errorf("the longest: %v", err)
	}
	if _, err := CheckSpokenWAV(wav(MinMillis-10, 16000, 1, 16)); !errors.Is(err, ErrTooShort) {
		t.Errorf("too short: %v", err)
	}
	if _, err := CheckSpokenWAV(wav(1000, 16000, 2, 16)); !errors.Is(err, ErrBadAudio) {
		t.Errorf("stereo: %v", err)
	}
	if _, err := CheckSpokenWAV(wav(MaxSpokenMillis+100, 16000, 1, 16)); !errors.Is(err, ErrBadAudio) {
		t.Errorf("over MaxSpokenBytes: %v", err)
	}
}

// CleanSpoken keeps a conversation message's length; Clean a check's.
func TestCleanSpoken(t *testing.T) {
	long := strings.Repeat("好", MaxSpokenRunes+50)
	if n := utf8.RuneCountInString(CleanSpoken(long)); n != MaxSpokenRunes {
		t.Errorf("CleanSpoken kept %d runes", n)
	}
	if n := utf8.RuneCountInString(Clean(long)); n != MaxHeardRunes {
		t.Errorf("Clean kept %d runes", n)
	}
	if got := CleanSpoken("  你好\u0000 吗\n\n "); got != "你好 吗" {
		t.Errorf("CleanSpoken = %q", got)
	}
}
