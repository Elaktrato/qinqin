package shareddecks

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"qinqin/internal/safety"
)

// The statuses of a deck.
const (
	StatusPublished = "published"
	StatusPending   = "pending"
)

// ContentKind is the deck's content kind for reports and hiding (#329).
const ContentKind = "deck"

// approvalKey is the server_meta key of the approval switch.
const approvalKey = "shared_decks_require_approval"

// ErrNotFound is an unknown deck (or one the caller may not see).
var ErrNotFound = errors.New("shareddecks: not found")

// Deck is a stored shared deck.
type Deck struct {
	ID          int64
	SourceID    string
	UserID      int64
	OwnerName   string
	WorkspaceID int64
	DeckID      string
	GroupID     *int64
	GroupName   string
	Name        string
	Description string
	Language    string
	Level       string
	Licence     string
	Author      string
	CardTypes   []string
	Words       []Word
	WordCount   int
	Version     int
	Status      string
	Downloads   int
	Hidden      bool
	// Ratings and imports (#336): the average stars (one decimal, 0 with
	// none), the number of ratings and of people who imported it here.
	RatingAverage float64
	RatingCount   int
	Imports       int
	CreatedAt     string
	UpdatedAt     string
}

// File is the deck as a deck file.
func (d Deck) File() File {
	return File{Format: Format, FormatVersion: FormatVersion, SourceID: d.SourceID, Version: d.Version, Name: d.Name,
		Description: d.Description, Language: d.Language, Level: d.Level, Licence: d.Licence, Author: d.Author,
		CardTypes: CleanCardTypes(d.CardTypes), Words: d.Words}
}

// Queryer reads (a *sql.DB or *sql.Tx).
type Queryer = safety.Queryer

// Store reads and writes shared decks.
type Store struct {
	DB  *sql.DB
	Now func() time.Time
}

func (s *Store) now() string {
	n := time.Now
	if s.Now != nil {
		n = s.Now
	}
	return n().UTC().Format(time.RFC3339)
}

const deckColumns = `d.id, d.source_id, d.user_id, COALESCE(u.username, ''), d.workspace_id, d.deck_id, d.group_id, COALESCE(g.name, ''),
	d.name, d.description, d.language, d.level, d.licence, d.author, d.card_types, d.words, d.word_count, d.version, d.status,
	d.downloads, ` + `EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = 'deck' AND hc.content_id = d.id)` + `, d.created_at, d.updated_at,
	COALESCE((SELECT AVG(r.stars) FROM shared_deck_ratings r WHERE r.deck_id = d.id), 0) AS rating_avg,
	(SELECT COUNT(*) FROM shared_deck_ratings r WHERE r.deck_id = d.id) AS rating_count,
	(SELECT COUNT(*) FROM shared_deck_imports i WHERE i.deck_id = d.id) AS imports`

const deckFrom = ` FROM shared_decks d LEFT JOIN users u ON u.id = d.user_id LEFT JOIN user_groups g ON g.id = d.group_id`

func scanDeck(sc interface{ Scan(...any) error }, withWords bool) (Deck, error) {
	var d Deck
	var group sql.NullInt64
	var cardTypes, words string
	var hidden int
	if err := sc.Scan(&d.ID, &d.SourceID, &d.UserID, &d.OwnerName, &d.WorkspaceID, &d.DeckID, &group, &d.GroupName, &d.Name,
		&d.Description, &d.Language, &d.Level, &d.Licence, &d.Author, &cardTypes, &words, &d.WordCount, &d.Version, &d.Status,
		&d.Downloads, &hidden, &d.CreatedAt, &d.UpdatedAt, &d.RatingAverage, &d.RatingCount, &d.Imports); err != nil {
		return Deck{}, err
	}
	if group.Valid {
		g := group.Int64
		d.GroupID = &g
	}
	d.Hidden = hidden != 0
	d.RatingAverage = roundAverage(d.RatingAverage)
	if err := json.Unmarshal([]byte(cardTypes), &d.CardTypes); err != nil {
		d.CardTypes = []string{}
	}
	d.CardTypes = CleanCardTypes(d.CardTypes)
	if withWords {
		if err := json.Unmarshal([]byte(words), &d.Words); err != nil {
			return Deck{}, fmt.Errorf("shared deck %d: words: %w", d.ID, err)
		}
	}
	return d, nil
}

// Get returns a deck with its words, whoever may see it; ErrNotFound for
// none.
func (s *Store) Get(ctx context.Context, id int64) (Deck, error) {
	return get(ctx, s.DB, id)
}

func get(ctx context.Context, q Queryer, id int64) (Deck, error) {
	d, err := scanDeck(q.QueryRowContext(ctx, `SELECT `+deckColumns+deckFrom+` WHERE d.id = ?`, id), true)
	if errors.Is(err, sql.ErrNoRows) {
		return Deck{}, ErrNotFound
	}
	if err != nil {
		return Deck{}, fmt.Errorf("get shared deck: %w", err)
	}
	return d, nil
}

// visibleSQL is the listing rule for a viewer (?1): published, not hidden,
// no group or one the viewer is an active member of. Blocks are left out by
// the caller (safety.NotBlockedSQL).
const visibleSQL = `(d.status = 'published' AND ` + `NOT EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = 'deck' AND hc.content_id = d.id)` + `
	AND (d.group_id IS NULL OR EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = d.group_id AND m.user_id = ?1 AND m.status = 'active')))`

func isAdmin(ctx context.Context, q Queryer, userID int64) (bool, error) {
	var admin int
	err := q.QueryRowContext(ctx, `SELECT admin FROM users WHERE id = ? AND disabled_at IS NULL`, userID).Scan(&admin)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return admin != 0, err
}

// VisibleTo reports whether viewer may see deck d: its author and server
// admins always; anyone else a published deck that no moderator hid, of no
// group or of a group the viewer is an active member of. (Blocks are the
// caller's check: safety.CanInteract.)
func VisibleTo(ctx context.Context, q Queryer, viewer int64, d Deck) (bool, error) {
	if viewer == d.UserID {
		return true, nil
	}
	if admin, err := isAdmin(ctx, q, viewer); err != nil || admin {
		return admin, err
	}
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM shared_decks d WHERE d.id = ?2 AND `+visibleSQL, viewer, d.ID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ListQuery filters a listing.
type ListQuery struct {
	Language string // "" for every language
	Text     string // matched in the name, description, level and author
	Limit    int    // 1..200 (default 100)
	Sort     string // "" or "newest", "rating", "imports" (#336; ValidSort)
}

// The listing's orders (#336): newest first; rated decks first by average,
// then number of ratings; most importers first. Each ends newest first.
var sortOrders = map[string]string{
	"":        `d.updated_at DESC, d.id DESC`,
	"newest":  `d.updated_at DESC, d.id DESC`,
	"rating":  `rating_count > 0 DESC, rating_avg DESC, rating_count DESC, d.updated_at DESC, d.id DESC`,
	"imports": `imports DESC, d.updated_at DESC, d.id DESC`,
}

// Sorts are the listing's sort names.
var Sorts = []string{"newest", "rating", "imports"}

// ValidSort reports whether sort names an order of the listing.
func ValidSort(sort string) bool {
	_, ok := sortOrders[sort]
	return ok && sort != ""
}

// List returns the decks viewer sees in the listing (VisibleTo without the
// admin's view of everything) and the viewer's own, newest first, without
// their words; people the viewer blocked or is blocked by are left out.
func (s *Store) List(ctx context.Context, viewer int64, lq ListQuery) ([]Deck, error) {
	limit := lq.Limit
	if limit < 1 || limit > 200 {
		limit = 100
	}
	where := `(d.user_id = ?1 OR (` + visibleSQL + ` AND ` + safety.NotBlockedSQL("?1", "d.user_id") + `))`
	args := []any{viewer}
	if lq.Language != "" {
		where += ` AND d.language = ?2`
		args = append(args, lq.Language)
	} else {
		where += ` AND ?2 = ''`
		args = append(args, "")
	}
	if t := strings.TrimSpace(lq.Text); t != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(t)) + "%"
		where += ` AND (lower(d.name) LIKE ?3 ESCAPE '\' OR lower(d.description) LIKE ?3 ESCAPE '\' OR lower(d.level) LIKE ?3 ESCAPE '\' OR lower(d.author) LIKE ?3 ESCAPE '\')`
		args = append(args, like)
	}
	order, ok := sortOrders[lq.Sort]
	if !ok {
		return nil, fmt.Errorf("list shared decks: unknown sort %q", lq.Sort)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT `+deckColumns+deckFrom+` WHERE `+where+` ORDER BY `+order+` LIMIT `+fmt.Sprint(limit), args...)
	if err != nil {
		return nil, fmt.Errorf("list shared decks: %w", err)
	}
	defer rows.Close()
	out := []Deck{}
	for rows.Next() {
		d, err := scanDeck(rows, false)
		if err != nil {
			return nil, fmt.Errorf("list shared decks: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Pending returns the decks waiting for a server admin's approval, oldest
// first, without their words.
func (s *Store) Pending(ctx context.Context) ([]Deck, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+deckColumns+deckFrom+` WHERE d.status = 'pending' ORDER BY d.updated_at, d.id LIMIT 500`)
	if err != nil {
		return nil, fmt.Errorf("pending shared decks: %w", err)
	}
	defer rows.Close()
	out := []Deck{}
	for rows.Next() {
		d, err := scanDeck(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Publication is what an author publishes (checked by the caller: the
// workspace and group are the author's, the words cleaned).
type Publication struct {
	UserID      int64
	WorkspaceID int64
	DeckID      string
	GroupID     *int64
	Name        string
	Description string
	Language    string
	Level       string
	Licence     string
	Author      string
	CardTypes   []string
	Words       []Word
}

// Publish stores p: a new deck (a fresh source id, version 1), or, for a
// deck the author published from the same workspace deck before, an update
// (version + 1, same source id). With approval required it waits (pending).
func (s *Store) Publish(ctx context.Context, p Publication) (Deck, bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Deck{}, false, err
	}
	defer tx.Rollback()
	approval, err := RequireApproval(ctx, tx)
	if err != nil {
		return Deck{}, false, err
	}
	status := StatusPublished
	if approval {
		status = StatusPending
	}
	cardTypes, _ := json.Marshal(CleanCardTypes(p.CardTypes))
	words, _ := json.Marshal(p.Words)
	now := s.now()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM shared_decks WHERE user_id = ? AND workspace_id = ? AND deck_id = ?`,
		p.UserID, p.WorkspaceID, p.DeckID).Scan(&id)
	created := errors.Is(err, sql.ErrNoRows)
	switch {
	case created:
		buf := make([]byte, 16)
		if _, err := rand.Read(buf); err != nil {
			return Deck{}, false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, group_id, name, description,
			language, level, licence, author, card_types, words, word_count, version, status, downloads, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, 0, ?, ?)`,
			hex.EncodeToString(buf), p.UserID, p.WorkspaceID, p.DeckID, p.GroupID, p.Name, p.Description, p.Language, p.Level,
			p.Licence, p.Author, string(cardTypes), string(words), len(p.Words), status, now, now)
		if err != nil {
			return Deck{}, false, fmt.Errorf("publish shared deck: %w", err)
		}
		id, _ = res.LastInsertId()
	case err != nil:
		return Deck{}, false, fmt.Errorf("publish shared deck: %w", err)
	default:
		if _, err := tx.ExecContext(ctx, `UPDATE shared_decks SET group_id = ?, name = ?, description = ?, language = ?, level = ?,
			licence = ?, author = ?, card_types = ?, words = ?, word_count = ?, version = version + 1, status = ?, updated_at = ?
			WHERE id = ?`, p.GroupID, p.Name, p.Description, p.Language, p.Level, p.Licence, p.Author, string(cardTypes),
			string(words), len(p.Words), status, now, id); err != nil {
			return Deck{}, false, fmt.Errorf("update shared deck: %w", err)
		}
	}
	d, err := get(ctx, tx, id)
	if err != nil {
		return Deck{}, false, err
	}
	return d, created, tx.Commit()
}

// Delete removes a deck with its reports and hidden mark (#329).
func (s *Store) Delete(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range deckFeedbackSQL(`SELECT ?1`) {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete shared deck feedback: %w", err)
		}
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM shared_decks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete shared deck: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := safety.ForgetContent(ctx, tx, ContentKind, id); err != nil {
		return err
	}
	return tx.Commit()
}

// CountImport adds one to a deck's downloads.
func (s *Store) CountImport(ctx context.Context, id int64) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE shared_decks SET downloads = downloads + 1 WHERE id = ?`, id)
	return err
}

// Approve publishes a waiting deck; ErrNotFound when it is not waiting.
func (s *Store) Approve(ctx context.Context, id int64) (Deck, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE shared_decks SET status = 'published' WHERE id = ? AND status = 'pending'`, id)
	if err != nil {
		return Deck{}, fmt.Errorf("approve shared deck: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Deck{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

// RequireApproval reads the approval switch (off unless an admin set it).
func RequireApproval(ctx context.Context, q Queryer) (bool, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM server_meta WHERE key = ?`, approvalKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return v == "on", err
}

// SetRequireApproval sets the approval switch.
func SetRequireApproval(ctx context.Context, ex safety.Execer, on bool) error {
	v := "off"
	if on {
		v = "on"
	}
	_, err := ex.ExecContext(ctx, `INSERT INTO server_meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, approvalKey, v)
	return err
}

func init() {
	safety.RegisterKind(safety.ContentKind{Name: ContentKind, Lookup: func(ctx context.Context, q safety.Queryer, viewer, id int64) (safety.Content, error) {
		d, err := get(ctx, q, id)
		if errors.Is(err, ErrNotFound) {
			return safety.Content{}, safety.ErrNotFound
		}
		if err != nil {
			return safety.Content{}, err
		}
		visible, err := VisibleTo(ctx, q, viewer, d)
		return safety.Content{Owner: d.UserID, GroupID: d.GroupID, Visible: visible}, err
	}})
}

// ByAuthor is author's published decks that viewer sees in the listing (the
// listing rule, also when viewer is the author: a hidden deck never shows),
// newest first, at most limit; serverOnly keeps only the decks of no group
// (#364 part 2: a profile's Shared part; the preview has no real viewer).
// Blocks and reach are the caller's checks.
func ByAuthor(ctx context.Context, q Queryer, viewer, author int64, serverOnly bool, limit int) ([]Deck, error) {
	where := `d.user_id = ?2 AND ` + visibleSQL
	if serverOnly {
		where += ` AND d.group_id IS NULL`
	}
	rows, err := q.QueryContext(ctx, `SELECT `+deckColumns+deckFrom+` WHERE `+where+` ORDER BY d.updated_at DESC, d.id DESC LIMIT ?3`, viewer, author, limit)
	if err != nil {
		return nil, fmt.Errorf("shared decks by author: %w", err)
	}
	defer rows.Close()
	out := []Deck{}
	for rows.Next() {
		d, err := scanDeck(rows, false)
		if err != nil {
			return nil, fmt.Errorf("shared decks by author: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
