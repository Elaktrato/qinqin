package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/features"
	"qinqin/internal/i18n"
	"qinqin/internal/journal"
	"qinqin/internal/lang"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
	"qinqin/internal/themes"
)

// The steps of a restore's transaction (applyRestore, restore.go): what goes, the account, the workspaces, the own
// sentences and overlays, the library and the rows. The events are in restore_events.go.

// restoreTx is one restore's transaction and what its steps share.
type restoreTx struct {
	ctx    context.Context
	tx     *sql.Tx
	userID int64
	now    string
	a      *Archive
	m      *Maps
	pm     perms
	res    *Result
}

// clear collects the user's book ids, keeps the appearance row when the user may not change the theme, and runs
// the registry's deletion statements for every table that is replaced or dropped.
func (st *restoreTx) clear() ([]int64, *keptRow, error) {
	ctx, tx, userID, pm := st.ctx, st.tx, st.userID, st.pm
	var oldBooks []int64
	rs, err := tx.QueryContext(ctx, `SELECT id FROM library_books WHERE user_id = ?`, userID)
	if err != nil {
		return nil, nil, err
	}
	for rs.Next() {
		var id int64
		if err := rs.Scan(&id); err != nil {
			rs.Close()
			return nil, nil, err
		}
		oldBooks = append(oldBooks, id)
	}
	if err := closeRows(rs); err != nil {
		return nil, nil, err
	}
	// Without changeTheme the current appearance row's theme choice and the
	// own themes stay (#330 review authz-1).
	var keptAppearance *keptRow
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
			return nil, nil, fmt.Errorf("backup: appearance: %w", err)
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
				return nil, nil, fmt.Errorf("backup: clear %s: %w", t.Name, err)
			}
		}
	}
	return oldBooks, keptAppearance, nil
}

// account restores the account state: the feature switches, the interface language, the time zones and the own
// themes.
func (st *restoreTx) account() error {
	ctx, tx, userID, now, a, pm, res := st.ctx, st.tx, st.userID, st.now, st.a, st.pm, st.res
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
			return fmt.Errorf("backup: feature switch: %w", err)
		}
	}
	if l := a.Account.InterfaceLanguage; l != nil && i18n.IsLanguageSetting(*l) && !pm.language {
		var cur sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT interface_language FROM users WHERE id = ?`, userID).Scan(&cur); err != nil {
			return fmt.Errorf("backup: interface language: %w", err)
		}
		if cur.String != *l {
			res.skip(SkippedInterfaceLanguage)
		}
	} else if l != nil && i18n.IsLanguageSetting(*l) {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET interface_language = ? WHERE id = ?`, *l, userID); err != nil {
			return fmt.Errorf("backup: interface language: %w", err)
		}
	}
	for i, tz := range a.Account.TimeZones {
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_time_zones (user_id, seq, zone, effective_from, created_at) VALUES (?, ?, ?, ?, ?)`,
			userID, i, tz.Zone, tz.From, tz.CreatedAt); err != nil {
			return fmt.Errorf("backup: time zone: %w", err)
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
			return fmt.Errorf("backup: own theme: %w", err)
		}
	}
	return nil
}

// workspaces restores the workspaces under new ids; the kept rows that name a workspace follow it.
func (st *restoreTx) workspaces() error {
	ctx, tx, userID, now, a, m, pm, res := st.ctx, st.tx, st.userID, st.now, st.a, st.m, st.pm, st.res
	for _, w := range a.Workspaces {
		if !lang.Registered(w.Language) { // the row workspace creation writes for a language that is not compiled in
			if _, err := tx.ExecContext(ctx, `INSERT INTO languages (code, name, updated_at) VALUES (?, ?, ?) ON CONFLICT (code) DO NOTHING`, w.Language, w.Language, now); err != nil {
				return fmt.Errorf("backup: language: %w", err)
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
			return fmt.Errorf("backup: workspace: %w", err)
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
		return err
	}
	// 4c. the other kept rows that name a workspace (journal shares, shared
	// decks, challenge targets, reminder facts) and the reactions to the
	// user's milestones follow it the same way (review server-1).
	if err := remapKeptWorkspaceRows(ctx, tx, userID, m.Workspaces); err != nil {
		return err
	}
	return nil
}

// sentences restores the own sentences (new ids) and the overlays; it returns the restored sentences whose source
// names a book (new sentence id -> archive book id).
func (st *restoreTx) sentences() (map[int64]int64, error) {
	ctx, tx, userID, a, m, res := st.ctx, st.tx, st.userID, st.a, st.m, st.res
	insSent, err := tx.PrepareContext(ctx, `INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at, ai_provider, ai_model, ai_level,
		source_kind, source_book_id, source_title, source_chapter, source_paragraph, source_start, source_end,
		translation_ai_provider, translation_ai_model, source_time_ms) VALUES (?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, ?, ?, ?, ?, ?, ?)`)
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
			src.Kind, src.Title, src.Chapter, src.Paragraph, src.Start, src.End, trMark.Provider, trMark.Model, src.Time)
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
	return sourceBooks, nil
}

// library restores the books, points the restored sentences at their new books, then the bookmarks and highlights.
func (st *restoreTx) library(sourceBooks map[int64]int64) error {
	ctx, tx, userID, now, a, m, pm, res := st.ctx, st.tx, st.userID, st.now, st.a, st.m, st.pm, st.res
	if !pm.texts && len(a.Books) > 0 {
		res.skip(SkippedBooks)
	}
	for _, b := range a.Books {
		if !pm.texts {
			break
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO library_books (user_id, workspace_id, language, title, author, source, source_id, source_url,
			attribution, license_note, chapter_count, position, created_at, updated_at, video_name, video_ms)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, m.Workspaces[b.WorkspaceID], b.Language, b.Title, b.Author, b.Source, b.SourceID, b.SourceURL,
			b.Attribution, b.LicenseNote, b.ChapterCount, b.Position, b.CreatedAt, now, b.VideoName, b.VideoMs)
		if err != nil {
			return fmt.Errorf("backup: book: %w", err)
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
			return fmt.Errorf("backup: sentence source: %w", err)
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
		return err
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
		return err
	}
	return nil
}

// rows restores the keyed rows: every card id and note winner decided first, then each row to its table.
func (st *restoreTx) rows(keptAppearance *keptRow) error {
	ctx, tx, userID, now, a, m, pm, res := st.ctx, st.tx, st.userID, st.now, st.a, st.m, st.pm, st.res
	appearanceWritten := false
	m.Cards = map[string]string{}
	m.noteWinner = map[string]noteCandidate{}
	if err := a.Rows(func(r Row) error {
		if strings.HasPrefix(r.Key, cardKeyPrefix) {
			m.RegisterCard(r.Key, r.Data)
		}
		m.RegisterNote(r)
		return nil
	}); err != nil {
		return err
	}
	insRow, err := tx.PrepareContext(ctx, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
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
		return err
	}
	if keptAppearance != nil && !appearanceWritten {
		if _, err := insRow.ExecContext(ctx, userID, nil, appearanceKey, string(keptAppearance.data), keptAppearance.version, now, keptAppearance.modified); err != nil {
			return fmt.Errorf("backup: appearance: %w", err)
		}
	}
	return nil
}
