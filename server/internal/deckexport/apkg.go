package deckexport

import (
	"archive/zip"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"qinqin/internal/study/rows"
)

var (
	// ErrNothingForAnki: none of the cards is of a kind an Anki package holds.
	ErrNothingForAnki = errors.New("deckexport: no card of a kind Anki takes")
	// ErrTooLarge: the export is past a limit (cards, reviews or the
	// temporary collection's size).
	ErrTooLarge = errors.New("deckexport: the export is too large")
)

// maxCollectionBytes caps the temporary collection (tests lower it).
var maxCollectionBytes int64 = 256 << 20

// The note types' ids: fixed, so Anki recognises its "qinqin vocab" and
// "qinqin cloze" note types on the next import.
const (
	VocabModelID int64 = 1764460800141
	ClozeModelID int64 = 1764460800142
)

func inAPKG(kind string) bool { return slices.Contains(APKGKinds, kind) }

// group is one Anki note: the vocab (ord 0) and reverse (ord 1) card of an
// entry, or one cloze card.
type group struct {
	cloze bool
	cards [2]*rows.Card
}

func (g *group) all() []rows.Card {
	var out []rows.Card
	for _, c := range g.cards {
		if c != nil {
			out = append(out, *c)
		}
	}
	return out
}

// groupNotes forms the notes in the order of their first card; a second
// card of the same entry and template (a legacy duplicate) gets its own note.
func groupNotes(cards []rows.Card) []*group {
	var out []*group
	open := map[int64]*group{}
	for i := range cards {
		c := &cards[i]
		switch c.Kind {
		case "vocab", "reverse":
			ord := 0
			if c.Kind == "reverse" {
				ord = 1
			}
			g := open[c.EntryID]
			if g == nil || g.cards[ord] != nil {
				g = &group{}
				open[c.EntryID] = g
				out = append(out, g)
			}
			g.cards[ord] = c
		case "cloze":
			out = append(out, &group{cloze: true, cards: [2]*rows.Card{c}})
		}
	}
	return out
}

// Anki's collection schema 11 (the legacy collection.anki2 every Anki 2.1
// and AnkiDroid imports).
const ankiSchema11 = `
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
CREATE INDEX ix_notes_usn ON notes (usn);
CREATE INDEX ix_cards_usn ON cards (usn);
CREATE INDEX ix_revlog_usn ON revlog (usn);
CREATE INDEX ix_cards_nid ON cards (nid);
CREATE INDEX ix_cards_sched ON cards (did, queue, due);
CREATE INDEX ix_revlog_cid ON revlog (cid);
CREATE INDEX ix_notes_csum ON notes (csum);
`

// WriteAPKG builds the export's Anki package in a temporary collection
// under tmpDir (removed when it returns) and streams the zip to w. Cards
// of the other kinds are left out (CSVOnly counts them).
func WriteAPKG(ctx context.Context, w io.Writer, x *Export, tmpDir string) error {
	notes := groupNotes(x.Cards)
	if len(notes) == 0 {
		return ErrNothingForAnki
	}
	dir, err := os.MkdirTemp(tmpDir, "apkg-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "collection.anki2")
	if err := buildCollection(ctx, path, x, notes); err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(w)
	part, err := zw.CreateHeader(&zip.FileHeader{Name: "collection.anki2", Method: zip.Deflate, Modified: x.Now})
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		return err
	}
	media, err := zw.CreateHeader(&zip.FileHeader{Name: "media", Method: zip.Deflate, Modified: x.Now})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(media, "{}"); err != nil {
		return err
	}
	return zw.Close()
}

// full reports whether err is SQLite's "database or disk is full" (the
// max_page_count cap).
func full(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code()&0xff == sqlite3.SQLITE_FULL
}

func buildCollection(ctx context.Context, path string, x *Export, notes []*group) (err error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := db.Close(); err == nil {
			err = cerr
		}
		if full(err) {
			err = fmt.Errorf("%w: the Anki collection passed %d bytes", ErrTooLarge, maxCollectionBytes)
		}
	}()
	db.SetMaxOpenConns(1)
	for _, p := range []string{"PRAGMA page_size = 4096", "PRAGMA journal_mode = OFF", "PRAGMA synchronous = OFF",
		"PRAGMA max_page_count = " + strconv.FormatInt(maxCollectionBytes/4096, 10)} {
		if _, err := db.ExecContext(ctx, p); err != nil {
			return err
		}
	}
	if _, err := db.ExecContext(ctx, ankiSchema11); err != nil {
		return err
	}
	b := newBuilder(x, notes)
	for start := 0; start < len(notes); {
		end, n := start, 0
		var cards []rows.Card
		for end < len(notes) && n < ChunkSize {
			cs := notes[end].all()
			cards = append(cards, cs...)
			n += len(cs)
			end++
		}
		book, err := x.Load(ctx, cards)
		if err != nil {
			return err
		}
		if err := b.write(ctx, db, notes[start:end], book); err != nil {
			return err
		}
		start = end
	}
	return b.finish(ctx, db)
}

// builder holds what spans chunks: ids, decks, guids, the sources.
type builder struct {
	x        *Export
	crt      int64 // the collection's creation: day 0 of review due days
	now      int64 // seconds
	nextNote int64
	nextCard int64
	newPos   int64
	deckIDs  map[string]int64
	deckList []string
	guids    map[string]bool
	revIDs   map[int64]bool
	sources  []string
}

func newBuilder(x *Export, notes []*group) *builder {
	first := x.Now
	if x.Scheduling {
		for _, g := range notes {
			for _, c := range g.all() {
				if s := x.Schedules[c.ID]; s != nil && s.State == 2 && s.Due.Before(first) {
					first = s.Due
				}
			}
		}
	}
	day := first.UTC().Truncate(24 * time.Hour)
	ms := x.Now.UnixMilli()
	return &builder{
		x: x, crt: day.Unix(), now: x.Now.Unix(), nextNote: ms, nextCard: ms, newPos: 1,
		deckIDs: map[string]int64{}, guids: map[string]bool{}, revIDs: map[int64]bool{},
	}
}

func (b *builder) deckID(n Note) int64 {
	name := b.x.GeneralDeck
	if len(n.Decks) > 0 {
		name = n.Decks[0]
	}
	if name == "" {
		name = "qinqin"
	}
	id, ok := b.deckIDs[name]
	if !ok {
		id = b.x.Now.UnixMilli() + int64(len(b.deckIDs)) + 1
		b.deckIDs[name] = id
		b.deckList = append(b.deckList, name)
	}
	return id
}

// guid is the note's stable identity: the note type, written form and
// reading, never the server-local entry id (a repeat in one file gets a
// suffix).
func (b *builder) guid(model, written, reading string) string {
	sum := sha256.Sum256([]byte("qinqin\x00" + model + "\x00" + written + "\x00" + reading))
	g := base64.RawURLEncoding.EncodeToString(sum[:9])
	for i := 2; b.guids[g]; i++ {
		g = base64.RawURLEncoding.EncodeToString(sum[:9]) + "-" + strconv.Itoa(i)
	}
	b.guids[g] = true
	return g
}

// csum is Anki's checksum of the sort field: the first 8 hex digits of the
// SHA-1 of its text without HTML.
func csum(field string) int64 {
	sum := sha1.Sum([]byte(html.UnescapeString(field)))
	return int64(binary.BigEndian.Uint32(sum[:4]))
}

func esc(s string) string { return html.EscapeString(s) }

func (b *builder) write(ctx context.Context, db *sql.DB, notes []*group, book Book) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, g := range notes {
		cards := g.all()
		lead := NoteOf(cards[0], book, b.x.Options)
		var tags []string
		for _, c := range cards {
			for _, t := range NoteOf(c, book, b.x.Options).Tags {
				if !slices.ContainsFunc(tags, func(x string) bool { return strings.EqualFold(x, t) }) {
					tags = append(tags, t)
				}
			}
		}
		for _, s := range lead.Sources {
			if !slices.Contains(b.sources, s) {
				b.sources = append(b.sources, s)
			}
		}
		source := esc(strings.Join(lead.Sources, "; "))
		var mid int64
		var fields []string
		var guid string
		if g.cloze {
			mid = ClozeModelID
			var sentences []string
			for _, s := range book.EntrySentences[cards[0].EntryID] {
				sentences = append(sentences, s.Text)
			}
			extra := []string{}
			for _, s := range []string{lead.Reading, lead.Meaning} {
				if s != "" {
					extra = append(extra, esc(s))
				}
			}
			if lead.Sentence != nil && lead.Sentence.Translation != "" {
				extra = append(extra, esc(lead.Sentence.Translation))
			}
			fields = []string{ClozeText(lead.Written, lead.Meaning, sentences), strings.Join(extra, "<br>"), source}
			guid = b.guid("cloze", lead.Written, lead.Reading)
		} else {
			mid = VocabModelID
			reverse := ""
			if g.cards[1] != nil {
				reverse = "y"
			}
			fields = []string{esc(lead.Written), esc(lead.Reading), esc(lead.Meaning), reverse, source}
			guid = b.guid("vocab", lead.Written, lead.Reading)
		}
		noteID := b.nextNote
		b.nextNote++
		sort := html.UnescapeString(fields[0])
		tagText := ""
		if len(tags) > 0 {
			tagText = " " + strings.Join(tags, " ") + " "
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO notes VALUES (?, ?, ?, ?, -1, ?, ?, ?, ?, 0, '')`,
			noteID, guid, mid, b.now, tagText, strings.Join(fields, "\x1f"), sort, csum(fields[0])); err != nil {
			return err
		}
		for ord, c := range g.cards {
			if c == nil {
				continue
			}
			if err := b.writeCard(ctx, tx, noteID, ord, *c, NoteOf(*c, book, b.x.Options)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (b *builder) writeCard(ctx context.Context, tx *sql.Tx, noteID int64, ord int, c rows.Card, n Note) error {
	cardID := b.nextCard
	b.nextCard++
	typ, queue, due, ivl, factor, reps, lapses, data := 0, 0, int64(0), 0, 0, 0, 0, ""
	var s *Schedule
	if b.x.Scheduling {
		s = b.x.Schedules[c.ID]
	}
	if s != nil {
		reps, lapses = s.Reviews, s.Lapses
	}
	switch {
	case s == nil || s.State == 0:
		due = b.newPos
		b.newPos++
	case s.State == 2:
		typ, queue, factor = 2, 2, 2500
		due = int64(math.Floor(float64(s.Due.Unix()-b.crt) / 86400))
		ivl = dayInterval(s)
	default: // learning (1), relearning (3)
		typ, queue = s.State, 1
		due = s.Due.Unix()
		if s.State == 3 {
			factor, ivl = 2500, dayInterval(s)
		}
	}
	if s != nil && s.State != 0 {
		// Anki's FSRS memory state (card.data "s" and "d").
		data = `{"s":` + strconv.FormatFloat(round4(s.Stability), 'f', -1, 64) + `,"d":` + strconv.FormatFloat(round4(s.Difficulty), 'f', -1, 64) + `}`
	}
	if n.Suspended {
		queue = -1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO cards VALUES (?, ?, ?, ?, ?, -1, ?, ?, ?, ?, ?, ?, ?, 0, 0, 0, 0, ?)`,
		cardID, noteID, b.deckID(n), ord, b.now, typ, queue, due, ivl, factor, reps, lapses, data); err != nil {
		return err
	}
	if !b.x.Scheduling {
		return nil
	}
	reviews := b.x.Reviews[c.ID]
	var dueAt *time.Time
	if s != nil {
		dueAt = &s.Due
	}
	for i, e := range Revlog(reviews, dueAt) {
		id := reviews[i].TS.UnixMilli()
		for b.revIDs[id] {
			id++
		}
		b.revIDs[id] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO revlog VALUES (?, ?, -1, ?, ?, ?, ?, ?, ?)`,
			id, cardID, e.Ease, e.Ivl, e.LastIvl, e.Factor, e.Time, e.Type); err != nil {
			return err
		}
	}
	return nil
}

func dayInterval(s *Schedule) int {
	if s.LastReview == nil {
		return 1
	}
	return max(1, int(math.Round(s.Due.Sub(*s.LastReview).Hours()/24)))
}

func round4(f float64) float64 { return math.Round(f*1e4) / 1e4 }

func (b *builder) finish(ctx context.Context, db *sql.DB) error {
	desc := "Exported from qinqin on " + b.x.Now.UTC().Format("2006-01-02") + "."
	if len(b.sources) > 0 {
		desc += " Sources: " + strings.Join(b.sources, "; ") + "."
	}
	deck := func(id int64, name, desc string) map[string]any {
		return map[string]any{
			"id": id, "name": name, "desc": esc(desc), "mod": b.now, "usn": -1, "collapsed": false, "browserCollapsed": false,
			"dyn": 0, "conf": 1, "extendNew": 0, "extendRev": 0,
			"newToday": []int{0, 0}, "revToday": []int{0, 0}, "lrnToday": []int{0, 0}, "timeToday": []int{0, 0},
		}
	}
	decks := map[string]any{"1": deck(1, "Default", "")}
	for _, name := range b.deckList {
		id := b.deckIDs[name]
		decks[strconv.FormatInt(id, 10)] = deck(id, name, desc)
	}
	firstDeck := b.deckIDs[b.deckList[0]]
	models := map[string]any{
		strconv.FormatInt(VocabModelID, 10): b.vocabModel(firstDeck),
		strconv.FormatInt(ClozeModelID, 10): b.clozeModel(firstDeck),
	}
	dconf := map[string]any{"1": map[string]any{
		"id": 1, "name": "Default", "mod": 0, "usn": 0, "maxTaken": 60, "autoplay": true, "timer": 0, "replayq": true,
		"dyn":   false,
		"new":   map[string]any{"bury": false, "delays": []int{1, 10}, "initialFactor": 2500, "ints": []int{1, 4, 0}, "order": 1, "perDay": 20},
		"lapse": map[string]any{"delays": []int{10}, "leechAction": 1, "leechFails": 8, "minInt": 1, "mult": 0},
		"rev":   map[string]any{"bury": false, "ease4": 1.3, "ivlFct": 1, "maxIvl": 36500, "perDay": 200, "hardFactor": 1.2},
	}}
	conf := map[string]any{
		"activeDecks": []int64{firstDeck}, "curDeck": firstDeck, "newSpread": 0, "collapseTime": 1200, "timeLim": 0,
		"estTimes": true, "dueCounts": true, "curModel": VocabModelID, "nextPos": b.newPos, "sortType": "noteFld",
		"sortBackwards": false, "addToCur": true,
		// The revlog's learning rows use four buttons: the v2 scheduler (an
		// absent schedVer reads as v1, #60).
		"schedVer": 2,
	}
	j := func(v any) string {
		out, _ := json.Marshal(v)
		return string(out)
	}
	_, err := db.ExecContext(ctx, `INSERT INTO col VALUES (1, ?, ?, ?, 11, 0, 0, 0, ?, ?, ?, ?, '{}')`,
		b.crt, b.x.Now.UnixMilli(), b.x.Now.UnixMilli(), j(conf), j(models), j(decks), j(dconf))
	return err
}

const ankiCSS = `.card { font-family: sans-serif; font-size: 22px; text-align: center; color: black; background-color: white; }
.written { font-size: 2.2em; }
.reading { font-size: 1.1em; margin-top: .4em; }
.meaning { margin-top: .4em; }
.source { font-size: .6em; opacity: .6; margin-top: 1.5em; }
.cloze { font-weight: bold; color: blue; }
.nightMode .cloze { color: lightblue; }`

func field(name string, ord int) map[string]any {
	return map[string]any{"name": name, "ord": ord, "sticky": false, "rtl": false, "font": "Arial", "size": 20, "media": []string{}}
}

func template(name string, ord int, q, a string) map[string]any {
	return map[string]any{"name": name, "ord": ord, "qfmt": q, "afmt": a, "bqfmt": "", "bafmt": "", "did": nil, "bfont": "", "bsize": 0}
}

func (b *builder) model(id int64, name string, typ int, did int64, flds []string, tmpls []map[string]any, req [][]any) map[string]any {
	fs := make([]map[string]any, len(flds))
	for i, f := range flds {
		fs[i] = field(f, i)
	}
	return map[string]any{
		"id": id, "name": name, "type": typ, "mod": b.now, "usn": -1, "sortf": 0, "did": did, "flds": fs, "tmpls": tmpls,
		"css": ankiCSS, "latexPre": "\\documentclass[12pt]{article}\n\\special{papersize=3in,5in}\n\\usepackage[utf8]{inputenc}\n\\usepackage{amssymb,amsmath}\n\\pagestyle{empty}\n\\setlength{\\parindent}{0in}\n\\begin{document}\n",
		"latexPost": "\\end{document}", "latexsvg": false, "req": req, "tags": []string{}, "vers": []int{},
	}
}

func (b *builder) vocabModel(did int64) map[string]any {
	src := `<div class="source">{{Source}}</div>`
	return b.model(VocabModelID, "qinqin vocab", 0, did,
		[]string{"Written", "Reading", "Meaning", "Reverse", "Source"},
		[]map[string]any{
			template("Recognition", 0, `<div class="written">{{Written}}</div>`,
				`{{FrontSide}}<hr id="answer"><div class="reading">{{Reading}}</div><div class="meaning">{{Meaning}}</div>`+src),
			template("Reverse", 1, `{{#Reverse}}<div class="meaning">{{Meaning}}</div>{{/Reverse}}`,
				`{{FrontSide}}<hr id="answer"><div class="written">{{Written}}</div><div class="reading">{{Reading}}</div>`+src),
		},
		[][]any{{0, "any", []int{0}}, {1, "all", []int{2, 3}}})
}

func (b *builder) clozeModel(did int64) map[string]any {
	return b.model(ClozeModelID, "qinqin cloze", 1, did,
		[]string{"Text", "Back Extra", "Source"},
		[]map[string]any{template("Cloze", 0, `{{cloze:Text}}`,
			`{{cloze:Text}}<br><div class="meaning">{{Back Extra}}</div><div class="source">{{Source}}</div>`)},
		[][]any{{0, "any", []int{0}}})
}
