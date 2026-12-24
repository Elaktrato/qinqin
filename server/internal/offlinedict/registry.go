package offlinedict

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/pack"
)

// fileRow is one offline_dictionary_files row.
type fileRow struct {
	subject       subject
	revision      int
	formatVersion int
	contentHash   string
	chunks        []Chunk
	bytes         int64
	items         int
	deviceBytes   int64
	sources       []Source
	state, errMsg string
	builtAt       sql.NullString
	deletedAt     sql.NullString
}

const fileColumns = `subject, revision, format_version, content_hash, chunks, bytes, items, device_bytes, sources, state, error, built_at, deleted_at`

func scanFile(row interface{ Scan(...any) error }) (fileRow, error) {
	var (
		f                    fileRow
		sub, chunks, sources string
	)
	if err := row.Scan(&sub, &f.revision, &f.formatVersion, &f.contentHash, &chunks, &f.bytes, &f.items, &f.deviceBytes, &sources, &f.state, &f.errMsg,
		&f.builtAt, &f.deletedAt); err != nil {
		return fileRow{}, err
	}
	var err error
	if f.subject, err = parseSubject(sub); err != nil {
		return fileRow{}, err
	}
	if err := errors.Join(json.Unmarshal([]byte(chunks), &f.chunks), json.Unmarshal([]byte(sources), &f.sources)); err != nil {
		return fileRow{}, fmt.Errorf("offlinedict: row %s r%d: %w", sub, f.revision, err)
	}
	if f.chunks == nil {
		f.chunks = []Chunk{}
	}
	if f.sources == nil {
		f.sources = []Source{}
	}
	return f, nil
}

// current reads the subject's current file (its ready row that is not deleted) and its pending row (revision 0:
// building or failed); either may be absent.
func (s Store) current(ctx context.Context, sub subject) (cur, pending *fileRow, err error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+fileColumns+` FROM offline_dictionary_files
		WHERE subject = ? AND deleted_at IS NULL AND (state = 'ready' OR revision = 0) ORDER BY revision DESC`, sub.String())
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case f.revision == 0 && pending == nil:
			pending = &f
		case f.revision > 0 && f.state == StateReady && cur == nil:
			cur = &f
		}
	}
	return cur, pending, rows.Err()
}

// intact reports whether every chunk of a ready row is on disk at its size.
func (s Store) intact(f fileRow) bool {
	for i, c := range f.chunks {
		st, err := os.Stat(filepath.Join(s.revisionDir(f.subject, f.revision), chunkName(i)))
		if err != nil || !st.Mode().IsRegular() || st.Size() != c.Bytes {
			return false
		}
	}
	return true
}

// buildHook runs before every build (tests count builds and inject failures).
var buildHook func(sub string) error

// renameDir moves a built directory into place (tests inject failures).
var renameDir = os.Rename

// build makes the subject's rows and files match the database: retired when the dictionary is gone (or the language
// has no stroke data), else a build that becomes a new revision only when its content hash differs from the current
// one. A failed build keeps a ready revision ready and records the error; without one the pending row says failed.
func (s Store) build(ctx context.Context, sub subject) error {
	unlock, err := datapkg.LockDir(ctx, s.Dir)
	if err != nil {
		return fmt.Errorf("offlinedict: lock: %w", err)
	}
	defer unlock()
	return s.buildLocked(ctx, sub)
}

func (s Store) buildLocked(ctx context.Context, sub subject) error {
	now := s.now()
	stamp := now.Format(time.RFC3339)
	live, lang, err := s.planned(ctx, sub)
	if err != nil {
		return err
	}
	if !live {
		return s.retire(ctx, sub, stamp)
	}
	cur, _, err := s.current(ctx, sub)
	if err != nil {
		return err
	}
	b, err := s.write(ctx, sub)
	if err != nil {
		return s.recordFailure(ctx, sub, lang, cur, err, stamp)
	}
	defer os.RemoveAll(b.dir) // gone after a rename; a leftover on failure
	same := cur != nil && cur.contentHash == b.contentHash && cur.formatVersion == FormatVersion
	if same && s.intact(*cur) {
		// An equal rebuild changes nothing but the error and the device estimate (a file built before migration 121
		// has none; a newer server may estimate better).
		if cur.errMsg == "" && cur.deviceBytes == b.deviceBytes {
			return nil
		}
		_, err := s.DB.ExecContext(ctx, `UPDATE offline_dictionary_files SET error = '', device_bytes = ? WHERE subject = ? AND revision = ?`,
			b.deviceBytes, sub.String(), cur.revision)
		return err
	}
	rev := 0
	if same {
		rev = cur.revision // the files of the current revision are gone (a restored database): write them again
	} else {
		var maxEver int
		if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(revision), 0) FROM offline_dictionary_files WHERE subject = ?`, sub.String()).Scan(&maxEver); err != nil {
			return err
		}
		rev = datapkg.NextRevision(maxEver)
	}
	if err := s.commit(ctx, sub, lang, b, rev, stamp); err != nil {
		return s.recordFailure(ctx, sub, lang, cur, err, stamp)
	}
	return nil
}

// planned reports whether the subject should have a file, and its language: a live dictionary, or a language with a
// live server dictionary and a live stroke pack.
func (s Store) planned(ctx context.Context, sub subject) (bool, string, error) {
	if sub.isDictionary() {
		var lang string
		err := s.DB.QueryRowContext(ctx, `SELECT language FROM dictionaries WHERE id = ? AND deleted_at IS NULL`, sub.dictionary).Scan(&lang)
		if errors.Is(err, sql.ErrNoRows) {
			return false, "", nil
		}
		return err == nil, lang, err
	}
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM dictionaries WHERE language = ?1 AND deleted_at IS NULL AND scope = 'server')
		* (SELECT COUNT(*) FROM stroke_packs WHERE deleted_at IS NULL)`, sub.language).Scan(&n)
	return n > 0, sub.language, err
}

// write builds the subject's file into a temporary directory under Dir, in one read transaction (a snapshot).
func (s Store) write(ctx context.Context, sub subject) (built, error) {
	if buildHook != nil {
		if err := buildHook(sub.String()); err != nil {
			return built{}, err
		}
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return built{}, err
	}
	dir, err := os.MkdirTemp(s.Dir, ".tmp-")
	if err != nil {
		return built{}, err
	}
	b, err := s.writeInto(ctx, sub, dir)
	if err != nil {
		os.RemoveAll(dir)
		return built{}, err
	}
	return b, nil
}

func (s Store) writeInto(ctx context.Context, sub subject, dir string) (built, error) {
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return built{}, err
	}
	defer tx.Rollback()
	w := newChunkWriter(dir, sub, chunkTarget)
	// The writer's stages end on every way out, a panic of the caller's included.
	ended := false
	defer func() {
		if !ended {
			w.abort()
		}
	}()
	b := built{dir: dir, sources: []Source{}}
	if sub.isDictionary() {
		b.items, err = writeDictionary(ctx, tx, sub.dictionary, w)
	} else {
		b.items, b.sources, err = writeStrokes(ctx, tx, sub.language, w)
	}
	if err != nil {
		return built{}, err
	}
	ended = true // finish ends the stages
	b.contentHash, b.chunks, b.bytes, err = w.finish()
	if err != nil {
		return built{}, err // the estimate may be cut short
	}
	b.deviceBytes = w.device.bytes()
	return b, nil
}

// commit moves a built directory into place as revision rev and makes it the subject's current file; every other
// live revision starts its retention. The rename runs inside the rows' transaction, just before its commit, like
// datapkg's commit: a failed rename rolls the rows back.
func (s Store) commit(ctx context.Context, sub subject, lang string, b built, rev int, stamp string) error {
	dest := s.revisionDir(sub, rev)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	// The damaged files of the same revision go before the write transaction begins, so it holds the write lock
	// only for its rows and the rename.
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	chunks, _ := json.Marshal(b.chunks)
	sources, _ := json.Marshal(b.sources)
	var dictID any
	if sub.isDictionary() {
		dictID = sub.dictionary
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM offline_dictionary_files WHERE subject = ? AND revision = 0`, sub.String()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE offline_dictionary_files SET deleted_at = ? WHERE subject = ? AND revision <> ? AND deleted_at IS NULL`,
		stamp, sub.String(), rev); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO offline_dictionary_files (subject, dictionary_id, language, revision, format_version, content_hash,
		chunks, bytes, items, device_bytes, sources, state, error, built_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ready', '', ?, NULL)
		ON CONFLICT (subject, revision) DO UPDATE SET format_version = excluded.format_version, content_hash = excluded.content_hash,
		chunks = excluded.chunks, bytes = excluded.bytes, items = excluded.items, device_bytes = excluded.device_bytes, sources = excluded.sources,
		state = 'ready', error = '', built_at = excluded.built_at, deleted_at = NULL`,
		sub.String(), dictID, lang, rev, FormatVersion, b.contentHash, string(chunks), b.bytes, b.items, b.deviceBytes, string(sources), stamp); err != nil {
		return err
	}
	if err := renameDir(b.dir, dest); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		os.RemoveAll(dest)
		return err
	}
	return nil
}

// recordFailure records a failed build: a ready revision keeps serving with the error; without one the pending row
// says failed.
func (s Store) recordFailure(ctx context.Context, sub subject, lang string, cur *fileRow, cause error, stamp string) error {
	msg := cause.Error()
	if msg == "" {
		msg = "build failed"
	}
	var err error
	if cur != nil {
		_, err = s.DB.ExecContext(ctx, `UPDATE offline_dictionary_files SET error = ? WHERE subject = ? AND revision = ?`, msg, sub.String(), cur.revision)
	} else {
		err = s.setPending(ctx, sub, lang, StateFailed, msg)
	}
	return errors.Join(fmt.Errorf("offlinedict: build %s: %w", sub, cause), err)
}

// setPending writes the subject's revision-0 row.
func (s Store) setPending(ctx context.Context, sub subject, lang, state, msg string) error {
	var dictID any
	if sub.isDictionary() {
		dictID = sub.dictionary
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO offline_dictionary_files (subject, dictionary_id, language, revision, format_version, state, error)
		VALUES (?, ?, ?, 0, ?, ?, ?) ON CONFLICT (subject, revision) DO UPDATE SET state = excluded.state, error = excluded.error, deleted_at = NULL`,
		sub.String(), dictID, lang, FormatVersion, state, msg)
	return err
}

// retire ends a subject that should have no file: its live revisions start their retention and its pending row
// goes.
func (s Store) retire(ctx context.Context, sub subject, stamp string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM offline_dictionary_files WHERE subject = ? AND revision = 0`, sub.String()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE offline_dictionary_files SET deleted_at = ? WHERE subject = ? AND deleted_at IS NULL`, stamp, sub.String()); err != nil {
		return err
	}
	return tx.Commit()
}

// Reconcile brings the files in line with the database (datapkg.Extra): it deletes interrupted builds, the files of
// revisions past their retention and every directory no row names (a purged group or personal dictionary), retires
// the subjects that should have no file, and builds every server dictionary and stroke file that is missing, failed,
// of an old format or damaged on disk, and every group or personal dictionary someone asked for (it has a row) in the
// same state. It returns the first build error after trying them all.
func (s Store) Reconcile(ctx context.Context) error {
	unlock, err := datapkg.LockDir(ctx, s.Dir)
	if err != nil {
		return fmt.Errorf("offlinedict: lock: %w", err)
	}
	defer unlock()
	if err := datapkg.PurgeTemp(s.Dir); err != nil {
		return err
	}
	if err := s.purgeFiles(ctx); err != nil {
		return err
	}
	subs, err := s.subjects(ctx)
	if err != nil {
		return err
	}
	var first error
	for _, sub := range subs {
		cur, pending, err := s.current(ctx, sub)
		if err != nil {
			return err
		}
		if cur != nil && cur.errMsg == "" && cur.formatVersion == FormatVersion && s.intact(*cur) && pending == nil {
			continue
		}
		if err := s.buildLocked(ctx, sub); err != nil && first == nil {
			first = err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return first
}

// subjects lists what a reconcile looks at: every server dictionary, every subject with a live row, and every
// language with a server dictionary (its stroke file), in a stable order.
func (s Store) subjects(ctx context.Context) ([]subject, error) {
	seen := map[string]bool{}
	var out []subject
	add := func(sub subject) {
		if !seen[sub.String()] {
			seen[sub.String()] = true
			out = append(out, sub)
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, language FROM dictionaries WHERE deleted_at IS NULL AND scope = 'server' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var langs []string
	for rows.Next() {
		var (
			id   int64
			lang string
		)
		if err := rows.Scan(&id, &lang); err != nil {
			rows.Close()
			return nil, err
		}
		add(dictionarySubject(id))
		if ValidLanguage(lang) && !slices.Contains(langs, lang) {
			langs = append(langs, lang)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.Sort(langs)
	for _, l := range langs {
		add(strokesSubject(l))
	}
	rows, err = s.DB.QueryContext(ctx, `SELECT DISTINCT subject FROM offline_dictionary_files WHERE deleted_at IS NULL ORDER BY subject`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		if sub, err := parseSubject(v); err == nil {
			add(sub)
		}
	}
	return out, rows.Err()
}

// purgeFiles deletes the revision directories past their retention (their rows stay: a download answers gone), the
// revision directories no row names, and the subject directories no row names at all.
func (s Store) purgeFiles(ctx context.Context) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT subject, revision, deleted_at FROM offline_dictionary_files WHERE revision > 0`)
	if err != nil {
		return err
	}
	keep := map[string]bool{} // subject dir / r<rev>
	subjects := map[string]bool{}
	now := s.now()
	for rows.Next() {
		var (
			v       string
			rev     int
			deleted sql.NullString
		)
		if err := rows.Scan(&v, &rev, &deleted); err != nil {
			rows.Close()
			return err
		}
		sub, err := parseSubject(v)
		if err != nil {
			continue
		}
		subjects[sub.dir()] = true
		if deleted.Valid {
			t, perr := time.Parse(time.RFC3339, deleted.String)
			if perr != nil || datapkg.Expired(t.Add(datapkg.Retention).Format(time.RFC3339), now) {
				continue
			}
		}
		keep[sub.dir()+"/r"+strconv.Itoa(rev)] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	ents, err := os.ReadDir(s.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if _, ok := parseDir(e.Name()); !ok {
			continue // not ours (the lock file is a file; .tmp- went before)
		}
		path := filepath.Join(s.Dir, e.Name())
		if !subjects[e.Name()] {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			s.logf("offline: removed %s (no longer listed)", e.Name())
			continue
		}
		revs, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, r := range revs {
			if !keep[e.Name()+"/"+r.Name()] {
				if err := os.RemoveAll(filepath.Join(path, r.Name())); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s Store) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

// PackChanged returns the builder keys a changed pack touches (datapkg.Extra): a dictionary its own file and every
// file of its language (forms and readings are shared between the language's dictionaries, and its stroke file
// lists the language's characters); a stroke pack every stroke file. Group and personal dictionaries are rebuilt
// only once someone asked for them (they have a row).
func (s Store) PackChanged(ctx context.Context, typ, packID, language string) []string {
	var keys []string
	switch typ {
	case pack.TypeDictionary:
		rows, err := s.DB.QueryContext(ctx, `SELECT id FROM dictionaries WHERE (language = ?1 AND (scope = 'server'
			OR EXISTS (SELECT 1 FROM offline_dictionary_files o WHERE o.subject = 'dictionary:' || dictionaries.id AND o.deleted_at IS NULL)))
			OR pack_id = ?2 ORDER BY id`, language, packID)
		if err == nil {
			for rows.Next() {
				var id int64
				if rows.Scan(&id) == nil {
					keys = append(keys, DictionaryKey(id))
				}
			}
			rows.Close()
		}
		if ValidLanguage(language) {
			keys = append(keys, StrokesKey(language))
		}
	case pack.TypeStrokes:
		rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT language FROM dictionaries WHERE deleted_at IS NULL AND scope = 'server' ORDER BY language`)
		if err == nil {
			for rows.Next() {
				var l string
				if rows.Scan(&l) == nil && ValidLanguage(l) {
					keys = append(keys, StrokesKey(l))
				}
			}
			rows.Close()
		}
	}
	return keys
}
