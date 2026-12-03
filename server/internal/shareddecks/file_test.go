package shareddecks_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/shareddecks"
)

type fileFixture struct {
	Version   int    `json:"version"`
	Rule      string `json:"rule"`
	Limits    map[string]int
	Licences  []string
	CardTypes []string `json:"cardTypes"`
	Cases     []struct {
		Name   string          `json:"name"`
		File   json.RawMessage `json:"file"`
		Valid  bool            `json:"valid"`
		Expect json.RawMessage `json:"expect"`
	} `json:"cases"`
}

func readFileFixture(t *testing.T) fileFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/shared-decks/deck-file.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fileFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "shared-decks/deck-file" || len(fx.Cases) < 10 {
		t.Fatalf("fixture header %d %q %d", fx.Version, fx.Rule, len(fx.Cases))
	}
	return fx
}

func TestDeckFileCases(t *testing.T) {
	fx := readFileFixture(t)
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got, err := shareddecks.ParseFile(c.File)
			if !c.Valid {
				if err == nil {
					t.Fatalf("accepted %s", c.File)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want shareddecks.File
			if err := json.Unmarshal(c.Expect, &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v\nwant %+v", got, want)
			}
			// The normalised file reads back as itself.
			out, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			again, err := shareddecks.ParseFile(out)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Errorf("round trip %v %+v", err, again)
			}
		})
	}
}

func TestDeckFileLimitsMatchTheContract(t *testing.T) {
	fx := readFileFixture(t)
	want := map[string]int{"maxWords": shareddecks.MaxWords, "name": shareddecks.MaxName, "description": shareddecks.MaxDescription,
		"level": shareddecks.MaxLevel, "author": shareddecks.MaxAuthor, "written": shareddecks.MaxWritten, "reading": shareddecks.MaxReading,
		"fileBytes": shareddecks.MaxFileBytes}
	if !reflect.DeepEqual(fx.Limits, want) {
		t.Errorf("limits %v, want %v", fx.Limits, want)
	}
	if !slices.Equal(fx.Licences, shareddecks.Licences) || !slices.Equal(fx.CardTypes, shareddecks.CardTypes) {
		t.Errorf("licences %v / card types %v", fx.Licences, fx.CardTypes)
	}
}

// Too many words is refused.
func TestDeckFileRefusesTooManyWords(t *testing.T) {
	f := shareddecks.File{Format: shareddecks.Format, FormatVersion: 1, SourceID: "0123456789abcdef0123456789abcdef", Version: 1,
		Name: "Big", Language: "ja", Licence: "CC0-1.0", Author: "ann", CardTypes: []string{}}
	for i := 0; i <= shareddecks.MaxWords; i++ {
		f.Words = append(f.Words, shareddecks.Word{Written: "w" + string(rune('a'+i%26)) + string(rune(0x4e00+i))})
	}
	raw, _ := json.Marshal(f)
	if _, err := shareddecks.ParseFile(raw); err == nil {
		t.Error("accepted 2,001 words")
	}
	f.Words = f.Words[:shareddecks.MaxWords]
	raw, _ = json.Marshal(f)
	if _, err := shareddecks.ParseFile(raw); err != nil {
		t.Errorf("refused 2,000 words: %v", err)
	}
}
