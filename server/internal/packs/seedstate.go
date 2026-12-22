package packs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"qinqin/internal/pack"
	"qinqin/internal/seedchoice"
)

// The first-start seed's states, the values of AutoSeedMarker: none yet
// (""), waiting for the first administrator's language choice, running (or
// cut short), done.
const (
	SeedWaiting = "waiting"
	SeedRunning = "running"
	SeedDone    = "done"
)

// SeedChoiceKey is the server_meta key of the languages the first-start
// seed installed (seedchoice.Choice, JSON): the doctor and `qinqin seed`
// leave the other languages' bundled packs out.
const SeedChoiceKey = "packs_seed_choice"

// SeedMarker reads the first-start seed marker ("" when unset).
func SeedMarker(ctx context.Context, db *sql.DB) (string, error) {
	return readMeta(ctx, db, AutoSeedMarker)
}

// SetSeedMarker stores the first-start seed marker.
func SetSeedMarker(ctx context.Context, db *sql.DB, value string) error {
	return writeMeta(ctx, db, AutoSeedMarker, value)
}

// StoredSeedChoice reads the languages the first-start seed installed; ok
// is false when none is stored (a server seeded before the choice existed:
// every pack).
func StoredSeedChoice(ctx context.Context, db *sql.DB) (c seedchoice.Choice, ok bool, err error) {
	v, err := readMeta(ctx, db, SeedChoiceKey)
	if err != nil || v == "" {
		return seedchoice.Choice{}, false, err
	}
	c, err = seedchoice.Unmarshal(v)
	return c, err == nil, err
}

// SaveSeedChoice stores the languages the first-start seed installs.
func SaveSeedChoice(ctx context.Context, db *sql.DB, c seedchoice.Choice) error {
	return writeMeta(ctx, db, SeedChoiceKey, c.Marshal())
}

// HasDictionary reports whether any dictionary pack is installed (a
// waiting server that was seeded another way: `qinqin seed`, an upload).
func HasDictionary(ctx context.Context, db *sql.DB) (bool, error) {
	installed, err := List(ctx, db)
	if err != nil {
		return false, err
	}
	for _, p := range installed {
		if p.Type == pack.TypeDictionary {
			return true, nil
		}
	}
	return false, nil
}

func readMeta(ctx context.Context, db *sql.DB, key string) (string, error) {
	var v string
	err := db.QueryRowContext(ctx, `SELECT value FROM server_meta WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("packs: read %s: %w", key, err)
	}
	return v, nil
}

func writeMeta(ctx context.Context, db *sql.DB, key, value string) error {
	if _, err := db.ExecContext(ctx, `
		INSERT INTO server_meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		return fmt.Errorf("packs: set %s: %w", key, err)
	}
	return nil
}
