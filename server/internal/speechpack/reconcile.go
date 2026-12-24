package speechpack

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// Ready is a live speech pack whose files are there, as GET /api/speech
// credits it (docs/contracts/speech/api.json, status.packKeys), with the
// voices it speaks: both for a Kokoro pack, its own for a Piper voice.
type Ready struct {
	PackID      string
	Language    string
	Version     string
	License     string
	Attribution string
	// Piper: the pack is a Piper voice (it needs the engine's espeak-ng).
	Piper bool
	// Voices are female and male, or the Piper voice's one.
	Voices []string
}

// ReadyPacks are the live speech packs in StateReady, sorted by language and
// pack id.
func ReadyPacks(ctx context.Context, q dbx.Querier) ([]Ready, error) {
	rows, err := q.QueryContext(ctx, `SELECT pack_id, language, version, license, attribution, files FROM speech_packs
		WHERE state = ? AND deleted_at IS NULL ORDER BY language, pack_id`, StateReady)
	if err != nil {
		return nil, fmt.Errorf("speech packs: %w", err)
	}
	defer rows.Close()
	var out []Ready
	for rows.Next() {
		var r Ready
		var files string
		if err := rows.Scan(&r.PackID, &r.Language, &r.Version, &r.License, &r.Attribution, &files); err != nil {
			return nil, fmt.Errorf("speech packs: %w", err)
		}
		r.Voices = []string{pack.VoiceFemale, pack.VoiceMale}
		var list []pack.File
		if json.Unmarshal([]byte(files), &list) == nil {
			m := pack.Manifest{Format: pack.FormatKokoroONNX, Files: list}
			if _, ok := m.SpeechFile(pack.RoleConfig, ""); ok {
				m.Format = pack.FormatPiperONNX
				r.Piper = true
				if v := m.PiperVoice(); v != "" {
					r.Voices = []string{v}
				}
			}
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("speech packs: %w", err)
	}
	return out, nil
}

// Reconcile runs at start: a live pack in StateReady whose files are not all
// under <store>/<pack id>/<version>/ as regular files of their stated sizes
// (a restored server backup leaves them out, docs/contracts/speech/README.md)
// is marked StateFilesMissing, so Server admin offers to reinstall it. It
// only looks at the disk: nothing is fetched, and a pack is never put back
// to ready here (an install does that after checking every hash). The
// hashes are not read at start (a model is 100 MB); the speech service
// reads the files it uses. It answers the pack ids it marked.
func Reconcile(ctx context.Context, sqlDB *sql.DB, store string) ([]string, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT pack_id, version, files FROM speech_packs WHERE state = ? AND deleted_at IS NULL ORDER BY pack_id`, StateReady)
	if err != nil {
		return nil, fmt.Errorf("reconcile speech packs: %w", err)
	}
	type live struct{ id, version, files string }
	var all []live
	for rows.Next() {
		var l live
		if err := rows.Scan(&l.id, &l.version, &l.files); err != nil {
			rows.Close()
			return nil, fmt.Errorf("reconcile speech packs: %w", err)
		}
		all = append(all, l)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("reconcile speech packs: %w", err)
	}
	rows.Close()
	var marked []string
	for _, l := range all {
		if filesPresent(store, l.id, l.version, l.files) {
			continue
		}
		stamp := pack.Now()
		if _, err := sqlDB.ExecContext(ctx, `UPDATE speech_packs SET state = ?, updated_at = ? WHERE pack_id = ? AND state = ? AND deleted_at IS NULL`,
			StateFilesMissing, stamp, l.id, StateReady); err != nil {
			return marked, fmt.Errorf("reconcile speech pack %s: %w", l.id, err)
		}
		marked = append(marked, l.id)
	}
	return marked, nil
}

// filesPresent reports whether every file of the list is a regular file of
// its stated size in the pack's directory (no link followed).
func filesPresent(store, id, version, filesJSON string) bool {
	dir, err := Dir(store, id, version)
	if err != nil {
		return false
	}
	var files []pack.File
	if err := json.Unmarshal([]byte(filesJSON), &files); err != nil || len(files) == 0 {
		return false
	}
	for _, f := range files {
		fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f.Name)))
		if err != nil || !fi.Mode().IsRegular() || fi.Size() != f.Bytes {
			return false
		}
	}
	return true
}
