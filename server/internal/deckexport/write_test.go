package deckexport

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"qinqin/internal/study/rows"
)

var now = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func card(id, kind string, entry int64, decks []string, extra string) rows.Card {
	if extra == "" {
		extra = "{}"
	}
	return rows.Card{ID: id, Kind: kind, EntryID: entry, DeckIDs: decks, CreatedAt: "2026-11-01T10:00:00Z", Extra: json.RawMessage(extra)}
}

func ptime(s string) *time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return &t
}

// sample is an export of five cards: vocab and reverse of 银行 (one note),
// a suspended cloze, a writing card (CSV only) and a vocab card of 好.
func sample(scheduling bool) *Export {
	book := Book{
		Entries: map[int64]Entry{
			1: {Written: "银行", Readings: []string{"yín háng"}, Glosses: []string{"bank"}, Sources: []string{"CC-CEDICT (CC BY-SA 4.0)"}},
			2: {Written: "好", Readings: []string{"hǎo"}, Glosses: []string{"good", "<well>"}, Sources: []string{"CC-CEDICT (CC BY-SA 4.0)"}},
		},
		Sentences: map[int64]Sentence{},
		EntrySentences: map[int64][]Sentence{
			1: {{ID: 9, EntryID: 1, Text: "我去银行。", Translation: "I go to the bank.", Credit: "Tatoeba #9 by ann (CC BY 2.0 FR)"}},
		},
	}
	x := &Export{
		Cards: []rows.Card{
			card("c-vocab-1", "vocab", 1, []string{"d1"}, `{"tags":["finance"]}`),
			card("c-writing-1", "writing", 1, []string{"d1"}, ""),
			card("c-reverse-1", "reverse", 1, []string{"d1"}, `{"tags":["leech"]}`),
			card("c-cloze-1", "cloze", 1, []string{"d2", "d1"}, `{"suspended":{"at":"2026-11-20T00:00:00Z"}}`),
			card("c-vocab-2", "vocab", 2, nil, ""),
		},
		Options: Options{Scheduling: scheduling, GeneralDeck: "General", Decks: map[string]string{"d1": "Money", "d2": "A::B"}, Schedules: map[string]*Schedule{}},
		Now:     now,
		Load:    func(context.Context, []rows.Card) (Book, error) { return book, nil },
	}
	if scheduling {
		x.Schedules["c-vocab-1"] = &Schedule{State: 2, Due: *ptime("2026-12-03T09:00:00Z"), Stability: 4.5, Difficulty: 5.25, LastReview: ptime("2026-11-29T09:00:00Z"), Reviews: 2, Lapses: 0}
		x.Schedules["c-reverse-1"] = &Schedule{State: 1, Due: *ptime("2026-11-30T12:10:00Z"), Stability: 0.4, Difficulty: 7, LastReview: ptime("2026-11-30T12:00:00Z"), Reviews: 1, Lapses: 0}
		x.Reviews = map[string][]Review{
			"c-vocab-1": {
				{TS: *ptime("2026-11-28T09:00:00Z"), Grade: 3, DurationMs: 3000},
				{TS: *ptime("2026-11-29T09:00:00Z"), Grade: 3, DurationMs: 2000},
			},
			"c-reverse-1": {{TS: *ptime("2026-11-30T12:00:00Z"), Grade: 1}},
			// a CSV-only card's reviews never reach the revlog
			"c-writing-1": {{TS: *ptime("2026-11-30T12:00:00Z"), Grade: 3}},
		}
	}
	return x
}

func TestWriteCSVReadsBack(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(context.Background(), &buf, sample(true)); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if !bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) {
		t.Fatal("no byte order mark")
	}
	if !bytes.Contains(b, []byte("\r\n")) {
		t.Error("lines do not end in CRLF")
	}
	r := csv.NewReader(bytes.NewReader(b[3:]))
	all, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(all[0], Columns) {
		t.Fatalf("header %v", all[0])
	}
	if len(all) != 6 {
		t.Fatalf("%d lines, want header + 5", len(all))
	}
	col := func(row []string, name string) string { return row[slices.Index(Columns, name)] }
	if got := col(all[1], "card_id") + "|" + col(all[1], "tags") + "|" + col(all[1], "state") + "|" + col(all[1], "reviews"); got != "c-vocab-1|finance|review|2" {
		t.Errorf("first row %q", got)
	}
	if col(all[2], "kind") != "writing" || col(all[4], "suspended") != "true" || col(all[4], "decks") != "A::B; Money" {
		t.Errorf("rows %q", all[1:])
	}
	if col(all[4], "sentence") != "我去银行。" || !strings.Contains(col(all[4], "source"), "Tatoeba #9 by ann") {
		t.Errorf("cloze row %q", all[4])
	}
	if col(all[5], "decks") != "" || col(all[5], "meaning") != "good; <well>" || col(all[5], "state") != "new" {
		t.Errorf("last row %q", all[5])
	}
}

// openAPKG unzips an .apkg and opens its collection.
func openAPKG(t *testing.T, b []byte) (*sql.DB, map[string][]byte) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = data
	}
	if files["collection.anki2"] == nil {
		t.Fatalf("no collection.anki2 in %v", files)
	}
	path := filepath.Join(t.TempDir(), "collection.anki2")
	if err := os.WriteFile(path, files["collection.anki2"], 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, files
}

// ankiSchema is Anki's collection schema 11 (rslib/src/storage/schema11.sql):
// every table with its columns and declared types in order.
var ankiSchema = map[string][]string{
	"col":    {"id integer", "crt integer", "mod integer", "scm integer", "ver integer", "dty integer", "usn integer", "ls integer", "conf text", "models text", "decks text", "dconf text", "tags text"},
	"notes":  {"id integer", "guid text", "mid integer", "mod integer", "usn integer", "tags text", "flds text", "sfld integer", "csum integer", "flags integer", "data text"},
	"cards":  {"id integer", "nid integer", "did integer", "ord integer", "mod integer", "usn integer", "type integer", "queue integer", "due integer", "ivl integer", "factor integer", "reps integer", "lapses integer", "left integer", "odue integer", "odid integer", "flags integer", "data text"},
	"revlog": {"id integer", "cid integer", "usn integer", "ease integer", "ivl integer", "lastIvl integer", "factor integer", "time integer", "type integer"},
	"graves": {"usn integer", "oid integer", "type integer"},
}

func TestWriteAPKGFollowsAnkisSchemaAndReadsBack(t *testing.T) {
	var buf bytes.Buffer
	x := sample(true)
	if err := WriteAPKG(context.Background(), &buf, x, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	db, files := openAPKG(t, buf.Bytes())
	if string(files["media"]) != "{}" {
		t.Errorf("media = %q, want {}", files["media"])
	}
	for table, want := range ankiSchema {
		rs, err := db.Query(`SELECT name, type FROM pragma_table_info(?) ORDER BY cid`, table)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rs.Next() {
			var n, ty string
			rs.Scan(&n, &ty)
			got = append(got, n+" "+strings.ToLower(ty))
		}
		rs.Close()
		if !slices.Equal(got, want) {
			t.Errorf("%s columns %v, want %v", table, got, want)
		}
	}
	var ver int
	var crt int64
	var models, decks, dconf, conf string
	if err := db.QueryRow(`SELECT ver, crt, models, decks, dconf, conf FROM col`).Scan(&ver, &crt, &models, &decks, &dconf, &conf); err != nil {
		t.Fatal(err)
	}
	if ver != 11 {
		t.Errorf("ver = %d, want 11", ver)
	}
	var ms map[string]struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Type int    `json:"type"`
		Flds []struct {
			Name string `json:"name"`
			Ord  int    `json:"ord"`
		} `json:"flds"`
		Tmpls []struct {
			Name string `json:"name"`
			Ord  int    `json:"ord"`
			Qfmt string `json:"qfmt"`
		} `json:"tmpls"`
	}
	if err := json.Unmarshal([]byte(models), &ms); err != nil {
		t.Fatalf("models: %v", err)
	}
	vocab, cloze := ms[strconv.FormatInt(VocabModelID, 10)], ms[strconv.FormatInt(ClozeModelID, 10)]
	if vocab.Name != "qinqin vocab" || vocab.Type != 0 || len(vocab.Tmpls) != 2 || len(vocab.Flds) != 5 ||
		!strings.Contains(vocab.Tmpls[1].Qfmt, "{{#Reverse}}") {
		t.Errorf("vocab model %+v", vocab)
	}
	if cloze.Name != "qinqin cloze" || cloze.Type != 1 || len(cloze.Tmpls) != 1 || cloze.Flds[0].Name != "Text" {
		t.Errorf("cloze model %+v", cloze)
	}
	var ds map[string]struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Desc string `json:"desc"`
	}
	if err := json.Unmarshal([]byte(decks), &ds); err != nil {
		t.Fatalf("decks: %v", err)
	}
	deckName := map[int64]string{}
	for _, d := range ds {
		deckName[d.ID] = d.Name
	}
	if deckName[1] != "Default" || !strings.Contains(ds[strconv.FormatInt(firstDeck(ds), 10)].Desc, "CC-CEDICT (CC BY-SA 4.0)") {
		t.Errorf("decks %+v", ds)
	}
	if json.Unmarshal([]byte(dconf), &map[string]any{}) != nil || json.Unmarshal([]byte(conf), &map[string]any{}) != nil {
		t.Error("dconf or conf is not JSON")
	}

	// Notes: 银行 (vocab + reverse), the cloze, 好. The writing card is CSV only.
	type note struct {
		id, mid    int64
		guid, tags string
		flds, sfld string
		csum       int64
	}
	var notes []note
	rs, _ := db.Query(`SELECT id, mid, guid, tags, flds, sfld, csum FROM notes ORDER BY id`)
	for rs.Next() {
		var n note
		rs.Scan(&n.id, &n.mid, &n.guid, &n.tags, &n.flds, &n.sfld, &n.csum)
		notes = append(notes, n)
	}
	rs.Close()
	if len(notes) != 3 {
		t.Fatalf("%d notes, want 3: %+v", len(notes), notes)
	}
	f0 := strings.Split(notes[0].flds, "\x1f")
	if notes[0].mid != VocabModelID || !slices.Equal(f0, []string{"银行", "yín háng", "bank", "y", "CC-CEDICT (CC BY-SA 4.0)"}) ||
		notes[0].tags != " finance leech " || notes[0].sfld != "银行" {
		t.Errorf("银行 note %+v", notes[0])
	}
	sum := sha1.Sum([]byte("银行"))
	if want, _ := strconv.ParseInt(hex.EncodeToString(sum[:4]), 16, 64); notes[0].csum != want {
		t.Errorf("csum %d, want %d", notes[0].csum, want)
	}
	f1 := strings.Split(notes[1].flds, "\x1f")
	if notes[1].mid != ClozeModelID || f1[0] != "我去{{c1::银行}}。" || !strings.Contains(f1[1], "yín háng") || !strings.Contains(f1[2], "Tatoeba #9") {
		t.Errorf("cloze note %+v", notes[1])
	}
	f2 := strings.Split(notes[2].flds, "\x1f")
	if f2[2] != "good; &lt;well&gt;" || f2[3] != "" {
		t.Errorf("好 note %q (fields are HTML: escaped; no reverse card, no Reverse flag)", f2)
	}
	for _, n := range notes {
		if strings.Contains(n.guid, "1") && n.guid == strconv.Itoa(1) {
			t.Errorf("guid %q is the entry id", n.guid)
		}
	}

	// Cards: ord 0 and 1 of the first note; the cloze suspended; 好 new in the General deck.
	type cardRow struct {
		id, nid, did                   int64
		ord, typ, queue                int
		due, ivl, factor, reps, lapses int64
		data                           string
	}
	var cards []cardRow
	rs, _ = db.Query(`SELECT id, nid, did, ord, type, queue, due, ivl, factor, reps, lapses, data FROM cards ORDER BY id`)
	for rs.Next() {
		var c cardRow
		rs.Scan(&c.id, &c.nid, &c.did, &c.ord, &c.typ, &c.queue, &c.due, &c.ivl, &c.factor, &c.reps, &c.lapses, &c.data)
		cards = append(cards, c)
	}
	rs.Close()
	if len(cards) != 4 {
		t.Fatalf("%d cards, want 4", len(cards))
	}
	today := (now.Unix() - crt) / 86400
	vc := cards[0]
	if vc.nid != notes[0].id || vc.ord != 0 || vc.typ != 2 || vc.queue != 2 || vc.due != today+3 || vc.ivl != 4 || vc.factor != 2500 ||
		vc.reps != 2 || vc.data != `{"s":4.5,"d":5.25}` || deckName[vc.did] != "Money" {
		t.Errorf("vocab card %+v (today %d)", vc, today)
	}
	rc := cards[1]
	if rc.nid != notes[0].id || rc.ord != 1 || rc.typ != 1 || rc.queue != 1 || rc.due != ptime("2026-11-30T12:10:00Z").Unix() {
		t.Errorf("reverse card %+v", rc)
	}
	cc := cards[2]
	if cc.nid != notes[1].id || cc.queue != -1 || cc.typ != 0 || deckName[cc.did] != "A::B" {
		t.Errorf("cloze card %+v (suspended: queue -1; first deck by name)", cc)
	}
	nc := cards[3]
	if nc.typ != 0 || nc.queue != 0 || nc.due <= 0 || deckName[nc.did] != "General" || nc.data != "" {
		t.Errorf("new card %+v", nc)
	}

	// The revlog: two reviews of the vocab card, one of the reverse card; none of the writing card.
	var revs []struct {
		id, cid                     int64
		ease, ivl, lastIvl, tm, typ int
	}
	rs, _ = db.Query(`SELECT id, cid, ease, ivl, lastIvl, time, type FROM revlog ORDER BY id`)
	for rs.Next() {
		var r struct {
			id, cid                     int64
			ease, ivl, lastIvl, tm, typ int
		}
		rs.Scan(&r.id, &r.cid, &r.ease, &r.ivl, &r.lastIvl, &r.tm, &r.typ)
		revs = append(revs, r)
	}
	rs.Close()
	if len(revs) != 3 {
		t.Fatalf("%d revlog rows, want 3: %+v", len(revs), revs)
	}
	if revs[0].id != ptime("2026-11-28T09:00:00Z").UnixMilli() || revs[0].cid != vc.id || revs[0].ease != 3 || revs[0].ivl != 1 || revs[0].tm != 3000 || revs[0].typ != 0 {
		t.Errorf("first revlog row %+v", revs[0])
	}
	if revs[2].cid != rc.id || revs[2].ease != 1 || revs[2].ivl != -600 {
		t.Errorf("reverse revlog row %+v", revs[2])
	}
	if revs[1].id == revs[2].id {
		t.Error("revlog ids repeat")
	}
}

func firstDeck(ds map[string]struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
}) int64 {
	for _, d := range ds {
		if d.ID != 1 {
			return d.ID
		}
	}
	return 0
}

// Without scheduling every card is new and the revlog is empty; a second
// export gives the same note guids (Anki updates instead of duplicating).
func TestWriteAPKGWithoutSchedulingAndStableGuids(t *testing.T) {
	guids := func() []string {
		var buf bytes.Buffer
		if err := WriteAPKG(context.Background(), &buf, sample(false), t.TempDir()); err != nil {
			t.Fatal(err)
		}
		db, _ := openAPKG(t, buf.Bytes())
		var n int
		db.QueryRow(`SELECT count(*) FROM revlog`).Scan(&n)
		if n != 0 {
			t.Errorf("revlog has %d rows without scheduling", n)
		}
		db.QueryRow(`SELECT count(*) FROM cards WHERE type <> 0 OR data <> ''`).Scan(&n)
		if n != 0 {
			t.Errorf("%d cards carry a schedule without scheduling", n)
		}
		var out []string
		rs, _ := db.Query(`SELECT guid FROM notes ORDER BY id`)
		for rs.Next() {
			var g string
			rs.Scan(&g)
			out = append(out, g)
		}
		rs.Close()
		return out
	}
	a, b := guids(), guids()
	if len(a) != 3 || !slices.Equal(a, b) {
		t.Errorf("guids %v then %v, want the same three", a, b)
	}
}

// Only CSV-only kinds: the package refuses (nothing to put in it).
func TestWriteAPKGWithNothingForAnki(t *testing.T) {
	x := sample(false)
	x.Cards = x.Cards[1:2]
	err := WriteAPKG(context.Background(), io.Discard, x, t.TempDir())
	if !errors.Is(err, ErrNothingForAnki) {
		t.Errorf("err = %v, want ErrNothingForAnki", err)
	}
}

// A large export streams: the CSV writer never holds more than a chunk.
func TestWriteCSVLoadsInChunks(t *testing.T) {
	x := sample(false)
	var cards []rows.Card
	for i := range 1234 {
		cards = append(cards, card("c-vocab-"+strconv.Itoa(i), "vocab", int64(i%2+1), nil, ""))
	}
	x.Cards = cards
	inner := x.Load
	var calls, most int
	x.Load = func(ctx context.Context, cs []rows.Card) (Book, error) {
		calls++
		most = max(most, len(cs))
		return inner(ctx, cs)
	}
	var lines int
	w := writerFunc(func(p []byte) (int, error) {
		lines += bytes.Count(p, []byte("\r\n"))
		return len(p), nil
	})
	if err := WriteCSV(context.Background(), w, x); err != nil {
		t.Fatal(err)
	}
	if lines != 1235 || calls != 3 || most != ChunkSize {
		t.Errorf("lines %d, loads %d, largest chunk %d", lines, calls, most)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// The temporary collection is capped: an export past the cap fails with
// ErrTooLarge instead of filling the disk, and leaves no file behind.
func TestWriteAPKGSizeCap(t *testing.T) {
	x := sample(false)
	var cards []rows.Card
	for i := range 3000 {
		cards = append(cards, card("c-vocab-"+strconv.Itoa(i), "vocab", int64(i+10), nil, ""))
	}
	x.Cards = cards
	x.Load = func(_ context.Context, cs []rows.Card) (Book, error) {
		b := Book{Entries: map[int64]Entry{}}
		for _, c := range cs {
			b.Entries[c.EntryID] = Entry{Written: strings.Repeat("长", 300), Glosses: []string{strings.Repeat("long ", 200)}}
		}
		return b, nil
	}
	dir := t.TempDir()
	old := maxCollectionBytes
	maxCollectionBytes = 1 << 20
	t.Cleanup(func() { maxCollectionBytes = old })
	err := WriteAPKG(context.Background(), io.Discard, x, dir)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
