package frontend

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

type jaFixture struct {
	Rule   string   `json:"rule"`
	Fields []string `json:"fields"`
	Cases  []struct {
		Name       string   `json:"name"`
		Text       string   `json:"text"`
		Reading    *string  `json:"reading"`
		NJD        []string `json:"njd"`
		ReadingNJD []string `json:"readingNjd"`
		Path       Path     `json:"path"`
		Phonemes   string   `json:"phonemes"`
	} `json:"cases"`
}

func readJSON(t *testing.T, rel string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../../../docs/contracts/" + rel)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// docs/contracts/speech/ja-g2p.json: the NJD lines of every case give its
// phonemes, and the reading path picks the NJD the contract names.
func TestJaContract(t *testing.T) {
	var fx jaFixture
	readJSON(t, "speech/ja-g2p.json", &fx)
	if fx.Rule != "speech/ja-g2p" || len(fx.Fields) != njdFields || len(fx.Cases) == 0 {
		t.Fatalf("rule %q, %d fields, %d cases", fx.Rule, len(fx.Fields), len(fx.Cases))
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			lines := c.NJD
			if c.ReadingNJD != nil {
				lines = c.ReadingNJD
			}
			if got := NJDToPhonemes(lines); got != c.Phonemes {
				t.Errorf("NJDToPhonemes = %q, want %q", got, c.Phonemes)
			}
			reading := ""
			if c.Reading != nil {
				reading = *c.Reading
			}
			calls := 0
			njd := func(s string) ([]string, error) {
				calls++
				switch {
				case s == c.Text:
					return c.NJD, nil
				case c.ReadingNJD != nil && s == reading:
					return c.ReadingNJD, nil
				}
				t.Errorf("njd of an unexpected text")
				return nil, nil
			}
			got, path, err := jaPhonemes(c.Text, reading, njd)
			if err != nil || got != c.Phonemes {
				t.Errorf("JaPhonemes = %q, %v; want %q", got, err, c.Phonemes)
			}
			want := c.Path
			if want == "" {
				want = PathText
			}
			if path != want {
				t.Errorf("path %q, want %q", path, want)
			}
			if wantCalls := map[Path]int{PathText: 1, PathReading: 2}[want]; calls != wantCalls {
				t.Errorf("%d njd calls, want %d", calls, wantCalls)
			}
		})
	}
}

func TestJaPhonemesEmptyIsNoReading(t *testing.T) {
	for name, lines := range map[string][]string{
		"no lines":     nil,
		"a short line": {"x,y"},
		"only a 「":     {"「,記号,括弧開,*,*,*,*,「,、,、,0/0,*,-1"},
	} {
		_, err := JaPhonemes("x", "", func(string) ([]string, error) { return lines, nil })
		if name == "only a 「" {
			// “ is a phoneme string of its own: not empty.
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrNoReading) {
			t.Errorf("%s: err %v, want ErrNoReading", name, err)
		}
	}
	boom := errors.New("engine")
	if _, err := JaPhonemes("x", "", func(string) ([]string, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Errorf("an njd error is returned: %v", err)
	}
}

// A comma in the surface (and so in the base form) splits the line into
// more fields; the parser takes them back together.
func TestNJDLineWithCommaInSurface(t *testing.T) {
	w, ok := parseNJD("a,b,記号,一般,*,*,*,*,a,b,、,、,0/0,*,0")
	if !ok || w.surface != "a,b" || !w.symbol {
		t.Fatalf("parseNJD = %+v, %v", w, ok)
	}
	if _, ok := parseNJD("a,b,記号,一般,*,*,*,*,a,、,、,0/0,*,0"); ok {
		t.Error("an odd number of extra fields is skipped")
	}
}

// jaSymbols are the characters of Kokoro v1.0's vocab (kokoro-ja's
// tokenizer.json model.vocab keys, hand-copied; ids in kokoro.json's subset).
// The maintainer test TestJaSymbolsMatchTheRealVocab compares them with a
// local tokenizer.json.
const jaSymbols = "$;:,.!?—…\"()“” ̃ʣʥʦʨᵝꭧAIOQSTWYᵊabcdefhijklmnopqrstuvwxyzɑɐɒæβɔɕçɖðʤəɚɛɜɟɡɥɨɪʝɯɰŋɳɲɴøɸθœɹɾɻʁɽʂʃʈʧʊʋʌɣɤχʎʒʔˈˌːʰʲ↓→↗↘ᵻ"

// Property: for any kana words and the common punctuation, the phonemes
// use only vocab characters, with single spaces and none at the edges.
func TestJaPhonemesUseVocabCharacters(t *testing.T) {
	var kana []string
	for k := range hira {
		r := []rune(k)
		if len(r) == 1 && r[0] >= 'ぁ' && r[0] <= 'ゖ' {
			kana = append(kana, k)
		}
	}
	kana = append(kana, "ー", "っ", "ん")
	symbols := []string{"。", "、", "？", "！", "「", "」", "・"}
	seed := uint32(12345)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	for range 2000 {
		var lines []string
		for range 1 + next(6) {
			if next(4) == 0 {
				s := symbols[next(len(symbols))]
				lines = append(lines, s+",記号,一般,*,*,*,*,"+s+",、,、,0/0,*,0")
				continue
			}
			var b strings.Builder
			for range 1 + next(5) {
				b.WriteString(kana[next(len(kana))])
			}
			w := b.String()
			lines = append(lines, w+",名詞,一般,*,*,*,*,"+w+","+w+","+w+",0/1,*,0")
		}
		p := NJDToPhonemes(lines)
		for _, r := range p {
			if !strings.ContainsRune(jaSymbols, r) {
				t.Fatalf("%q from %q: %q is not in the vocab", p, lines, r)
			}
		}
		if strings.Contains(p, "  ") || strings.HasPrefix(p, " ") || strings.HasSuffix(p, " ") {
			t.Fatalf("%q from %q: bad spacing", p, lines)
		}
	}
}
