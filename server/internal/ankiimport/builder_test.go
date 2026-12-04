package ankiimport

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// Test packages built by hand: Anki's schema 11 (collection.anki2 or
// .anki21) and schema 18 (collection.anki21b, zstd), so every branch of the
// reader is reached without a real Anki.

const schema11 = `
CREATE TABLE col (id integer primary key, crt integer not null, mod integer not null, scm integer not null,
  ver integer not null, dty integer not null, usn integer not null, ls integer not null, conf text not null,
  models text not null, decks text not null, dconf text not null, tags text not null);
CREATE TABLE notes (id integer primary key, guid text not null, mid integer not null, mod integer not null,
  usn integer not null, tags text not null, flds text not null, sfld integer not null, csum integer not null,
  flags integer not null, data text not null);
CREATE TABLE cards (id integer primary key, nid integer not null, did integer not null, ord integer not null,
  mod integer not null, usn integer not null, type integer not null, queue integer not null, due integer not null,
  ivl integer not null, factor integer not null, reps integer not null, lapses integer not null, left integer not null,
  odue integer not null, odid integer not null, flags integer not null, data text not null);
CREATE TABLE revlog (id integer primary key, cid integer not null, usn integer not null, ease integer not null,
  ivl integer not null, lastIvl integer not null, factor integer not null, time integer not null, type integer not null);
CREATE TABLE graves (usn integer not null, oid integer not null, type integer not null);
`

// The schema 18 tables a reader needs besides schema 11's.
const schema18 = `
CREATE TABLE notetypes (id integer not null primary key, name text not null, mtime_secs integer not null,
  usn integer not null, config blob not null);
CREATE TABLE fields (ntid integer not null, ord integer not null, name text not null, config blob not null,
  primary key (ntid, ord));
CREATE TABLE templates (ntid integer not null, ord integer not null, name text not null, mtime_secs integer not null,
  usn integer not null, config blob not null, primary key (ntid, ord));
CREATE TABLE decks (id integer primary key not null, name text not null, mtime_secs integer not null,
  usn integer not null, common blob not null, kind blob not null);
CREATE TABLE config (KEY text not null primary key, usn integer not null, mtime_secs integer not null, val blob not null);
`

type tNoteType struct {
	id     int64
	name   string
	cloze  bool
	fields []string
	sortf  int
}

type tCard struct {
	id, did, odid   int64
	ord, typ, queue int
	revlog          []Revlog
}

type tNote struct {
	id    int64
	guid  string
	mid   int64
	flds  []string
	tags  string
	cards []tCard
}

type tCollection struct {
	modern   bool
	schedVer *int // schema 11 conf.schedVer (nil: absent)
	types    []tNoteType
	decks    map[int64]string
	notes    []tNote
	extraSQL string // run after the inserts (a malicious change)
}

func (c tCollection) sqlite(t testing.TB, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ddl := schema11
	if c.modern {
		ddl += schema18
	}
	if _, err := db.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	conf := map[string]any{}
	if c.schedVer != nil {
		conf["schedVer"] = *c.schedVer
	}
	models, decks := map[string]any{}, map[string]any{}
	for _, nt := range c.types {
		var flds []map[string]any
		for i, f := range nt.fields {
			flds = append(flds, map[string]any{"name": f, "ord": i})
		}
		typ := 0
		if nt.cloze {
			typ = 1
		}
		models[strconv.FormatInt(nt.id, 10)] = map[string]any{"id": nt.id, "name": nt.name, "type": typ, "sortf": nt.sortf, "flds": flds}
	}
	for id, name := range c.decks {
		decks[strconv.FormatInt(id, 10)] = map[string]any{"id": id, "name": name}
	}
	j := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	ver := 11
	modelText, deckText, confText := j(models), j(decks), j(conf)
	if c.modern {
		ver, modelText, deckText, confText = 18, "", "", ""
		for _, nt := range c.types {
			kind := 0
			if nt.cloze {
				kind = 1
			}
			// NotetypeConfig: field 1 kind, field 2 sort field (varints), then a string field 3 to skip.
			cfg := []byte{0x08, byte(kind), 0x10, byte(nt.sortf), 0x1a, 0x02, 'x', 'y'}
			mustExec(t, db, `INSERT INTO notetypes VALUES (?, ?, 0, 0, ?)`, nt.id, nt.name, cfg)
			for i, f := range nt.fields {
				mustExec(t, db, `INSERT INTO fields VALUES (?, ?, ?, x'')`, nt.id, i, f)
			}
		}
		for id, name := range c.decks {
			mustExec(t, db, `INSERT INTO decks VALUES (?, ?, 0, 0, x'', x'')`, id, strings.ReplaceAll(name, "::", "\x1f"))
		}
	}
	mustExec(t, db, `INSERT INTO col VALUES (1, 0, 0, 0, ?, 0, 0, 0, ?, ?, ?, '{}', '{}')`, ver, confText, modelText, deckText)
	for _, n := range c.notes {
		mustExec(t, db, `INSERT INTO notes VALUES (?, ?, ?, 0, 0, ?, ?, '', 0, 0, '')`, n.id, n.guid, n.mid, n.tags, strings.Join(n.flds, "\x1f"))
		for _, cd := range n.cards {
			mustExec(t, db, `INSERT INTO cards VALUES (?, ?, ?, ?, 0, 0, ?, ?, 0, 0, 0, 0, 0, 0, 0, ?, 0, '')`,
				cd.id, n.id, cd.did, cd.ord, cd.typ, cd.queue, cd.odid)
			for _, r := range cd.revlog {
				mustExec(t, db, `INSERT INTO revlog VALUES (?, ?, 0, ?, ?, 0, ?, ?, ?)`, r.ID, cd.id, r.Ease, r.Ivl, r.Factor, r.Time, r.Type)
			}
		}
	}
	if c.extraSQL != "" {
		mustExec(t, db, c.extraSQL)
	}
}

func mustExec(t testing.TB, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// member is one zip member of a test package.
type member struct {
	name string
	data []byte
}

// writeZip writes the members as a zip file and returns its path.
func writeZip(t testing.TB, dir string, members ...member) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, m := range members {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: m.name, Method: zip.Deflate})
		if err != nil {
			t.Fatal(err)
		}
		w.Write(m.data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "upload.apkg")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// collectionBytes builds c as SQLite bytes.
func collectionBytes(t testing.TB, c tCollection) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "c.sqlite")
	c.sqlite(t, path)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func zstdBytes(t testing.TB, b []byte) []byte {
	t.Helper()
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	return enc.EncodeAll(b, nil)
}

// legacyPackage is c as an Anki 2.1 package (collection.anki21) with media.
func legacyPackage(t testing.TB, c tCollection, media int) string {
	t.Helper()
	ms := []member{{"collection.anki21", collectionBytes(t, c)}, {"media", []byte("{}")}}
	for i := range media {
		ms = append(ms, member{strconv.Itoa(i), []byte("picture")})
	}
	return writeZip(t, t.TempDir(), ms...)
}

// modernPackage is c as an Anki 2.1.50+ package: collection.anki21b (zstd)
// beside the stub collection.anki2 older versions read.
func modernPackage(t testing.TB, c tCollection) string {
	t.Helper()
	c.modern = true
	stub := tCollection{
		types: []tNoteType{{id: 1, name: "Basic", fields: []string{"Front", "Back"}}},
		decks: map[int64]string{1: "Default"},
		notes: []tNote{{id: 1, guid: "stub", mid: 1, flds: []string{"Please update to the latest Anki version, then import the .colpkg/.apkg file again.", ""},
			cards: []tCard{{id: 1, did: 1}}}},
	}
	return writeZip(t, t.TempDir(),
		member{"collection.anki2", collectionBytes(t, stub)},
		member{"collection.anki21b", zstdBytes(t, collectionBytes(t, c))},
		member{"media", zstdBytes(t, nil)},
	)
}

func intp(i int) *int { return &i }

// sampleCollection is a small Chinese and Japanese deck: a basic note type
// with a reverse template, a cloze type, three notes with history.
func sampleCollection() tCollection {
	return tCollection{
		schedVer: intp(2),
		types: []tNoteType{
			{id: 1700000000001, name: "Chinese (and reversed)", fields: []string{"Hanzi", "Pinyin", "Meaning"}},
			{id: 1700000000002, name: "Cloze", cloze: true, fields: []string{"Text", "Back Extra"}},
		},
		decks: map[int64]string{1: "Default", 1700000000100: "Chinese::HSK 1"},
		notes: []tNote{
			{id: 1768000000000, guid: "g-xuexi", mid: 1700000000001, flds: []string{"<b>学习</b>", "xuéxí", "to study"}, tags: " verb hsk1 ",
				cards: []tCard{
					{id: 1768000000010, did: 1700000000100, ord: 0, typ: 2, queue: 2, revlog: []Revlog{
						{ID: 1768035600000, Ease: 3, Ivl: 1, Factor: 2500, Time: 4000, Type: 0},
						{ID: 1768122000000, Ease: 3, Ivl: 3, Factor: 2500, Time: 3000, Type: 1},
					}},
					{id: 1768000000011, did: 1700000000100, ord: 1, typ: 0, queue: -1},
				}},
			{id: 1768000000001, guid: "g-shui", mid: 1700000000001, flds: []string{"水", "shuǐ", "water"},
				cards: []tCard{{id: 1768000000020, did: 0, odid: 1700000000100, ord: 0, typ: 1, queue: 1, revlog: []Revlog{
					{ID: 1768036200000, Ease: 1, Ivl: -600, Factor: 0, Time: 2000, Type: 0},
				}}}},
			{id: 1768000000002, guid: "g-cloze", mid: 1700000000002, flds: []string{"我{{c1::学习}}中文", "study"},
				cards: []tCard{{id: 1768000000030, did: 1, ord: 0}, {id: 1768000000031, did: 1, ord: 1}}},
		},
	}
}
