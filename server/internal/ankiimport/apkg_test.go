package ankiimport

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"qinqin/internal/deckexport"
	"qinqin/internal/study/rows"
)

func readPkg(t *testing.T, path string) (*Collection, error) {
	t.Helper()
	return ReadPackage(context.Background(), path, t.TempDir())
}

func mustRead(t *testing.T, path string) *Collection {
	t.Helper()
	col, err := readPkg(t, path)
	if err != nil {
		t.Fatal(err)
	}
	return col
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	e, ok := IsError(err)
	if !ok || e.Code != code {
		t.Fatalf("err %v, want %s", err, code)
	}
}

func checkSample(t *testing.T, col *Collection) {
	t.Helper()
	if len(col.NoteTypes) != 2 || col.NoteTypes[0].Name != "Chinese (and reversed)" || !col.NoteTypes[1].Cloze ||
		!reflect.DeepEqual(col.NoteTypes[0].Fields, []string{"Hanzi", "Pinyin", "Meaning"}) {
		t.Fatalf("note types %+v", col.NoteTypes)
	}
	if col.Decks[1700000000100] != "Chinese::HSK 1" {
		t.Fatalf("decks %v", col.Decks)
	}
	if len(col.Notes) != 3 {
		t.Fatalf("%d notes", len(col.Notes))
	}
	xuexi := col.Notes[0]
	if xuexi.GUID != "g-xuexi" || xuexi.Fields[0] != "<b>学习</b>" || !reflect.DeepEqual(xuexi.Tags, []string{"verb", "hsk1"}) || len(xuexi.Cards) != 2 {
		t.Fatalf("note %+v", xuexi)
	}
	if c := xuexi.Cards[1]; c.Ord != 1 || !c.Suspended || !c.New {
		t.Fatalf("reverse card %+v", c)
	}
	if len(xuexi.Cards[0].Revlog) != 2 {
		t.Fatalf("revlog %+v", xuexi.Cards[0].Revlog)
	}
	if c := col.Notes[1].Cards[0]; c.DeckID != 1700000000100 {
		t.Fatalf("a card in a filtered deck belongs to its original deck: %+v", c)
	}
}

func TestReadsALegacyPackage(t *testing.T) {
	col := mustRead(t, legacyPackage(t, sampleCollection(), 3))
	checkSample(t, col)
	if col.SchedV1 || col.Media != 3 || col.Format != FormatAPKG || !col.HTML {
		t.Fatalf("col %+v", col)
	}
}

func TestReadsAModernPackageNotItsStub(t *testing.T) {
	col := mustRead(t, modernPackage(t, sampleCollection()))
	checkSample(t, col)
	if col.SchedV1 {
		t.Fatal("schema 18 has no v1 scheduler")
	}
}

func TestTheV1SchedulerIsReadFromConf(t *testing.T) {
	c := sampleCollection()
	c.schedVer = nil
	if col := mustRead(t, legacyPackage(t, c, 0)); !col.SchedV1 {
		t.Fatal("no schedVer is the v1 scheduler")
	}
	c.schedVer = intp(1)
	if col := mustRead(t, legacyPackage(t, c, 0)); !col.SchedV1 {
		t.Fatal("schedVer 1 is the v1 scheduler")
	}
}

// The package #141's export writes reads back: note type, fields, deck,
// tags, the reverse card, suspension and the review log.
func TestReadsQinqinsOwnExport(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }
	last := at("2026-11-20T09:00:00Z")
	x := &deckexport.Export{
		Cards: []rows.Card{
			{ID: "c-vocab-1", Kind: "vocab", EntryID: 1, DeckIDs: []string{"d1"}, CreatedAt: "2026-11-01T10:00:00Z", Extra: json.RawMessage(`{"tags":["finance"]}`)},
			{ID: "c-reverse-1", Kind: "reverse", EntryID: 1, DeckIDs: []string{"d1"}, CreatedAt: "2026-11-01T10:00:00Z",
				Extra: json.RawMessage(`{"suspended":{"at":"2026-11-25T00:00:00Z","reason":"manual"}}`)},
		},
		Options: deckexport.Options{Scheduling: true, GeneralDeck: "General", Decks: map[string]string{"d1": "HSK"},
			Schedules: map[string]*deckexport.Schedule{"c-vocab-1": {State: 2, Due: at("2026-12-01T09:00:00Z"), Stability: 10, Difficulty: 5, LastReview: &last, Reviews: 2}}},
		Reviews: map[string][]deckexport.Review{"c-vocab-1": {
			{TS: at("2026-11-10T09:00:00Z"), Grade: 3, DurationMs: 4000},
			{TS: last, Grade: 4, DurationMs: 2000},
		}},
		Now: now,
		Load: func(context.Context, []rows.Card) (deckexport.Book, error) {
			return deckexport.Book{Entries: map[int64]deckexport.Entry{1: {Written: "银行", Readings: []string{"yín háng"}, Glosses: []string{"bank"}}}}, nil
		},
	}
	var buf bytes.Buffer
	if err := deckexport.WriteAPKG(context.Background(), &buf, x, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "qinqin.apkg")
	os.WriteFile(path, buf.Bytes(), 0o600)
	col := mustRead(t, path)
	if col.SchedV1 || len(col.Notes) != 1 {
		t.Fatalf("col %+v", col)
	}
	n := col.Notes[0]
	nt := col.NoteTypes[n.Type]
	m := GuessMapping(nt.Fields, nt.SortField, nt.Cloze)
	if nt.Name != "qinqin vocab" || n.Fields[m.Written] != "银行" || n.Fields[m.Reading] != "yín háng" {
		t.Fatalf("note %+v type %+v mapping %+v", n, nt, m)
	}
	if len(n.Cards) != 2 || col.DeckName(n.Cards[0].DeckID) != "HSK" || !n.Cards[1].Suspended || n.Cards[1].Ord != 1 {
		t.Fatalf("cards %+v", n.Cards)
	}
	h := MapRevlog(n.Cards[0].Revlog, col.SchedV1, n.Cards[0].New, now)
	if len(h.Reviews) != 2 || !h.Reviews[0].At.Equal(at("2026-11-10T09:00:00Z")) || h.Reviews[1].Grade != 4 || h.Reset != nil {
		t.Fatalf("history %+v", h)
	}
}

func TestRefusesWhatIsNotAnAnkiPackage(t *testing.T) {
	dir := t.TempDir()
	notZip := filepath.Join(dir, "x.apkg")
	os.WriteFile(notZip, []byte("hello"), 0o600)
	_, err := readPkg(t, notZip)
	wantCode(t, err, CodeUnreadable)

	_, err = readPkg(t, writeZip(t, t.TempDir(), member{"readme.txt", []byte("hi")}))
	wantCode(t, err, CodeUnreadable)

	_, err = readPkg(t, writeZip(t, t.TempDir(), member{"collection.anki2", []byte("not sqlite at all, sorry")}))
	wantCode(t, err, CodeUnreadable)

	_, err = readPkg(t, writeZip(t, t.TempDir(), member{"collection.anki21b", []byte("not zstd")}))
	wantCode(t, err, CodeUnreadable)

	// A SQLite file without Anki's tables.
	empty := tCollection{extraSQL: "DROP TABLE revlog"}
	_, err = readPkg(t, writeZip(t, t.TempDir(), member{"collection.anki2", collectionBytes(t, empty)}))
	wantCode(t, err, CodeUnreadable)

	// No notes at all.
	_, err = readPkg(t, legacyPackage(t, tCollection{types: sampleCollection().types}, 0))
	wantCode(t, err, CodeEmpty)
}

func TestRefusesUnsafeArchives(t *testing.T) {
	col := collectionBytes(t, sampleCollection())
	for name, path := range map[string]string{
		"a member outside the folder": writeZip(t, t.TempDir(), member{"collection.anki2", col}, member{"../evil", []byte("x")}),
		"an absolute member":          writeZip(t, t.TempDir(), member{"collection.anki2", col}, member{"/etc/passwd", []byte("x")}),
		"a name twice":                writeZip(t, t.TempDir(), member{"collection.anki2", col}, member{"Collection.anki2", col}),
		"a zip bomb":                  writeZip(t, t.TempDir(), member{"collection.anki2", col}, member{"0", make([]byte, 64<<20)}),
	} {
		if _, err := readPkg(t, path); err == nil {
			t.Errorf("%s: accepted", name)
		} else if _, ok := IsError(err); !ok {
			t.Errorf("%s: %v is not a refusal", name, err)
		}
	}
}

func TestRefusesACollectionOverTheCap(t *testing.T) {
	old := collectionCap
	collectionCap = 64 << 10
	defer func() { collectionCap = old }()
	big := tCollection{types: sampleCollection().types, decks: map[int64]string{1: "Default"}}
	for i := range 400 {
		big.notes = append(big.notes, tNote{id: int64(1768000000000 + i), guid: "g" + strings.Repeat("x", 200), mid: 1700000000001,
			flds: []string{strings.Repeat("水", 100), "", ""}})
	}
	_, err := readPkg(t, legacyPackage(t, big, 0))
	wantCode(t, err, CodeTooLarge)
	// The zstd stream of a modern package is cut at the cap while it is read.
	_, err = readPkg(t, modernPackage(t, big))
	wantCode(t, err, CodeTooLarge)
}

func TestReadsOnlyRealTables(t *testing.T) {
	c := sampleCollection()
	c.extraSQL = `ALTER TABLE notes RENAME TO notes_real; CREATE VIEW notes AS SELECT * FROM notes_real`
	_, err := readPkg(t, legacyPackage(t, c, 0))
	wantCode(t, err, CodeUnreadable)
}

func TestSkipsOversizedNotesAndUnknownNoteTypes(t *testing.T) {
	c := sampleCollection()
	c.notes = append(c.notes,
		tNote{id: 1768000000003, guid: "big", mid: 1700000000001, flds: []string{strings.Repeat("水", MaxFieldsBytes), "", ""}},
		tNote{id: 1768000000004, guid: "orphan", mid: 42, flds: []string{"火"}})
	col := mustRead(t, legacyPackage(t, c, 0))
	if len(col.Notes) != 3 {
		t.Fatalf("%d notes: an oversized note and one of an unknown type are left out", len(col.Notes))
	}
}

func TestNotetypeConfigSurvivesGarbage(t *testing.T) {
	for _, b := range [][]byte{nil, {0xff}, {0x08}, {0x0a, 0x7f}, {0x08, 0x01, 0x10, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}} {
		kind, sortField := notetypeConfig(b)
		if kind < 0 || kind > 2 || sortField < 0 || sortField > MaxColumns {
			t.Errorf("%x: %d %d", b, kind, sortField)
		}
	}
	if kind, sf := notetypeConfig([]byte{0x08, 0x01, 0x10, 0x02}); kind != 1 || sf != 2 {
		t.Errorf("kind %d sort %d", kind, sf)
	}
}
