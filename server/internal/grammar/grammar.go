package grammar

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync/atomic"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// ErrNotFound reports a lesson (or its pack) that does not exist or was
// removed by a re-import.
var ErrNotFound = pack.NotFound("grammar lesson not found")

// ErrNotGrammar reports an Import of a pack whose manifest type is not
// "grammar"; pack dispatch happens in the seed CLI, which routes by
// type, so this guards a misrouted call.
var ErrNotGrammar = errors.New("grammar: manifest type is not \"grammar\"")

// Result counts what one pack import covers.
type Result struct {
	Lessons int // lessons of the pack after the import
}

// LessonSummary is one row of the browse list.
type LessonSummary struct {
	ID       string `json:"id"`
	Level    string `json:"level"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	Examples int    `json:"examples"`
	// SameAs: the lesson's sameAs points (schema.go); absent when none.
	SameAs []string `json:"sameAs,omitempty"`
	// Tags (#373) are the point's topic tags: the lesson's own, then those
	// of the installed lessons of other packs of the language that teach the
	// same point (sameAs, either direction), each once; absent when none.
	Tags []string `json:"tags,omitempty"`
	// own are the lesson's own tags (schema.go).
	own []string
}

// PackInfo is an installed grammar pack: its credits, ordered levels and
// (in listings) its lesson summaries in level, then pack order.
type PackInfo struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
	// GlossLanguage (#766) is the language the lessons are explained in
	// (the manifest's glossLanguage; en when it states none).
	GlossLanguage string `json:"glossLanguage"`
	// TranslationOf (#766) is the grammar pack whose lessons this one
	// explains in GlossLanguage under the same ids; absent for a pack of its
	// own. A run of its lesson is recorded under that pack's point.
	TranslationOf string          `json:"translationOf,omitempty"`
	Levels        []Level         `json:"levels"`
	Lessons       []LessonSummary `json:"lessons,omitempty"`
}

// Related is an installed lesson of another pack of the same language
// that teaches the same grammar point: one the lesson's sameAs names, or
// one whose sameAs names the lesson.
type Related struct {
	Pack     string `json:"pack"`
	PackName string `json:"packName"`
	Lesson   string `json:"lesson"`
	Level    string `json:"level"`
	Title    string `json:"title"`
}

// LessonView is one lesson with its pack's credits (without the lesson
// list), the neighbouring lesson ids in the pack's level order ("" at
// the ends) and the related lessons of other installed packs (never nil).
type LessonView struct {
	Pack    PackInfo  `json:"pack"`
	Lesson  Lesson    `json:"lesson"`
	Prev    string    `json:"prev"`
	Next    string    `json:"next"`
	Related []Related `json:"related"`
	// Tags (#373) are the point's topic tags as LessonSummary.Tags gives
	// them (the lesson's own in Lesson.Tags); never nil.
	Tags []string `json:"tags"`
}

// Import installs the grammar pack: the pack row is upserted and its
// lessons are diffed against the stored ones in one transaction. A
// lesson the pack dropped is soft-deleted, a returning one revived, a
// changed one updated; an identical pack writes nothing. The data is
// validated before anything is written.
func Import(ctx context.Context, sqlDB *sql.DB, pk pack.Pack) (Result, error) {
	m := pk.Manifest
	m.Language = strings.ToLower(strings.TrimSpace(m.Language))
	if err := m.Validate(); err != nil {
		return Result{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != pack.TypeGrammar {
		return Result{}, fmt.Errorf("%w: %q is a %s pack", ErrNotGrammar, m.ID, m.Type)
	}
	if m.Format != pack.FormatJSON {
		return Result{}, fmt.Errorf("%w: grammar pack format %q is not implemented (want json)", pack.ErrInvalidPack, m.Format)
	}
	data, err := ReadData(pk.Dir)
	if err != nil {
		return Result{}, err
	}
	for i, l := range data.Lessons {
		for j, point := range l.SameAs {
			if packID, _, _ := SplitPoint(point); packID == m.ID {
				return Result{}, fmt.Errorf("%w: %s of %s: lessons[%d].sameAs[%d]: %q names the pack itself", pack.ErrInvalidPack, lessonsFile, m.ID, i, j, point)
			}
		}
	}
	levelsJSON, err := json.Marshal(data.Levels)
	if err != nil {
		return Result{}, fmt.Errorf("import grammar %s: %w", m.ID, err)
	}

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import grammar %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()

	packRow, err := upsertPack(ctx, tx.Tx, m, string(levelsJSON), stamp)
	if err != nil {
		return Result{}, err
	}

	type stored struct {
		id                               int64
		levelID, title, summary, content string
		ord                              int
		active                           bool
	}
	cur, err := tx.QueryContext(ctx, `
		SELECT id, lesson_id, level_id, ord, title, summary, content_json, deleted_at IS NULL
		FROM grammar_lessons WHERE pack_id = ?`, packRow)
	if err != nil {
		return Result{}, fmt.Errorf("read grammar lessons of %s: %w", m.ID, err)
	}
	existing := map[string]stored{}
	for cur.Next() {
		var (
			lid string
			s   stored
		)
		if err := cur.Scan(&s.id, &lid, &s.levelID, &s.ord, &s.title, &s.summary, &s.content, &s.active); err != nil {
			cur.Close()
			return Result{}, fmt.Errorf("read grammar lessons of %s: %w", m.ID, err)
		}
		existing[lid] = s
	}
	err = cur.Err()
	cur.Close()
	if err != nil {
		return Result{}, fmt.Errorf("read grammar lessons of %s: %w", m.ID, err)
	}

	wanted := map[string]bool{}
	for ord, l := range data.Lessons {
		wanted[l.ID] = true
		content, err := json.Marshal(l)
		if err != nil {
			return Result{}, fmt.Errorf("import grammar %s: %w", m.ID, err)
		}
		have, ok := existing[l.ID]
		rowID := have.id
		switch {
		case !ok:
			var res sql.Result
			res, err = tx.ExecContext(ctx, `
				INSERT INTO grammar_lessons (pack_id, lesson_id, level_id, ord, title, summary, content_json, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				packRow, l.ID, l.Level, ord, l.Title, l.Summary, string(content), stamp)
			if err == nil {
				rowID, err = res.LastInsertId()
			}
			if err == nil {
				err = writeWords(ctx, tx.Tx, rowID, l.Words)
			}
		case !have.active || have.levelID != l.Level || have.ord != ord || have.title != l.Title ||
			have.summary != l.Summary || have.content != string(content):
			_, err = tx.ExecContext(ctx, `
				UPDATE grammar_lessons
				SET level_id = ?, ord = ?, title = ?, summary = ?, content_json = ?, updated_at = ?, deleted_at = NULL
				WHERE id = ?`,
				l.Level, ord, l.Title, l.Summary, string(content), stamp, have.id)
			if err == nil && have.content != string(content) {
				err = writeWords(ctx, tx.Tx, rowID, l.Words)
			}
		}
		if err != nil {
			return Result{}, fmt.Errorf("write grammar lesson %s of %s: %w", l.ID, m.ID, err)
		}
	}
	for lid, s := range existing {
		if s.active && !wanted[lid] {
			if _, err := tx.ExecContext(ctx, `
				UPDATE grammar_lessons SET deleted_at = ?, updated_at = ? WHERE id = ?`,
				stamp, stamp, s.id); err != nil {
				return Result{}, fmt.Errorf("retire grammar lesson %s of %s: %w", lid, m.ID, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import grammar %s: %w", m.ID, err)
	}
	writes.Add(1)
	return Result{Lessons: len(data.Lessons)}, nil
}

// writeWords replaces the key words of the lesson row (grammar_lesson_words) with words, in their order.
func writeWords(ctx context.Context, tx *sql.Tx, lessonRow int64, words []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM grammar_lesson_words WHERE lesson_id = ?`, lessonRow); err != nil {
		return err
	}
	for i, w := range words {
		if _, err := tx.ExecContext(ctx, `INSERT INTO grammar_lesson_words (lesson_id, word, ord) VALUES (?, ?, ?)`, lessonRow, w, i); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall soft-deletes the pack with manifest id packID and its
// lessons in one transaction; a reinstall revives both (see Import). An
// unknown or already uninstalled pack returns ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall grammar pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM grammar_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("uninstall grammar pack %s: %w", packID, err)
	}
	stamp := pack.Now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE grammar_lessons SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`,
		stamp, stamp, id); err != nil {
		return fmt.Errorf("uninstall grammar lessons of %s: %w", packID, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE grammar_packs SET deleted_at = ?, updated_at = ? WHERE id = ?`, stamp, stamp, id); err != nil {
		return fmt.Errorf("uninstall grammar pack %s: %w", packID, err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writes.Add(1)
	return nil
}

// upsertPack inserts or updates the pack row, writing only when a stored
// field differs (or the pack was deleted), and returns its row id.
func upsertPack(ctx context.Context, tx *sql.Tx, m pack.Manifest, levelsJSON, stamp string) (int64, error) {
	id, _, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "grammar_packs", PackID: m.ID, Stamp: stamp,
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: m.Language}, pack.Column{Name: "levels_json", Value: levelsJSON},
			pack.Column{Name: "gloss_language", Value: m.Gloss()}, pack.Column{Name: "translation_of", Value: m.TranslationOf})})
	if err != nil {
		return 0, fmt.Errorf("register grammar pack %s: %w", m.ID, err)
	}
	return id, nil
}

// packRow is a pack's stored row.
type packRow struct {
	rowID int64
	PackInfo
}

// loadPacks reads the active packs (of language, or all when empty),
// their levels and, when withLessons, their lesson summaries in level
// then pack order.
func loadPacks(ctx context.Context, sqlDB *sql.DB, language, packID string, withLessons bool) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT id, pack_id, name, version, language, license, attribution, notice, levels_json, gloss_language, translation_of
		FROM grammar_packs
		WHERE deleted_at IS NULL AND (? = '' OR language = ?) AND (? = '' OR pack_id = ?)
		ORDER BY language, pack_id`, language, language, packID, packID)
	if err != nil {
		return nil, fmt.Errorf("list grammar packs: %w", err)
	}
	var packs []packRow
	for rows.Next() {
		var (
			p      packRow
			levels string
		)
		if err := rows.Scan(&p.rowID, &p.PackID, &p.Name, &p.Version, &p.Language, &p.License,
			&p.Attribution, &p.Notice, &levels, &p.GlossLanguage, &p.TranslationOf); err != nil {
			rows.Close()
			return nil, fmt.Errorf("list grammar packs: %w", err)
		}
		if err := json.Unmarshal([]byte(levels), &p.Levels); err != nil {
			rows.Close()
			return nil, fmt.Errorf("decode levels of grammar pack %s: %w", p.PackID, err)
		}
		packs = append(packs, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("list grammar packs: %w", err)
	}

	out := make([]PackInfo, 0, len(packs))
	for _, p := range packs {
		if withLessons {
			p.Lessons, err = loadSummaries(ctx, sqlDB, p.rowID, p.Levels)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, p.PackInfo)
	}
	if withLessons {
		mergeTags(out)
	}
	return out, nil
}

// mergeTags sets each summary's Tags (#373): its own tags, then those of the
// lessons of the other packs of its language in packs that teach the same
// point — the lessons its sameAs names and those whose sameAs names it — in
// pack, then lesson order, each tag once. Only the packs given count, so a
// caller passes every installed pack of the language for the full answer.
func mergeTags(packs []PackInfo) {
	type ref struct{ pack, lesson int }
	at := map[string]ref{}
	for i, p := range packs {
		for j, l := range p.Lessons {
			at[p.PackID+":"+l.ID] = ref{i, j}
		}
	}
	partners := map[ref][]ref{}
	link := func(a, b ref) {
		if a.pack != b.pack && packs[a.pack].Language == packs[b.pack].Language && !slices.Contains(partners[a], b) {
			partners[a] = append(partners[a], b)
		}
	}
	for i, p := range packs {
		for j, l := range p.Lessons {
			for _, point := range l.SameAs {
				if r, ok := at[point]; ok {
					link(ref{i, j}, r)
					link(r, ref{i, j})
				}
			}
		}
	}
	for i := range packs {
		for j := range packs[i].Lessons {
			l := &packs[i].Lessons[j]
			tags := slices.Clone(l.own)
			ps := partners[ref{i, j}]
			slices.SortFunc(ps, func(a, b ref) int {
				if a.pack != b.pack {
					return a.pack - b.pack
				}
				return a.lesson - b.lesson
			})
			for _, r := range ps {
				for _, t := range packs[r.pack].Lessons[r.lesson].own {
					if !slices.Contains(tags, t) {
						tags = append(tags, t)
					}
				}
			}
			if len(tags) > 0 {
				l.Tags = tags
			}
		}
	}
}

// PointTags returns the topic tags of every installed grammar point of
// language that has any, keyed "<packId>:<lessonId>", as the summaries give
// them (mergeTags: a point's own tags and those of the points it shares).
// #375 matches a journal correction to a point through them.
func PointTags(ctx context.Context, sqlDB *sql.DB, language string) (map[string][]string, error) {
	packs, err := ListPacks(ctx, sqlDB, language)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, p := range packs {
		for _, l := range p.Lessons {
			if len(l.Tags) > 0 {
				out[p.PackID+":"+l.ID] = l.Tags
			}
		}
	}
	return out, nil
}

// loadSummaries reads a pack's active lessons, ordered by the pack's
// level order and then lesson order.
func loadSummaries(ctx context.Context, sqlDB *sql.DB, packRowID int64, levels []Level) ([]LessonSummary, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT lesson_id, level_id, title, summary, content_json
		FROM grammar_lessons WHERE pack_id = ? AND deleted_at IS NULL ORDER BY ord`, packRowID)
	if err != nil {
		return nil, fmt.Errorf("list grammar lessons: %w", err)
	}
	defer rows.Close()
	list := []LessonSummary{}
	for rows.Next() {
		var (
			s       LessonSummary
			content string
			l       struct {
				Examples []json.RawMessage `json:"examples"`
				SameAs   []string          `json:"sameAs"`
				Tags     []string          `json:"tags"`
			}
		)
		if err := rows.Scan(&s.ID, &s.Level, &s.Title, &s.Summary, &content); err != nil {
			return nil, fmt.Errorf("list grammar lessons: %w", err)
		}
		if err := json.Unmarshal([]byte(content), &l); err != nil {
			return nil, fmt.Errorf("decode grammar lesson %s: %w", s.ID, err)
		}
		s.Examples = len(l.Examples)
		s.SameAs = l.SameAs
		s.own = l.Tags
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list grammar lessons: %w", err)
	}
	rank := map[string]int{}
	for i, lv := range levels {
		rank[lv.ID] = i
	}
	sort.SliceStable(list, func(i, j int) bool { return rank[list[i].Level] < rank[list[j].Level] })
	return list, nil
}

// ListPacks returns the installed grammar packs of language ("" for
// every language) with their lesson summaries; never nil.
func ListPacks(ctx context.Context, sqlDB *sql.DB, language string) ([]PackInfo, error) {
	return loadPacks(ctx, sqlDB, strings.ToLower(strings.TrimSpace(language)), "", true)
}

// ListPackCredits returns the installed grammar packs of language ("" for
// every language) with their credits and levels but no lessons (the
// Sources page's table); never nil.
func ListPackCredits(ctx context.Context, sqlDB *sql.DB, language string) ([]PackInfo, error) {
	return loadPacks(ctx, sqlDB, strings.ToLower(strings.TrimSpace(language)), "", false)
}

// writes counts this process's committed Imports and Uninstalls: the
// stamps Version reads have a resolution of one second, so two writes
// within the same second would otherwise look alike.
var writes atomic.Uint64

// Version names the state of the installed grammar packs and lessons: it
// changes with every Import and Uninstall of this process (writes) and,
// for a write by another process such as `qinqin seed`, with the stamps,
// ids and counts the write leaves (both stamp updated_at on what they
// touch), so a cached listing built under it stays valid while it is
// unchanged. It reads the tables' ends and counts, not the lessons' content.
func Version(ctx context.Context, sqlDB *sql.DB) (string, error) {
	var (
		packStamp, lessonStamp string
		packID, lessonID       int64
		packs, lessons         int64
	)
	err := sqlDB.QueryRowContext(ctx, `
		SELECT
			(SELECT COALESCE(MAX(updated_at), '') FROM grammar_packs),
			(SELECT COALESCE(MAX(id), 0) FROM grammar_packs),
			(SELECT COUNT(*) FROM grammar_packs WHERE deleted_at IS NULL),
			(SELECT COALESCE(MAX(updated_at), '') FROM grammar_lessons),
			(SELECT COALESCE(MAX(id), 0) FROM grammar_lessons),
			(SELECT COUNT(*) FROM grammar_lessons WHERE deleted_at IS NULL)`).Scan(
		&packStamp, &packID, &packs, &lessonStamp, &lessonID, &lessons)
	if err != nil {
		return "", fmt.Errorf("grammar version: %w", err)
	}
	return fmt.Sprintf("%d/%s/%d/%d/%s/%d/%d", writes.Load(), packStamp, packID, packs, lessonStamp, lessonID, lessons), nil
}

// LessonByID returns one lesson of an installed pack with the pack's
// credits and the neighbouring lessons; ErrNotFound when the pack or
// lesson is unknown or was removed. A pack that is not installed but has
// an installed translation (translationOf, #766) answers with the
// translation's lesson, so a point that names the source still opens.
func LessonByID(ctx context.Context, sqlDB *sql.DB, packID, lessonID string) (LessonView, error) {
	if packID == "" {
		return LessonView{}, ErrNotFound
	}
	packs, err := loadPacks(ctx, sqlDB, "", packID, true)
	if err != nil {
		return LessonView{}, err
	}
	if len(packs) == 0 {
		// A point names its source pack (#766): with only a translation of it installed, its lesson is served.
		var other string
		err := sqlDB.QueryRowContext(ctx, `SELECT pack_id FROM grammar_packs
			WHERE translation_of = ? AND deleted_at IS NULL ORDER BY pack_id LIMIT 1`, packID).Scan(&other)
		if errors.Is(err, sql.ErrNoRows) {
			return LessonView{}, ErrNotFound
		}
		if err != nil {
			return LessonView{}, fmt.Errorf("grammar lesson %s:%s: %w", packID, lessonID, err)
		}
		return LessonByID(ctx, sqlDB, other, lessonID)
	}
	pk := packs[0]
	idx := -1
	for i, s := range pk.Lessons {
		if s.ID == lessonID {
			idx = i
		}
	}
	if idx < 0 {
		return LessonView{}, ErrNotFound
	}
	var content string
	err = sqlDB.QueryRowContext(ctx, `
		SELECT l.content_json FROM grammar_lessons l JOIN grammar_packs p ON p.id = l.pack_id
		WHERE p.pack_id = ? AND l.lesson_id = ? AND l.deleted_at IS NULL`, packID, lessonID).Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return LessonView{}, ErrNotFound
	}
	if err != nil {
		return LessonView{}, fmt.Errorf("read grammar lesson %s/%s: %w", packID, lessonID, err)
	}
	v := LessonView{}
	if err := json.Unmarshal([]byte(content), &v.Lesson); err != nil {
		return LessonView{}, fmt.Errorf("decode grammar lesson %s/%s: %w", packID, lessonID, err)
	}
	if idx > 0 {
		v.Prev = pk.Lessons[idx-1].ID
	}
	if idx < len(pk.Lessons)-1 {
		v.Next = pk.Lessons[idx+1].ID
	}
	if v.Related, v.Tags, err = related(ctx, sqlDB, pk, v.Lesson); err != nil {
		return LessonView{}, err
	}
	pk.Lessons = nil
	v.Pack = pk
	return v, nil
}

// related lists the installed lessons of the other packs of pk's language
// that teach lesson's point (sameAs, either direction), in pack, then
// lesson order, and the point's tags (mergeTags); both never nil.
func related(ctx context.Context, sqlDB *sql.DB, pk PackInfo, lesson Lesson) ([]Related, []string, error) {
	out := []Related{}
	tags := []string{}
	packs, err := loadPacks(ctx, sqlDB, pk.Language, "", true)
	if err != nil {
		return nil, nil, err
	}
	self := pk.PackID + ":" + lesson.ID
	for _, other := range packs {
		if other.PackID == pk.PackID {
			for _, s := range other.Lessons {
				if s.ID == lesson.ID && s.Tags != nil {
					tags = s.Tags
				}
			}
			continue
		}
		for _, s := range other.Lessons {
			if slices.Contains(lesson.SameAs, other.PackID+":"+s.ID) || slices.Contains(s.SameAs, self) {
				out = append(out, Related{Pack: other.PackID, PackName: other.Name, Lesson: s.ID, Level: s.Level, Title: s.Title})
			}
		}
	}
	return out, tags, nil
}
