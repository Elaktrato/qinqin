package origins_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/origins"
)

// fixture is docs/contracts/origins/origins.json.
type fixture struct {
	Pages []struct {
		Char, Section, URL string
	} `json:"pages"`
	Records []origins.Record `json:"records"`
	Invalid []struct {
		Line       string `json:"line"`
		Why        string `json:"why"`
		StrictOnly bool   `json:"strictOnly"`
	} `json:"invalid"`
	Limits struct {
		TextBytes, GlossBytes, Components, LineBytes, FileBytes int
	} `json:"limits"`
	Kinds []string `json:"kinds"`
	Roles []string `json:"roles"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/origins/origins.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Records) == 0 || len(f.Invalid) == 0 {
		t.Fatal("fixture has no cases")
	}
	return f
}

func TestContractConstants(t *testing.T) {
	f := loadFixture(t)
	if !slices.Equal(f.Kinds, origins.Kinds) {
		t.Errorf("kinds %v, contract %v", origins.Kinds, f.Kinds)
	}
	if !slices.Equal(f.Roles, origins.Roles) {
		t.Errorf("roles %v, contract %v", origins.Roles, f.Roles)
	}
	got := []int{origins.MaxTextBytes, origins.MaxGlossBytes, origins.MaxComponents, origins.MaxLineBytes, origins.MaxFileBytes}
	want := []int{f.Limits.TextBytes, f.Limits.GlossBytes, f.Limits.Components, f.Limits.LineBytes, f.Limits.FileBytes}
	if !slices.Equal(got, want) {
		t.Errorf("limits %v, contract %v", got, want)
	}
	if origins.Type != "origins" || origins.Format != "origins-jsonl" || origins.File != "origins.jsonl" {
		t.Errorf("names %q %q %q", origins.Type, origins.Format, origins.File)
	}
}

func TestPageURL(t *testing.T) {
	for _, p := range loadFixture(t).Pages {
		if got := origins.PageURL(p.Char, p.Section); got != p.URL {
			t.Errorf("PageURL(%q, %q) = %q, want %q", p.Char, p.Section, got, p.URL)
		}
	}
}

func TestValidRecordsRoundTrip(t *testing.T) {
	f := loadFixture(t)
	var file bytes.Buffer
	for _, r := range f.Records {
		if err := r.Validate(); err != nil {
			t.Errorf("%s: %v", r.Char, err)
		}
		line, err := origins.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(line, []byte(`\u`)) || bytes.ContainsRune(line, '\n') {
			t.Errorf("%s: line %s is escaped or spans lines", r.Char, line)
		}
		file.Write(line)
		file.WriteByte('\n')
	}
	got, err := origins.Parse(bytes.NewReader(file.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, f.Records) {
		t.Fatalf("Parse =\n%v\nwant\n%v", got, f.Records)
	}
	// Write sorts by code point and writes the same bytes.
	shuffled := slices.Clone(f.Records)
	slices.Reverse(shuffled)
	var out bytes.Buffer
	if err := origins.Write(&out, shuffled); err != nil {
		t.Fatal(err)
	}
	if out.String() != file.String() {
		t.Fatalf("Write =\n%s\nwant\n%s", out.String(), file.String())
	}
}

func TestInvalidLines(t *testing.T) {
	for _, c := range loadFixture(t).Invalid {
		_, err := origins.Parse(strings.NewReader(c.Line + "\n"))
		if err == nil {
			t.Errorf("%s: accepted %s", c.Why, c.Line)
			continue
		}
		if !errors.Is(err, origins.ErrInvalid) || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("%s: error %v does not name line 1 or wrap ErrInvalid", c.Why, err)
		}
	}
}

func TestFileRules(t *testing.T) {
	ok := `{"char":"日","kind":"pictogram","text":"Pictogram."}`
	other := `{"char":"月","kind":"pictogram","text":"Pictogram."}`
	// A blank line, a byte order mark and CRLF are tolerated.
	got, err := origins.Parse(strings.NewReader("\xef\xbb\xbf" + ok + "\r\n\n" + other + "\n"))
	if err != nil || len(got) != 2 {
		t.Fatalf("Parse = %v, %v", got, err)
	}
	for name, src := range map[string]string{
		"duplicate char": ok + "\n" + ok + "\n",
		"long text":      `{"char":"日","kind":"pictogram","text":"` + strings.Repeat("a", origins.MaxTextBytes+1) + `"}`,
		"long gloss":     `{"char":"好","kind":"other","components":[{"char":"女","role":"part","gloss":"` + strings.Repeat("a", origins.MaxGlossBytes+1) + `"}],"text":"x"}`,
		"many parts":     `{"char":"好","kind":"other","components":[` + strings.TrimSuffix(strings.Repeat(`{"char":"女","role":"part"},`, origins.MaxComponents+1), ",") + `],"text":"x"}`,
		"long line":      `{"char":"日","kind":"pictogram","text":"x","pad":"` + strings.Repeat("a", origins.MaxLineBytes) + `"}`,
		"broken utf-8":   `{"char":"日","kind":"pictogram","text":"a` + "\xff" + `"}`,
		"second error":   ok + "\n" + `{"char":"月"}` + "\n",
	} {
		if _, err := origins.Parse(strings.NewReader(src)); err == nil || !errors.Is(err, origins.ErrInvalid) {
			t.Errorf("%s: Parse error = %v", name, err)
		}
	}
	_, err = origins.Parse(strings.NewReader(ok + "\n" + `{"char":"月"}` + "\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("error %v does not name line 2", err)
	}
	// The record limits hold at their bounds.
	edge := origins.Record{Char: "日", Kind: "other", Text: strings.Repeat("é", origins.MaxTextBytes/2)}
	if err := edge.Validate(); err != nil {
		t.Errorf("text of %d bytes: %v", len(edge.Text), err)
	}
	// Write refuses an invalid record and a duplicate.
	if err := origins.Write(&bytes.Buffer{}, []origins.Record{{Char: "日", Kind: "pictogram"}}); err == nil {
		t.Error("Write accepted a record without text")
	}
	r := origins.Record{Char: "日", Kind: "pictogram", Text: "x"}
	if err := origins.Write(&bytes.Buffer{}, []origins.Record{r, r}); err == nil {
		t.Error("Write accepted a duplicate")
	}
}

func TestFileCap(t *testing.T) {
	restore := origins.SetMaxFileBytes(64)
	defer restore()
	src := strings.Repeat(`{"char":"日","kind":"pictogram","text":"Pictogram."}`+"\n", 1)
	src += `{"char":"月","kind":"pictogram","text":"Pictogram."}` + "\n"
	if _, err := origins.Parse(strings.NewReader(src)); err == nil || !errors.Is(err, origins.ErrInvalid) {
		t.Errorf("a file over the cap: %v", err)
	}
}
