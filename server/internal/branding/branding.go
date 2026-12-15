// Package branding is the server's own look and its legal pages (#339,
// docs/contracts/branding/): the name, accent colour and logo an
// administrator gives the server, the terms of use, privacy policy and
// imprint they write in Markdown (one text per interface language), and the
// record of who accepted which version of the terms.
//
// qinqin's own name and licence notices stay where they are (the About and
// Sources pages): the branding is shown next to them, never instead.
package branding

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
	"qinqin/internal/i18n"
)

// The legal pages, in the order a client lists them.
const (
	KindTerms   = "terms"
	KindPrivacy = "privacy"
	KindImprint = "imprint"
)

// Kinds lists the legal pages.
var Kinds = []string{KindTerms, KindPrivacy, KindImprint}

// Limits (characters, counts).
const (
	MaxNameRunes    = 60
	MaxBodyRunes    = 50_000
	MaxTranslations = 8
)

var (
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("invalid branding input")
	// ErrNotFound: no such legal page, or one with no text.
	ErrNotFound = errors.New("legal page not found")
	// ErrNoTerms: acceptance cannot be required while there are no terms,
	// and the terms cannot be removed while it is.
	ErrNoTerms = errors.New("no terms of use")
	// ErrVersion: the version accepted is not the current one.
	ErrVersion = errors.New("not the current terms")
	// ErrNotRequired: there is nothing to accept.
	ErrNotRequired = errors.New("terms not required")
)

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInput}, a...)...)
}

// Branding is the server's look and the state of its legal pages, as
// everyone may read it (GET /api/branding).
type Branding struct {
	// Name is the server's own name; "" for none (the client shows qinqin).
	Name string `json:"name"`
	// AccentColor is "#rrggbb" (lower case), "" for none.
	AccentColor string `json:"accentColor"`
	// LogoURL is the logo's address, which changes with the logo; null for none.
	LogoURL *string `json:"logoUrl"`
	// Pages are the legal pages that have a text, in the order of Kinds.
	Pages []string `json:"pages"`
	// TermsRequired: an account must accept the current terms to use the server.
	TermsRequired bool `json:"termsRequired"`
	// TermsVersion is the published version of the terms; 0 when never published.
	TermsVersion int `json:"termsVersion"`
}

// LogoPath is the address of the logo; ?v= names the picture, so a client
// may keep it as long as it likes.
const LogoPath = "/api/branding/logo"

// Load reads the branding.
func Load(ctx context.Context, q dbx.Querier) (Branding, error) {
	var b Branding
	var hash string
	var required int
	err := q.QueryRowContext(ctx, `SELECT name, accent_color, logo_hash, terms_required, terms_version FROM branding WHERE id = 1`).
		Scan(&b.Name, &b.AccentColor, &hash, &required, &b.TermsVersion)
	if err != nil {
		return Branding{}, fmt.Errorf("read branding: %w", err)
	}
	b.TermsRequired = required != 0
	if hash != "" {
		u := LogoPath + "?v=" + hash
		b.LogoURL = &u
	}
	rows, err := q.QueryContext(ctx, `SELECT DISTINCT kind FROM legal_pages`)
	if err != nil {
		return Branding{}, fmt.Errorf("read legal pages: %w", err)
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return Branding{}, err
		}
		have[k] = true
	}
	if err := rows.Err(); err != nil {
		return Branding{}, err
	}
	b.Pages = []string{}
	for _, k := range Kinds {
		if have[k] {
			b.Pages = append(b.Pages, k)
		}
	}
	return b, nil
}

// Name is the server's own name, "" for none (the mails name the site by it).
func Name(ctx context.Context, q dbx.Querier) (string, error) {
	var name string
	if err := q.QueryRowContext(ctx, `SELECT name FROM branding WHERE id = 1`).Scan(&name); err != nil {
		return "", fmt.Errorf("read branding name: %w", err)
	}
	return name, nil
}

// Patch is an administrator's change; a nil member is kept.
type Patch struct {
	Name          *string
	AccentColor   *string
	TermsRequired *bool
}

var accentPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// CleanName trims a name and checks it: at most MaxNameRunes characters, no
// control character, no line break.
func CleanName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if !utf8.ValidString(v) || strings.ContainsFunc(v, unicode.IsControl) {
		return "", bad("the name holds a control character")
	}
	if utf8.RuneCountInString(v) > MaxNameRunes {
		return "", bad("the name must be at most %d characters", MaxNameRunes)
	}
	return v, nil
}

// CleanAccent lower-cases an accent colour and checks it: "" or #rrggbb.
func CleanAccent(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v != "" && !accentPattern.MatchString(v) {
		return "", bad("the accent colour must be #rrggbb")
	}
	return v, nil
}

// Actor is who changes the branding (auth_audit's actor).
type Actor struct{ ID int64 }

// Update applies p and writes one audit row per changed member
// (branding_changed with field). Turning the terms on needs published terms
// (ErrNoTerms).
func Update(ctx context.Context, db *sql.DB, actor Actor, p Patch, now time.Time) (Branding, error) {
	if p.Name != nil {
		v, err := CleanName(*p.Name)
		if err != nil {
			return Branding{}, err
		}
		p.Name = &v
	}
	if p.AccentColor != nil {
		v, err := CleanAccent(*p.AccentColor)
		if err != nil {
			return Branding{}, err
		}
		p.AccentColor = &v
	}
	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		return Branding{}, err
	}
	defer tx.Rollback()
	cur, err := Load(ctx, tx)
	if err != nil {
		return Branding{}, err
	}
	type change struct {
		field, column string
		value         any
		enabled       *bool
	}
	var changes []change
	if p.Name != nil && *p.Name != cur.Name {
		changes = append(changes, change{"name", "name", *p.Name, nil})
	}
	if p.AccentColor != nil && *p.AccentColor != cur.AccentColor {
		changes = append(changes, change{"accentColor", "accent_color", *p.AccentColor, nil})
	}
	if p.TermsRequired != nil && *p.TermsRequired != cur.TermsRequired {
		if *p.TermsRequired && (cur.TermsVersion == 0 || !slices.Contains(cur.Pages, KindTerms)) {
			return Branding{}, ErrNoTerms
		}
		changes = append(changes, change{"termsRequired", "terms_required", boolInt(*p.TermsRequired), p.TermsRequired})
	}
	if len(changes) == 0 {
		return cur, nil
	}
	stamp := now.UTC().Format(time.RFC3339)
	for _, c := range changes {
		// The column names are this function's own constants.
		if _, err := tx.ExecContext(ctx, `UPDATE branding SET `+c.column+` = ?, updated_at = ? WHERE id = 1`, c.value, stamp); err != nil {
			return Branding{}, fmt.Errorf("write branding: %w", err)
		}
		detail := map[string]any{"field": c.field}
		if c.enabled != nil {
			detail["enabled"] = *c.enabled
		}
		if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "branding_changed", ActorID: actor.ID, Detail: detail}); err != nil {
			return Branding{}, err
		}
	}
	next, err := Load(ctx, tx)
	if err != nil {
		return Branding{}, err
	}
	return next, tx.Commit()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Text is one language's version of a legal page.
type Text struct {
	Lang string `json:"lang"`
	Body string `json:"body"`
}

// PageSet is a legal page with all its languages, as its administrator edits it.
type PageSet struct {
	Kind         string `json:"kind"`
	Translations []Text `json:"translations"`
	// UpdatedAt is the newest save of any of its languages; null for a page with no text.
	UpdatedAt *string `json:"updatedAt"`
	// Version is the published version of the terms (terms only; 0 otherwise).
	Version int `json:"version"`
}

// Pages reads every legal page with all its languages, in the order of Kinds.
func Pages(ctx context.Context, q dbx.Querier) ([]PageSet, error) {
	b, err := Load(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]PageSet, 0, len(Kinds))
	for _, k := range Kinds {
		set, err := pageSet(ctx, q, k)
		if err != nil {
			return nil, err
		}
		if k == KindTerms {
			set.Version = b.TermsVersion
		}
		out = append(out, set)
	}
	return out, nil
}

func pageSet(ctx context.Context, q dbx.Querier, kind string) (PageSet, error) {
	set := PageSet{Kind: kind, Translations: []Text{}}
	rows, err := q.QueryContext(ctx, `SELECT lang, body, updated_at FROM legal_pages WHERE kind = ? ORDER BY lang`, kind)
	if err != nil {
		return PageSet{}, fmt.Errorf("read legal page: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var t Text
		var at string
		if err := rows.Scan(&t.Lang, &t.Body, &at); err != nil {
			return PageSet{}, err
		}
		set.Translations = append(set.Translations, t)
		if set.UpdatedAt == nil || at > *set.UpdatedAt {
			set.UpdatedAt = &at
		}
	}
	return set, rows.Err()
}

// ValidKind reports whether kind names a legal page.
func ValidKind(kind string) bool { return slices.Contains(Kinds, kind) }

// cleanBody folds CRLF to LF, trims the ends and checks the text: 1 to
// MaxBodyRunes characters, no control character but line breaks and tabs.
func cleanBody(s string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	if s == "" || utf8.RuneCountInString(s) > MaxBodyRunes {
		return "", bad("the text must be 1 to %d characters", MaxBodyRunes)
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) {
		return "", bad("the text holds a control character")
	}
	return s, nil
}

// CleanTexts checks a page's languages: at most MaxTranslations, each a
// language tag (en, zh-Hant) once, each text cleaned. An empty list removes
// the page.
func CleanTexts(texts []Text) ([]Text, error) {
	if len(texts) > MaxTranslations {
		return nil, bad("a page has at most %d languages", MaxTranslations)
	}
	out := make([]Text, 0, len(texts))
	seen := map[string]bool{}
	for _, t := range texts {
		if t.Lang == "" || !i18n.IsLanguageSetting(t.Lang) {
			return nil, bad("the language must be a language tag such as en or zh-Hant")
		}
		if seen[strings.ToLower(t.Lang)] {
			return nil, bad("the language %s is there twice", t.Lang)
		}
		seen[strings.ToLower(t.Lang)] = true
		body, err := cleanBody(t.Body)
		if err != nil {
			return nil, err
		}
		out = append(out, Text{Lang: t.Lang, Body: body})
	}
	return out, nil
}

// SavePage replaces a legal page's languages and writes legal_page_changed.
// The terms' first text publishes version 1, and a text after the terms
// were removed the next one; newVersion publishes the next one too
// (everyone accepts it again while acceptance is required). Removing
// the terms while acceptance is required is ErrNoTerms.
func SavePage(ctx context.Context, db *sql.DB, actor Actor, kind string, texts []Text, newVersion bool, now time.Time) (PageSet, error) {
	if !ValidKind(kind) {
		return PageSet{}, ErrNotFound
	}
	texts, err := CleanTexts(texts)
	if err != nil {
		return PageSet{}, err
	}
	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		return PageSet{}, err
	}
	defer tx.Rollback()
	b, err := Load(ctx, tx)
	if err != nil {
		return PageSet{}, err
	}
	version := b.TermsVersion
	if kind == KindTerms {
		switch {
		case len(texts) == 0 && b.TermsRequired:
			return PageSet{}, ErrNoTerms
		case len(texts) > 0 && (newVersion || !slices.Contains(b.Pages, KindTerms)):
			// A new version, or terms where there were none: whatever was
			// accepted before is not this text.
			version++
		}
	}
	stamp := now.UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, `DELETE FROM legal_pages WHERE kind = ?`, kind); err != nil {
		return PageSet{}, fmt.Errorf("write legal page: %w", err)
	}
	for _, t := range texts {
		if _, err := tx.ExecContext(ctx, `INSERT INTO legal_pages (kind, lang, body, updated_at) VALUES (?, ?, ?, ?)`, kind, t.Lang, t.Body, stamp); err != nil {
			return PageSet{}, fmt.Errorf("write legal page: %w", err)
		}
	}
	detail := map[string]any{"kind": kind, "count": len(texts)}
	if kind == KindTerms {
		if _, err := tx.ExecContext(ctx, `UPDATE branding SET terms_version = ?, updated_at = ? WHERE id = 1`, version, stamp); err != nil {
			return PageSet{}, fmt.Errorf("write terms version: %w", err)
		}
		detail["termsVersion"] = version
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "legal_page_changed", ActorID: actor.ID, Detail: detail}); err != nil {
		return PageSet{}, err
	}
	set, err := pageSet(ctx, tx, kind)
	if err != nil {
		return PageSet{}, err
	}
	if kind == KindTerms {
		set.Version = version
	}
	return set, tx.Commit()
}

// Page is one legal page in one language, as everyone may read it.
type Page struct {
	Kind string `json:"kind"`
	// Lang is the language of Body: the one asked for, else its base
	// language, else English, else the first there is.
	Lang      string   `json:"lang"`
	Body      string   `json:"body"` // Markdown; a client renders it without HTML
	UpdatedAt string   `json:"updatedAt"`
	Langs     []string `json:"langs"`   // every language the page has
	Version   int      `json:"version"` // the terms' version (terms only; 0 otherwise)
}

// ReadPage reads a legal page in the language closest to lang.
func ReadPage(ctx context.Context, q dbx.Querier, kind, lang string) (Page, error) {
	if !ValidKind(kind) {
		return Page{}, ErrNotFound
	}
	// The version is read before the text: a new version published between
	// the two reads then pairs the new text with the old version, which the
	// acceptance refuses (terms_changed), never the old text with the new one.
	var version int
	if kind == KindTerms {
		if err := q.QueryRowContext(ctx, `SELECT COALESCE((SELECT terms_version FROM branding WHERE id = 1), 0)`).Scan(&version); err != nil {
			return Page{}, err
		}
	}
	set, err := pageSet(ctx, q, kind)
	if err != nil {
		return Page{}, err
	}
	if len(set.Translations) == 0 {
		return Page{}, ErrNotFound
	}
	t := pick(set.Translations, lang)
	p := Page{Kind: kind, Lang: t.Lang, Body: t.Body, UpdatedAt: *set.UpdatedAt, Langs: make([]string, 0, len(set.Translations))}
	for _, x := range set.Translations {
		p.Langs = append(p.Langs, x.Lang)
	}
	p.Version = version
	return p, nil
}

// pick chooses the text for lang: the same tag (case ignored), else the
// same base language (zh for zh-Hant and the reverse), else en, else the first.
func pick(texts []Text, lang string) Text {
	base := func(l string) string { return strings.ToLower(strings.SplitN(l, "-", 2)[0]) }
	for _, t := range texts {
		if strings.EqualFold(t.Lang, lang) {
			return t
		}
	}
	if lang != "" {
		for _, t := range texts {
			if base(t.Lang) == base(lang) {
				return t
			}
		}
	}
	for _, t := range texts {
		if base(t.Lang) == "en" {
			return t
		}
	}
	return texts[0]
}

// Accept records that the user accepted version of the terms. The version
// must be the current one (ErrVersion: the terms changed since they were
// shown); accepting it again changes nothing. ErrNotRequired when the
// server asks no acceptance.
func Accept(ctx context.Context, db *sql.DB, userID int64, version int, now time.Time) error {
	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := AcceptTx(ctx, tx, userID, version, now); err != nil {
		return err
	}
	return tx.Commit()
}

// AcceptTx is Accept inside the caller's transaction (a registration).
func AcceptTx(ctx context.Context, ex dbx.Execer, userID int64, version int, now time.Time) error {
	b, err := Load(ctx, ex)
	if err != nil {
		return err
	}
	if !b.TermsRequired {
		return ErrNotRequired
	}
	if version != b.TermsVersion {
		return ErrVersion
	}
	if _, err := ex.ExecContext(ctx, `INSERT OR IGNORE INTO terms_acceptances (user_id, version, accepted_at) VALUES (?, ?, ?)`,
		userID, version, now.UTC().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("record terms acceptance: %w", err)
	}
	return nil
}

// Acceptance is one recorded acceptance.
type Acceptance struct {
	Version    int    `json:"version"`
	AcceptedAt string `json:"acceptedAt"`
}

// Acceptances lists what the user accepted, newest version first.
func Acceptances(ctx context.Context, q dbx.Querier, userID int64) ([]Acceptance, error) {
	rows, err := q.QueryContext(ctx, `SELECT version, accepted_at FROM terms_acceptances WHERE user_id = ? ORDER BY version DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("read terms acceptances: %w", err)
	}
	defer rows.Close()
	out := []Acceptance{}
	for rows.Next() {
		var a Acceptance
		if err := rows.Scan(&a.Version, &a.AcceptedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
