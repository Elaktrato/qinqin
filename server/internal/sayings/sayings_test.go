package sayings_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/sayings"
)

// packFixture is docs/contracts/sayings/pack.json.
type packFixture struct {
	Valid struct {
		Lines   []string         `json:"lines"`
		Sayings []sayings.Saying `json:"sayings"`
	} `json:"valid"`
	Invalid []struct {
		Name string `json:"name"`
		Line string `json:"line"`
	} `json:"invalid"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func TestPackFixture(t *testing.T) {
	var fx packFixture
	readJSON(t, "../../../docs/contracts/sayings/pack.json", &fx)
	got, err := sayings.Parse(strings.NewReader(strings.Join(fx.Valid.Lines, "\n") + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, fx.Valid.Sayings) {
		t.Errorf("Parse = %+v\nwant %+v", got, fx.Valid.Sayings)
	}
	for _, c := range fx.Invalid {
		if _, err := sayings.Parse(strings.NewReader(fx.Valid.Lines[0] + "\n" + c.Line + "\n")); err == nil || !strings.Contains(err.Error(), "line 2") {
			t.Errorf("%s: err = %v, want an error naming line 2", c.Name, err)
		}
	}
	// Write and Parse round-trip.
	var b bytes.Buffer
	if err := sayings.Write(&b, got); err != nil {
		t.Fatal(err)
	}
	again, err := sayings.Parse(&b)
	if err != nil || !reflect.DeepEqual(again, got) {
		t.Errorf("round trip = %+v, %v", again, err)
	}
}

func TestParseLimits(t *testing.T) {
	if _, err := sayings.Parse(strings.NewReader("\n\n")); err == nil {
		t.Error("a file with no rows parsed")
	}
	long := `{"text":"a","kind":"idiom","meanings":["` + strings.Repeat("b", sayings.MaxMeaningBytes+1) + `"]}`
	if _, err := sayings.Parse(strings.NewReader(long)); err == nil {
		t.Error("an overlong meaning parsed")
	}
	// A valid saying padded past the line limit, with and without a newline after it.
	padded := `{"text":"a","kind":"idiom","meanings":["b"]` + strings.Repeat(" ", sayings.MaxLineBytes) + `}`
	for _, in := range []string{padded, padded + "\n"} {
		if _, err := sayings.Parse(strings.NewReader(in)); err == nil {
			t.Error("a line over MaxLineBytes parsed")
		}
	}
	atLimit := `{"text":"a","kind":"idiom","meanings":["b"]`
	atLimit += strings.Repeat(" ", sayings.MaxLineBytes-len(atLimit)-1) + "}\n"
	if _, err := sayings.Parse(strings.NewReader(atLimit)); err != nil {
		t.Errorf("a line of MaxLineBytes: %v", err)
	}
	full := sayings.Saying{Text: "a", Kind: "idiom", Origin: strings.Repeat(`"`, sayings.MaxOriginBytes)}
	for range sayings.MaxMeanings {
		full.Meanings = append(full.Meanings, strings.Repeat(`"`, sayings.MaxMeaningBytes))
	}
	for range sayings.MaxExamples {
		full.Examples = append(full.Examples, sayings.Example{
			Text:        strings.Repeat(`"`, sayings.MaxExampleBytes),
			Translation: strings.Repeat(`"`, sayings.MaxExampleBytes),
		})
	}
	if err := sayings.Write(&bytes.Buffer{}, []sayings.Saying{full}); err == nil {
		t.Error("Write wrote a line Parse refuses")
	} else if !strings.Contains(err.Error(), "a line of more than") {
		t.Errorf("Write: %v, want the line limit", err)
	}
	if err := sayings.Write(&bytes.Buffer{}, []sayings.Saying{{Text: "a", Kind: "idiom"}}); err == nil {
		t.Error("Write took a saying with no meaning")
	}
}

func TestKey(t *testing.T) {
	for in, want := range map[string]string{"Ёлки-Палки": "елки-палки", "It’s": "it's", "a—b": "a-b"} {
		if got := sayings.Key(in); got != want {
			t.Errorf("Key(%q) = %q, want %q", in, got, want)
		}
	}
}
