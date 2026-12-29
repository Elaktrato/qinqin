package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"qinqin/internal/avatar"
	"qinqin/internal/branding"
	"qinqin/internal/themes"
)

// exportAccount is account.json: the account's settings, and for
// information only its groups, blocks, warnings, profile, inbox and the
// terms accepted.
func exportAccount(ctx context.Context, tx *sql.Tx, userID int64, username, interfaceLanguage string) (Account, error) {
	acc := Account{Username: username, TimeZones: []TimeZone{}, Features: []FeatureSwitch{}, InterfaceLanguage: &interfaceLanguage}
	zones, err := queryAll(ctx, tx, "time zones", `SELECT zone, effective_from, created_at FROM user_time_zones WHERE user_id = ? ORDER BY seq`, []any{userID},
		func(rs *sql.Rows) (TimeZone, error) {
			var tz TimeZone
			err := rs.Scan(&tz.Zone, &tz.From, &tz.CreatedAt)
			return tz, err
		})
	if err != nil {
		return acc, err
	}
	acc.TimeZones = append(acc.TimeZones, zones...)
	features, err := queryAll(ctx, tx, "feature switches", `SELECT feature, enabled FROM feature_switches WHERE user_id = ? ORDER BY feature`, []any{userID},
		func(rs *sql.Rows) (FeatureSwitch, error) {
			var f FeatureSwitch
			var en int
			err := rs.Scan(&f.ID, &en)
			f.Enabled = en != 0
			return f, err
		})
	if err != nil {
		return acc, err
	}
	acc.Features = append(acc.Features, features...)
	own, err := themes.ListOwn(ctx, tx, userID)
	if err != nil {
		return acc, fmt.Errorf("backup: own themes: %w", err)
	}
	for _, th := range own {
		b, err := th.MarshalJSON()
		if err != nil {
			return acc, fmt.Errorf("backup: own themes: %w", err)
		}
		acc.OwnThemes = append(acc.OwnThemes, b)
	}
	if err := exportSafety(ctx, tx, userID, &acc); err != nil {
		return acc, err
	}
	// The profile and the inbox, for information only (#364, #365).
	if acc.Profile, err = exportProfile(ctx, tx, userID); err != nil {
		return acc, err
	}
	if acc.Notifications, err = exportNotifications(ctx, tx, userID); err != nil {
		return acc, err
	}
	// The terms of use accepted, for information only (#339).
	if acc.TermsAccepted, err = branding.Acceptances(ctx, tx, userID); err != nil {
		return acc, fmt.Errorf("backup: terms: %w", err)
	}
	if len(acc.TermsAccepted) == 0 {
		acc.TermsAccepted = nil
	}
	return acc, nil
}

// exportSafety adds the group memberships (#313), the blocks and the
// warnings (#329) to the account, all for information only.
func exportSafety(ctx context.Context, tx *sql.Tx, userID int64, acc *Account) error {
	var err error
	acc.Groups, err = queryAll(ctx, tx, "groups", `
		SELECT g.name, m.role, m.status, m.joined_at FROM group_members m JOIN user_groups g ON g.id = m.group_id
		WHERE m.user_id = ? ORDER BY g.name_norm, g.id`, []any{userID},
		func(rs *sql.Rows) (GroupMembership, error) {
			var g GroupMembership
			var joined sql.NullString
			if err := rs.Scan(&g.Name, &g.Role, &g.Status, &joined); err != nil {
				return g, err
			}
			if g.Role == "group_admin" {
				g.Role = "groupAdmin"
			}
			if joined.Valid {
				g.JoinedAt = &joined.String
			}
			return g, nil
		})
	if err != nil {
		return err
	}
	acc.Blocks, err = queryAll(ctx, tx, "blocks", `
		SELECT u.username, b.created_at FROM user_blocks b JOIN users u ON u.id = b.target_id
		WHERE b.user_id = ? ORDER BY u.username COLLATE NOCASE, b.target_id`, []any{userID},
		func(rs *sql.Rows) (BlockedPerson, error) {
			var b BlockedPerson
			err := rs.Scan(&b.Username, &b.BlockedAt)
			return b, err
		})
	if err != nil {
		return err
	}
	acc.Warnings, err = queryAll(ctx, tx, "warnings", `
		SELECT w.source, g.name, w.reason, w.message, w.created_at, w.seen_at
		FROM safety_warnings w LEFT JOIN user_groups g ON g.id = w.group_id WHERE w.user_id = ? ORDER BY w.id`, []any{userID},
		func(rs *sql.Rows) (AccountWarning, error) {
			var w AccountWarning
			var group, seen sql.NullString
			if err := rs.Scan(&w.Source, &group, &w.Reason, &w.Message, &w.CreatedAt, &seen); err != nil {
				return w, err
			}
			if group.Valid {
				w.Group = &group.String
			}
			if seen.Valid {
				w.SeenAt = &seen.String
			}
			return w, nil
		})
	return err
}

// writeAvatar writes account/avatar.jpg, the 256 px file of the profile
// picture, if there is one, and answers how many it wrote.
func writeAvatar(ctx context.Context, tx *sql.Tx, a *archiveWriter, dataDir string, userID int64) (int, error) {
	_, pic, err := avatar.ReadLarge(ctx, tx, avatar.Dir(dataDir), userID)
	if err != nil {
		return 0, fmt.Errorf("backup: profile picture: %w", err)
	}
	if pic == nil {
		return 0, nil
	}
	o, err := a.begin(NameAvatar)
	if err != nil {
		return 0, err
	}
	if _, err := o.bw.Write(pic); err != nil {
		return 0, err
	}
	if err := o.finish(); err != nil {
		return 0, err
	}
	return 1, nil
}

// writeWorkspaces writes workspaces.json and notes the dictionaries their
// settings name.
func writeWorkspaces(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64, refs *refSet) (int, error) {
	wsList := []Workspace{}
	rows, err := tx.QueryContext(ctx, `SELECT id, language, name, settings, updated_at FROM workspaces WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return 0, fmt.Errorf("backup: workspaces: %w", err)
	}
	for rows.Next() {
		var ws Workspace
		var settings string
		if err := rows.Scan(&ws.ID, &ws.Language, &ws.Name, &settings, &ws.UpdatedAt); err != nil {
			rows.Close()
			return 0, err
		}
		if !json.Valid([]byte(settings)) {
			rows.Close()
			return 0, fmt.Errorf("backup: workspace %d has unreadable settings", ws.ID)
		}
		ws.Settings = json.RawMessage(settings)
		for _, id := range settingsDictionaryIDs(ws.Settings) {
			refs.dicts[id] = struct{}{}
		}
		wsList = append(wsList, ws)
	}
	if err := closeRows(rows); err != nil {
		return 0, err
	}
	return len(wsList), a.jsonFile(NameWorkspaces, wsList)
}

// writeOverlays writes the user's edits of dictionary entries.
func writeOverlays(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64, refs *refSet) (int, error) {
	return writeParts(ctx, tx, a, NameOverlays,
		`SELECT entry_id, written, readings, updated_at FROM user_edits WHERE user_id = ? ORDER BY entry_id`, []any{userID},
		func(rs *sql.Rows) (any, error) {
			var o Overlay
			if err := rs.Scan(&o.EntryID, &o.Written, &o.Readings, &o.UpdatedAt); err != nil {
				return nil, err
			}
			refs.entries[o.EntryID] = struct{}{}
			return o, nil
		})
}

// writeOwnSentences writes the user's own sentences (pack sentences are
// content, not user data).
func writeOwnSentences(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64, refs *refSet) (int, error) {
	return writeParts(ctx, tx, a, NameSentences,
		// The book id only for a book of this snapshot: an id that names
		// no exported book would make the whole archive unrestorable.
		`SELECT s.id, s.entry_id, s.hanzi, s.pinyin, s.translation, s.updated_at, s.ai_provider, s.ai_model, s.ai_level,
			s.source_kind, b.id, s.source_title, s.source_chapter, s.source_paragraph, s.source_start, s.source_end,
			s.translation_ai_provider, s.translation_ai_model, s.source_time_ms
			FROM sentences s LEFT JOIN library_books b ON b.id = s.source_book_id AND b.user_id = s.user_id
			WHERE s.user_id = ? AND s.deleted_at IS NULL ORDER BY s.id`, []any{userID},
		func(rs *sql.Rows) (any, error) {
			s, err := scanOwnSentence(rs)
			if err != nil {
				return nil, err
			}
			refs.entries[s.EntryID] = struct{}{}
			return s, nil
		})
}

func scanOwnSentence(rs *sql.Rows) (OwnSentence, error) {
	var s OwnSentence
	var aiProvider, aiModel, aiLevel string
	var src SentenceSource
	var srcBook, srcTime sql.NullInt64
	var trProvider, trModel string
	if err := rs.Scan(&s.ID, &s.EntryID, &s.Hanzi, &s.Pinyin, &s.Translation, &s.UpdatedAt, &aiProvider, &aiModel, &aiLevel,
		&src.Kind, &srcBook, &src.Title, &src.Chapter, &src.Paragraph, &src.Start, &src.End, &trProvider, &trModel,
		&srcTime); err != nil {
		return s, err
	}
	if trProvider != "" || trModel != "" { // a translation an AI wrote (#184)
		s.TranslationAI = &TranslationAI{Provider: trProvider, Model: trModel}
	}
	if src.Kind != "" { // saved from the reader (#280); a deleted book leaves no id
		if srcBook.Valid {
			id := srcBook.Int64
			src.BookID = &id
		}
		if srcTime.Valid { // a line of a video text (#470)
			tm := srcTime.Int64
			src.Time = &tm
		}
		s.Source = &src
	}
	if aiProvider != "" || aiModel != "" { // a kept AI example (#186)
		s.AI = &SentenceAI{Provider: aiProvider, Model: aiModel, Level: aiLevel}
	}
	return s, nil
}

// writeLibrary writes the books, their bookmarks and highlights, and
// counts them into counts.
func writeLibrary(ctx context.Context, tx *sql.Tx, a *archiveWriter, dataDir string, userID int64, counts map[string]int) error {
	bookIDs, err := writeBooks(ctx, tx, a, dataDir, userID)
	if err != nil {
		return err
	}
	counts["books"] = len(bookIDs)
	if counts["bookmarks"], err = writeParts(ctx, tx, a, NameBookmarks,
		`SELECT id, book_id, position, label, created_at FROM library_bookmarks WHERE user_id = ? ORDER BY id`, []any{userID},
		func(rs *sql.Rows) (any, error) {
			var b Bookmark
			err := rs.Scan(&b.ID, &b.BookID, &b.Position, &b.Label, &b.CreatedAt)
			return b, err
		}); err != nil {
		return err
	}
	counts["highlights"], err = writeParts(ctx, tx, a, NameHighlights,
		`SELECT id, book_id, chapter, paragraph, start_cp, end_cp, text, color, note, created_at, updated_at
		 FROM library_highlights WHERE user_id = ? ORDER BY id`, []any{userID},
		func(rs *sql.Rows) (any, error) {
			var h Highlight
			err := rs.Scan(&h.ID, &h.BookID, &h.Chapter, &h.Paragraph, &h.StartCP, &h.EndCP, &h.Text, &h.Color, &h.Note, &h.CreatedAt, &h.UpdatedAt)
			return h, err
		})
	return err
}

// writeExplanations writes the saved sentence explanations, oldest first.
func writeExplanations(ctx context.Context, tx *sql.Tx, a *archiveWriter, userID int64) (int, error) {
	return writeParts(ctx, tx, a, NameExplanations,
		`SELECT language, explanation_language, sentence, answer, provider, model, created_at
		 FROM sentence_explanations WHERE user_id = ? ORDER BY id`, []any{userID},
		func(rs *sql.Rows) (any, error) {
			var e Explanation
			var answer string
			err := rs.Scan(&e.Language, &e.ExplanationLanguage, &e.Sentence, &answer, &e.Provider, &e.Model, &e.CreatedAt)
			e.Answer = json.RawMessage(answer)
			return e, err
		})
}
