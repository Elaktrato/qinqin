package themes

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// Your themes (#311, docs/contracts/themes/README.md "Your themes"): a
// learner's own themes, stored per user in user_themes, each a theme of the
// theme-file format whose id starts with OwnPrefix.
const (
	// OwnPrefix starts every personal theme id; uploaded packs may not use it.
	OwnPrefix = "own-"
	// MaxOwn is the most personal themes one account keeps.
	MaxOwn = 32
	// MaxOwnBytes is the largest theme a client may send (a full theme is
	// about 700 bytes).
	MaxOwnBytes = 16 << 10
	// customSuffix makes an exported id that a built-in theme uses unique.
	customSuffix = "-custom"
)

var (
	// ErrOwnNotFound: no such theme of this user.
	ErrOwnNotFound = errors.New("themes: own theme not found")
	// ErrOwnLimit: the user already keeps MaxOwn themes.
	ErrOwnLimit = errors.New("themes: too many own themes")
)

// ContrastError refuses a theme whose text checks fail.
type ContrastError struct {
	Checks   []Check // every review check
	Blocking []Check // the failing text checks
}

// Error counts the blocking checks.
func (e *ContrastError) Error() string {
	return fmt.Sprintf("themes: %d text checks below %.1f:1", len(e.Blocking), MinText)
}

// ParseOwn validates one personal theme as a client sends it: at most
// MaxOwnBytes, the theme-file rules of one theme (strict: no member the
// contract does not name, colours lower-case #rrggbb only), and an id with
// OwnPrefix. Errors are *FileError.
func ParseOwn(raw []byte) (Theme, error) {
	if len(raw) > MaxOwnBytes {
		return Theme{}, fail("too-large", "$")
	}
	t, err := ParseTheme(raw)
	if err != nil {
		return Theme{}, err
	}
	if !IsOwnID(t.ID) {
		return Theme{}, fail("bad-id", "$.id")
	}
	return t, nil
}

// IsOwnID reports whether id is a personal theme id.
func IsOwnID(id string) bool {
	return ValidID(id) && strings.HasPrefix(id, OwnPrefix) && len(id) > len(OwnPrefix)
}

// Blocking returns the failing text checks (minimum MinText) of a review,
// in review order: a personal theme with any of them is not saved. Failing
// 3:1 checks only warn.
func Blocking(checks []Check) []Check {
	var out []Check
	for _, c := range checks {
		if !c.Pass && c.Min >= MinText {
			out = append(out, c)
		}
	}
	return out
}

// cutID cuts an id to max bytes and drops trailing hyphens (ids are ASCII).
func cutID(id string, max int) string {
	if len(id) > max {
		id = id[:max]
	}
	return strings.TrimRight(id, "-")
}

// ImportID is the personal id of a theme read from a theme file: the
// prefix added unless present, cut to the id's 64 bytes.
func ImportID(id string) string {
	if !strings.HasPrefix(id, OwnPrefix) {
		id = OwnPrefix + id
	}
	return cutID(id, maxIDBytes)
}

// ExportID is the id of a personal theme in an exported file or pack: the
// prefix dropped, and -custom added when that is a built-in theme's id (an
// administrator could not install it otherwise).
func ExportID(id string) string {
	id = strings.TrimPrefix(id, OwnPrefix)
	if builtinThemeID(id) {
		id = cutID(id, maxIDBytes-len(customSuffix)) + customSuffix
	}
	return id
}

func builtinThemeID(id string) bool {
	for _, b := range Builtin() {
		for _, t := range b.Themes {
			if t.ID == id {
				return true
			}
		}
	}
	return false
}

// ImportFile reads a theme file (themes.json) as drafts of personal
// themes: the file's strict validation, then each id made personal
// (ImportID). Nothing is stored; the learner saves each one (PutOwn).
func ImportFile(data []byte) ([]Theme, error) {
	list, err := ParseFile(data)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].ID = ImportID(list[i].ID)
	}
	return list, nil
}

// ExportFile is a theme file (themes.json) holding the theme with its
// export id; ImportFile reads it back to the same theme.
func ExportFile(t Theme) []byte {
	t.ID = ExportID(t.ID)
	b, _ := t.MarshalJSON() // a Theme always marshals
	return append(append(append([]byte("["), b...), ']'), '\n')
}

// ExportPack is a theme pack zip of the theme (manifest.json and
// themes.json) that an administrator installs through the staged upload.
// The manifest names the theme and the editor, never the user; the
// licence is CC0 1.0 (docs/contracts/themes/README.md, Rulings).
func ExportPack(t Theme) ([]byte, error) {
	id := ExportID(t.ID)
	manifest, err := json.MarshalIndent(map[string]string{
		"id": "theme-" + id, "name": t.Name, "version": "1.0", "type": pack.TypeTheme, "format": pack.FormatThemesJSON,
		"license":     "CC0-1.0",
		"attribution": "The theme " + t.Name + ", made with the qinqin theme editor (CC0 1.0)",
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct {
		name string
		body []byte
	}{{"manifest.json", append(manifest, '\n')}, {DataFile, ExportFile(t)}} {
		w, err := z.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(f.body); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ListOwn returns the user's personal themes, oldest first. A stored row
// that no longer parses is skipped and logged (it was validated on write).
func ListOwn(ctx context.Context, q dbx.Querier, userID int64) ([]Theme, error) {
	rows, err := q.QueryContext(ctx, `SELECT theme_id, data FROM user_themes WHERE user_id = ? ORDER BY created_at, rowid`, userID)
	if err != nil {
		return nil, fmt.Errorf("themes: list own: %w", err)
	}
	defer rows.Close()
	out := []Theme{}
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, fmt.Errorf("themes: list own: %w", err)
		}
		t, err := ParseOwn([]byte(data))
		if err != nil || t.ID != id {
			log.Printf("themes: stored own theme of user %d skipped: %v", userID, err)
			continue
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("themes: list own: %w", err)
	}
	return out, nil
}

// GetOwn returns one personal theme of the user, or ErrOwnNotFound.
func GetOwn(ctx context.Context, q dbx.Querier, userID int64, id string) (Theme, error) {
	var data string
	err := q.QueryRowContext(ctx, `SELECT data FROM user_themes WHERE user_id = ? AND theme_id = ?`, userID, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Theme{}, ErrOwnNotFound
	}
	if err != nil {
		return Theme{}, fmt.Errorf("themes: get own: %w", err)
	}
	t, err := ParseOwn([]byte(data))
	if err != nil {
		return Theme{}, fmt.Errorf("themes: stored own theme %s: %w", id, err)
	}
	return t, nil
}

// PutOwn creates or replaces a personal theme of the user (created
// reports which). It refuses an id without the prefix (*FileError), a
// failing text check (*ContrastError) and a new theme past MaxOwn
// (ErrOwnLimit), in that order.
func PutOwn(ctx context.Context, sqlDB *sql.DB, userID int64, t Theme) (created bool, err error) {
	if !IsOwnID(t.ID) {
		return false, fail("bad-id", "$.id")
	}
	checks := Review(t)
	if block := Blocking(checks); len(block) > 0 {
		return false, &ContrastError{Checks: checks, Blocking: block}
	}
	data, err := t.MarshalJSON()
	if err != nil {
		return false, fmt.Errorf("themes: put own: %w", err)
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return false, fmt.Errorf("themes: put own: %w", err)
	}
	defer tx.Rollback()
	var exists, count int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(theme_id = ?2), 0), COUNT(*) FROM user_themes WHERE user_id = ?1`,
		userID, t.ID).Scan(&exists, &count); err != nil {
		return false, fmt.Errorf("themes: put own: %w", err)
	}
	stamp := pack.Now()
	if exists == 0 {
		if count >= MaxOwn {
			return false, ErrOwnLimit
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_themes (user_id, theme_id, data, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			userID, t.ID, string(data), stamp, stamp); err != nil {
			return false, fmt.Errorf("themes: put own: %w", err)
		}
	} else if _, err := tx.ExecContext(ctx, `UPDATE user_themes SET data = ?, updated_at = ? WHERE user_id = ? AND theme_id = ?`,
		string(data), stamp, userID, t.ID); err != nil {
		return false, fmt.Errorf("themes: put own: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("themes: put own: %w", err)
	}
	return exists == 0, nil
}

// DeleteOwn removes a personal theme of the user, or ErrOwnNotFound. An
// `appearance` row that names it is left as it is: it paints the slot's
// default theme (docs/contracts/themes/README.md, Resolve).
func DeleteOwn(ctx context.Context, sqlDB *sql.DB, userID int64, id string) error {
	res, err := sqlDB.ExecContext(ctx, `DELETE FROM user_themes WHERE user_id = ? AND theme_id = ?`, userID, id)
	if err != nil {
		return fmt.Errorf("themes: delete own: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrOwnNotFound
	}
	return nil
}
