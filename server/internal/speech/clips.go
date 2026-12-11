package speech

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
)

// CacheDir is the clip files' directory under the data directory
// (docs/contracts/speech/cache.json): <data>/speech-cache/<k[:2]>/<k>.wav.
const CacheDir = "speech-cache"

// ClipTable is the clip cache read and emptied directly: the speech_clips
// rows (no text, no user) and their WAV files under Dir. It is what Server
// admin → Speech uses until the speech service brings the cache with its
// locking against concurrent writes (task C6).
type ClipTable struct {
	DB  *sql.DB
	Dir string // <data>/speech-cache
}

// NewClipTable is the clip table of dataDir.
func NewClipTable(sqlDB *sql.DB, dataDir string) ClipTable {
	return ClipTable{DB: sqlDB, Dir: filepath.Join(dataDir, CacheDir)}
}

// Bytes is the size of the cached clips, as their rows record it.
func (c ClipTable) Bytes(ctx context.Context) (int64, error) {
	var n int64
	if err := c.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM speech_clips`).Scan(&n); err != nil {
		return 0, fmt.Errorf("speech cache size: %w", err)
	}
	return n, nil
}

// Clear removes the clip files, then their rows: a row whose file is gone
// answers speech_clip_gone and the client asks again, while a file without
// a row would only take space.
func (c ClipTable) Clear(ctx context.Context) error {
	if err := os.RemoveAll(c.Dir); err != nil {
		return fmt.Errorf("empty the speech cache: %w", err)
	}
	if _, err := c.DB.ExecContext(ctx, `DELETE FROM speech_clips`); err != nil {
		return fmt.Errorf("empty the speech cache: %w", err)
	}
	return nil
}
