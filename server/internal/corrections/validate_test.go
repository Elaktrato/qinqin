package corrections

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePatchPerKind(t *testing.T) {
	ok := []struct {
		kind string
		p    Patch
	}{
		{KindReading, Patch{Readings: []ReadingValue{{Type: " pinyin ", Value: " mao1 "}}}},
		{KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: 0, Glosses: []string{"cat"}}}},
		{KindPartOfSpeech, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: 0, POS: []string{"n"}, Glosses: []string{"cat"}}}},
		{KindMeasureWord, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: -1, Glosses: []string{"CL:只[zhi1]"}}}},
		{KindExample, Patch{Example: &Example{Text: "猫很可爱。", Translation: "Cats are cute."}}},
	}
	for _, c := range ok {
		got, err := ValidPatch(c.kind, c.p)
		if err != nil {
			t.Errorf("%s: %v", c.kind, err)
		}
		if c.kind == KindReading && (got.Readings[0].Type != "pinyin" || got.Readings[0].Value != "mao1") {
			t.Errorf("reading not trimmed: %+v", got.Readings)
		}
	}
	long := strings.Repeat("x", 301)
	bad := []struct {
		name string
		kind string
		p    Patch
	}{
		{"unknown kind", "spelling", Patch{Readings: []ReadingValue{{Type: "a", Value: "b"}}}},
		{"no readings", KindReading, Patch{}},
		{"empty reading", KindReading, Patch{Readings: []ReadingValue{{Type: "pinyin", Value: " "}}}},
		{"too many readings", KindReading, Patch{Readings: make([]ReadingValue, 11)}},
		{"two members", KindReading, Patch{Readings: []ReadingValue{{Type: "a", Value: "b"}}, Example: &Example{Text: "x"}}},
		{"no sense", KindMeaning, Patch{Readings: []ReadingValue{{Type: "a", Value: "b"}}}},
		{"no glosses", KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 1}}},
		{"long gloss", KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 1, Glosses: []string{long}}}},
		{"bad ord", KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: -2, Glosses: []string{"x"}}}},
		{"no dictionary", KindMeaning, Patch{Sense: &SensePatch{Glosses: []string{"x"}}}},
		{"empty example", KindExample, Patch{Example: &Example{Text: " "}}},
		{"long translation", KindExample, Patch{Example: &Example{Text: "x", Translation: long}}},
	}
	for _, c := range bad {
		if _, err := ValidPatch(c.kind, c.p); !errors.Is(err, ErrInput) {
			t.Errorf("%s: err = %v, want ErrInput", c.name, err)
		}
	}
}

func TestCleanReasonSourceNote(t *testing.T) {
	if r, err := CleanReason("  the tone is wrong \r\n"); err != nil || r != "the tone is wrong" {
		t.Errorf("reason %q %v", r, err)
	}
	for _, r := range []string{"", "   ", strings.Repeat("a", 501), "a\x00b"} {
		if _, err := CleanReason(r); !errors.Is(err, ErrInput) {
			t.Errorf("reason %q accepted", r)
		}
	}
	for _, s := range []string{"", "https://www.mdbg.net/x", "http://example.org"} {
		if _, err := CleanSource(s); err != nil {
			t.Errorf("source %q: %v", s, err)
		}
	}
	for _, s := range []string{"javascript:alert(1)", "ftp://x", "https://", "https://a b", "https://x/" + strings.Repeat("a", 500)} {
		if _, err := CleanSource(s); !errors.Is(err, ErrInput) {
			t.Errorf("source %q accepted", s)
		}
	}
	if n, err := CleanNote(""); err != nil || n != "" {
		t.Errorf("an empty note is fine: %q %v", n, err)
	}
	if _, err := CleanNote(strings.Repeat("a", 501)); !errors.Is(err, ErrInput) {
		t.Error("long note accepted")
	}
}

func TestLicenseFor(t *testing.T) {
	if got := LicenseFor("CC BY-SA 4.0"); got != "CC BY-SA 4.0" {
		t.Errorf("share-alike kept: %q", got)
	}
	if got := LicenseFor("Public domain"); got != ProjectLicense {
		t.Errorf("not share-alike: %q", got)
	}
}
