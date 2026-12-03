package dict

import (
	"context"
	"database/sql"
	"errors"

	"qinqin/internal/pack"
)

// Group and personal dictionaries (#318, docs/contracts/yomitan/README.md
// "Scopes"): their owners' lists, their purge and the admin's metadata.

// Scoped is one group or personal dictionary as its owner's routes answer it.
type Scoped struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Bytes       int64  `json:"bytes"`
	UpdatedAt   string `json:"updatedAt"`
}

const scopedColumns = `id, name, version, language, license, attribution, bytes, updated_at`

func scanScoped(row interface{ Scan(...any) error }) (Scoped, error) {
	var d Scoped
	err := row.Scan(&d.ID, &d.Name, &d.Version, &d.Language, &d.License, &d.Attribution, &d.Bytes, &d.UpdatedAt)
	return d, err
}

// ListScoped lists the live dictionaries matching where (pack.PurgeUser or
// pack.PurgeGroup, ?1 = owner) by name, never nil.
func ListScoped(ctx context.Context, db *sql.DB, where string, owner int64) ([]Scoped, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+scopedColumns+` FROM dictionaries WHERE deleted_at IS NULL AND `+where+` ORDER BY name, id`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Scoped{}
	for rows.Next() {
		d, err := scanScoped(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ScopedByPack reads the live dictionary of a pack id.
func ScopedByPack(ctx context.Context, db *sql.DB, packID string) (Scoped, error) {
	return scanScoped(db.QueryRowContext(ctx, `SELECT `+scopedColumns+` FROM dictionaries WHERE pack_id = ? AND deleted_at IS NULL`, packID))
}

// ScopedPackOf returns the pack id of the live dictionary id when where (?1
// = owner) holds for it; ErrNotFound otherwise.
func ScopedPackOf(ctx context.Context, db *sql.DB, id int64, where string, owner int64) (string, error) {
	var packID string
	err := db.QueryRowContext(ctx, `SELECT pack_id FROM dictionaries WHERE id = ?2 AND deleted_at IS NULL AND `+where, owner, id).Scan(&packID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return packID, err
}

// Purge runs pack.PurgeScopedSQL(where) with ?1 = arg in one transaction.
func Purge(ctx context.Context, db *sql.DB, where string, arg any) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range pack.PurgeScopedSQL(where) {
		if _, err := tx.ExecContext(ctx, q, arg); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AdminScoped is a group or personal dictionary as a server admin sees it:
// metadata only, never its content, licence texts or pack id.
type AdminScoped struct {
	ID        int64  `json:"id"`
	Scope     string `json:"scope"`
	Name      string `json:"name"`
	Language  string `json:"language"`
	Bytes     int64  `json:"bytes"`
	UpdatedAt string `json:"updatedAt"`
	UserID    int64  `json:"userId,omitempty"`
	Username  string `json:"username,omitempty"`
	GroupID   int64  `json:"groupId,omitempty"`
	GroupName string `json:"groupName,omitempty"`
}

// ListAdminScoped lists every live group and personal dictionary, largest
// first, never nil.
func ListAdminScoped(ctx context.Context, db *sql.DB) ([]AdminScoped, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT d.id, d.scope, d.name, d.language, d.bytes, d.updated_at,
			IFNULL(d.owner_user_id, 0), IFNULL(u.username, ''), IFNULL(d.owner_group_id, 0), IFNULL(g.name, '')
		FROM dictionaries d
		LEFT JOIN users u ON u.id = d.owner_user_id
		LEFT JOIN user_groups g ON g.id = d.owner_group_id
		WHERE d.deleted_at IS NULL AND d.scope <> 'server'
		ORDER BY d.bytes DESC, d.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminScoped{}
	for rows.Next() {
		var d AdminScoped
		if err := rows.Scan(&d.ID, &d.Scope, &d.Name, &d.Language, &d.Bytes, &d.UpdatedAt, &d.UserID, &d.Username, &d.GroupID, &d.GroupName); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
