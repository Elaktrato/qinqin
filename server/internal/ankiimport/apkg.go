package ankiimport

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"
	_ "modernc.org/sqlite"

	"qinqin/internal/intake"
)

// The collection members of a package, newest format first: Anki 2.1.50+
// writes a zstd-compressed collection.anki21b (and a stub collection.anki2
// asking older versions to update), Anki 2.1 collection.anki21, older
// versions and "support older Anki versions" collection.anki2.
var collectionMembers = []string{"collection.anki21b", "collection.anki21", "collection.anki2"}

// zstdWindow caps the zstd window of the collection.
const zstdWindow = 64 << 20

// collectionCap is MaxCollectionBytes (tests lower it).
var collectionCap int64 = MaxCollectionBytes

// ReadPackage reads the Anki package at path (a zip of size bytes, already
// received by the intake): the archive passes intake.CheckZip with the
// anki limits, only the collection member is read, decompressed into a
// temporary file under tmpDir (removed before it returns) and opened
// read-only. Media members are counted, never read.
func ReadPackage(ctx context.Context, path string, tmpDir string) (*Collection, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := intake.NewZipReader(f, st.Size(), intake.AnkiZip)
	if err != nil {
		var ae *intake.ArchiveError
		if errors.As(err, &ae) && (ae.Reason == intake.ReasonSize || ae.Reason == intake.ReasonEntries) {
			return nil, tooLarge("The package is too large. In Anki, export it without media, or a deck at a time.")
		}
		return nil, unreadable("This is not a readable Anki package.", err)
	}
	var member *zip.File
	media := 0
	byName := map[string]*zip.File{}
	for _, zf := range zr.File {
		byName[zf.Name] = zf
		if isMediaName(zf.Name) {
			media++
		}
	}
	for _, name := range collectionMembers {
		if zf := byName[name]; zf != nil {
			member = zf
			break
		}
	}
	if member == nil {
		return nil, unreadable("This zip holds no Anki collection.", nil)
	}
	if member.UncompressedSize64 > uint64(collectionCap) {
		return nil, tooLarge("The Anki collection is larger than 256 MiB. Export a deck at a time.")
	}
	dir, err := os.MkdirTemp(tmpDir, "anki-import-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	dbPath := filepath.Join(dir, "collection.sqlite")
	if err := copyCollection(member, dbPath); err != nil {
		return nil, err
	}
	col, err := readCollection(ctx, dbPath)
	if err != nil {
		return nil, err
	}
	col.Media = media
	return col, nil
}

// isMediaName: Anki stores media files under their number (0, 1, …).
func isMediaName(name string) bool {
	if name == "" || len(name) > 9 {
		return false
	}
	for _, r := range name {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// copyCollection writes the member (zstd-decoded for anki21b) to dst,
// refusing more than MaxCollectionBytes and anything that is not SQLite.
func copyCollection(zf *zip.File, dst string) error {
	rc, err := zf.Open()
	if err != nil {
		return unreadable("The Anki collection could not be read.", err)
	}
	defer rc.Close()
	var src io.Reader = rc
	if strings.HasSuffix(zf.Name, ".anki21b") {
		dec, err := zstd.NewReader(rc, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(uint64(collectionCap)),
			zstd.WithDecoderMaxWindow(zstdWindow))
		if err != nil {
			return unreadable("The Anki collection could not be read.", err)
		}
		defer dec.Close()
		src = dec
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(src, collectionCap+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return err // the disk, not the file
		}
		if errors.Is(err, zstd.ErrDecoderSizeExceeded) {
			return tooLarge("The Anki collection is larger than 256 MiB. Export a deck at a time.")
		}
		return unreadable("The Anki collection could not be read.", err)
	}
	if n > collectionCap {
		return tooLarge("The Anki collection is larger than 256 MiB. Export a deck at a time.")
	}
	head := make([]byte, 16)
	f, err := os.Open(dst)
	if err != nil {
		return err
	}
	_, err = io.ReadFull(f, head)
	f.Close()
	if err != nil || !bytes.Equal(head, []byte("SQLite format 3\x00")) {
		return unreadable("The Anki collection is not a database.", err)
	}
	return nil
}

// openReadOnly opens the copied collection read-only: SQLite's immutable
// read-only URI, query_only, defensive mode, no trusted schema, one
// connection.
func openReadOnly(path string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&immutable=1&_query_only=1&_defensive=1&_pragma=trusted_schema(0)&_pragma=cell_size_check(1)&_pragma=mmap_size(0)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// tables reads which names are plain tables (not views or virtual tables).
func tables(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rs, err := db.QueryContext(ctx, `SELECT name, coalesce(sql, '') FROM sqlite_master WHERE type = 'table' LIMIT 1000`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := map[string]bool{}
	for rs.Next() {
		var name, def string
		if err := rs.Scan(&name, &def); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(def)), "CREATE VIRTUAL") {
			out[strings.ToLower(name)] = true
		}
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	rs.Close()
	// A generated column runs an expression the file chose each time a row
	// is read (a few bytes can build a string of a gigabyte per row). Anki
	// never writes one, so a collection that has one is refused.
	var generated int
	err = db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master m, pragma_table_xinfo(m.name) x
		WHERE m.type = 'table' AND x.hidden IN (2, 3)`).Scan(&generated)
	if err != nil {
		return nil, err
	}
	if generated > 0 {
		return nil, unreadable("This is not an Anki collection (a table has generated columns).", nil)
	}
	return out, nil
}

func readCollection(ctx context.Context, path string) (col *Collection, err error) {
	db, err := openReadOnly(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	defer func() {
		if err == nil {
			return
		}
		if _, ok := IsError(err); !ok && ctx.Err() == nil {
			// SQLite's own complaint about the file: damaged or not Anki's.
			err = unreadable("The Anki collection could not be read.", err)
		}
	}()
	have, err := tables(ctx, db)
	if err != nil {
		return nil, err
	}
	for _, t := range []string{"col", "notes", "cards", "revlog"} {
		if !have[t] {
			return nil, unreadable("This is not an Anki collection (no "+t+" table).", nil)
		}
	}
	col = &Collection{Format: FormatAPKG, HTML: true, Decks: map[int64]string{}}
	var ver int64
	var models, decks, conf sql.NullString
	err = db.QueryRowContext(ctx, `SELECT ver,
		CASE WHEN length(models) <= ?1 THEN models END,
		CASE WHEN length(decks) <= ?1 THEN decks END,
		CASE WHEN length(conf) <= ?1 THEN conf END FROM col LIMIT 1`, maxModelsBytes).Scan(&ver, &models, &decks, &conf)
	if err != nil {
		return nil, err
	}
	modelText := strings.TrimSpace(models.String)
	if (modelText == "" || modelText == "{}") && have["notetypes"] && have["fields"] && have["decks"] {
		err = readModernSchema(ctx, db, col)
	} else {
		err = readLegacySchema(col, models, decks, conf)
	}
	if err != nil {
		return nil, err
	}
	if err := readNotes(ctx, db, col); err != nil {
		return nil, err
	}
	if len(col.Notes) == 0 {
		return nil, errEmpty
	}
	return col, nil
}

// legacyModel is a note type in col.models (schema 11).
type legacyModel struct {
	ID    json.Number `json:"id"`
	Name  string      `json:"name"`
	Type  int         `json:"type"`
	Sortf int         `json:"sortf"`
	Flds  []struct {
		Name string `json:"name"`
		Ord  int    `json:"ord"`
	} `json:"flds"`
}

func readLegacySchema(col *Collection, models, decks, conf sql.NullString) error {
	if !models.Valid || !decks.Valid {
		return tooLarge("The Anki collection's note types are too large.")
	}
	var ms map[string]legacyModel
	if err := json.Unmarshal([]byte(models.String), &ms); err != nil {
		return unreadable("The Anki collection's note types could not be read.", err)
	}
	if len(ms) > MaxNoteTypes {
		return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxNoteTypes) + " note types.")
	}
	for key, m := range ms {
		id := m.ID.String()
		if id == "" {
			id = key
		}
		if len(m.Flds) == 0 || len(m.Flds) > MaxColumns {
			continue
		}
		fields := make([]string, len(m.Flds))
		for i, f := range m.Flds {
			fields[i] = f.Name
		}
		col.NoteTypes = append(col.NoteTypes, NoteType{ID: id, Name: m.Name, Cloze: m.Type == 1, Fields: fields, SortField: m.Sortf})
	}
	var ds map[string]struct {
		ID   json.Number `json:"id"`
		Name string      `json:"name"`
	}
	if err := json.Unmarshal([]byte(decks.String), &ds); err != nil {
		return unreadable("The Anki collection's decks could not be read.", err)
	}
	if len(ds) > MaxDecks {
		return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxDecks) + " decks.")
	}
	for key, d := range ds {
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			if id, err = d.ID.Int64(); err != nil {
				continue
			}
		}
		col.Decks[id] = d.Name
	}
	// The v1 scheduler: conf has no schedVer, or 1.
	var c struct {
		SchedVer *int `json:"schedVer"`
	}
	if conf.Valid && json.Unmarshal([]byte(conf.String), &c) == nil {
		col.SchedV1 = c.SchedVer == nil || *c.SchedVer == 1
	} else {
		col.SchedV1 = true
	}
	sortNoteTypes(col)
	return nil
}

// readModernSchema reads the note types and decks of a schema 15+
// collection (their own tables). Its Anki has no v1 scheduler.
func readModernSchema(ctx context.Context, db *sql.DB, col *Collection) error {
	rs, err := db.QueryContext(ctx, `SELECT id, name, CASE WHEN length(config) <= 65536 THEN config END FROM notetypes ORDER BY id LIMIT ?`, MaxNoteTypes+1)
	if err != nil {
		return err
	}
	byID := map[int64]int{}
	for rs.Next() {
		var id int64
		var name string
		var config []byte
		if err := rs.Scan(&id, &name, &config); err != nil {
			rs.Close()
			return err
		}
		if len(col.NoteTypes) == MaxNoteTypes {
			rs.Close()
			return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxNoteTypes) + " note types.")
		}
		kind, sortField := notetypeConfig(config)
		byID[id] = len(col.NoteTypes)
		col.NoteTypes = append(col.NoteTypes, NoteType{ID: strconv.FormatInt(id, 10), Name: name, Cloze: kind == 1, SortField: sortField})
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return err
	}
	rs, err = db.QueryContext(ctx, `SELECT ntid, ord, name FROM fields ORDER BY ntid, ord LIMIT ?`, (MaxNoteTypes+1)*MaxColumns)
	if err != nil {
		return err
	}
	for rs.Next() {
		var ntid int64
		var ord int
		var name string
		if err := rs.Scan(&ntid, &ord, &name); err != nil {
			rs.Close()
			return err
		}
		i, ok := byID[ntid]
		if !ok || len(col.NoteTypes[i].Fields) >= MaxColumns {
			continue
		}
		col.NoteTypes[i].Fields = append(col.NoteTypes[i].Fields, name)
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return err
	}
	kept := col.NoteTypes[:0]
	for _, nt := range col.NoteTypes {
		if len(nt.Fields) > 0 {
			kept = append(kept, nt)
		}
	}
	col.NoteTypes = kept
	rs, err = db.QueryContext(ctx, `SELECT id, name FROM decks LIMIT ?`, MaxDecks+1)
	if err != nil {
		return err
	}
	for rs.Next() {
		var id int64
		var name string
		if err := rs.Scan(&id, &name); err != nil {
			rs.Close()
			return err
		}
		if len(col.Decks) == MaxDecks {
			rs.Close()
			return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxDecks) + " decks.")
		}
		// Schema 15+ separates deck levels with 0x1f; Anki shows "::".
		col.Decks[id] = strings.ReplaceAll(name, "\x1f", "::")
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return err
	}
	sortNoteTypes(col)
	return nil
}

// notetypeConfig reads the kind (field 1) and sort field (field 2) of a
// notetype's protobuf config; anything unreadable is a normal type sorted
// by its first field.
func notetypeConfig(b []byte) (kind, sortField int) {
	for len(b) > 0 {
		tag, n := uvarint(b)
		if n <= 0 {
			return
		}
		b = b[n:]
		field, wire := tag>>3, tag&7
		switch wire {
		case 0:
			v, n := uvarint(b)
			if n <= 0 {
				return
			}
			b = b[n:]
			switch field {
			case 1:
				kind = int(min(v, 2))
			case 2:
				sortField = int(min(v, MaxColumns))
			}
		case 1:
			if len(b) < 8 {
				return
			}
			b = b[8:]
		case 2:
			l, n := uvarint(b)
			if n <= 0 || l > uint64(len(b)-n) {
				return
			}
			b = b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return
			}
			b = b[4:]
		default:
			return
		}
	}
	return
}

func uvarint(b []byte) (uint64, int) {
	var v uint64
	for i := 0; i < len(b) && i < 10; i++ {
		v |= uint64(b[i]&0x7f) << (7 * i)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, -1
}

// sortNoteTypes orders the note types by id (the maps above have none).
func sortNoteTypes(col *Collection) {
	nts := col.NoteTypes
	for i := 1; i < len(nts); i++ {
		for j := i; j > 0 && lessID(nts[j].ID, nts[j-1].ID); j-- {
			nts[j], nts[j-1] = nts[j-1], nts[j]
		}
	}
}

func lessID(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// readNotes reads the notes, their cards and the review log, each bounded.
func readNotes(ctx context.Context, db *sql.DB, col *Collection) error {
	types := map[string]int{}
	for i, nt := range col.NoteTypes {
		types[nt.ID] = i
	}
	rs, err := db.QueryContext(ctx, `SELECT id, CASE WHEN length(CAST(guid AS BLOB)) <= 256 THEN guid ELSE '' END, mid,
		CASE WHEN length(CAST(flds AS BLOB)) <= ? THEN flds END,
		CASE WHEN length(tags) <= 4096 THEN tags END
		FROM notes ORDER BY id LIMIT ?`, MaxFieldsBytes, MaxNotes+1)
	if err != nil {
		return err
	}
	noteAt := map[int64]int{}
	n := 0
	for rs.Next() {
		var id, mid int64
		var guid string
		var flds, tags sql.NullString
		if err := rs.Scan(&id, &guid, &mid, &flds, &tags); err != nil {
			rs.Close()
			return err
		}
		if n++; n > MaxNotes {
			rs.Close()
			return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxNotes) + " notes. Export a deck at a time.")
		}
		ti, ok := types[strconv.FormatInt(mid, 10)]
		if !ok || !flds.Valid {
			continue
		}
		fields := strings.Split(strings.ToValidUTF8(flds.String, "\uFFFD"), "\x1f")
		want := len(col.NoteTypes[ti].Fields)
		for len(fields) < want {
			fields = append(fields, "")
		}
		if len(guid) > 128 {
			guid = guid[:128]
		}
		noteAt[id] = len(col.Notes)
		col.Notes = append(col.Notes, Note{ID: id, GUID: strings.ToValidUTF8(guid, ""), Type: ti, Fields: fields[:want],
			Tags: strings.Fields(strings.ToValidUTF8(tags.String, ""))})
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return err
	}
	rs, err = db.QueryContext(ctx, `SELECT id, nid, did, odid, ord, type, queue FROM cards ORDER BY id LIMIT ?`, MaxCards+1)
	if err != nil {
		return err
	}
	type at struct{ note, card int }
	cardAt := map[int64]at{}
	n = 0
	for rs.Next() {
		var id, nid, did, odid int64
		var ord, typ, queue int
		if err := rs.Scan(&id, &nid, &did, &odid, &ord, &typ, &queue); err != nil {
			rs.Close()
			return err
		}
		if n++; n > MaxCards {
			rs.Close()
			return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxCards) + " cards. Export a deck at a time.")
		}
		ni, ok := noteAt[nid]
		if !ok || ord < 0 {
			continue
		}
		if odid != 0 {
			did = odid // a card in a filtered deck belongs to its original deck
		}
		note := &col.Notes[ni]
		cardAt[id] = at{ni, len(note.Cards)}
		note.Cards = append(note.Cards, Card{ID: id, Ord: ord, DeckID: did, New: typ == 0, Suspended: queue == -1})
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return err
	}
	rs, err = db.QueryContext(ctx, `SELECT id, cid, ease, ivl, factor, time, type FROM revlog ORDER BY id LIMIT ?`, MaxReviews+1)
	if err != nil {
		return err
	}
	defer rs.Close()
	n = 0
	for rs.Next() {
		var r Revlog
		var cid int64
		if err := rs.Scan(&r.ID, &cid, &r.Ease, &r.Ivl, &r.Factor, &r.Time, &r.Type); err != nil {
			return err
		}
		if n++; n > MaxReviews {
			return tooLarge("The Anki collection has more than " + strconv.Itoa(MaxReviews) + " reviews. Export a deck at a time.")
		}
		if a, ok := cardAt[cid]; ok {
			c := &col.Notes[a.note].Cards[a.card]
			c.Revlog = append(c.Revlog, r)
		}
	}
	return rs.Err()
}
