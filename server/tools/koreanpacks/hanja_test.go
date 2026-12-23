package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

// unihanSample is a database with n education Hanja (U+4E00 onwards, the
// stroke count falling so the deck reverses them) plus 樂 and a name-only
// Hanja.
func unihanSample(n int) dict.UnihanData {
	d := dict.UnihanData{
		Hangul:          map[string][]dict.HangulReading{},
		KoreanEducation: map[string]string{},
		KoreanName:      map[string]string{},
		Definitions:     map[string]string{},
		Attrs:           map[string]map[string]string{},
	}
	for i := range n - 1 {
		ch := string(rune(0x4E00 + i))
		d.Hangul[ch] = []dict.HangulReading{{Hangul: "가", Sources: "0E"}}
		d.KoreanEducation[ch] = "2007"
		d.Attrs[ch] = map[string]string{"strokes": strconv.Itoa(n + 10 - i)}
	}
	d.Hangul["樂"] = []dict.HangulReading{{Hangul: "낙", Sources: "0"}, {Hangul: "락", Sources: "0E"}, {Hangul: "악", Sources: "0N"}}
	d.KoreanEducation["樂"] = "2007"
	d.Definitions["樂"] = "happy, glad; enjoyable; music"
	d.Attrs["樂"] = map[string]string{"strokes": "15"}
	d.Hangul["㒚"] = []dict.HangulReading{{Hangul: "온", Sources: "N"}}
	d.KoreanName["㒚"] = "2015"
	return d
}

// The character entries: the education reading first, the definition,
// strokes and the education mark; a name-only Hanja is an entry without
// the mark and not in the deck. The deck: fewest strokes first.
func TestHanjaPacks(t *testing.T) {
	chars, deck, err := hanjaPacks(unihanSample(educationCount))
	if err != nil {
		t.Fatal(err)
	}
	if len(chars) != educationCount+1 || len(deck) != educationCount {
		t.Fatalf("got %d characters and %d in the deck", len(chars), len(deck))
	}
	var le hanjaEntry
	for _, e := range chars {
		if e.Written == "樂" {
			le = e
		}
		if e.Written == "㒚" && e.Attrs["education"] != "" {
			t.Errorf("㒚 is marked as an education Hanja")
		}
	}
	want := hanjaEntry{Written: "樂", Kind: "character",
		Readings: []jsonReading{{"pron", "락"}, {"pron", "낙"}, {"pron", "악"}},
		Glosses:  []string{"happy, glad; enjoyable; music"},
		Attrs:    map[string]string{"strokes": "15", "education": "1"}}
	if !reflect.DeepEqual(le, want) {
		t.Errorf("樂 = %+v, want %+v", le, want)
	}
	if deck[0] != string(rune(0x4E00+educationCount-2)) {
		t.Errorf("deck starts with %s, want the fewest-stroke character", deck[0])
	}
}

// A list of another size, an education Hanja without a reading, or a kHangul
// value that did not parse fails.
func TestHanjaPacksRejectsChangedShape(t *testing.T) {
	if _, _, err := hanjaPacks(unihanSample(10)); err == nil || !strings.Contains(err.Error(), "holds 10") {
		t.Errorf("10 Hanja: err = %v", err)
	}
	d := unihanSample(educationCount)
	d.KoreanEducation["㐀"] = "2007"
	if _, _, err := hanjaPacks(d); err == nil || !strings.Contains(err.Error(), "no kHangul") {
		t.Errorf("unread Hanja: err = %v", err)
	}
	d = unihanSample(educationCount)
	d.HangulErrors = []string{`line 7: kHangul value "hak:0E": "hak" is not one Hangul syllable`}
	if _, _, err := hanjaPacks(d); err == nil || !strings.Contains(err.Error(), "line 7") {
		t.Errorf("unparsed kHangul: err = %v", err)
	}
}

// The written packs load as the server loads them.
func TestWriteHanja(t *testing.T) {
	chars, deck, err := hanjaPacks(unihanSample(educationCount))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := writeHanja(hanjaConfig{version: "2026-11-11", out: out}, chars, deck); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{idHanjaChars, idHanja} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if p.Manifest.Language != "ko" || p.Manifest.License != unicodeName {
			t.Errorf("%s manifest = %+v", id, p.Manifest)
		}
	}
	raw, err := os.ReadFile(filepath.Join(out, idHanja, "levels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lv struct {
		Unit   string `json:"unit"`
		Levels []struct {
			Name    string   `json:"name"`
			Entries []string `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(raw, &lv); err != nil {
		t.Fatal(err)
	}
	if lv.Unit != "character" || len(lv.Levels) != 1 || lv.Levels[0].Name != educationLevel || len(lv.Levels[0].Entries) != educationCount {
		t.Errorf("levels.json = unit %q, %d levels", lv.Unit, len(lv.Levels))
	}
}
