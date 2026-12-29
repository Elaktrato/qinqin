package backup

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/journal"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// Meta is what the manifest records about the producing server.
type Meta struct {
	AppVersion    string
	SchemaVersion string
	Now           time.Time
	// MaxBytes, when positive, is the largest compressed archive WriteUser
	// may produce: beyond it the export fails with ErrTooLargeToRestore
	// instead of producing a file this server would then refuse to restore.
	MaxBytes int64
	// Lock, when set, runs the server backup's snapshot and the staging of
	// the profile pictures under the lock the pictures' writers hold
	// (auth.Users.WithUserLock), so the files match the snapshot's rows.
	Lock func(func() error) error
}

// ErrTooLargeToRestore: the archive would exceed what a restore accepts
// (upload cap, expanded-size cap or book size cap).
var ErrTooLargeToRestore = errors.New("backup: this archive would be larger than a restore accepts")

// partBytes is the size at which a part is closed and the next one started.
var partBytes int64 = 32 << 20

// limitWriter fails once more than max bytes went through it.
type limitWriter struct {
	w   io.Writer
	n   int64
	max int64
}

func (l *limitWriter) Write(p []byte) (int, error) {
	l.n += int64(len(p))
	if l.max > 0 && l.n > l.max {
		return 0, ErrTooLargeToRestore
	}
	return l.w.Write(p)
}

// eventsPerFile is EventsPerFile; tests lower it.
var eventsPerFile = EventsPerFile

// SchemaVersion reads the newest applied migration.
func SchemaVersion(ctx context.Context, db *sql.DB) string {
	var v sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&v); err != nil || !v.Valid {
		return ""
	}
	return v.String
}

type countingHash struct {
	h io.Writer
	n int64
}

func (c *countingHash) Write(p []byte) (int, error) { c.n += int64(len(p)); return c.h.Write(p) }

// archiveWriter adds entries to a zip while hashing and counting them.
type archiveWriter struct {
	z     *zip.Writer
	now   time.Time
	files []FileEntry
	raw   int64 // uncompressed bytes of the finished entries
}

type openEntry struct {
	a    *archiveWriter
	name string
	hash interface {
		io.Writer
		Sum([]byte) []byte
	}
	cnt *countingHash
	bw  *bufio.Writer
	enc *json.Encoder
}

func (a *archiveWriter) begin(name string) (*openEntry, error) {
	fw, err := a.z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: a.now})
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	cnt := &countingHash{h: io.MultiWriter(fw, h)}
	bw := bufio.NewWriterSize(cnt, 64<<10)
	enc := json.NewEncoder(bw)
	enc.SetEscapeHTML(false)
	return &openEntry{a: a, name: name, hash: h, cnt: cnt, bw: bw, enc: enc}, nil
}

// size is the number of bytes written to the entry so far, buffered ones included.
func (o *openEntry) size() int64 { return o.cnt.n + int64(o.bw.Buffered()) }

func (o *openEntry) finish() error {
	if err := o.bw.Flush(); err != nil {
		return err
	}
	o.a.files = append(o.a.files, FileEntry{Name: o.name, Bytes: o.cnt.n, SHA256: hex.EncodeToString(o.hash.Sum(nil))})
	o.a.raw += o.cnt.n
	if o.a.raw > capTotal {
		return ErrTooLargeToRestore
	}
	return nil
}

// jsonFile writes v as one pretty-free JSON document.
func (a *archiveWriter) jsonFile(name string, v any) error {
	o, err := a.begin(name)
	if err != nil {
		return err
	}
	if err := o.enc.Encode(v); err != nil {
		return err
	}
	return o.finish()
}

type refSet struct {
	entries   map[int64]struct{}
	sentences map[int64]struct{}
	dicts     map[int64]struct{}
}

func newRefs() *refSet {
	return &refSet{entries: map[int64]struct{}{}, sentences: map[int64]struct{}{}, dicts: map[int64]struct{}{}}
}

// noteCardID records the entry a derived card id (c-<kind>-<n>) names.
func (r *refSet) noteCardID(id string) {
	if _, n, ok := ParseDerivedCardID(id); ok {
		r.entries[n] = struct{}{}
	}
}

// WriteUser streams the user's personal data as a format-v1 zip into w.
// It reads from ONE read-only transaction (a WAL snapshot: events and cards
// agree; no write lock), row by row, so memory is O(references), not
// O(events). A slow client holds the snapshot, and with it the WAL
// checkpoint, for the download's duration. Tables whose registry decision
// is not ExportRows are never read.
func WriteUser(ctx context.Context, db *sql.DB, dataDir string, userID int64, w io.Writer, meta Meta) (Manifest, error) {
	var man Manifest
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return man, fmt.Errorf("backup: begin: %w", err)
	}
	defer tx.Rollback()
	var username, interfaceLanguage string
	if err := tx.QueryRowContext(ctx, `SELECT username, interface_language FROM users WHERE id = ?`, userID).Scan(&username, &interfaceLanguage); err != nil {
		return man, fmt.Errorf("backup: read user: %w", err)
	}
	a := &archiveWriter{z: zip.NewWriter(&limitWriter{w: w, max: meta.MaxBytes}), now: meta.Now.UTC()}
	refs := newRefs()
	counts := map[string]int{}

	acc, err := exportAccount(ctx, tx, userID, username, interfaceLanguage)
	if err != nil {
		return man, err
	}
	if err := a.jsonFile(NameAccount, acc); err != nil {
		return man, err
	}
	if counts["avatar"], err = writeAvatar(ctx, tx, a, dataDir, userID); err != nil {
		return man, err
	}
	if counts["workspaces"], err = writeWorkspaces(ctx, tx, a, userID, refs); err != nil {
		return man, err
	}
	if counts["events"], err = writeEvents(ctx, tx, a, userID, refs); err != nil {
		return man, err
	}
	// keyed and typed rows (all live rows, user-global ones included)
	if counts["rows"], err = writeRows(ctx, tx, a, userID, refs); err != nil {
		return man, err
	}
	if counts["overlays"], err = writeOverlays(ctx, tx, a, userID, refs); err != nil {
		return man, err
	}
	if counts["sentences"], err = writeOwnSentences(ctx, tx, a, userID, refs); err != nil {
		return man, err
	}
	if err := writeLibrary(ctx, tx, a, dataDir, userID, counts); err != nil {
		return man, err
	}
	if counts["explanations"], err = writeExplanations(ctx, tx, a, userID); err != nil {
		return man, err
	}
	// refs (collected while streaming)
	if err := writeRefs(ctx, tx, a, refs, userID); err != nil {
		return man, err
	}

	man = Manifest{Format: FormatName, FormatVersion: FormatVersion, AppVersion: meta.AppVersion, SchemaVersion: meta.SchemaVersion,
		CreatedAt: meta.Now.UTC().Format(time.RFC3339), User: ManifestUser{ID: userID, Username: username},
		Counts: counts, Files: a.files}
	if err := tx.Commit(); err != nil {
		return man, err
	}
	return man, a.finishWithManifest(man)
}

// finishWithManifest writes manifest.json last and closes the zip.
func (a *archiveWriter) finishWithManifest(man Manifest) error {
	fw, err := a.z.CreateHeader(&zip.FileHeader{Name: NameManifest, Method: zip.Deflate, Modified: a.now})
	if err != nil {
		return err
	}
	enc := json.NewEncoder(fw)
	enc.SetIndent("", " ")
	if err := enc.Encode(man); err != nil {
		return err
	}
	return a.z.Close()
}

// queryAll reads every row of a query into a list: a failed query is
// wrapped with what it reads, a failed scan is not.
func queryAll[T any](ctx context.Context, tx *sql.Tx, what, query string, args []any, scan func(*sql.Rows) (T, error)) ([]T, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("backup: %s: %w", what, err)
	}
	var out []T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, v)
	}
	if err := closeRows(rows); err != nil {
		return nil, err
	}
	return out, nil
}

func closeRows(rs *sql.Rows) error {
	if err := rs.Err(); err != nil {
		rs.Close()
		return err
	}
	return rs.Close()
}

// partWriter rolls over to the next numbered part of a family when a part is
// full (lines or bytes).
type partWriter struct {
	a     *archiveWriter
	fam   string
	cur   *openEntry
	n, in int
	total int
}

func (p *partWriter) encode(v any) error {
	if p.cur == nil || p.in >= eventsPerFile || p.cur.size() >= partBytes {
		if p.cur != nil {
			if err := p.cur.finish(); err != nil {
				return err
			}
		}
		p.n++
		p.in = 0
		var err error
		if p.cur, err = p.a.begin(PartName(p.fam, p.n)); err != nil {
			return err
		}
	}
	if err := p.cur.enc.Encode(v); err != nil {
		return err
	}
	p.in++
	p.total++
	return nil
}

func (p *partWriter) close() error {
	if p.cur == nil {
		return nil
	}
	return p.cur.finish()
}

// writeParts streams a query as JSON Lines into numbered parts of a family
// and returns the number of lines. A family without rows has no entry.
func writeParts(ctx context.Context, tx *sql.Tx, a *archiveWriter, fam, query string, args []any, scan func(*sql.Rows) (any, error)) (int, error) {
	rs, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("backup: %s: %w", fam, err)
	}
	pw := &partWriter{a: a, fam: fam}
	for rs.Next() {
		v, err := scan(rs)
		if err != nil {
			rs.Close()
			return 0, fmt.Errorf("backup: %s: %w", fam, err)
		}
		if err := pw.encode(v); err != nil {
			rs.Close()
			return 0, err
		}
	}
	if err := closeRows(rs); err != nil {
		return 0, err
	}
	return pw.total, pw.close()
}

func writeEvents(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64, refs *refSet) (int, error) {
	return writeParts(ctx, tx, a, FamEvents, `SELECT id, workspace_id, device, ts, type, payload, updated_at FROM study_events WHERE user_id = ? ORDER BY ts, id`,
		[]any{userID}, func(rs *sql.Rows) (any, error) {
			var e Event
			var payload string
			if err := rs.Scan(&e.ID, &e.WorkspaceID, &e.Device, &e.TS, &e.Type, &payload, &e.UpdatedAt); err != nil {
				return nil, err
			}
			if !json.Valid([]byte(payload)) {
				return nil, fmt.Errorf("event %s has an unreadable payload", e.ID)
			}
			e.Payload = json.RawMessage(payload)
			switch e.Type {
			case "review", practiceEvent:
				var p struct {
					CardID string `json:"cardId"`
				}
				if json.Unmarshal(e.Payload, &p) == nil {
					refs.noteCardID(p.CardID)
				}
			case notebookEvent:
				var p struct {
					Item string `json:"item"`
				}
				if json.Unmarshal(e.Payload, &p) == nil && strings.HasPrefix(p.Item, notebookCardPrefix) {
					refs.noteCardID(strings.TrimPrefix(p.Item, notebookCardPrefix))
				}
			case "view":
				var p struct {
					EntryID int64 `json:"entryId"`
				}
				if json.Unmarshal(e.Payload, &p) == nil && p.EntryID > 0 {
					refs.entries[p.EntryID] = struct{}{}
				}
			}
			return e, nil
		})
}

// writeRows writes the rows family: the live keyed rows, then every live
// typed study row in its keyed form (rows.ToLegacy) and the journal's
// documents in theirs. Grammar lesson runs are events (#277).
func writeRows(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64, refs *refSet) (int, error) {
	pw := &partWriter{a: a, fam: NameRows}
	rs, err := tx.QueryContext(ctx, `SELECT workspace_id, key, data, version, updated_at, modified_at FROM keyed_rows
		 WHERE user_id = ? AND deleted_at IS NULL ORDER BY IFNULL(workspace_id, 0), key`, userID)
	if err != nil {
		return 0, fmt.Errorf("backup: %s: %w", NameRows, err)
	}
	for rs.Next() {
		var r Row
		var data, modified string
		if err := rs.Scan(&r.WorkspaceID, &r.Key, &data, &r.Version, &r.UpdatedAt, &modified); err != nil {
			rs.Close()
			return 0, fmt.Errorf("backup: %s: %w", NameRows, err)
		}
		r.ModifiedAt = &modified
		if !json.Valid([]byte(data)) {
			rs.Close()
			return 0, fmt.Errorf("backup: %s: row %s holds unreadable JSON", NameRows, r.Key)
		}
		r.Data = json.RawMessage(data)
		// a personal note or known mark names its entry, so a restore can move it to the same word
		if id, ok := entryKeyedID(r); ok {
			refs.entries[id] = struct{}{}
		}
		// so does every word of the lookup history
		for _, id := range lookupEntryIDs(r) {
			refs.entries[id] = struct{}{}
		}
		if err := pw.encode(r); err != nil {
			rs.Close()
			return 0, err
		}
	}
	if err := closeRows(rs); err != nil {
		return 0, err
	}
	for _, f := range rows.Families {
		if err := study.ForEach(ctx, tx, userID, f, func(r rows.Row) error {
			key, data := rows.ToLegacy(r)
			m := r.M()
			ws := m.WorkspaceID
			modified := m.ModifiedAt.UTC().Format(time.RFC3339)
			if r.Family() == rows.Cards {
				noteCard(refs, key, data)
			}
			return pw.encode(Row{WorkspaceID: &ws, Key: key, Data: data,
				Version: int64(m.Version), UpdatedAt: m.UpdatedAt.UTC().Format(time.RFC3339), ModifiedAt: &modified})
		}); err != nil {
			return 0, fmt.Errorf("backup: %s: %w", NameRows, err)
		}
	}
	// the journal's documents in their keyed form (journal/keyed.go)
	if err := journal.EachKeyed(ctx, tx, userID, func(d journal.KeyedDoc) error {
		ws := d.WorkspaceID
		return pw.encode(Row{WorkspaceID: &ws, Key: d.Key, Data: d.Data, Version: 1, UpdatedAt: d.UpdatedAt})
	}); err != nil {
		return 0, fmt.Errorf("backup: %s: %w", NameRows, err)
	}
	return pw.total, pw.close()
}

// noteCard records the entry and sentence a card row points at.
func noteCard(refs *refSet, key string, data json.RawMessage) {
	refs.noteCardID(strings.TrimPrefix(key, "card:"))
	var c struct {
		EntryID    int64 `json:"entryId"`
		SentenceID int64 `json:"sentenceId"`
	}
	if json.Unmarshal(data, &c) != nil {
		return
	}
	if c.EntryID > 0 {
		refs.entries[c.EntryID] = struct{}{}
	}
	if c.SentenceID > 0 {
		refs.sentences[c.SentenceID] = struct{}{}
	}
}

func writeRefs(ctx context.Context, tx *sql.Tx, a *archiveWriter, refs *refSet, userID int64) error {
	ents := []EntryRef{}
	for _, id := range sortedIDs(refs.entries) {
		var e EntryRef
		e.ID = id
		err := tx.QueryRowContext(ctx, `SELECT language, kind, ext_key FROM entries WHERE id = ?`, id).Scan(&e.Language, &e.Kind, &e.ExtKey)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("backup: entry ref %d: %w", id, err)
		}
		err = tx.QueryRowContext(ctx, `SELECT text FROM forms WHERE entry_id = ? AND deleted_at IS NULL ORDER BY ord LIMIT 1`, id).Scan(&e.Written)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("backup: entry ref %d: %w", id, err)
		}
		ents = append(ents, e)
	}
	if err := a.jsonFile(NameRefEntries, ents); err != nil {
		return err
	}
	dicts := []DictRef{}
	for _, id := range sortedIDs(refs.dicts) {
		var d DictRef
		d.ID = id
		err := tx.QueryRowContext(ctx, `SELECT pack_id FROM dictionaries WHERE id = ?`, id).Scan(&d.PackID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		dicts = append(dicts, d)
	}
	if err := a.jsonFile(NameRefDicts, dicts); err != nil {
		return err
	}
	sents := []SentenceRef{}
	for _, id := range sortedIDs(refs.sentences) {
		var s SentenceRef
		var owner sql.NullInt64
		s.ID = id
		err := tx.QueryRowContext(ctx, `SELECT entry_id, source_pack, user_id, hanzi FROM sentences WHERE id = ?`, id).
			Scan(&s.EntryID, &s.SourcePack, &owner, &s.Hanzi)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		s.Own = owner.Valid && owner.Int64 == userID
		if s.Own {
			s.SourcePack = ""
		} else if owner.Valid {
			continue // another user's sentence: never leaves the server in this archive
		}
		sents = append(sents, s)
	}
	return a.jsonFile(NameRefSentences, sents)
}

func sortedIDs(m map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// settingsDictionaryIDs reads the dictionary ids a workspace's settings
// name: hiddenDictionaries, dictionaryOrder, lookupHiddenDictionaries and the
// keys of dictionaryNames (#397); positive integers only, anything else is
// ignored.
func settingsDictionaryIDs(settings json.RawMessage) []int64 {
	var s map[string]json.RawMessage
	if json.Unmarshal(settings, &s) != nil {
		return nil
	}
	var out []int64
	for _, key := range dictionaryListKeys {
		ids, _ := numericIDs(s[key])
		for _, id := range ids {
			if id > 0 {
				out = append(out, id)
			}
		}
	}
	var names map[string]json.RawMessage
	if json.Unmarshal(s[dictionaryNamesKey], &names) == nil {
		for key := range names {
			if id, err := strconv.ParseInt(key, 10, 64); err == nil && id > 0 {
				out = append(out, id)
			}
		}
	}
	return out
}
