// Package sharednotes is shared mnemonics and notes on dictionary entries
// (#332, docs/contracts/shared-notes/): a learner publishes a plain-text note
// on an entry to the whole server or to one of their groups, with their name
// or anonymously; others upvote it. The author is always stored (edits,
// withdrawing, account deletion and moderation need it) and never shown to
// other users of an anonymous note.
//
// The store keeps the data and the access rule (visibleSQL); who may reach
// whom (#329's safety.CanInteract, #319's shareNotes key) is the API's
// decision, passed in as a keep function or made before each call.
package sharednotes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/dbx"
	"qinqin/internal/safety"
)

var (
	// ErrNotFound: no such note, or one the caller may not see or change, or
	// a group the caller is not an active member of (the API answers 404).
	ErrNotFound = errors.New("sharednotes: not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("sharednotes: invalid input")
)

// Limits (docs/contracts/shared-notes/rules.json).
const (
	MaxChars    = 1000 // code points of a note's text
	MaxPerEntry = 5    // notes per author and entry
	MaxList     = 200  // notes in one list answer
	MaxLanguage = 35   // characters of a language tag
)

// KindNote is the reportable content kind of a shared note (#329).
const KindNote = "note"

func init() {
	safety.RegisterKind(safety.ContentKind{Name: KindNote, Lookup: Lookup})
}

var languageRE = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{1,8})*$`)

// ValidLanguage reports whether tag is a language tag a note may carry.
func ValidLanguage(tag string) bool {
	return len(tag) <= MaxLanguage && languageRE.MatchString(tag)
}

// CleanText normalises a note's text: line breaks become \n, surrounding
// whitespace goes; empty, longer than MaxChars code points or holding a
// control character other than \n and \t is ErrInput.
func CleanText(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("%w: text is not UTF-8", ErrInput)
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimFunc(s, unicode.IsSpace)
	if s == "" {
		return "", fmt.Errorf("%w: text is empty", ErrInput)
	}
	if n := utf8.RuneCountInString(s); n > MaxChars {
		return "", fmt.Errorf("%w: text has %d characters, at most %d", ErrInput, n, MaxChars)
	}
	for _, r := range s {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return "", fmt.Errorf("%w: text holds a control character", ErrInput)
		}
	}
	return s, nil
}

// Store reads and changes shared notes of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) stamp() string {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return now().UTC().Format(time.RFC3339)
}

// Input is what an author writes.
type Input struct {
	Text     string
	Language string
	GroupID  *int64 // nil: the whole server, or all groups (AllGroups)
	// AllGroups: every group the author is an active member of, when the note is read (#361); never with GroupID.
	AllGroups bool
	Anonymous bool
}

// Person is an author as others see them.
type Person struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// GroupRef is the group a note is published to.
type GroupRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Note is a shared note as one viewer sees it.
type Note struct {
	ID        int64     `json:"id"`
	EntryID   int64     `json:"entryId"`
	Text      string    `json:"text"`
	Language  string    `json:"language"`
	Group     *GroupRef `json:"group"`     // null: the whole server, or all groups (AllGroups)
	AllGroups bool      `json:"allGroups"` // shared with all the author's groups (#361)
	Anonymous bool      `json:"anonymous"` // the author chose to be anonymous
	Author    *Person   `json:"author"`    // null for another's anonymous note
	Mine      bool      `json:"mine"`
	Votes     int       `json:"votes"`
	Voted     bool      `json:"voted"`  // the viewer's own vote
	Hidden    bool      `json:"hidden"` // a moderator hid it (only its author sees it)
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`

	author int64
}

// AuthorID is the note's author (the API's reach checks; never sent).
func (n Note) AuthorID() int64 { return n.author }

func (s *Store) check(ctx context.Context, q dbx.Querier, user int64, in *Input) error {
	text, err := CleanText(in.Text)
	if err != nil {
		return err
	}
	in.Text = text
	if !ValidLanguage(in.Language) {
		return fmt.Errorf("%w: language is not a language tag", ErrInput)
	}
	if in.AllGroups && in.GroupID != nil {
		return fmt.Errorf("%w: allGroups and groupId exclude each other", ErrInput)
	}
	if in.GroupID != nil {
		var n int
		if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'active'`, *in.GroupID, user).Scan(&n); err != nil {
			return fmt.Errorf("read membership: %w", err)
		}
		if n == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Publish stores user's note on entry (the API checked that it exists).
func (s *Store) Publish(ctx context.Context, user, entry int64, in Input) (Note, error) {
	if err := s.check(ctx, s.DB, user, &in); err != nil {
		return Note{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Note{}, fmt.Errorf("begin publish: %w", err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM shared_notes WHERE user_id = ? AND entry_id = ?`, user, entry).Scan(&n); err != nil {
		return Note{}, fmt.Errorf("count notes: %w", err)
	}
	if n >= MaxPerEntry {
		return Note{}, fmt.Errorf("%w: at most %d shared notes per entry", ErrInput, MaxPerEntry)
	}
	at := s.stamp()
	res, err := tx.ExecContext(ctx, `INSERT INTO shared_notes (user_id, entry_id, group_id, all_groups, language, text, anonymous, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, user, entry, in.GroupID, boolInt(in.AllGroups), in.Language, in.Text, boolInt(in.Anonymous), at, at)
	if err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return Note{}, fmt.Errorf("commit publish: %w", err)
	}
	return s.get(ctx, user, id)
}

// Update changes user's own note id.
func (s *Store) Update(ctx context.Context, user, id int64, in Input) (Note, error) {
	if err := s.check(ctx, s.DB, user, &in); err != nil {
		return Note{}, err
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE shared_notes SET group_id = ?, all_groups = ?, language = ?, text = ?, anonymous = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`, in.GroupID, boolInt(in.AllGroups), in.Language, in.Text, boolInt(in.Anonymous), s.stamp(), id, user)
	if err != nil {
		return Note{}, fmt.Errorf("update note: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Note{}, ErrNotFound
	}
	return s.get(ctx, user, id)
}

// Withdraw deletes user's own note id with its votes, reports and hidden
// mark.
func (s *Store) Withdraw(ctx context.Context, user, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin withdraw: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM shared_notes WHERE id = ? AND user_id = ?`, id, user)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM shared_note_votes WHERE note_id = ?`, id); err != nil {
		return fmt.Errorf("delete votes: %w", err)
	}
	if err := safety.ForgetContent(ctx, tx, KindNote, id); err != nil {
		return err
	}
	return tx.Commit()
}

// visibleSQL is the condition that note n (a table alias) is seen by viewer
// (an SQL expression): its own author always; anyone else when it is not
// hidden and it is server-wide, or both are active members of its group, or
// it is for all the author's groups and both are active members of one group.
// The per-person checks (blocks, permissions) are the caller's.
func visibleSQL(n, viewer string) string {
	return `(` + n + `.user_id = ` + viewer + ` OR (((` + n + `.group_id IS NULL AND ` + n + `.all_groups = 0) OR (` + n + `.all_groups = 1 AND EXISTS (
		SELECT 1 FROM group_members mv JOIN group_members ma ON ma.group_id = mv.group_id
		WHERE mv.user_id = ` + viewer + ` AND mv.status = 'active' AND ma.user_id = ` + n + `.user_id AND ma.status = 'active')) OR (
		EXISTS (SELECT 1 FROM group_members mv WHERE mv.group_id = ` + n + `.group_id AND mv.user_id = ` + viewer + ` AND mv.status = 'active')
		AND EXISTS (SELECT 1 FROM group_members ma WHERE ma.group_id = ` + n + `.group_id AND ma.user_id = ` + n + `.user_id AND ma.status = 'active')))
		AND ` + safety.NotHiddenSQL(KindNote, n+".id") + `))`
}

// selectSQL reads notes as viewer ?1 sees them.
const selectSQL = `SELECT n.id, n.entry_id, n.text, n.language, n.group_id, COALESCE(g.name, ''), n.all_groups, n.anonymous, n.user_id, u.username,
	(SELECT COUNT(*) FROM shared_note_votes v WHERE v.note_id = n.id),
	EXISTS (SELECT 1 FROM shared_note_votes v WHERE v.note_id = n.id AND v.user_id = ?1),
	EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = 'note' AND hc.content_id = n.id),
	n.created_at, n.updated_at
	FROM shared_notes n JOIN users u ON u.id = n.user_id LEFT JOIN user_groups g ON g.id = n.group_id`

func scan(sc interface{ Scan(...any) error }, viewer int64) (Note, error) {
	var n Note
	var group sql.NullInt64
	var groupName, username string
	if err := sc.Scan(&n.ID, &n.EntryID, &n.Text, &n.Language, &group, &groupName, &n.AllGroups, &n.Anonymous, &n.author, &username,
		&n.Votes, &n.Voted, &n.Hidden, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return Note{}, err
	}
	if group.Valid {
		n.Group = &GroupRef{ID: group.Int64, Name: groupName}
	}
	n.Mine = n.author == viewer
	if n.Mine || !n.Anonymous {
		n.Author = &Person{UserID: n.author, Username: username}
	}
	if !n.Mine {
		n.Hidden = false // only seen when not hidden
	}
	return n, nil
}

func (s *Store) get(ctx context.Context, viewer, id int64) (Note, error) {
	n, err := scan(s.DB.QueryRowContext(ctx, selectSQL+` WHERE n.id = ?2 AND `+visibleSQL("n", "?1"), viewer, id), viewer)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, fmt.Errorf("read note: %w", err)
	}
	return n, nil
}

// Get is note id as viewer sees it (ErrNotFound when they do not).
func (s *Store) Get(ctx context.Context, viewer, id int64) (Note, error) {
	return s.get(ctx, viewer, id)
}

// List is the notes on entry viewer sees, keep deciding per other author;
// most votes first, then newest, then the higher id; at most MaxList.
func (s *Store) List(ctx context.Context, viewer, entry int64, keep func(author int64) bool) ([]Note, error) {
	rows, err := s.DB.QueryContext(ctx, selectSQL+` WHERE n.entry_id = ?2 AND `+visibleSQL("n", "?1")+`
		ORDER BY 11 DESC, n.created_at DESC, n.id DESC`, viewer, entry)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		n, err := scan(rows, viewer)
		if err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		if !n.Mine && !keep(n.author) {
			continue
		}
		out = append(out, n)
		if len(out) == MaxList {
			break
		}
	}
	return out, rows.Err()
}

// Vote sets viewer's upvote on note id (on or off): the note's votes and
// whether viewer voted. A note viewer does not see is ErrNotFound; their own
// is ErrInput.
func (s *Store) Vote(ctx context.Context, viewer, id int64, on bool) (int, bool, error) {
	n, err := s.get(ctx, viewer, id)
	if err != nil {
		return 0, false, err
	}
	if n.Mine {
		return 0, false, fmt.Errorf("%w: a note cannot be voted on by its author", ErrInput)
	}
	if on {
		_, err = s.DB.ExecContext(ctx, `INSERT INTO shared_note_votes (note_id, user_id, created_at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, id, viewer, s.stamp())
	} else {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM shared_note_votes WHERE note_id = ? AND user_id = ?`, id, viewer)
	}
	if err != nil {
		return 0, false, fmt.Errorf("vote: %w", err)
	}
	if n, err = s.get(ctx, viewer, id); err != nil {
		return 0, false, err
	}
	return n.Votes, n.Voted, nil
}

// Lookup is the content kind's description of note id for viewer (#329): a
// named group note is moderated by the group's admins too; an anonymous or
// server-wide one by the server administrators only (a group admin's report
// queue names the subject, which would undo the anonymity).
func Lookup(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	var owner int64
	var group sql.NullInt64
	var anon bool
	err := q.QueryRowContext(ctx, `SELECT n.user_id, n.group_id, n.anonymous FROM shared_notes n WHERE n.id = ?2 AND `+visibleSQL("n", "?1"), viewer, id).
		Scan(&owner, &group, &anon)
	if errors.Is(err, sql.ErrNoRows) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	c := safety.Content{Owner: owner, Visible: true}
	if group.Valid && !anon {
		g := group.Int64
		c.GroupID = &g
	}
	return c, nil
}

// MaxForWords caps ForWords.
const MaxForWords = 20

// WordNote is a note on one of the viewer's words, with the word as their
// card writes it.
type WordNote struct {
	Note
	Headword string `json:"headword"`
}

// ForWords is the notes other people shared on the entries of viewer's live
// word cards in workspace (#364, the Shared tab's "Mnemonics for your words"):
// only notes viewer sees (visibleSQL) and keep allows per author, never
// viewer's own; most votes first, then newest, then the higher id; at most
// MaxForWords. A workspace that is not viewer's has no cards of theirs, so it
// lists nothing.
func (s *Store) ForWords(ctx context.Context, viewer, workspace int64, keep func(author int64) bool) ([]WordNote, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT * FROM (`+selectSQL+`
		WHERE n.user_id <> ?1 AND `+visibleSQL("n", "?1")+`
		AND n.entry_id IN (SELECT c.entry_id FROM study_cards c WHERE c.user_id = ?1 AND c.workspace_id = ?2
			AND c.deleted_at IS NULL AND c.entry_kind IS NULL)) x
		ORDER BY 11 DESC, 14 DESC, 1 DESC`, viewer, workspace)
	if err != nil {
		return nil, fmt.Errorf("notes for words: %w", err)
	}
	var list []Note
	for rows.Next() {
		n, err := scan(rows, viewer)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan note: %w", err)
		}
		list = append(list, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []WordNote{}
	for _, n := range list {
		if !keep(n.author) {
			continue
		}
		var head string
		err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(MIN(written), '') FROM study_cards
			WHERE user_id = ? AND workspace_id = ? AND entry_id = ? AND deleted_at IS NULL AND entry_kind IS NULL`,
			viewer, workspace, n.EntryID).Scan(&head)
		if err != nil {
			return nil, fmt.Errorf("notes for words: headword: %w", err)
		}
		out = append(out, WordNote{Note: n, Headword: head})
		if len(out) == MaxForWords {
			break
		}
	}
	return out, nil
}

// ByAuthor is author's named notes (never an anonymous one, never a hidden
// one) that viewer sees, most votes first, then newest, at most limit, and
// how many there are; serverOnly keeps only the server-wide ones (#364
// part 2: a profile's Shared part; the preview has no real viewer). The
// per-person checks (reach, shareNotes) are the caller's.
func (s *Store) ByAuthor(ctx context.Context, viewer, author int64, serverOnly bool, limit int) ([]Note, int, error) {
	where := `n.user_id = ?2 AND n.anonymous = 0 AND ` + safety.NotHiddenSQL(KindNote, "n.id") + ` AND ` + visibleSQL("n", "?1")
	if serverOnly {
		where += ` AND n.group_id IS NULL AND n.all_groups = 0`
	}
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM shared_notes n WHERE `+where, viewer, author).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("notes by author: %w", err)
	}
	rows, err := s.DB.QueryContext(ctx, selectSQL+` WHERE `+where+` ORDER BY 11 DESC, n.created_at DESC, n.id DESC LIMIT ?3`, viewer, author, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("notes by author: %w", err)
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		n, err := scan(rows, viewer)
		if err != nil {
			return nil, 0, fmt.Errorf("scan note: %w", err)
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}
