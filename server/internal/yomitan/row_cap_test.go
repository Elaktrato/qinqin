package yomitan_test

import (
	"bytes"
	"errors"
	"testing"

	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// oneRowBank is a term bank of one row whose glossary is items one-letter
// strings, varied so the zip passes the ratio cap.
func oneRowBank(items int) []byte {
	var bank bytes.Buffer
	bank.WriteString(`[["x","x","","",0,[`)
	for i := range items {
		if i > 0 {
			bank.WriteByte(',')
		}
		bank.WriteByte('"')
		bank.WriteByte(byte('a' + (i*7919+i/26)%26))
		bank.WriteByte('"')
	}
	bank.WriteString(`],1,""]]`)
	return bank.Bytes()
}

func eachTermOf(t *testing.T, bank []byte, fn func(yomitan.Term) error) error {
	t.Helper()
	zipPath := writeZip(t, map[string][]byte{
		"index.json":       []byte(`{"title":"t","revision":"1","format":3,"sourceLanguage":"ja"}`),
		"term_bank_1.json": bank,
	})
	src, err := yomitan.OpenZip(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	return src.EachTerm(3, yomitan.Tags{}, nil, nil, fn)
}

// A row's parse costs a multiple of its bytes, so a bank of one huge row
// (a personal dictionary may hold 256 MiB banks) is refused before it is
// parsed.
func TestOversizedRowIsRefused(t *testing.T) {
	bank := oneRowBank(1 << 20) // a 4 MiB row
	err := eachTermOf(t, bank, func(yomitan.Term) error {
		t.Fatal("a row larger than MaxRowBytes reached the parser")
		return nil
	})
	if !errors.Is(err, pack.ErrInvalidPack) {
		t.Fatalf("err = %v, want ErrInvalidPack", err)
	}
}

// A row under the cap keeps at most MaxGlosses glosses.
func TestRowGlossesAreCapped(t *testing.T) {
	got := -1
	err := eachTermOf(t, oneRowBank(100_000), func(term yomitan.Term) error {
		got = len(term.Glosses)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != yomitan.MaxGlosses {
		t.Fatalf("glosses = %d, want %d", got, yomitan.MaxGlosses)
	}
}
