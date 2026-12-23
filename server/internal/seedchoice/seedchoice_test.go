package seedchoice

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		languages, meanings string
		want                Choice
		ok, err             bool
	}{
		{"", "", Choice{}, false, false},
		{"  ", "", Choice{}, false, false},
		{"", "de", Choice{}, false, true},
		{"all", "", Every, true, false},
		{"ALL", "de", Every, true, false},
		{"zh, ja,zh", "de,en, DE", Choice{Languages: []string{"zh", "ja"}, Meanings: []string{"de"}}, true, false},
		{"zh,", "", Choice{Languages: []string{"zh"}, Meanings: []string{}}, true, false},
		{"zh;ja", "", Choice{}, false, true},
		{"zh", "x", Choice{}, false, true},
	} {
		got, ok, err := Parse(tc.languages, tc.meanings)
		if (err != nil) != tc.err || ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q, %q) = %+v, %v, %v; want %+v, %v, err %v", tc.languages, tc.meanings, got, ok, err, tc.want, tc.ok, tc.err)
		}
	}
}

func TestWants(t *testing.T) {
	c := Choice{Languages: []string{"zh"}, Meanings: []string{"de"}}
	for _, tc := range []struct {
		language  string
		languages []string
		gloss     string
		want      bool
	}{
		{"", nil, "", true},                  // a font
		{"zh", nil, "", true},                // CC-CEDICT
		{"zh", nil, "en", true},              // English named
		{"zh", nil, "de", true},              // HanDeDict
		{"zh", nil, "es", false},             // a meaning language not picked
		{"ja", nil, "", false},               // JMdict
		{"ja", nil, "de", false},             // JMdict in German: no Japanese
		{"", []string{"ja", "zh"}, "", true}, // strokes for both
		{"", []string{"ja"}, "", false},
	} {
		if got := c.Wants(tc.language, tc.languages, tc.gloss); got != tc.want {
			t.Errorf("Wants(%q, %v, %q) = %v, want %v", tc.language, tc.languages, tc.gloss, got, tc.want)
		}
	}
	if !Every.Wants("ja", nil, "es") {
		t.Error("Every must want every pack")
	}
}

func TestStoredForm(t *testing.T) {
	c := Choice{Languages: []string{"ja", "ja"}, Meanings: []string{"en", "es"}}
	got, err := Unmarshal(c.Marshal())
	if err != nil || !reflect.DeepEqual(got, Choice{Languages: []string{"ja"}, Meanings: []string{"es"}}) {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	if got, err := Unmarshal(Every.Marshal()); err != nil || !got.All {
		t.Fatalf("Every round trip: %+v, %v", got, err)
	}
	if _, err := Unmarshal(`{"languages":["../x"]}`); err == nil {
		t.Fatal("a bad code must not load")
	}
	if s := (Choice{Languages: []string{"zh", "ja"}, Meanings: []string{"de"}}).String(); s != "zh, ja (meanings also in de)" {
		t.Fatalf("String = %q", s)
	}
}
