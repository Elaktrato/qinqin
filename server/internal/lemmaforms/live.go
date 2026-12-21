package lemmaforms

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/periodic"
)

// The languages with a live form index pack, the one thing of the packs a
// process keeps in memory: lookups read it to know whether to ask the index
// (lookup.LangOf), and /api/lookup and /api/segment serve a language that
// has one. Import and Uninstall reload it after they commit; `qinqin serve`
// calls Reload once at start and Watch for changes another process made.

var (
	liveMu sync.RWMutex
	live   = map[string]bool{}
	// reloadMu serialises Reload; loaded is the fingerprint of the rows the
	// last successful Reload read (Watch compares against it).
	reloadMu sync.Mutex
	loaded   string
)

// Live reports whether language has a live form index pack.
func Live(language string) bool {
	liveMu.RLock()
	defer liveMu.RUnlock()
	return live[strings.ToLower(language)]
}

// SetLive replaces the set of languages with a live pack (tests, Reload).
func SetLive(languages ...string) {
	next := make(map[string]bool, len(languages))
	for _, l := range languages {
		next[strings.ToLower(l)] = true
	}
	liveMu.Lock()
	defer liveMu.Unlock()
	live = next
}

// reload is Reload; tests swap it.
var reload = Reload

// reloadAfterCommit reloads the set after a committed import or uninstall,
// even when ctx ends now. A failure is logged, not returned: the change is
// committed, and Watch retries.
func reloadAfterCommit(ctx context.Context, q dbx.Querier, packID string) {
	if err := reload(context.WithoutCancel(ctx), q); err != nil {
		log.Printf("lemmaforms: %s changed, but reloading the languages with a form index failed (retried by the watcher): %v", packID, err)
	}
}

// Reload reads the languages with a live pack and installs them (SetLive).
// A database error keeps the set as it was.
func Reload(ctx context.Context, q dbx.Querier) error {
	reloadMu.Lock()
	defer reloadMu.Unlock()
	fp, err := fingerprint(ctx, q)
	if err != nil {
		return fmt.Errorf("lemmaforms: reload: %w", err)
	}
	rows, err := q.QueryContext(ctx, `SELECT DISTINCT language FROM lemma_form_packs WHERE deleted_at IS NULL ORDER BY language`)
	if err != nil {
		return fmt.Errorf("lemmaforms: reload: %w", err)
	}
	defer rows.Close()
	var languages []string
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return fmt.Errorf("lemmaforms: reload: %w", err)
		}
		languages = append(languages, l)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lemmaforms: reload: %w", err)
	}
	SetLive(languages...)
	loaded = fp
	return nil
}

// fingerprint identifies the live packs: it changes with every import,
// re-import and uninstall.
func fingerprint(ctx context.Context, q dbx.Querier) (string, error) {
	var fp string
	err := q.QueryRowContext(ctx, `SELECT COALESCE(group_concat(pack_id || ':' || content_hash || ':' || updated_at, ','), '')
		FROM (SELECT pack_id, content_hash, updated_at FROM lemma_form_packs WHERE deleted_at IS NULL ORDER BY pack_id)`).Scan(&fp)
	return fp, err
}

// Watch reloads the set whenever the live packs differ from what the last
// Reload read — `qinqin seed` run while the server serves writes the
// database, not this process's set — checking every interval until ctx
// ends.
func Watch(ctx context.Context, q dbx.Querier, every time.Duration) {
	periodic.Job{Name: "lemmaforms: watch", Every: every, Delay: true, Pass: func(ctx context.Context) {
		fp, err := fingerprint(ctx, q)
		reloadMu.Lock()
		same := fp == loaded
		reloadMu.Unlock()
		if err != nil || same {
			return
		}
		if err := Reload(ctx, q); err != nil {
			log.Printf("lemmaforms: watch: %v", err)
		}
	}}.Run(ctx)
}
