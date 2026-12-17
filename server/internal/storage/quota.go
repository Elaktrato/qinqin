package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Storage quotas (#317, docs/contracts/storage/quotas.json). A quota limits
// a user's files in total and per counted category. Quotas are off by
// default: with no row anywhere nothing is ever refused. A quota only
// refuses new uploads; it never deletes.

// QuotaTotal is the quota key of all counted categories together.
const QuotaTotal = "total"

// QuotaCategories are the categories a quota counts (#310's ids).
var QuotaCategories = []string{CatBooks, CatJournalPhotos, CatAvatars}

// QuotaKeys is every key a quota sets, in the contract's order.
var QuotaKeys = []string{QuotaTotal, CatBooks, CatJournalPhotos, CatAvatars}

// NearShare is the share of a limit from which a user is told they are near it.
const NearShare = 0.9

// Limits is one quota source's limits in bytes: nil not set here (inherit),
// 0 no limit (set explicitly), otherwise the limit.
type Limits struct {
	Total         *int64 `json:"total"`
	Books         *int64 `json:"books"`
	JournalPhotos *int64 `json:"journalPhotos"`
	Avatars       *int64 `json:"avatars"`
}

func (l *Limits) field(key string) **int64 {
	switch key {
	case QuotaTotal:
		return &l.Total
	case CatBooks:
		return &l.Books
	case CatJournalPhotos:
		return &l.JournalPhotos
	case CatAvatars:
		return &l.Avatars
	}
	return nil
}

// Get answers the limit of key (nil: not set).
func (l Limits) Get(key string) *int64 { return *l.field(key) }

// Valid reports whether every set limit is 0 or more.
func (l Limits) Valid() bool {
	for _, k := range QuotaKeys {
		if v := l.Get(k); v != nil && *v < 0 {
			return false
		}
	}
	return true
}

// Empty reports whether no limit is set.
func (l Limits) Empty() bool {
	for _, k := range QuotaKeys {
		if l.Get(k) != nil {
			return false
		}
	}
	return true
}

// ErrNoSuchGroup and ErrNoSuchUser answer a quota for a subject that does not exist.
var (
	ErrNoSuchGroup = errors.New("storage: no such group")
	ErrNoSuchUser  = errors.New("storage: no such user")
)

const quotaColumns = `total_bytes, books_bytes, journal_photos_bytes, avatars_bytes`

func scanLimits(sc interface{ Scan(...any) error }, extra ...any) (Limits, error) {
	var t, b, j, a sql.NullInt64
	err := sc.Scan(append(extra, &t, &b, &j, &a)...)
	ptr := func(n sql.NullInt64) *int64 {
		if !n.Valid {
			return nil
		}
		v := n.Int64
		return &v
	}
	return Limits{Total: ptr(t), Books: ptr(b), JournalPhotos: ptr(j), Avatars: ptr(a)}, err
}

func limitArgs(l Limits) []any {
	out := make([]any, 0, len(QuotaKeys))
	for _, k := range QuotaKeys {
		if v := l.Get(k); v != nil {
			out = append(out, *v)
		} else {
			out = append(out, nil)
		}
	}
	return out
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// ServerQuota reads the server default.
func ServerQuota(ctx context.Context, db *sql.DB) (Limits, error) {
	l, err := scanLimits(db.QueryRowContext(ctx, `SELECT `+quotaColumns+` FROM storage_quotas WHERE scope = 'server'`))
	if errors.Is(err, sql.ErrNoRows) {
		return Limits{}, nil
	}
	return l, err
}

// GroupQuotas reads every group's quota by group id.
func GroupQuotas(ctx context.Context, db *sql.DB) (map[int64]Limits, error) {
	return quotaRows(ctx, db, `SELECT group_id, `+quotaColumns+` FROM storage_quotas WHERE scope = 'group'`)
}

// UserQuotas reads every user override by user id.
func UserQuotas(ctx context.Context, db *sql.DB) (map[int64]Limits, error) {
	return quotaRows(ctx, db, `SELECT user_id, `+quotaColumns+` FROM user_storage_quotas`)
}

func quotaRows(ctx context.Context, db *sql.DB, q string, args ...any) (map[int64]Limits, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]Limits{}
	for rows.Next() {
		var id int64
		l, err := scanLimits(rows, &id)
		if err != nil {
			return nil, err
		}
		out[id] = l
	}
	return out, rows.Err()
}

// SetServerQuota replaces the server default; empty limits remove it.
func SetServerQuota(ctx context.Context, db *sql.DB, l Limits, now time.Time) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM storage_quotas WHERE scope = 'server'`); err != nil {
		return err
	}
	if l.Empty() {
		return nil
	}
	_, err := db.ExecContext(ctx, `INSERT INTO storage_quotas (scope, group_id, `+quotaColumns+`, updated_at)
		VALUES ('server', NULL, ?, ?, ?, ?, ?)`, append(limitArgs(l), stamp(now))...)
	return err
}

// SetGroupQuota replaces a group's quota; empty limits remove it.
func SetGroupQuota(ctx context.Context, db *sql.DB, groupID int64, l Limits, now time.Time) error {
	return setSubject(ctx, db, `SELECT 1 FROM user_groups WHERE id = ?`, ErrNoSuchGroup,
		`DELETE FROM storage_quotas WHERE scope = 'group' AND group_id = ?`,
		`INSERT INTO storage_quotas (scope, group_id, `+quotaColumns+`, updated_at) VALUES ('group', ?, ?, ?, ?, ?, ?)`,
		groupID, l, now)
}

// SetUserQuota replaces a user's override; empty limits remove it.
func SetUserQuota(ctx context.Context, db *sql.DB, userID int64, l Limits, now time.Time) error {
	return setSubject(ctx, db, `SELECT 1 FROM users WHERE id = ?`, ErrNoSuchUser,
		`DELETE FROM user_storage_quotas WHERE user_id = ?`,
		`INSERT INTO user_storage_quotas (user_id, `+quotaColumns+`, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, l, now)
}

func setSubject(ctx context.Context, db *sql.DB, exists string, missing error, del, ins string, id int64, l Limits, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, exists, id).Scan(&one); errors.Is(err, sql.ErrNoRows) {
		return missing
	} else if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, del, id); err != nil {
		return err
	}
	if !l.Empty() {
		if _, err := tx.ExecContext(ctx, ins, append(append([]any{id}, limitArgs(l)...), stamp(now))...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EffectiveLimits answers the limits that apply to a user by key (0: no
// limit). Per key: the user's override if set; else the most generous value
// among the user's active groups that set it; else the server default; else
// no limit.
func EffectiveLimits(ctx context.Context, db *sql.DB, userID int64) (map[string]int64, error) {
	user, err := quotaRows(ctx, db, `SELECT user_id, `+quotaColumns+` FROM user_storage_quotas WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	groups, err := quotaRows(ctx, db, `SELECT q.group_id, `+quotaColumns+` FROM storage_quotas q
		JOIN group_members m ON m.group_id = q.group_id AND m.user_id = ? AND m.status = 'active'
		WHERE q.scope = 'group'`, userID)
	if err != nil {
		return nil, err
	}
	server, err := ServerQuota(ctx, db)
	if err != nil {
		return nil, err
	}
	gs := make([]Limits, 0, len(groups))
	for _, g := range groups {
		gs = append(gs, g)
	}
	return Resolve(user[userID], gs, server), nil
}

// Resolve answers the limits by key (0: no limit) from a user's override,
// the quotas of the user's active groups and the server default: per key
// the override if set; else the most generous group value that is set (0,
// no limit, beats any number); else the server default; else no limit.
func Resolve(user Limits, groups []Limits, server Limits) map[string]int64 {
	out := make(map[string]int64, len(QuotaKeys))
	for _, k := range QuotaKeys {
		if v := user.Get(k); v != nil {
			out[k] = *v
			continue
		}
		var best *int64
		for _, g := range groups {
			v := g.Get(k)
			if v == nil {
				continue
			}
			if best == nil || *v == 0 || (*best != 0 && *v > *best) {
				best = v
			}
		}
		switch {
		case best != nil:
			out[k] = *best
		case server.Get(k) != nil:
			out[k] = *server.Get(k)
		default:
			out[k] = 0
		}
	}
	return out
}

// userDirs are the folders of a user's files by category (auth.UserDirs).
var userDirs = map[string]string{
	CatBooks: "books", CatJournalPhotos: "journal", CatAvatars: "avatars", CatAIAudio: "ai-speech",
	CatBackups: filepath.Join("backups", "pre-restore"),
}

// UserCategories are the categories of a user's own files.
var UserCategories = []string{CatBooks, CatJournalPhotos, CatAvatars, CatAIAudio, CatBackups}

// UserFiles measures one user's files by category (UserCategories). It
// reads sizes only; symlinks are not followed and names starting with a dot
// (files being written, a restore's staging) are left out.
func UserFiles(dataDir string, userID int64) map[string]Usage {
	out := make(map[string]Usage, len(UserCategories))
	id := strconv.FormatInt(userID, 10)
	for _, cat := range UserCategories {
		var u Usage
		root := filepath.Join(dataDir, userDirs[cat], id)
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if path != root && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			if info, err := d.Info(); err == nil {
				u.Bytes += info.Size()
				u.Files++
			}
			return nil
		})
		out[cat] = u
	}
	return out
}

// QuotaUsed is a user's usage by quota key (the counted categories and
// their total).
func QuotaUsed(files map[string]Usage) map[string]int64 {
	out := map[string]int64{}
	for _, c := range QuotaCategories {
		out[c] = files[c].Bytes
		out[QuotaTotal] += files[c].Bytes
	}
	return out
}

// CatDictionaries is the account storage line of a user's group and
// personal dictionaries (#318): counted in the total only.
const CatDictionaries = "dictionaries"

// DictionaryBytes is the size of the group and personal dictionaries a
// user installed (#318): they count towards that user's total.
func DictionaryBytes(ctx context.Context, db *sql.DB, userID int64) (int64, error) {
	var n int64
	err := db.QueryRowContext(ctx, `SELECT IFNULL(SUM(bytes), 0) FROM dictionaries
		WHERE installed_by = ? AND scope <> 'server' AND deleted_at IS NULL`, userID).Scan(&n)
	return n, err
}

// QuotaExceeded is a refused upload: the key whose limit it passes.
type QuotaExceeded struct {
	Category string // a QuotaKeys key
	Used     int64
	Limit    int64
}

// Error names the category with the bytes used and the limit.
func (e *QuotaExceeded) Error() string {
	return fmt.Sprintf("storage quota %s: %d of %d bytes used", e.Category, e.Used, e.Limit)
}

// CheckQuota answers whether adding bytes to the user's category fits the
// limits that apply: nil when it fits (always, with no quota set), a
// *QuotaExceeded when not. replace: the upload replaces everything the user
// has in the category (a profile picture), so that usage is not counted.
// The category check comes before the total.
func CheckQuota(ctx context.Context, db *sql.DB, dataDir string, userID int64, category string, adding int64, replace bool) error {
	limits, err := EffectiveLimits(ctx, db, userID)
	if err != nil {
		return err
	}
	if limits[category] == 0 && limits[QuotaTotal] == 0 {
		return nil // no quota: nothing measured
	}
	used := QuotaUsed(UserFiles(dataDir, userID))
	dicts, err := DictionaryBytes(ctx, db, userID)
	if err != nil {
		return err
	}
	used[QuotaTotal] += dicts
	if replace {
		used[QuotaTotal] -= used[category]
		used[category] = 0
	}
	for _, k := range []string{category, QuotaTotal} {
		if l := limits[k]; l > 0 && used[k]+adding > l {
			return &QuotaExceeded{Category: k, Used: used[k], Limit: l}
		}
	}
	return nil
}

// NamedQuota is a group's quota or a user's override with the subject's name.
type NamedQuota struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Limits Limits `json:"limits"`
}

// AllQuotas reads the server default, every group quota and every user
// override with names, each list by name.
func AllQuotas(ctx context.Context, db *sql.DB) (Limits, []NamedQuota, []NamedQuota, error) {
	def, err := ServerQuota(ctx, db)
	if err != nil {
		return Limits{}, nil, nil, err
	}
	named := func(q string) ([]NamedQuota, error) {
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []NamedQuota{}
		for rows.Next() {
			var n NamedQuota
			if n.Limits, err = scanLimits(rows, &n.ID, &n.Name); err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, rows.Err()
	}
	groups, err := named(`SELECT q.group_id, g.name, ` + prefixed("q") + ` FROM storage_quotas q
		JOIN user_groups g ON g.id = q.group_id WHERE q.scope = 'group' ORDER BY g.name_norm, g.id`)
	if err != nil {
		return Limits{}, nil, nil, err
	}
	users, err := named(`SELECT q.user_id, u.username, ` + prefixed("q") + ` FROM user_storage_quotas q
		JOIN users u ON u.id = q.user_id ORDER BY u.username, u.id`)
	if err != nil {
		return Limits{}, nil, nil, err
	}
	return def, groups, users, nil
}

func prefixed(alias string) string {
	return alias + ".total_bytes, " + alias + ".books_bytes, " + alias + ".journal_photos_bytes, " + alias + ".avatars_bytes"
}
