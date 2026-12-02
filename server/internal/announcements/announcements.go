// Package announcements is the administrators' messages to everyone or to
// groups (#320, docs/contracts/announcements/): the model, its validation,
// who sees what (resolved at read time from active group memberships), the
// per-user dismissal and the email run.
//
// A server announcement (group_id NULL) is written by a server admin for
// everyone or any groups. A group's own announcement is written by one of
// its group admins; its audience is exactly that group and it belongs to the
// group, not to its author.
package announcements

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/auth"
	"qinqin/internal/i18n"
)

// The audiences and severities as the API spells them.
const (
	AudienceAll       = "all"
	AudienceGroups    = "groups"
	SeverityInfo      = "info"
	SeverityImportant = "important"
)

// Limits (characters, counts).
const (
	MaxTitleRunes   = 120
	MaxBodyRunes    = 2000
	MaxTranslations = 8
	MaxGroups       = 50
	MaxServer       = 200 // stored server announcements
	MaxPerGroup     = 50  // stored announcements of one group
	MaxVisible      = 50  // the newest a user's list holds
	MaxPublic       = 10  // on the sign-in page
)

var (
	// ErrNotFound: no such announcement, or not one the caller may reach
	// (the API answers 404 for both).
	ErrNotFound = errors.New("announcement not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("invalid announcement input")
	// ErrLimit: the owner has as many announcements as it may store.
	ErrLimit = errors.New("too many announcements")
)

// NameRef is an id with a name.
type NameRef = auth.NameRef

// Text is one language's title and body.
type Text struct {
	Lang  string `json:"lang"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// Announcement is the full record as its managers see it (a server admin,
// or the group admins of its group).
type Announcement struct {
	ID           int64     `json:"id"`
	Group        *NameRef  `json:"group"` // the owning group; null: the server's
	Audience     string    `json:"audience"`
	Groups       []NameRef `json:"groups"` // the audience's groups ([] for everyone)
	Severity     string    `json:"severity"`
	Lang         string    `json:"lang"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	Translations []Text    `json:"translations"`
	StartsAt     string    `json:"startsAt"`
	EndsAt       *string   `json:"endsAt"`
	Email        bool      `json:"email"`
	MailDone     bool      `json:"mailDone"`
	Author       *NameRef  `json:"author"` // null once the author's account is gone
	CreatedAt    string    `json:"createdAt"`
	UpdatedAt    string    `json:"updatedAt"`
}

// Item is an announcement as a reader sees it: never the author.
type Item struct {
	ID           int64    `json:"id"`
	Group        *NameRef `json:"group"` // the group it comes from; null: the server
	Severity     string   `json:"severity"`
	Lang         string   `json:"lang"`
	Title        string   `json:"title"`
	Body         string   `json:"body"`
	Translations []Text   `json:"translations"`
	StartsAt     string   `json:"startsAt"`
	EndsAt       *string  `json:"endsAt"`
	Active       bool     `json:"active"`
	Dismissed    bool     `json:"dismissed"`
}

// PublicItem is an announcement on the sign-in page.
type PublicItem struct {
	ID           int64   `json:"id"`
	Severity     string  `json:"severity"`
	Lang         string  `json:"lang"`
	Title        string  `json:"title"`
	Body         string  `json:"body"`
	Translations []Text  `json:"translations"`
	StartsAt     string  `json:"startsAt"`
	EndsAt       *string `json:"endsAt"`
}

// Input is a new announcement. A group's own ignores Audience and GroupIDs
// (they must be empty or match) and may not ask for email.
type Input struct {
	Audience     string  `json:"audience"`
	GroupIDs     []int64 `json:"groupIds"`
	Severity     string  `json:"severity"`
	Lang         string  `json:"lang"`
	Title        string  `json:"title"`
	Body         string  `json:"body"`
	Translations []Text  `json:"translations"`
	StartsAt     *string `json:"startsAt"`
	EndsAt       *string `json:"endsAt"`
	Email        bool    `json:"email"`
}

// Patch is a change; nil fields stay. EndsAt "" removes the end.
type Patch struct {
	Audience     *string  `json:"audience"`
	GroupIDs     *[]int64 `json:"groupIds"`
	Severity     *string  `json:"severity"`
	Lang         *string  `json:"lang"`
	Title        *string  `json:"title"`
	Body         *string  `json:"body"`
	Translations *[]Text  `json:"translations"`
	StartsAt     *string  `json:"startsAt"`
	EndsAt       *string  `json:"endsAt"`
	Email        *bool    `json:"email"`
}

// Scope is who manages: the server admin (every announcement) or the group
// admins of one group (its own only).
type Scope struct{ GroupID int64 }

// ServerScope is the server admin's.
var ServerScope = Scope{}

// GroupScope is the group admins' of groupID.
func GroupScope(groupID int64) Scope { return Scope{GroupID: groupID} }

func (sc Scope) server() bool { return sc.GroupID == 0 }

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type execer interface {
	queryer
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Store changes and reads the announcements of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) clock() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Stamp formats t as stored: RFC 3339 UTC to the second (text-comparable).
func Stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInput}, a...)...)
}

// CleanTitle trims and checks a title.
func CleanTitle(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n == 0 || n > MaxTitleRunes {
		return "", bad("the title must be 1 to %d characters", MaxTitleRunes)
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
		return "", bad("the title holds a control character")
	}
	return s, nil
}

// CleanBody trims and checks a body: plain text, line breaks and tabs
// allowed (CR LF becomes LF), no other control characters.
func CleanBody(s string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	if n := utf8.RuneCountInString(s); n == 0 || n > MaxBodyRunes {
		return "", bad("the text must be 1 to %d characters", MaxBodyRunes)
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) {
		return "", bad("the text holds a control character")
	}
	return s, nil
}

func cleanLang(l string) (string, error) {
	if l == "" || !i18n.IsLanguageSetting(l) {
		return "", bad("the language must be a language tag such as en or zh-Hant")
	}
	return l, nil
}

// cleanTime parses an RFC 3339 time.
func cleanTime(what, v string) (string, error) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(v))
	if err != nil {
		return "", bad("%s must be an RFC 3339 time", what)
	}
	return Stamp(t), nil
}

// state is a stored announcement's editable values.
type state struct {
	groupID      int64 // 0: the server's
	audience     string
	groupIDs     []int64
	severity     string
	lang         string
	title, body  string
	translations []Text
	startsAt     string
	endsAt       *string
	email        bool
}

func (st *state) check(ctx context.Context, q queryer, mailOK bool) error {
	var err error
	if st.title, err = CleanTitle(st.title); err != nil {
		return err
	}
	if st.body, err = CleanBody(st.body); err != nil {
		return err
	}
	if st.lang, err = cleanLang(st.lang); err != nil {
		return err
	}
	if st.severity != SeverityInfo && st.severity != SeverityImportant {
		return bad("the importance must be info or important")
	}
	if len(st.translations) > MaxTranslations {
		return bad("at most %d translations", MaxTranslations)
	}
	seen := map[string]bool{st.lang: true}
	for i, tr := range st.translations {
		if tr.Lang, err = cleanLang(tr.Lang); err != nil {
			return err
		}
		if seen[tr.Lang] {
			return bad("one text per language")
		}
		seen[tr.Lang] = true
		if tr.Title, err = CleanTitle(tr.Title); err != nil {
			return err
		}
		if tr.Body, err = CleanBody(tr.Body); err != nil {
			return err
		}
		st.translations[i] = tr
	}
	if st.endsAt != nil && *st.endsAt <= st.startsAt {
		return bad("the end must be after the start")
	}
	if st.groupID != 0 {
		if st.audience != AudienceGroups || len(st.groupIDs) != 1 || st.groupIDs[0] != st.groupID {
			return bad("a group's announcement goes to that group only")
		}
		if st.email {
			return bad("only the server's announcements can be emailed")
		}
		return nil
	}
	if st.email && !mailOK {
		return bad("email cannot be asked for here")
	}
	switch st.audience {
	case AudienceAll:
		if len(st.groupIDs) != 0 {
			return bad("an announcement to everyone names no groups")
		}
	case AudienceGroups:
		ids := slices.Clone(st.groupIDs)
		slices.Sort(ids)
		ids = slices.Compact(ids)
		if len(ids) == 0 || len(ids) > MaxGroups {
			return bad("name 1 to %d groups", MaxGroups)
		}
		for _, id := range ids {
			var one int
			if err := q.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, id).Scan(&one); errors.Is(err, sql.ErrNoRows) {
				return bad("no group with id %d", id)
			} else if err != nil {
				return fmt.Errorf("read group: %w", err)
			}
		}
		st.groupIDs = ids
	default:
		return bad("the audience must be all or groups")
	}
	return nil
}

func audit(ctx context.Context, ex execer, action string, actorID, id, groupID int64) error {
	d := map[string]any{"announcementId": id}
	if groupID != 0 {
		d["groupId"] = groupID
	}
	return auth.Audit(ctx, ex, auth.AuditEvent{Action: action, ActorID: actorID, Detail: d})
}

// Create stores a new announcement in sc. Email may only be asked for in
// the server scope, and the API checks that mail is configured first.
func (s *Store) Create(ctx context.Context, actorID int64, sc Scope, in Input) (Announcement, error) {
	now := Stamp(s.clock())
	st := state{groupID: sc.GroupID, audience: in.Audience, groupIDs: in.GroupIDs, severity: in.Severity, lang: in.Lang,
		title: in.Title, body: in.Body, translations: slices.Clone(in.Translations), startsAt: now, email: in.Email}
	if !sc.server() {
		st.audience, st.groupIDs = AudienceGroups, []int64{sc.GroupID}
		if (in.Audience != "" && in.Audience != AudienceGroups) || (len(in.GroupIDs) > 0 && !slices.Equal(in.GroupIDs, []int64{sc.GroupID})) {
			return Announcement{}, bad("a group's announcement goes to that group only")
		}
	}
	if in.StartsAt != nil && strings.TrimSpace(*in.StartsAt) != "" {
		t, err := cleanTime("the start", *in.StartsAt)
		if err != nil {
			return Announcement{}, err
		}
		st.startsAt = t
	}
	if in.EndsAt != nil && strings.TrimSpace(*in.EndsAt) != "" {
		t, err := cleanTime("the end", *in.EndsAt)
		if err != nil {
			return Announcement{}, err
		}
		st.endsAt = &t
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Announcement{}, fmt.Errorf("begin create announcement: %w", err)
	}
	defer tx.Rollback()
	if err := st.check(ctx, tx, sc.server()); err != nil {
		return Announcement{}, err
	}
	var n int
	limit := MaxServer
	if sc.server() {
		err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM announcements WHERE group_id IS NULL`).Scan(&n)
	} else {
		limit = MaxPerGroup
		err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM announcements WHERE group_id = ?`, sc.GroupID).Scan(&n)
	}
	if err != nil {
		return Announcement{}, fmt.Errorf("count announcements: %w", err)
	}
	if n >= limit {
		return Announcement{}, ErrLimit
	}
	var group any
	if !sc.server() {
		group = sc.GroupID
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO announcements (group_id, audience, severity, lang, title, body, starts_at, ends_at, email, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		group, st.audience, st.severity, st.lang, st.title, st.body, st.startsAt, st.endsAt, st.email, actorID, now, now)
	if err != nil {
		return Announcement{}, fmt.Errorf("insert announcement: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := writeParts(ctx, tx, id, st); err != nil {
		return Announcement{}, err
	}
	if err := audit(ctx, tx, "announcement_created", actorID, id, sc.GroupID); err != nil {
		return Announcement{}, err
	}
	if err := tx.Commit(); err != nil {
		return Announcement{}, fmt.Errorf("commit announcement: %w", err)
	}
	return s.Get(ctx, sc, id)
}

// writeParts replaces the translations and the audience's groups.
func writeParts(ctx context.Context, tx *sql.Tx, id int64, st state) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM announcement_texts WHERE announcement_id = ?`, id); err != nil {
		return fmt.Errorf("clear translations: %w", err)
	}
	for _, tr := range st.translations {
		if _, err := tx.ExecContext(ctx, `INSERT INTO announcement_texts (announcement_id, lang, title, body) VALUES (?, ?, ?, ?)`, id, tr.Lang, tr.Title, tr.Body); err != nil {
			return fmt.Errorf("insert translation: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM announcement_groups WHERE announcement_id = ?`, id); err != nil {
		return fmt.Errorf("clear audience: %w", err)
	}
	if st.audience == AudienceGroups {
		for _, g := range st.groupIDs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO announcement_groups (announcement_id, group_id) VALUES (?, ?)`, id, g); err != nil {
				return fmt.Errorf("insert audience: %w", err)
			}
		}
	}
	return nil
}

// owned reads the editable state of id if sc may manage it (ErrNotFound).
func owned(ctx context.Context, q queryer, sc Scope, id int64) (state, error) {
	var st state
	var group sql.NullInt64
	var ends sql.NullString
	err := q.QueryRowContext(ctx, `SELECT group_id, audience, severity, lang, title, body, starts_at, ends_at, email FROM announcements WHERE id = ?`, id).
		Scan(&group, &st.audience, &st.severity, &st.lang, &st.title, &st.body, &st.startsAt, &ends, &st.email)
	if errors.Is(err, sql.ErrNoRows) {
		return st, ErrNotFound
	}
	if err != nil {
		return st, fmt.Errorf("read announcement: %w", err)
	}
	st.groupID = group.Int64
	if !sc.server() && st.groupID != sc.GroupID {
		return st, ErrNotFound
	}
	if ends.Valid {
		st.endsAt = &ends.String
	}
	if st.translations, err = translations(ctx, q, id); err != nil {
		return st, err
	}
	rows, err := q.QueryContext(ctx, `SELECT group_id FROM announcement_groups WHERE announcement_id = ? ORDER BY group_id`, id)
	if err != nil {
		return st, fmt.Errorf("read audience: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var g int64
		if err := rows.Scan(&g); err != nil {
			return st, err
		}
		st.groupIDs = append(st.groupIDs, g)
	}
	return st, rows.Err()
}

// Update applies p to id in sc.
func (s *Store) Update(ctx context.Context, actorID int64, sc Scope, id int64, p Patch) (Announcement, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Announcement{}, fmt.Errorf("begin update announcement: %w", err)
	}
	defer tx.Rollback()
	st, err := owned(ctx, tx, sc, id)
	if err != nil {
		return Announcement{}, err
	}
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&st.audience, p.Audience)
	set(&st.severity, p.Severity)
	set(&st.lang, p.Lang)
	set(&st.title, p.Title)
	set(&st.body, p.Body)
	if p.GroupIDs != nil {
		st.groupIDs = slices.Clone(*p.GroupIDs)
	}
	if p.Audience != nil && *p.Audience == AudienceAll && p.GroupIDs == nil {
		st.groupIDs = nil
	}
	if p.Translations != nil {
		st.translations = slices.Clone(*p.Translations)
	}
	if p.StartsAt != nil {
		if st.startsAt, err = cleanTime("the start", *p.StartsAt); err != nil {
			return Announcement{}, err
		}
	}
	if p.EndsAt != nil {
		if strings.TrimSpace(*p.EndsAt) == "" {
			st.endsAt = nil
		} else {
			t, err := cleanTime("the end", *p.EndsAt)
			if err != nil {
				return Announcement{}, err
			}
			st.endsAt = &t
		}
	}
	if p.Email != nil {
		st.email = *p.Email
	}
	// Turning email on (again) continues the run from its cursor; the API
	// checks that mail is configured first.
	if err := st.check(ctx, tx, sc.server()); err != nil {
		return Announcement{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE announcements SET audience = ?, severity = ?, lang = ?, title = ?, body = ?, starts_at = ?, ends_at = ?, email = ?, updated_at = ?
		WHERE id = ?`, st.audience, st.severity, st.lang, st.title, st.body, st.startsAt, st.endsAt, st.email, Stamp(s.clock()), id); err != nil {
		return Announcement{}, fmt.Errorf("update announcement: %w", err)
	}
	if err := writeParts(ctx, tx, id, st); err != nil {
		return Announcement{}, err
	}
	if err := audit(ctx, tx, "announcement_updated", actorID, id, st.groupID); err != nil {
		return Announcement{}, err
	}
	if err := tx.Commit(); err != nil {
		return Announcement{}, fmt.Errorf("commit announcement: %w", err)
	}
	return s.Get(ctx, sc, id)
}

// deleteRows removes an announcement and everything hanging on it.
func deleteRows(ctx context.Context, ex execer, id int64) error {
	for _, q := range []string{
		`DELETE FROM announcement_texts WHERE announcement_id = ?`,
		`DELETE FROM announcement_groups WHERE announcement_id = ?`,
		`DELETE FROM announcement_dismissals WHERE announcement_id = ?`,
		`DELETE FROM announcements WHERE id = ?`,
	} {
		if _, err := ex.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete announcement: %w", err)
		}
	}
	return nil
}

// Delete removes id (in sc) with its translations, audience and
// dismissals.
func (s *Store) Delete(ctx context.Context, actorID int64, sc Scope, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete announcement: %w", err)
	}
	defer tx.Rollback()
	st, err := owned(ctx, tx, sc, id)
	if err != nil {
		return err
	}
	if err := deleteRows(ctx, tx, id); err != nil {
		return err
	}
	if err := audit(ctx, tx, "announcement_deleted", actorID, id, st.groupID); err != nil {
		return err
	}
	return tx.Commit()
}

// ForgetGroup runs inside a group's deletion: the group leaves every
// audience, and an announcement left without groups (the group's own, or a
// server announcement to that group only) is deleted, never widened to
// everyone.
func ForgetGroup(ctx context.Context, tx *sql.Tx, groupID int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM announcement_groups WHERE group_id = ?`, groupID); err != nil {
		return fmt.Errorf("forget group audience: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM announcements a WHERE a.group_id = ?1 OR (a.audience = 'groups'
		AND NOT EXISTS (SELECT 1 FROM announcement_groups g WHERE g.announcement_id = a.id))`, groupID)
	if err != nil {
		return fmt.Errorf("find orphaned announcements: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if err := deleteRows(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

func translations(ctx context.Context, q queryer, id int64) ([]Text, error) {
	rows, err := q.QueryContext(ctx, `SELECT lang, title, body FROM announcement_texts WHERE announcement_id = ? ORDER BY lang`, id)
	if err != nil {
		return nil, fmt.Errorf("read translations: %w", err)
	}
	defer rows.Close()
	out := []Text{}
	for rows.Next() {
		var t Text
		if err := rows.Scan(&t.Lang, &t.Title, &t.Body); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

const fullColumns = `a.id, a.group_id, og.name, a.audience, a.severity, a.lang, a.title, a.body, a.starts_at, a.ends_at,
	a.email, a.mail_done_at IS NOT NULL, a.created_by, u.username, a.created_at, a.updated_at
	FROM announcements a LEFT JOIN user_groups og ON og.id = a.group_id LEFT JOIN users u ON u.id = a.created_by`

func scanFull(ctx context.Context, q queryer, sc interface{ Scan(...any) error }) (Announcement, error) {
	var a Announcement
	var group, author sql.NullInt64
	var groupName, authorName, ends sql.NullString
	if err := sc.Scan(&a.ID, &group, &groupName, &a.Audience, &a.Severity, &a.Lang, &a.Title, &a.Body, &a.StartsAt, &ends,
		&a.Email, &a.MailDone, &author, &authorName, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return a, err
	}
	if group.Valid {
		a.Group = &NameRef{ID: group.Int64, Name: groupName.String}
	}
	if author.Valid && authorName.Valid {
		a.Author = &NameRef{ID: author.Int64, Name: authorName.String}
	}
	if ends.Valid {
		a.EndsAt = &ends.String
	}
	return a, nil
}

// fill adds the translations and the audience's groups.
func fill(ctx context.Context, q queryer, a *Announcement) error {
	var err error
	if a.Translations, err = translations(ctx, q, a.ID); err != nil {
		return err
	}
	rows, err := q.QueryContext(ctx, `SELECT g.id, g.name FROM announcement_groups ag JOIN user_groups g ON g.id = ag.group_id WHERE ag.announcement_id = ? ORDER BY g.name_norm`, a.ID)
	if err != nil {
		return fmt.Errorf("read audience: %w", err)
	}
	defer rows.Close()
	a.Groups = []NameRef{}
	for rows.Next() {
		var g NameRef
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return err
		}
		a.Groups = append(a.Groups, g)
	}
	return rows.Err()
}

// Get returns id if sc may manage it (ErrNotFound).
func (s *Store) Get(ctx context.Context, sc Scope, id int64) (Announcement, error) {
	q := `SELECT ` + fullColumns + ` WHERE a.id = ?`
	args := []any{id}
	if !sc.server() {
		q += ` AND a.group_id = ?`
		args = append(args, sc.GroupID)
	}
	a, err := scanFull(ctx, s.DB, s.DB.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("read announcement: %w", err)
	}
	return a, fill(ctx, s.DB, &a)
}

// List returns what sc manages, newest start first: every announcement for
// the server admin, the group's own for its group admins.
func (s *Store) List(ctx context.Context, sc Scope) ([]Announcement, error) {
	q := `SELECT ` + fullColumns
	var args []any
	if !sc.server() {
		q += ` WHERE a.group_id = ?`
		args = append(args, sc.GroupID)
	}
	q += ` ORDER BY a.starts_at DESC, a.id DESC`
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list announcements: %w", err)
	}
	out := []Announcement{}
	for rows.Next() {
		a, err := scanFull(ctx, s.DB, rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := fill(ctx, s.DB, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// seesSQL is the audience rule, resolved now: everyone, or an active
// member of one of the audience's groups (?2 is the user's id).
const seesSQL = `(a.audience = 'all' OR EXISTS (SELECT 1 FROM announcement_groups ag
	JOIN group_members m ON m.group_id = ag.group_id AND m.status = 'active'
	WHERE ag.announcement_id = a.id AND m.user_id = ?2))`

// Visible lists what userID sees at now: started announcements of their
// audience (current and past, newest start first, at most MaxVisible),
// each with whether it is active and whether the user dismissed it.
func Visible(ctx context.Context, q queryer, userID int64, now time.Time) ([]Item, error) {
	t := Stamp(now)
	rows, err := q.QueryContext(ctx, `
		SELECT a.id, a.group_id, og.name, a.severity, a.lang, a.title, a.body, a.starts_at, a.ends_at,
		       a.ends_at IS NULL OR a.ends_at > ?1,
		       EXISTS (SELECT 1 FROM announcement_dismissals d WHERE d.announcement_id = a.id AND d.user_id = ?2)
		FROM announcements a LEFT JOIN user_groups og ON og.id = a.group_id
		WHERE a.starts_at <= ?1 AND `+seesSQL+`
		ORDER BY a.starts_at DESC, a.id DESC LIMIT ?3`, t, userID, MaxVisible)
	if err != nil {
		return nil, fmt.Errorf("list visible announcements: %w", err)
	}
	out := []Item{}
	for rows.Next() {
		var it Item
		var group sql.NullInt64
		var groupName, ends sql.NullString
		if err := rows.Scan(&it.ID, &group, &groupName, &it.Severity, &it.Lang, &it.Title, &it.Body, &it.StartsAt, &ends, &it.Active, &it.Dismissed); err != nil {
			rows.Close()
			return nil, err
		}
		if group.Valid {
			it.Group = &NameRef{ID: group.Int64, Name: groupName.String}
		}
		if ends.Valid {
			it.EndsAt = &ends.String
		}
		out = append(out, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Translations, err = translations(ctx, q, out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Public lists the sign-in page's announcements at now: active, important
// and to everyone (a group's never reaches someone signed out).
func Public(ctx context.Context, q queryer, now time.Time) ([]PublicItem, error) {
	t := Stamp(now)
	rows, err := q.QueryContext(ctx, `
		SELECT id, severity, lang, title, body, starts_at, ends_at FROM announcements
		WHERE audience = 'all' AND group_id IS NULL AND severity = 'important' AND starts_at <= ?1 AND (ends_at IS NULL OR ends_at > ?1)
		ORDER BY starts_at DESC, id DESC LIMIT ?2`, t, MaxPublic)
	if err != nil {
		return nil, fmt.Errorf("list public announcements: %w", err)
	}
	out := []PublicItem{}
	for rows.Next() {
		var it PublicItem
		var ends sql.NullString
		if err := rows.Scan(&it.ID, &it.Severity, &it.Lang, &it.Title, &it.Body, &it.StartsAt, &ends); err != nil {
			rows.Close()
			return nil, err
		}
		if ends.Valid {
			it.EndsAt = &ends.String
		}
		out = append(out, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Translations, err = translations(ctx, q, out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Dismiss records that userID closed the banner of id. An announcement the
// user does not see now (another group's, not started, unknown) is
// ErrNotFound; dismissing again is a no-op.
func (s *Store) Dismiss(ctx context.Context, userID, id int64) error {
	now := Stamp(s.clock())
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO announcement_dismissals (announcement_id, user_id, dismissed_at)
		SELECT a.id, ?2, ?3 FROM announcements a WHERE a.id = ?1 AND a.starts_at <= ?3 AND `+seesSQL+`
		ON CONFLICT (announcement_id, user_id) DO NOTHING`, id, userID, now)
	if err != nil {
		return fmt.Errorf("dismiss announcement: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	var one int
	err = s.DB.QueryRowContext(ctx, `SELECT 1 FROM announcement_dismissals WHERE announcement_id = ? AND user_id = ?`, id, userID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// Pick chooses the text for an interface language: the translation or the
// main text whose tag the language falls back to (zh-Hant-TW, zh-Hant, zh),
// else the main text.
func Pick(lang, title, body string, tr []Text, want string) Text {
	main := Text{Lang: lang, Title: title, Body: body}
	for tag := want; tag != ""; {
		if strings.EqualFold(tag, lang) {
			return main
		}
		for _, t := range tr {
			if strings.EqualFold(tag, t.Lang) {
				return t
			}
		}
		i := strings.LastIndexByte(tag, '-')
		if i < 0 {
			break
		}
		tag = tag[:i]
	}
	return main
}
