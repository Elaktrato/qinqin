package dict

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"qinqin/internal/model"
	"qinqin/internal/pack"
)

// Installed is one installed dictionary as the dictionaries table holds it.
type Installed struct {
	ID                                                            int64
	Name, Version, License, Attribution, Notice, PackID, Language string
	// GlossLanguage is the language the dictionary's meanings are written
	// in (the manifest's glossLanguage; en when it states none).
	GlossLanguage string
	// Local: the server's own copy of a user's Yomitan file
	// (docs/contracts/yomitan/README.md, "A local pack").
	Local bool
	// Scope (#318): pack.ScopeServer, ScopeGroup or ScopePersonal; GroupID
	// and GroupName name a group dictionary's group.
	Scope     string
	GroupID   int64
	GroupName string
}

const installedColumns = `d.id, d.name, d.version, d.license, d.attribution, d.notice, d.pack_id, d.language, d.gloss_language,
	d.local, d.scope, IFNULL(d.owner_group_id, 0), IFNULL(g.name, '')`

const installedFrom = ` FROM dictionaries d LEFT JOIN user_groups g ON g.id = d.owner_group_id`

func scanInstalled(row interface{ Scan(...any) error }) (Installed, error) {
	var d Installed
	err := row.Scan(&d.ID, &d.Name, &d.Version, &d.License, &d.Attribution, &d.Notice, &d.PackID, &d.Language, &d.GlossLanguage, &d.Local,
		&d.Scope, &d.GroupID, &d.GroupName)
	return d, err
}

// List returns every installed dictionary ctx's viewer may see (#318:
// server dictionaries, their own and their groups'; without a viewer the
// server's) in install order, never nil.
func List(ctx context.Context, sqlDB *sql.DB) ([]Installed, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT `+installedColumns+installedFrom+` WHERE d.deleted_at IS NULL AND `+
		pack.VisibleCondition(ctx, "d")+` ORDER BY d.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Installed, 0)
	for rows.Next() {
		d, err := scanInstalled(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// ByPack returns the installed dictionary of a pack id; ErrNotFound when
// it is not installed.
func ByPack(ctx context.Context, sqlDB *sql.DB, packID string) (Installed, error) {
	d, err := scanInstalled(sqlDB.QueryRowContext(ctx,
		`SELECT `+installedColumns+installedFrom+` WHERE d.pack_id = ? AND d.deleted_at IS NULL`, packID))
	if errors.Is(err, sql.ErrNoRows) {
		return Installed{}, ErrNotFound
	}
	return d, err
}

// PackOf returns the pack id of the dictionaries row id, installed or not,
// or "" when there is no such row.
func PackOf(ctx context.Context, sqlDB *sql.DB, id int64) (string, error) {
	var packID string
	err := sqlDB.QueryRowContext(ctx, `SELECT pack_id FROM dictionaries WHERE id = ?`, id).Scan(&packID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return packID, err
}

// Credits loads the credit (id, pack id, name, licence, attribution) of
// each dictionary id, keyed by id. Senses only load for active
// dictionaries, so the ids of an entry's senses are all found; an id
// without a row is an error.
func Credits(ctx context.Context, sqlDB *sql.DB, ids []int64) (map[int64]model.Dictionary, error) {
	out := map[int64]model.Dictionary{}
	for _, id := range ids {
		if _, ok := out[id]; ok {
			continue
		}
		var d model.Dictionary
		if err := sqlDB.QueryRowContext(ctx, `
			SELECT id, pack_id, name, license, attribution, scope FROM dictionaries WHERE id = ?`,
			id).Scan(&d.ID, &d.PackID, &d.Name, &d.License, &d.Attribution, &d.Scope); err != nil {
			return nil, fmt.Errorf("dictionary %d: %w", id, err)
		}
		out[id] = d
	}
	return out, nil
}
