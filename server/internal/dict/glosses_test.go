package dict_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

var glossesManifest = pack.Manifest{
	ID: "ja-glosses-openjlpt", Name: "Short meanings", Version: "1", Type: "dictionary", Language: "ja",
	License: "CC-BY-SA-4.0", Attribution: "Waller via OpenJLPT", Format: "glosses-json",
}

// glossesPack writes a glosses-json pack with the given glosses.json.
func glossesPack(t *testing.T, body string) *pack.Pack {
	t.Helper()
	dir := t.TempDir()
	manifest, err := json.Marshal(glossesManifest)
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(dir, "manifest.json"), string(manifest))
	mustWriteFile(t, filepath.Join(dir, "glosses.json"), body)
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	return &pk
}

// shortSenses are the senses the glosses dictionary gave the entry: tags and glosses.
func shortSenses(t *testing.T, sqlDB *sql.DB, entSeq string) [][2][]string {
	t.Helper()
	var out [][2][]string
	for _, s := range lexiconEntry(t, sqlDB, entSeq).Senses {
		var pack string
		if err := sqlDB.QueryRow(`SELECT pack_id FROM dictionaries WHERE id = ?`, s.DictionaryID).Scan(&pack); err != nil {
			t.Fatal(err)
		}
		if pack == glossesManifest.ID {
			out = append(out, [2][]string{s.Tags, s.Glosses})
		}
	}
	return out
}

const glossesBody = `{"entries":[
{"word":"成る","reading":"なる","glosses":["to become"]},
{"word":"これ","reading":"これ","glosses":["this","this one"]},
{"word":"居る","reading":"いる","glosses":["to be (of animate objects)"]},
{"word":"無い語","reading":"ないご","glosses":["nothing"]}
]}`

// #373: a glosses-json dictionary adds one short sense to the word with the
// same form and reading, never a new entry; unknown words are reported.
func TestGlossesAttachToExistingWords(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importLexicon(t, sqlDB, lexiconJMdict)
	var before int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM entries`).Scan(&before)

	res, err := dict.ImportLexicon(context.Background(), sqlDB, glossesPack(t, glossesBody))
	if err != nil {
		t.Fatal(err)
	}
	if res.Entries != 3 || res.Senses != 3 || res.Unknown != 1 {
		t.Errorf("result = %+v, want 3 entries, 3 senses, 無い語 unknown", res)
	}
	var after int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM entries`).Scan(&after)
	if after != before {
		t.Errorf("entries %d -> %d: a glosses dictionary never makes an entry", before, after)
	}
	if got, want := shortSenses(t, sqlDB, "1375610"), [][2][]string{{{"short", "reading:なる"}, {"to become"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("成る = %v, want %v", got, want)
	}
	if got, want := shortSenses(t, sqlDB, "1528300"), [][2][]string{{{"short", "reading:これ"}, {"this", "this one"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("これ = %v, want %v", got, want)
	}
	// JMdict's own senses stay.
	if n := len(lexiconEntry(t, sqlDB, "1577980").Senses); n != 3 {
		t.Errorf("居る has %d senses, want JMdict's 2 and the short one", n)
	}
}

// An identical re-import writes nothing; a changed line replaces that word's sense alone.
func TestGlossesReimport(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importLexicon(t, sqlDB, lexiconJMdict)
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossesPack(t, glossesBody)); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"entries", "senses", "dictionaries"} {
		if _, err := sqlDB.Exec(`UPDATE ` + table + ` SET updated_at = '` + longAgo + `'`); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossesPack(t, glossesBody)); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"entries", "senses", "dictionaries"} {
		var n int
		sqlDB.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE updated_at > '2021-01-01T00:00:00Z'`).Scan(&n)
		if n != 0 {
			t.Errorf("%s: %d rows written by an identical re-import", table, n)
		}
	}
	changed := `{"entries":[{"word":"成る","reading":"なる","glosses":["to turn into"]},{"word":"これ","reading":"これ","glosses":["this","this one"]}]}`
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossesPack(t, changed)); err != nil {
		t.Fatal(err)
	}
	if got := shortSenses(t, sqlDB, "1375610"); len(got) != 1 || got[0][1][0] != "to turn into" {
		t.Errorf("成る after the change = %v", got)
	}
	if got := shortSenses(t, sqlDB, "1577980"); len(got) != 0 {
		t.Errorf("居る dropped from the pack keeps %v", got)
	}
	var stamped int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses WHERE updated_at > '2021-01-01T00:00:00Z'`).Scan(&stamped)
	if stamped != 3 { // 成る: one retired, one new; 居る: one retired
		t.Errorf("senses written = %d, want 3 (これ untouched)", stamped)
	}
}

func TestGlossesRefuseMalformedPacks(t *testing.T) {
	sqlDB := dbtest.Open(t)
	for name, body := range map[string]string{
		"no entries":   `{"entries":[]}`,
		"no word":      `{"entries":[{"word":"","reading":"なる","glosses":["x"]}]}`,
		"no glosses":   `{"entries":[{"word":"成る","reading":"なる","glosses":[]}]}`,
		"blank gloss":  `{"entries":[{"word":"成る","reading":"なる","glosses":[" "]}]}`,
		"not json":     `{`,
		"control char": `{"entries":[{"word":"成る","reading":"なる","glosses":["a\u0007"]}]}`,
	} {
		if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossesPack(t, body)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestParseGlossesLargePack: a meaning pack with more lines than the old
// 100,000 limit (enwiktionary-es-en has 128,087, #207) parses; one over the
// limit does not.
func TestParseGlossesLargePack(t *testing.T) {
	pack := func(n int) []byte {
		var b strings.Builder
		b.WriteString(`{"entries":[`)
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"word":"w%d","glosses":["g"]}`, i)
		}
		b.WriteString(`]}`)
		return []byte(b.String())
	}
	if n, err := dict.ParseGlosses(pack(130000)); err != nil || n != 130000 {
		t.Fatalf("130,000 lines: %d, %v", n, err)
	}
	if _, err := dict.ParseGlosses(pack(250001)); err == nil {
		t.Fatal("250,001 lines parsed, want the line limit")
	}
}
