package offlinedict

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/pack"
)

// DictionaryRow is one dictionary of the catalogue (docs/contracts/offline/catalogue.json dictionaryKeys; groupId
// and groupName only on a group dictionary; deviceBytes only on a ready row whose file has an estimate).
type DictionaryRow struct {
	ID            int64   `json:"id"`
	PackID        string  `json:"packId"`
	Name          string  `json:"name"`
	Version       string  `json:"version"`
	Language      string  `json:"language"`
	GlossLanguage string  `json:"glossLanguage"`
	Scope         string  `json:"scope"`
	GroupID       *int64  `json:"groupId,omitempty"`
	GroupName     *string `json:"groupName,omitempty"`
	State         string  `json:"state"`
	FormatVersion int     `json:"formatVersion"`
	Revision      int     `json:"revision"`
	ContentHash   string  `json:"contentHash"`
	Bytes         int64   `json:"bytes"`
	Entries       int     `json:"entries"`
	DeviceBytes   *int64  `json:"deviceBytes,omitempty"`
	Chunks        []Chunk `json:"chunks"`
	BuiltAt       *string `json:"builtAt"`
	License       string  `json:"license"`
	Attribution   string  `json:"attribution"`
	Notice        string  `json:"notice"`
}

// StrokesRow is the stroke file of one language (catalogue.json strokesKeys).
type StrokesRow struct {
	Language      string   `json:"language"`
	State         string   `json:"state"`
	FormatVersion int      `json:"formatVersion"`
	Revision      int      `json:"revision"`
	ContentHash   string   `json:"contentHash"`
	Bytes         int64    `json:"bytes"`
	Characters    int      `json:"characters"`
	DeviceBytes   *int64   `json:"deviceBytes,omitempty"`
	Chunks        []Chunk  `json:"chunks"`
	BuiltAt       *string  `json:"builtAt"`
	Sources       []Source `json:"sources"`
}

// Catalogue is GET /api/offline/dictionaries. ETag is the quoted entity tag of its JSON.
type Catalogue struct {
	Format       int             `json:"format"`
	InstanceID   string          `json:"instanceId"`
	Dictionaries []DictionaryRow `json:"dictionaries"`
	Strokes      []StrokesRow    `json:"strokes"`
	ETag         string          `json:"-"`
}

// deviceBytes is a ready file's device estimate for the catalogue, or nil (none: a file built before migration 121
// until its next build).
func deviceBytes(cur *fileRow) *int64 {
	if cur == nil || cur.deviceBytes <= 0 {
		return nil
	}
	n := cur.deviceBytes
	return &n
}

// fill copies a file row (or its absence) into the catalogue fields.
func fill(cur, pending *fileRow) (state string, rev int, hash string, bytes int64, items int, chunks []Chunk, builtAt *string) {
	chunks = []Chunk{}
	switch {
	case cur != nil:
		state, rev, hash, bytes, items, chunks = StateReady, cur.revision, cur.contentHash, cur.bytes, cur.items, cur.chunks
		if cur.builtAt.Valid {
			b := cur.builtAt.String
			builtAt = &b
		}
	case pending != nil && pending.state == StateFailed:
		state = StateFailed
	default:
		state = StateBuilding
	}
	return
}

// Catalogue lists the dictionaries ctx's viewer may see (pack.VisibleCondition: the server's, their own personal
// ones and their active groups' ones), by language and id, and the stroke file of every language with a server
// dictionary and stroke data. A subject without a file yet is building (and kicked, so its first build starts).
func (s Store) Catalogue(ctx context.Context) (Catalogue, error) {
	instance, err := datapkg.InstanceID(ctx, s.DB)
	if err != nil {
		return Catalogue{}, err
	}
	c := Catalogue{Format: CatalogueFormat, InstanceID: instance, Dictionaries: []DictionaryRow{}, Strokes: []StrokesRow{}}
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id, d.pack_id, d.name, d.version, d.language, d.gloss_language, d.scope, d.owner_group_id, g.name,
		d.license, d.attribution, d.notice
		FROM dictionaries d LEFT JOIN user_groups g ON g.id = d.owner_group_id
		WHERE d.deleted_at IS NULL AND `+pack.VisibleCondition(ctx, "d")+` ORDER BY d.language, d.id`)
	if err != nil {
		return Catalogue{}, err
	}
	var list []DictionaryRow
	for rows.Next() {
		var (
			d         DictionaryRow
			groupID   sql.NullInt64
			groupName sql.NullString
		)
		if err := rows.Scan(&d.ID, &d.PackID, &d.Name, &d.Version, &d.Language, &d.GlossLanguage, &d.Scope, &groupID, &groupName, &d.License, &d.Attribution, &d.Notice); err != nil {
			rows.Close()
			return Catalogue{}, err
		}
		if d.Scope == pack.ScopeGroup && groupID.Valid {
			g, n := groupID.Int64, groupName.String
			d.GroupID, d.GroupName = &g, &n
		}
		list = append(list, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Catalogue{}, err
	}
	var kick []string
	langs := map[string]bool{}
	for _, d := range list {
		sub := dictionarySubject(d.ID)
		cur, pending, err := s.current(ctx, sub)
		if err != nil {
			return Catalogue{}, err
		}
		d.FormatVersion = FormatVersion
		d.State, d.Revision, d.ContentHash, d.Bytes, d.Entries, d.Chunks, d.BuiltAt = fill(cur, pending)
		d.DeviceBytes = deviceBytes(cur)
		if cur != nil {
			d.FormatVersion = cur.formatVersion
		}
		if cur == nil && pending == nil {
			// The first request for a group or personal dictionary (or a server dictionary the builder has not
			// reached): mark it building and queue its build.
			if err := s.setPending(ctx, sub, d.Language, StateBuilding, ""); err != nil {
				return Catalogue{}, err
			}
			kick = append(kick, sub.key())
		}
		if d.Scope == pack.ScopeServer && ValidLanguage(d.Language) {
			langs[d.Language] = true
		}
		c.Dictionaries = append(c.Dictionaries, d)
	}
	var strokeLangs []string
	if len(langs) > 0 {
		var packs int
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM stroke_packs WHERE deleted_at IS NULL`).Scan(&packs); err != nil {
			return Catalogue{}, err
		}
		if packs > 0 {
			for l := range langs {
				strokeLangs = append(strokeLangs, l)
			}
		}
	}
	slices.Sort(strokeLangs)
	for _, l := range strokeLangs {
		sub := strokesSubject(l)
		cur, pending, err := s.current(ctx, sub)
		if err != nil {
			return Catalogue{}, err
		}
		r := StrokesRow{Language: l, FormatVersion: FormatVersion, Sources: []Source{}}
		r.State, r.Revision, r.ContentHash, r.Bytes, r.Characters, r.Chunks, r.BuiltAt = fill(cur, pending)
		r.DeviceBytes = deviceBytes(cur)
		if cur != nil {
			r.FormatVersion, r.Sources = cur.formatVersion, cur.sources
		}
		if cur == nil && pending == nil {
			kick = append(kick, sub.key())
		}
		c.Strokes = append(c.Strokes, r)
	}
	if len(kick) > 0 && s.Kick != nil {
		s.Kick(kick...)
	}
	body, err := json.Marshal(c)
	if err != nil {
		return Catalogue{}, err
	}
	sum := sha256.Sum256(body)
	c.ETag = `"` + hex.EncodeToString(sum[:16]) + `"`
	return c, nil
}

// Visible reports whether dictionary id is live and in ctx's viewer's scope.
func (s Store) Visible(ctx context.Context, id int64) (bool, error) {
	var one int
	err := s.DB.QueryRowContext(ctx, `SELECT 1 FROM dictionaries d WHERE d.id = ? AND d.deleted_at IS NULL AND `+pack.VisibleCondition(ctx, "d"), id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// FileInfo describes an opened chunk.
type FileInfo struct {
	SHA256 string
	Bytes  int64
}

// OpenDictionaryChunk opens chunk n of revision of dictionary id; the caller checked the viewer may see it
// (Visible).
func (s Store) OpenDictionaryChunk(ctx context.Context, id int64, revision, n int) (*os.File, FileInfo, error) {
	return s.open(ctx, dictionarySubject(id), revision, n)
}

// OpenStrokesChunk opens chunk n of revision of a language's stroke file.
func (s Store) OpenStrokesChunk(ctx context.Context, lang string, revision, n int) (*os.File, FileInfo, error) {
	if !ValidLanguage(lang) {
		return nil, FileInfo{}, ErrNotFound
	}
	return s.open(ctx, strokesSubject(lang), revision, n)
}

// open opens a chunk: ErrNotFound for a revision or chunk the subject never had (or a revision whose files are not
// on disk yet, before a rebuild after a restore); ErrGone for a replaced revision past its retention or whose files
// were purged. The path is built from the validated subject and the integers only.
func (s Store) open(ctx context.Context, sub subject, revision, n int) (*os.File, FileInfo, error) {
	if revision < 1 || n < 0 {
		return nil, FileInfo{}, ErrNotFound
	}
	f, err := scanFile(s.DB.QueryRowContext(ctx, `SELECT `+fileColumns+` FROM offline_dictionary_files WHERE subject = ? AND revision = ?`,
		sub.String(), revision))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, FileInfo{}, ErrNotFound
	}
	if err != nil {
		return nil, FileInfo{}, err
	}
	if f.state != StateReady || n >= len(f.chunks) {
		return nil, FileInfo{}, ErrNotFound
	}
	retired := f.deletedAt.Valid
	if retired {
		t, perr := time.Parse(time.RFC3339, f.deletedAt.String)
		if perr != nil || datapkg.Expired(t.Add(datapkg.Retention).Format(time.RFC3339), s.now()) {
			return nil, FileInfo{}, ErrGone
		}
	}
	file, err := os.Open(filepath.Join(s.revisionDir(sub, revision), chunkName(n)))
	if errors.Is(err, os.ErrNotExist) {
		if retired {
			return nil, FileInfo{}, ErrGone
		}
		return nil, FileInfo{}, ErrNotFound
	}
	if err != nil {
		return nil, FileInfo{}, err
	}
	return file, FileInfo{SHA256: f.chunks[n].SHA256, Bytes: f.chunks[n].Bytes}, nil
}

// HasFile reports whether dictionary id has a file row (someone asked for it, or it is a server dictionary the
// builder reached).
func (s Store) HasFile(ctx context.Context, id int64) (bool, error) {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM offline_dictionary_files WHERE subject = ? AND deleted_at IS NULL`,
		dictionarySubject(id).String()).Scan(&n)
	return n > 0, err
}
