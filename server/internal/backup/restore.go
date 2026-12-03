package backup

import (
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"qinqin/internal/auth"
	"qinqin/internal/avatar"
	"qinqin/internal/features"
	"qinqin/internal/grammar"
	"qinqin/internal/i18n"
	"qinqin/internal/journal"
	"qinqin/internal/journalshare"
	"qinqin/internal/lang"
	"qinqin/internal/library"
	"qinqin/internal/permissions"
	"qinqin/internal/storage"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
	"qinqin/internal/themes"
)

// Errors a restore reports before it has changed anything.
var (
	ErrUnresolved = errors.New("backup: the archive refers to entries this server does not have; acknowledge dropping them")
	ErrBlocked    = errors.New("backup: the archive cannot be restored on this server")
	ErrUserGone   = errors.New("backup: the account is gone or disabled")
)

// RestoreDeps are the services a restore needs.
type RestoreDeps struct {
	DB      *sql.DB
	DataDir string
	Users   *auth.Users
	Now     func() time.Time // nil: time.Now
}

// Options of one restore.
type Options struct {
	DropUnresolved bool
	// BeforeCommit, when set, runs inside the transaction after the last
	// insert (tests inject a failure here).
	BeforeCommit func(tx *sql.Tx) error
}

// Result is what a finished restore did.
type Result struct {
	Restored           Counts `json:"restored"`
	DroppedRows        int    `json:"droppedRows"`
	ReidentifiedEvents int    `json:"reidentifiedEvents"`
	RevokedSessions    int64  `json:"revokedSessions"`
	SafetyExport       bool   `json:"safetyExport"`
	// Skipped names what the archive held but the user's #319 permissions
	// do not allow them to set (#330 review authz-1), each kept at the
	// current value or left out: interfaceLanguage, ownThemes, themeChoice,
	// books.
	Skipped []string `json:"skipped"`
}

// What a restore leaves to the user's permissions (#330 review authz-1).
const (
	SkippedInterfaceLanguage = "interfaceLanguage"
	SkippedOwnThemes         = "ownThemes"
	SkippedThemeChoice       = "themeChoice"
	SkippedBooks             = "books"
)

// perms are the #319 decisions a restore applies, as the routes do:
// changeLanguage (the account's and each workspace's interface language),
// changeTheme (the own themes and the appearance row's theme choice) and
// uploadTexts (the library's books).
type perms struct{ language, theme, texts bool }

func permsOf(ctx context.Context, db *sql.DB, userID int64) (perms, error) {
	var p perms
	for _, k := range []struct {
		key permissions.Key
		to  *bool
	}{{permissions.ChangeLanguage, &p.language}, {permissions.ChangeTheme, &p.theme}, {permissions.UploadTexts, &p.texts}} {
		d, err := permissions.AllowedUser(ctx, db, userID, k.key)
		if err != nil {
			return p, fmt.Errorf("backup: permissions: %w", err)
		}
		*k.to = d.Allowed
	}
	return p, nil
}

func (r *Result) skip(what string) {
	if !slices.Contains(r.Skipped, what) {
		r.Skipped = append(r.Skipped, what)
	}
}

func (d RestoreDeps) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// SafetyDir is where a user's pre-restore exports live.
func SafetyDir(dataDir string, userID int64) string {
	return filepath.Join(dataDir, "backups", "pre-restore", strconv.FormatInt(userID, 10))
}

// WriteSafetyExport writes the user's current data to <data>/backups/
// pre-restore/<id>/<ts>.zip (temp file, then rename) and removes the older
// ones: only the newest is kept.
func WriteSafetyExport(ctx context.Context, d RestoreDeps, userID int64) (string, error) {
	dir := SafetyDir(d.DataDir, userID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("backup: safety export dir: %w", err)
	}
	now := d.now().UTC()
	final := filepath.Join(dir, now.Format("20060102-150405.000")+".zip")
	tmp := final + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("backup: safety export: %w", err)
	}
	_, err = WriteUser(ctx, d.DB, d.DataDir, userID, f, Meta{AppVersion: AppVersion, SchemaVersion: SchemaVersion(ctx, d.DB), Now: now})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("backup: safety export: %w", err)
	}
	if err := os.Rename(tmp, final); err != nil {
		os.Remove(tmp)
		return "", err
	}
	pruneSafetyDir(dir, now)
	return final, nil
}

// pruneSafetyDir keeps the newest three safety exports and every one younger
// than 7 days (whichever keeps more); the rest go. An older copy is never
// dropped merely because a newer one was written: it needs three newer ones.
func pruneSafetyDir(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names) // names are timestamps: oldest first
	for i, n := range names {
		if i >= len(names)-3 {
			break // the newest three
		}
		info, err := os.Stat(filepath.Join(dir, n))
		if err == nil && now.Sub(info.ModTime()) <= 7*24*time.Hour {
			continue
		}
		os.Remove(filepath.Join(dir, n))
	}
}

// LatestSafetyExport returns the newest safety export of the user, if any.
func LatestSafetyExport(dataDir string, userID int64) (string, bool) {
	entries, err := os.ReadDir(SafetyDir(dataDir, userID))
	if err != nil {
		return "", false
	}
	best := ""
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") && e.Name() > best {
			best = e.Name()
		}
	}
	if best == "" {
		return "", false
	}
	return filepath.Join(SafetyDir(dataDir, userID), best), true
}

// SweepSafetyExports applies the retention rule (newest three or 7 days) to every user.
func SweepSafetyExports(dataDir string, _ time.Duration, now time.Time) {
	root := filepath.Join(dataDir, "backups", "pre-restore")
	users, _ := os.ReadDir(root)
	for _, u := range users {
		pruneSafetyDir(filepath.Join(root, u.Name()), now)
	}
}

func randHex() string {
	var b [8]byte
	crand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Restore replaces ALL of the user's data with the archive's, in one
// transaction. Order: plan (nothing written), safety export, book files into
// a staging directory, then under the users lock one transaction (guarded
// first statement, every statement on tx), and only after the commit the
// staged files move into place and the old ones go. Account identity is never
// touched; the user's other sessions are revoked (keepSessionID stays).
func Restore(ctx context.Context, d RestoreDeps, userID, keepSessionID int64, a *Archive, opts Options) (Result, Report, error) {
	res := Result{Skipped: []string{}}
	rep, maps, err := Plan(ctx, d.DB, a, userID)
	if err != nil {
		return res, rep, err
	}
	var pm perms
	if len(rep.Blocking) > 0 {
		return res, rep, ErrBlocked
	}
	if (rep.Unresolved.EntryCount > 0 || rep.Unresolved.Sentences > 0) && !opts.DropUnresolved {
		return res, rep, ErrUnresolved
	}
	uid := strconv.FormatInt(userID, 10)
	userBooks := filepath.Join(d.DataDir, "books", uid)
	stage := filepath.Join(userBooks, ".restore-"+randHex())
	cleanStage := func() { os.RemoveAll(stage) }

	var oldBooks []int64
	var committed bool
	// Everything that touches files or rows of the user runs under the lock a
	// deletion holds, taken BEFORE the transaction opens.
	err = d.Users.WithUserLock(func() error {
		var one int
		if err := d.DB.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ? AND disabled_at IS NULL`, userID).Scan(&one); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserGone
			}
			return err
		}
		var err error
		if pm, err = permsOf(ctx, d.DB, userID); err != nil {
			return err
		}
		// The books go through the books quota exactly as an import would
		// (#330 review uploads-2); the restore replaces every book, so what
		// the user holds there now is not counted.
		if len(a.bookFiles) > 0 && pm.texts {
			var adding int64
			for id := range a.bookFiles {
				adding += a.sizes[BookName(id)]
			}
			if err := storage.CheckQuota(ctx, d.DB, d.DataDir, userID, storage.CatBooks, adding, true); err != nil {
				return err
			}
		}
		if _, err := WriteSafetyExport(ctx, d, userID); err != nil {
			return err
		}
		res.SafetyExport = true
		if len(a.bookFiles) > 0 && pm.texts {
			if err := os.MkdirAll(stage, 0o700); err != nil {
				return fmt.Errorf("backup: stage books: %w", err)
			}
			for id := range a.bookFiles {
				if err := copyBook(a, id, filepath.Join(stage, strconv.FormatInt(id, 10)+".json")); err != nil {
					return err
				}
			}
		}
		// The picture's files are written before the transaction (named by
		// their content, so the current ones stay); Prune keeps whatever the
		// row names once the transaction has ended, either way.
		pics := avatar.Store{DB: d.DB, Dir: avatar.Dir(d.DataDir)}
		var picHash string
		if a.Avatar != nil {
			if picHash, err = pics.WriteFiles(userID, *a.Avatar); err != nil {
				return err
			}
		}
		defer func() {
			if err := pics.Prune(context.WithoutCancel(ctx), userID); err != nil {
				log.Printf("restore of user %d: prune profile pictures: %v", userID, err)
			}
		}()
		tx, err := d.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("backup: begin restore: %w", err)
		}
		defer tx.Rollback()
		ob, err := applyRestore(ctx, tx, d, userID, keepSessionID, a, maps, opts, pm, &res)
		if err != nil {
			return err
		}
		oldBooks = ob
		// The registry cleared user_avatars (RestoreReplace); the archive's
		// picture, if any, takes its place.
		if picHash != "" {
			if err := avatar.SetTx(ctx, tx, userID, picHash, d.now().UTC().Format(time.RFC3339)); err != nil {
				return fmt.Errorf("backup: profile picture: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("backup: commit restore: %w", err)
		}
		committed = true
		// Files follow the commit; a failure here is logged, the database is right.
		for oldID, newID := range maps.Books {
			if !a.bookFiles[oldID] {
				continue
			}
			if err := os.MkdirAll(userBooks, 0o755); err == nil {
				err = os.Rename(filepath.Join(stage, strconv.FormatInt(oldID, 10)+".json"), filepath.Join(userBooks, strconv.FormatInt(newID, 10)+".json"))
				if err != nil {
					log.Printf("restore of user %d: move book %d: %v", userID, newID, err)
				}
			}
		}
		// The replaced books' content and derived files (a read-next tally):
		// no later delete names those ids again.
		if err := (library.Store{Dir: filepath.Join(d.DataDir, "books")}).RemoveContent(userID, oldBooks); err != nil {
			log.Printf("restore of user %d: remove old books: %v", userID, err)
		}
		if err := os.RemoveAll(filepath.Join(d.DataDir, "journal", uid)); err != nil {
			log.Printf("restore of user %d: remove journal photos: %v", userID, err)
		}
		return nil
	})
	cleanStage()
	if err != nil && !committed {
		return res, rep, err
	}
	return res, rep, err
}

func copyBook(a *Archive, id int64, dst string) error {
	rc, err := a.OpenBook(id)
	if err != nil {
		return err
	}
	defer rc.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("backup: stage book %d: %w", id, err)
	}
	if _, err := io.Copy(f, rc); err != nil {
		f.Close()
		return zipErr(err)
	}
	return f.Close()
}

func applyRestore(ctx context.Context, tx *sql.Tx, d RestoreDeps, userID, keepSession int64, a *Archive, m *Maps, opts Options, pm perms, res *Result) ([]int64, error) {
	now := d.now().UTC().Format(time.RFC3339)
	// 1. guarded first write: a deleted or disabled account aborts.
	r, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = ? WHERE id = ? AND disabled_at IS NULL`, now, userID)
	if err != nil {
		return nil, fmt.Errorf("backup: guard: %w", err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return nil, ErrUserGone
	}
	// 2. what goes: collect book ids, then run the registry's own deletion
	// statements for every table that is replaced or dropped.
	var oldBooks []int64
	rs, err := tx.QueryContext(ctx, `SELECT id FROM library_books WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	for rs.Next() {
		var id int64
		rs.Scan(&id)
		oldBooks = append(oldBooks, id)
	}
	if err := closeRows(rs); err != nil {
		return nil, err
	}
	// Without changeTheme the current appearance row's theme choice and the
	// own themes stay (#330 review authz-1).
	var keptAppearance *keptRow
	appearanceWritten := false
	if !pm.theme {
		var kr keptRow
		var data string
		err := tx.QueryRowContext(ctx, `SELECT data, version, modified_at FROM keyed_rows WHERE user_id = ? AND workspace_id IS NULL AND key = ?`,
			userID, appearanceKey).Scan(&data, &kr.version, &kr.modified)
		switch {
		case err == nil:
			kr.data = json.RawMessage(data)
			keptAppearance = &kr
		case !errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("backup: appearance: %w", err)
		}
	}
	for _, t := range auth.UserTables() {
		if t.Restore != auth.RestoreReplace && t.Restore != auth.RestoreDrop {
			continue
		}
		if t.Name == "user_themes" && !pm.theme {
			continue
		}
		for _, stmt := range t.Statements {
			if _, err := tx.ExecContext(ctx, stmt, userID); err != nil {
				return nil, fmt.Errorf("backup: clear %s: %w", t.Name, err)
			}
		}
	}
	// 3. account state: feature switches (an id this build does not know is
	// skipped) and the time zone history
	for _, f := range a.Account.Features {
		if !slices.Contains(features.IDs, f.ID) {
			continue
		}
		en := 0
		if f.Enabled {
			en = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO feature_switches (user_id, feature, enabled, updated_at) VALUES (?, ?, ?, ?)`,
			userID, f.ID, en, now); err != nil {
			return nil, fmt.Errorf("backup: feature switch: %w", err)
		}
	}
	if l := a.Account.InterfaceLanguage; l != nil && i18n.IsLanguageSetting(*l) && !pm.language {
		var cur sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT interface_language FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
			return nil, fmt.Errorf("backup: interface language: %w", err)
		}
		if cur.String != *l {
			res.skip(SkippedInterfaceLanguage)
		}
	} else if l != nil && i18n.IsLanguageSetting(*l) {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET interface_language = ? WHERE id = ?`, *l, userID); err != nil {
			return nil, fmt.Errorf("backup: interface language: %w", err)
		}
	}
	for i, tz := range a.Account.TimeZones {
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_time_zones (user_id, seq, zone, effective_from, created_at) VALUES (?, ?, ?, ?, ?)`,
			userID, i, tz.Zone, tz.From, tz.CreatedAt); err != nil {
			return nil, fmt.Errorf("backup: time zone: %w", err)
		}
	}
	// your themes (#311): validated like PUT /api/themes/own/{id}; a theme
	// that fails, repeats an id or comes past the cap is dropped
	seenThemes := map[string]bool{}
	if !pm.theme && len(a.Account.OwnThemes) > 0 {
		res.skip(SkippedOwnThemes)
	}
	for _, raw := range a.Account.OwnThemes {
		if !pm.theme {
			break
		}
		th, err := themes.ParseOwn(raw)
		if err != nil || seenThemes[th.ID] || len(seenThemes) >= themes.MaxOwn || len(themes.Blocking(themes.Review(th))) > 0 {
			res.DroppedRows++
			continue
		}
		seenThemes[th.ID] = true
		data, _ := th.MarshalJSON()
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_themes (user_id, theme_id, data, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			userID, th.ID, string(data), now, now); err != nil {
			return nil, fmt.Errorf("backup: own theme: %w", err)
		}
	}
	// 4. workspaces (new ids)
	for _, w := range a.Workspaces {
		if !lang.Registered(w.Language) { // the row workspace creation writes for a language that is not compiled in
			if _, err := tx.ExecContext(ctx, `INSERT INTO languages (code, name, updated_at) VALUES (?, ?, ?) ON CONFLICT (code) DO NOTHING`, w.Language, w.Language, now); err != nil {
				return nil, fmt.Errorf("backup: language: %w", err)
			}
		}
		settings := m.WorkspaceSettings(w.Settings)
		if !pm.language {
			if s, dropped := withoutMember(settings, i18n.WorkspaceLanguageKey); dropped {
				settings = s
				res.skip(SkippedInterfaceLanguage)
			}
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO workspaces (user_id, language, name, settings, updated_at) VALUES (?, ?, ?, ?, ?)`,
			userID, w.Language, w.Name, string(settings), now)
		if err != nil {
			return nil, fmt.Errorf("backup: workspace: %w", err)
		}
		id, _ := r.LastInsertId()
		m.Workspaces[w.ID] = id
		res.Restored.Workspaces++
	}
	// 4b. access tokens are kept (a restore is not a security action), but a
	// token limited to a workspace follows it to its new id; one limited to a
	// workspace the archive does not hold would point at a deleted id, so it
	// goes, audited.
	if err := remapTokenWorkspaces(ctx, tx, userID, m.Workspaces); err != nil {
		return nil, err
	}
	// 4c. the other kept rows that name a workspace (journal shares, shared
	// decks, challenge targets, reminder facts) and the reactions to the
	// user's milestones follow it the same way (review server-1).
	if err := remapKeptWorkspaceRows(ctx, tx, userID, m.Workspaces); err != nil {
		return nil, err
	}
	// 5. own sentences (new ids), overlays
	insSent, err := tx.PrepareContext(ctx, `INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at, ai_provider, ai_model, ai_level,
		source_kind, source_book_id, source_title, source_chapter, source_paragraph, source_start, source_end,
		translation_ai_provider, translation_ai_model) VALUES (?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer insSent.Close()
	ownSet := map[int64]bool{}
	// Restored sentences whose source names a book (#280): the book gets its
	// new id in step 6, then the sentence points at it.
	sourceBooks := map[int64]int64{} // new sentence id -> archive book id
	for _, s := range a.SentRefs {
		if s.Own {
			ownSet[s.ID] = true
			delete(m.Sentences, s.ID)
		}
	}
	if err := a.OwnSentences(func(s OwnSentence) error {
		ne, ok := m.Entries[s.EntryID]
		if !ok {
			res.DroppedRows++
			return nil
		}
		var aiProvider, aiModel, aiLevel string
		if s.AI != nil {
			aiProvider, aiModel, aiLevel = s.AI.Provider, s.AI.Model, s.AI.Level
		}
		var src SentenceSource
		if s.Source != nil {
			src = *s.Source
		}
		var trMark TranslationAI
		if s.TranslationAI != nil {
			trMark = *s.TranslationAI
		}
		r, err := insSent.ExecContext(ctx, ne, userID, s.Hanzi, s.Pinyin, s.Translation, s.UpdatedAt, aiProvider, aiModel, aiLevel,
			src.Kind, src.Title, src.Chapter, src.Paragraph, src.Start, src.End, trMark.Provider, trMark.Model)
		if err != nil {
			return fmt.Errorf("backup: sentence: %w", err)
		}
		id, _ := r.LastInsertId()
		if src.BookID != nil {
			sourceBooks[id] = *src.BookID
		}
		if ownSet[s.ID] {
			m.Sentences[s.ID] = id
		}
		res.Restored.Sentences++
		return nil
	}); err != nil {
		return nil, err
	}
	if err := a.Overlays(func(o Overlay) error {
		ne, ok := m.Entries[o.EntryID]
		if !ok {
			res.DroppedRows++
			return nil
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_edits (user_id, entry_id, written, readings, updated_at) VALUES (?, ?, ?, ?, ?)`,
			userID, ne, o.Written, o.Readings, o.UpdatedAt); err != nil {
			return fmt.Errorf("backup: overlay: %w", err)
		}
		res.Restored.Overlays++
		return nil
	}); err != nil {
		return nil, err
	}
	// 6. library. Every restored library row is a new row of this server:
	// updated_at = the restore time (a delta pull from an earlier cursor ships
	// it, like a restored keyed row); createdAt is the archive's.
	if !pm.texts && len(a.Books) > 0 {
		res.skip(SkippedBooks)
	}
	for _, b := range a.Books {
		if !pm.texts {
			break
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO library_books (user_id, workspace_id, language, title, author, source, source_id, source_url,
			attribution, license_note, chapter_count, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, m.Workspaces[b.WorkspaceID], b.Language, b.Title, b.Author, b.Source, b.SourceID, b.SourceURL,
			b.Attribution, b.LicenseNote, b.ChapterCount, b.Position, b.CreatedAt, now)
		if err != nil {
			return nil, fmt.Errorf("backup: book: %w", err)
		}
		id, _ := r.LastInsertId()
		m.Books[b.ID] = id
		res.Restored.Books++
	}
	for sid, old := range sourceBooks {
		nb, ok := m.Books[old]
		if !ok {
			continue // not restored: the source stays without a book, as after a delete
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sentences SET source_book_id = ? WHERE id = ?`, nb, sid); err != nil {
			return nil, fmt.Errorf("backup: sentence source: %w", err)
		}
	}
	if err := a.Bookmarks(func(b Bookmark) error {
		if _, ok := m.Books[b.BookID]; !ok {
			return nil // its book was not restored
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO library_bookmarks (user_id, book_id, position, label, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			userID, m.Books[b.BookID], b.Position, b.Label, b.CreatedAt, now); err != nil {
			return fmt.Errorf("backup: bookmark: %w", err)
		}
		res.Restored.Bookmarks++
		return nil
	}); err != nil {
		return nil, err
	}
	if err := a.Highlights(func(h Highlight) error {
		if _, ok := m.Books[h.BookID]; !ok {
			return nil // its book was not restored
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO library_highlights (user_id, book_id, chapter, paragraph, start_cp, end_cp, text, color, note, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, m.Books[h.BookID], h.Chapter, h.Paragraph, h.StartCP, h.EndCP, h.Text, h.Color, h.Note, h.CreatedAt, now); err != nil {
			return fmt.Errorf("backup: highlight: %w", err)
		}
		res.Restored.Highlights++
		return nil
	}); err != nil {
		return nil, err
	}
	// 7. rows: decide every card id and note winner first (one pass over the OLD ids), then insert
	m.Cards = map[string]string{}
	m.noteWinner = map[string]noteCandidate{}
	if err := a.Rows(func(r Row) error {
		if strings.HasPrefix(r.Key, cardKeyPrefix) {
			m.RegisterCard(r.Key, r.Data)
		}
		m.RegisterNote(r)
		return nil
	}); err != nil {
		return nil, err
	}
	insRow, err := tx.PrepareContext(ctx, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer insRow.Close()
	if err := a.Rows(func(r Row) error {
		nr, drop := m.Row(r)
		if drop {
			res.DroppedRows++
			return nil
		}
		ok := true
		switch kindOf(nr) {
		case kindTyped:
			// A typed study family goes to its typed table through the codec;
			// updated_at = now as below, version and edit time kept.
			row, _, decoded := typedRow(nr)
			if ok = decoded; ok {
				if err := study.InsertStored(ctx, tx, userID, row, int(nr.Version), now, restoredModified(nr, now), nil); err != nil {
					return fmt.Errorf("backup: study row: %w", err)
				}
				if row.Family() == rows.Cards {
					res.Restored.Cards++
				}
			}
		case kindJournal:
			// The journal's documents go to their tables (journal/keyed.go).
			if ok = nr.WorkspaceID != nil; ok {
				var err error
				if ok, err = journal.RestoreKeyed(ctx, tx, userID, *nr.WorkspaceID, nr.Key, nr.Data); err != nil {
					return fmt.Errorf("backup: journal document: %w", err)
				}
			}
		case kindGrammar:
			// The lesson progress of a backup from before #277 becomes the one
			// grammar event it stands for (grammar/runs.json, legacy).
			if ok = nr.WorkspaceID != nil; ok {
				var err error
				if ok, err = restoreLegacyGrammar(ctx, tx, userID, *nr.WorkspaceID, nr, now); err != nil {
					return fmt.Errorf("backup: grammar progress: %w", err)
				}
			}
		case kindKeyed:
			var ws any
			if nr.WorkspaceID != nil {
				ws = *nr.WorkspaceID
			}
			if nr.WorkspaceID == nil && nr.Key == appearanceKey && !pm.theme {
				// The archive's row may change the theme choice only with
				// changeTheme; otherwise the current row stays (put back
				// below), or none when there was none.
				var current json.RawMessage
				if keptAppearance != nil {
					current = keptAppearance.data
				}
				if themes.ParseChoice(nr.Data) != themes.ParseChoice(current) {
					res.skip(SkippedThemeChoice)
					return nil
				}
				appearanceWritten = true
			}
			// updated_at = now, so every client's delta pull sees the restored row.
			if _, err := insRow.ExecContext(ctx, userID, ws, nr.Key, string(nr.Data), nr.Version, now, restoredModified(nr, now)); err != nil {
				return fmt.Errorf("backup: row: %w", err)
			}
		default:
			ok = false
		}
		if !ok {
			res.DroppedRows++
			return nil
		}
		res.Restored.Rows++
		return nil
	}); err != nil {
		return nil, err
	}
	if keptAppearance != nil && !appearanceWritten {
		if _, err := insRow.ExecContext(ctx, userID, nil, appearanceKey, string(keptAppearance.data), keptAppearance.version, now, keptAppearance.modified); err != nil {
			return nil, fmt.Errorf("backup: appearance: %w", err)
		}
	}
	// 8. events, in chunks inside this one transaction: ids are kept; an id owned
	// by another user gets a new ULID of the same millisecond; ts is normalised
	// to UTC whole seconds like a normal push.
	batch := make([]Event, 0, eventChunk)
	reidentified := map[string]string{}
	flush := func() error {
		for len(batch) > 0 {
			n := min(eventStmtRows, len(batch))
			if err := insertEvents(ctx, tx, userID, batch[:n], res, reidentified); err != nil {
				return err
			}
			batch = batch[n:]
		}
		batch = make([]Event, 0, eventChunk)
		return ctx.Err()
	}
	if err := a.Events(func(e Event) error {
		ne, drop := m.Event(e)
		if drop {
			res.DroppedRows++
			return nil
		}
		ts, err := time.Parse(time.RFC3339, ne.TS)
		if err != nil {
			return fmt.Errorf("backup: event %s: bad timestamp", ne.ID)
		}
		ne.TS = ts.UTC().Format(time.RFC3339)
		batch = append(batch, ne)
		if len(batch) >= eventChunk {
			return flush()
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if err := relinkReplacements(ctx, tx, userID, reidentified); err != nil {
		return nil, err
	}
	// 9. other devices must reload instead of pushing stale rows into the restored state
	rv, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id <> ?`, userID, keepSession)
	if err != nil {
		return nil, fmt.Errorf("backup: revoke sessions: %w", err)
	}
	res.RevokedSessions, _ = rv.RowsAffected()
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "data_restored", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"count": res.Restored.Events, "revoked": res.RevokedSessions}}); err != nil {
		return nil, err
	}
	if opts.BeforeCommit != nil {
		if err := opts.BeforeCommit(tx); err != nil {
			return nil, err
		}
	}
	return oldBooks, nil
}

// restoreLegacyGrammar writes an old backup's lesson progress row as a
// grammar event of workspace ws with a fresh id of its instant; ok is false
// for a row the conversion refuses.
func restoreLegacyGrammar(ctx context.Context, tx *sql.Tx, userID, ws int64, r Row, now string) (bool, error) {
	at, payload, ok := grammar.LegacyEvent(r.Key, r.Data, r.UpdatedAt)
	if !ok {
		return false, nil
	}
	id, err := ulid.New(ulid.Timestamp(at), crand.Reader)
	if err != nil {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES (?, ?, ?, 'restore', ?, ?, ?, ?)`, id.String(), userID, ws, at.Format(time.RFC3339), grammar.EventType, string(payload), now); err != nil {
		return false, err
	}
	return true, nil
}

// Chunk sizes of the event inserts (variables so tests can shrink them).
var (
	eventChunk    = 5000 // events gathered before they are written
	eventStmtRows = 400  // rows of one multi-row INSERT (8 variables each)
)

// insertEvents writes up to eventStmtRows events with one statement. Rows whose
// id is taken are looked up: the user's own duplicate is skipped, another
// user's id is re-identified.
func insertEvents(ctx context.Context, tx *sql.Tx, userID int64, evs []Event, res *Result, reidentified map[string]string) error {
	if len(evs) == 0 {
		return nil
	}
	var q strings.Builder
	q.WriteString(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES `)
	args := make([]any, 0, len(evs)*8)
	for i, e := range evs {
		if i > 0 {
			q.WriteByte(',')
		}
		q.WriteString("(?,?,?,?,?,?,?,?)")
		args = append(args, e.ID, userID, e.WorkspaceID, e.Device, e.TS, e.Type, string(e.Payload), e.UpdatedAt)
	}
	q.WriteString(` ON CONFLICT (id) DO NOTHING`)
	r, err := tx.ExecContext(ctx, q.String(), args...)
	if err != nil {
		return fmt.Errorf("backup: events: %w", err)
	}
	n, _ := r.RowsAffected()
	res.Restored.Events += int(n)
	if int(n) == len(evs) {
		return nil
	}
	// Some ids were taken: by another user (re-identify) or twice in the archive (skip).
	for _, e := range evs {
		var owner int64
		if err := tx.QueryRowContext(ctx, `SELECT user_id FROM study_events WHERE id = ?`, e.ID).Scan(&owner); err != nil {
			return err
		}
		if owner == userID {
			continue
		}
		parsed, perr := ulid.ParseStrict(e.ID)
		if perr != nil {
			return perr
		}
		newID, merr := ulid.New(parsed.Time(), crand.Reader)
		if merr != nil {
			return merr
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
			newID.String(), userID, e.WorkspaceID, e.Device, e.TS, e.Type, string(e.Payload), e.UpdatedAt); err != nil {
			return fmt.Errorf("backup: event: %w", err)
		}
		res.Restored.Events++
		res.ReidentifiedEvents++
		reidentified[e.ID] = newID.String()
	}
	return nil
}

// relinkReplacements points every restored review whose "replaces" names a
// re-identified event id at that event's new id (a changed grade, #131:
// docs/contracts/events/review-replace.json), other members byte for byte.
// Only the restoring user's rows are read and written.
func relinkReplacements(ctx context.Context, tx *sql.Tx, userID int64, reidentified map[string]string) error {
	if len(reidentified) == 0 {
		return nil
	}
	old := make([]string, 0, len(reidentified))
	for id := range reidentified {
		old = append(old, id)
	}
	ids, _ := json.Marshal(old)
	rs, err := tx.QueryContext(ctx, `SELECT id, payload FROM study_events WHERE user_id = ? AND type = 'review'
		AND json_valid(payload) AND json_type(payload, '$.replaces') = 'text'
		AND payload->>'replaces' IN (SELECT value FROM json_each(?))`, userID, string(ids))
	if err != nil {
		return fmt.Errorf("backup: replacement links: %w", err)
	}
	type row struct{ id, payload string }
	var list []row
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.id, &r.payload); err != nil {
			rs.Close()
			return fmt.Errorf("backup: replacement links: %w", err)
		}
		list = append(list, r)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	for _, r := range list {
		v, ok := member(json.RawMessage(r.payload), "replaces")
		if !ok {
			continue
		}
		var target string
		if json.Unmarshal(v, &target) != nil {
			continue
		}
		to, ok := reidentified[target]
		if !ok {
			continue
		}
		b, _ := json.Marshal(to)
		next := rewriteObject(json.RawMessage(r.payload), map[string]json.RawMessage{"replaces": b})
		if _, err := tx.ExecContext(ctx, `UPDATE study_events SET payload = ? WHERE user_id = ? AND id = ?`, string(next), userID, r.id); err != nil {
			return fmt.Errorf("backup: replacement link: %w", err)
		}
	}
	return nil
}

// remapTokenWorkspaces moves the user's workspace-limited access tokens to
// the restored workspaces (old id -> new id of the archive) and deletes the
// ones whose workspace the archive does not hold, with one token_revoked
// audit row (scope "restore") when any went.
func remapTokenWorkspaces(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	rs, err := tx.QueryContext(ctx, `SELECT id, workspace_id FROM access_tokens WHERE user_id = ? AND workspace_id IS NOT NULL`, userID)
	if err != nil {
		return fmt.Errorf("backup: read access tokens: %w", err)
	}
	type bound struct{ id, ws int64 }
	var list []bound
	for rs.Next() {
		var b bound
		if err := rs.Scan(&b.id, &b.ws); err != nil {
			rs.Close()
			return fmt.Errorf("backup: scan access token: %w", err)
		}
		list = append(list, b)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	var dropped int64
	for _, b := range list {
		if to, ok := ws[b.ws]; ok {
			if _, err := tx.ExecContext(ctx, `UPDATE access_tokens SET workspace_id = ? WHERE id = ?`, to, b.id); err != nil {
				return fmt.Errorf("backup: remap access token: %w", err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM access_tokens WHERE id = ?`, b.id); err != nil {
			return fmt.Errorf("backup: drop access token: %w", err)
		}
		dropped++
	}
	if dropped == 0 {
		return nil
	}
	return auth.Audit(ctx, tx, auth.AuditEvent{Action: "token_revoked", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"scope": "restore", "count": dropped}})
}

// keptWorkspaceTable is a table kept on restore (auth.RestoreKeep) whose
// rows name a workspace of the user, with what happens to a row of a
// workspace the archive does not hold: what a workspace delete does
// (workspaces.Rules), or nothing when the row outlives its workspace.
type keptWorkspaceTable struct {
	name     string
	unmapped func(ctx context.Context, tx *sql.Tx, userID, workspaceID int64) error
}

func deleteByWorkspace(table string) func(context.Context, *sql.Tx, int64, int64) error {
	return func(ctx context.Context, tx *sql.Tx, userID, id int64) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE user_id = ? AND workspace_id = ?`, userID, id)
		return err
	}
}

// keptWorkspaceTables are remapped by remapKeptWorkspaceRows; access_tokens
// has its own remap (remapTokenWorkspaces, audited). The guard test
// TestEveryKeptWorkspaceTableIsRemapped holds the list to the registry.
var keptWorkspaceTables = []keptWorkspaceTable{
	{name: "reminder_facts", unmapped: deleteByWorkspace("reminder_facts")},
	{name: "journal_shares", unmapped: journalshare.DeleteWorkspaceTx},
	{name: "shared_decks"}, // a published deck outlives the workspace it came from
	{name: "challenge_members", unmapped: deleteByWorkspace("challenge_members")},
}

// RemappedWorkspaceTables names every table kept on restore whose
// workspace_id a restore moves to the workspace's new id.
func RemappedWorkspaceTables() []string {
	out := []string{"access_tokens"}
	for _, t := range keptWorkspaceTables {
		out = append(out, t.name)
	}
	return out
}

// remapKeptWorkspaceRows moves the user's kept rows from the old workspace
// ids to the new ones in one statement per table (a CASE over the old id, so
// an id that is both old and new cannot be moved twice), after handling the
// rows of workspaces the archive does not hold. The reactions to the user's
// milestones carry the workspace in their item id ("m:<workspace>:<id>").
func remapKeptWorkspaceRows(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	olds := make([]int64, 0, len(ws))
	for old := range ws {
		olds = append(olds, old)
	}
	slices.Sort(olds)
	for _, t := range keptWorkspaceTables {
		rs, err := tx.QueryContext(ctx, `SELECT DISTINCT workspace_id FROM `+t.name+` WHERE user_id = ?`, userID)
		if err != nil {
			return fmt.Errorf("backup: read %s: %w", t.name, err)
		}
		var gone []int64
		for rs.Next() {
			var id int64
			if err := rs.Scan(&id); err != nil {
				rs.Close()
				return fmt.Errorf("backup: scan %s: %w", t.name, err)
			}
			if _, ok := ws[id]; !ok {
				gone = append(gone, id)
			}
		}
		if err := closeRows(rs); err != nil {
			return err
		}
		if t.unmapped != nil {
			for _, id := range gone {
				if err := t.unmapped(ctx, tx, userID, id); err != nil {
					return fmt.Errorf("backup: %s of a workspace outside the archive: %w", t.name, err)
				}
			}
		}
		if len(olds) == 0 {
			continue
		}
		var b strings.Builder
		args := make([]any, 0, 3*len(olds)+1)
		b.WriteString(`UPDATE ` + t.name + ` SET workspace_id = CASE workspace_id`)
		for _, old := range olds {
			b.WriteString(` WHEN ? THEN ?`)
			args = append(args, old, ws[old])
		}
		b.WriteString(` END WHERE user_id = ? AND workspace_id IN (?` + strings.Repeat(`, ?`, len(olds)-1) + `)`)
		args = append(args, userID)
		for _, old := range olds {
			args = append(args, old)
		}
		if _, err := tx.ExecContext(ctx, b.String(), args...); err != nil {
			return fmt.Errorf("backup: remap %s: %w", t.name, err)
		}
	}
	return remapMilestoneReactions(ctx, tx, userID, ws)
}

// remapMilestoneReactions gives the reactions to the user's milestone items
// the item id of the restored workspace. A reaction to a milestone of a
// workspace the archive does not hold stays, as after a workspace delete.
func remapMilestoneReactions(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	rs, err := tx.QueryContext(ctx, `SELECT item_id, user_id FROM activity_reactions WHERE target_id = ? AND item_id LIKE 'm:%'`, userID)
	if err != nil {
		return fmt.Errorf("backup: read reactions: %w", err)
	}
	type reaction struct {
		item string
		by   int64
	}
	var list []reaction
	for rs.Next() {
		var r reaction
		if err := rs.Scan(&r.item, &r.by); err != nil {
			rs.Close()
			return fmt.Errorf("backup: scan reaction: %w", err)
		}
		list = append(list, r)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	for _, r := range list {
		wsPart, rest, ok := strings.Cut(strings.TrimPrefix(r.item, "m:"), ":")
		if !ok {
			continue
		}
		old, err := strconv.ParseInt(wsPart, 10, 64)
		if err != nil {
			continue
		}
		to, ok := ws[old]
		if !ok {
			continue
		}
		item := "m:" + strconv.FormatInt(to, 10) + ":" + rest
		if _, err := tx.ExecContext(ctx, `UPDATE OR IGNORE activity_reactions SET item_id = ? WHERE target_id = ? AND item_id = ? AND user_id = ?`,
			item, userID, r.item, r.by); err != nil {
			return fmt.Errorf("backup: remap reaction: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM activity_reactions WHERE target_id = ? AND item_id = ? AND user_id = ?`, userID, r.item, r.by); err != nil {
			return fmt.Errorf("backup: remap reaction: %w", err)
		}
	}
	return nil
}

// appearanceKey is the account's appearance row (the theme choice and the
// reading settings; api/permissions.go gates its theme choice).
const appearanceKey = "appearance"

// keptRow is a keyed row a restore puts back as it was.
type keptRow struct {
	data     json.RawMessage
	version  int64
	modified sql.NullString
}

// withoutMember is raw (a JSON object) without key, and whether it had it.
func withoutMember(raw json.RawMessage, key string) (json.RawMessage, bool) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return raw, false
	}
	if _, ok := obj[key]; !ok {
		return raw, false
	}
	delete(obj, key)
	out, err := json.Marshal(obj)
	if err != nil {
		return raw, false
	}
	return out, true
}
