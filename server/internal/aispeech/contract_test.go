package aispeech

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/dbtest"
)

type contractFile struct {
	Rule     string `json:"rule"`
	CacheKey struct {
		Prefix string `json:"prefix"`
		Cases  []struct {
			Name, Text, Lang, Provider, Model, Voice, Speed, Normalized, Key string
		} `json:"cases"`
	} `json:"cacheKey"`
	Limits struct {
		CapBytes        int64   `json:"capBytes"`
		MaxTextRunes    int     `json:"maxTextRunes"`
		MaxClipBytes    int     `json:"maxClipBytes"`
		SpeechPerHour   int     `json:"speechPerHour"`
		GenerationSpeed float64 `json:"generationSpeed"`
	} `json:"limits"`
	Eviction struct {
		Cases []struct {
			Name   string `json:"name"`
			Cap    int64  `json:"cap"`
			Stored []struct {
				Key    string `json:"key"`
				Bytes  int    `json:"bytes"`
				UsedAt string `json:"usedAt"`
			} `json:"stored"`
			Hits []struct {
				Key    string `json:"key"`
				UsedAt string `json:"usedAt"`
			} `json:"hits"`
			New struct {
				Key    string `json:"key"`
				Bytes  int    `json:"bytes"`
				UsedAt string `json:"usedAt"`
			} `json:"new"`
			Expect []string `json:"expect"`
		} `json:"cases"`
	} `json:"eviction"`
}

func readContract(t *testing.T) contractFile {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/audio/ai-voice.json")
	if err != nil {
		t.Fatal(err)
	}
	var f contractFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Rule != "audio/ai-voice" {
		t.Fatalf("rule %q", f.Rule)
	}
	return f
}

func TestContractCacheKey(t *testing.T) {
	f := readContract(t)
	if f.CacheKey.Prefix != Prefix {
		t.Errorf("prefix %q, code %q", f.CacheKey.Prefix, Prefix)
	}
	for _, c := range f.CacheKey.Cases {
		if got := Normalize(c.Text); got != c.Normalized {
			t.Errorf("%s: normalized %q, want %q", c.Name, got, c.Normalized)
		}
		if got := Key(c.Text, c.Lang, c.Provider, c.Model, c.Voice, c.Speed); got != c.Key {
			t.Errorf("%s: key %s, want %s", c.Name, got, c.Key)
		}
	}
}

func TestContractLimits(t *testing.T) {
	l := readContract(t).Limits
	if l.CapBytes != CapBytes || l.MaxTextRunes != MaxTextRunes || l.MaxClipBytes != ai.MaxSpeechBytes || l.SpeechPerHour != ai.SpeechHourlyLimit {
		t.Errorf("limits %+v; code cap %d, runes %d, clip %d, per hour %d", l, CapBytes, MaxTextRunes, ai.MaxSpeechBytes, ai.SpeechHourlyLimit)
	}
	if GenerationSpeed != "1" || l.GenerationSpeed != 1 {
		t.Errorf("generation speed %q / %v", GenerationSpeed, l.GenerationSpeed)
	}
}

// fixtureKey turns a fixture's short key into a valid 64-hex key that sorts the same way.
func fixtureKey(k string) string {
	return strings.Repeat("0", 64-len(k)*2) + hexOf(k)
}

func hexOf(s string) string {
	const digits = "0123456789abcdef"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(digits[s[i]>>4])
		b.WriteByte(digits[s[i]&15])
	}
	return b.String()
}

func TestContractEviction(t *testing.T) {
	for _, c := range readContract(t).Eviction.Cases {
		t.Run(c.Name, func(t *testing.T) {
			var now time.Time
			s := &Store{DB: dbtest.Open(t), DataDir: t.TempDir(), Cap: c.Cap, Now: func() time.Time { return now }}
			ctx := context.Background()
			at := func(v string) time.Time {
				tm, err := time.Parse(time.RFC3339, v)
				if err != nil {
					t.Fatal(err)
				}
				return tm
			}
			put := func(key string, bytes int, usedAt string) {
				now = at(usedAt)
				if err := s.Put(ctx, 1, Clip{Key: fixtureKey(key), Provider: "openai", Model: "tts-1", Voice: "nova", Lang: "zh", MediaType: "audio/mpeg", Ext: "mp3"}, make([]byte, bytes)); err != nil {
					t.Fatal(err)
				}
			}
			// The stored clips go in oldest first, so none is evicted before the new one.
			stored := c.Stored
			sort.SliceStable(stored, func(i, j int) bool { return stored[i].UsedAt < stored[j].UsedAt })
			for _, st := range stored {
				put(st.Key, st.Bytes, st.UsedAt)
			}
			for _, h := range c.Hits {
				now = at(h.UsedAt)
				if _, _, ok, err := s.Get(ctx, 1, fixtureKey(h.Key)); err != nil || !ok {
					t.Fatalf("hit %s: %v %v", h.Key, ok, err)
				}
			}
			put(c.New.Key, c.New.Bytes, c.New.UsedAt)
			got, err := s.Keys(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			want := make([]string, 0, len(c.Expect))
			for _, k := range c.Expect {
				want = append(want, fixtureKey(k))
			}
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("left %v, want %v", got, c.Expect)
			}
			// The files follow the rows.
			entries, _ := os.ReadDir(s.UserDir(1))
			if len(entries) != len(want) {
				t.Errorf("%d files for %d clips", len(entries), len(want))
			}
		})
	}
}
