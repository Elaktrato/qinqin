package recognize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

type fixture struct {
	Limits struct {
		MaxBytes         int64 `json:"maxBytes"`
		MaxMegapixels    int   `json:"maxMegapixels"`
		MaxRunes         int   `json:"maxRunes"`
		OfflineReadsHour int   `json:"offlineReadsHour"`
		SecondsPerRead   int   `json:"secondsPerRead"`
	} `json:"limits"`
	Options []struct {
		Lang   string `json:"lang"`
		Engine string `json:"engine"`
		Layout string `json:"layout"`
		OK     bool   `json:"ok"`
		Models string `json:"models"`
	} `json:"options"`
	Clean []struct {
		Name      string `json:"name"`
		In        string `json:"in"`
		Text      string `json:"text"`
		Truncated bool   `json:"truncated"`
	} `json:"clean"`
	CleanLong []struct {
		Name      string  `json:"name"`
		Repeat    string  `json:"repeat"`
		Times     int     `json:"times"`
		Lines     int     `json:"lines"`
		Runes     int     `json:"runes"`
		LastLine  *string `json:"lastLine"`
		Truncated bool    `json:"truncated"`
	} `json:"cleanLong"`
	Answer struct {
		Keys    []string       `json:"keys"`
		Offline map[string]any `json:"offline"`
		AI      map[string]any `json:"ai"`
		Empty   map[string]any `json:"empty"`
	} `json:"answer"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "recognize", "recognize.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func TestContractLimits(t *testing.T) {
	l := loadFixture(t).Limits
	if l.MaxBytes != MaxBytes || l.MaxMegapixels != MaxMegapixels || l.MaxRunes != MaxRunes ||
		l.OfflineReadsHour != OfflineReadsHour || l.SecondsPerRead != SecondsPerRead {
		t.Errorf("limits: fixture %+v, Go %d %d %d %d %d", l, MaxBytes, MaxMegapixels, MaxRunes, OfflineReadsHour, SecondsPerRead)
	}
}

func TestContractOptions(t *testing.T) {
	for _, c := range loadFixture(t).Options {
		o, err := ParseOptions(c.Lang, c.Engine, c.Layout)
		if (err == nil) != c.OK {
			t.Errorf("ParseOptions(%q, %q, %q): err %v, want ok %v", c.Lang, c.Engine, c.Layout, err, c.OK)
			continue
		}
		if c.OK && o.Models != c.Models {
			t.Errorf("ParseOptions(%q, %q, %q).Models = %q, want %q", c.Lang, c.Engine, c.Layout, o.Models, c.Models)
		}
	}
}

func TestContractClean(t *testing.T) {
	for _, c := range loadFixture(t).Clean {
		got := Clean(c.In)
		if got.Text != c.Text || got.Truncated != c.Truncated {
			t.Errorf("%s: Clean(%q) = %+v, want %q (truncated %v)", c.Name, c.In, got, c.Text, c.Truncated)
		}
	}
}

func TestContractCleanLong(t *testing.T) {
	for _, c := range loadFixture(t).CleanLong {
		got := Clean(strings.Repeat(c.Repeat, c.Times))
		lines := strings.Split(got.Text, "\n")
		if len(lines) != c.Lines || utf8.RuneCountInString(got.Text) != c.Runes || got.Truncated != c.Truncated {
			t.Errorf("%s: %d lines, %d runes, truncated %v", c.Name, len(lines), utf8.RuneCountInString(got.Text), got.Truncated)
		}
		if c.LastLine != nil && lines[len(lines)-1] != *c.LastLine {
			t.Errorf("%s: last line %q", c.Name, lines[len(lines)-1])
		}
	}
}

// The answer examples have exactly the keys the route sends.
func TestContractAnswerKeys(t *testing.T) {
	a := loadFixture(t).Answer
	for name, ex := range map[string]map[string]any{"offline": a.Offline, "ai": a.AI, "empty": a.Empty} {
		if len(ex) != len(a.Keys) {
			t.Errorf("%s: %d keys, want %v", name, len(ex), a.Keys)
		}
		for _, k := range a.Keys {
			if _, ok := ex[k]; !ok {
				t.Errorf("%s: no key %q", name, k)
			}
		}
	}
	raw, err := json.Marshal(Answer{Result: Clean("x"), Engine: EngineOffline}.JSON())
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(a.Keys) {
		t.Errorf("Answer.JSON has %d keys, want %v", len(got), a.Keys)
	}
	for _, k := range a.Keys {
		if _, ok := got[k]; !ok {
			t.Errorf("Answer.JSON has no key %q", k)
		}
	}
}
