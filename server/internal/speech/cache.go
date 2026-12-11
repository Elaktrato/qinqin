package speech

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/secretbox"
)

// CacheLabel is the label of the clip key's derivation (cache.json label):
// the key K = HMAC-SHA256(QINQIN_SECRET, CacheLabel), as secretbox's
// Sealer.MAC derives it. It is part of the format: changing it orphans
// every cached clip.
const CacheLabel = "qinqin-speech-cache-1"

// DefaultCacheBytes is QINQIN_SPEECH_CACHE_MB's default in bytes (api.json
// limits.cacheCapBytesDefault: 500 MB, decimal).
const DefaultCacheBytes int64 = 500_000_000

// stampLayout keeps the time stamps of a fixed width, so text order is time
// order (as aispeech's).
const stampLayout = "2006-01-02T15:04:05.000000000Z"

// ClipKey is the cache key of a clip (cache.json): lowercase hex of
// Sealer.MAC(CacheLabel, message), message = CacheLabel|model sha256|voice
// sha256|speed|ids joined by ',' (with the pads; speed the shortest
// decimal). The text is not in it: the ids are what the model reads, so the
// same speech is the same clip for everyone, and without QINQIN_SECRET no
// key can be computed from a text. Neither K nor the message is ever logged.
func ClipKey(s *secretbox.Sealer, modelSHA, voiceSHA string, speed float64, ids []int) string {
	var b strings.Builder
	b.WriteString(CacheLabel)
	b.WriteByte('|')
	b.WriteString(modelSHA)
	b.WriteByte('|')
	b.WriteString(voiceSHA)
	b.WriteByte('|')
	b.WriteString(strconv.FormatFloat(speed, 'f', -1, 64))
	b.WriteByte('|')
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(id))
	}
	return hex.EncodeToString(s.MAC(CacheLabel, []byte(b.String())))
}

// ValidKey reports whether k is a clip key: 64 lowercase hex characters
// (api.json clip.keyPattern). Only such a key ever names a file.
func ValidKey(k string) bool {
	if len(k) != 64 {
		return false
	}
	for _, c := range k {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// Clip is a cached clip's row: no text and no user, ever (cache.json row).
type Clip struct {
	Key      string
	Seconds  float64
	ModelSHA string
	VoiceSHA string
}

// Cache is the shared clip cache: the speech_clips rows and their WAV
// files at <data>/speech-cache/<k[:2]>/<k>.wav, at most Cap bytes, the
// least recently used clips dropped first (cache.json eviction). It is the
// api.SpeechCache of Server admin → Speech. Its methods are safe for
// concurrent use: writes (Put, Clear) are serialized, so an eviction sees
// every new clip and emptying never races a write.
type Cache struct {
	DB  *sql.DB
	Dir string // <data>/speech-cache
	Cap int64  // bytes; 0 is DefaultCacheBytes
	Now func() time.Time

	mu sync.Mutex
	// gen counts the Clears: the service's recent-keys map is emptied when
	// it moves on.
	gen atomic.Uint64
}

// generation is the number of Clears so far.
func (c *Cache) generation() uint64 { return c.gen.Load() }

// NewCache is the clip cache of dataDir with capBytes (0: the default).
func NewCache(sqlDB *sql.DB, dataDir string, capBytes int64) *Cache {
	return &Cache{DB: sqlDB, Dir: filepath.Join(dataDir, CacheDir), Cap: capBytes}
}

func (c *Cache) now() string {
	t := time.Now()
	if c.Now != nil {
		t = c.Now()
	}
	return t.UTC().Format(stampLayout)
}

func (c *Cache) capBytes() int64 {
	if c.Cap > 0 {
		return c.Cap
	}
	return DefaultCacheBytes
}

// Path is the file of the clip key, built only from a valid key; false for
// anything else.
func (c *Cache) Path(key string) (string, bool) {
	if !ValidKey(key) {
		return "", false
	}
	return filepath.Join(c.Dir, key[:2], key+".wav"), true
}

// Lookup answers a cached clip's length and refreshes its last use. A row
// whose file is gone (a restored backup leaves the folder out) is removed
// and reads as a miss, as does an invalid key.
func (c *Cache) Lookup(ctx context.Context, key string) (seconds float64, ok bool, err error) {
	path, valid := c.Path(key)
	if !valid {
		return 0, false, nil
	}
	err = c.DB.QueryRowContext(ctx, `SELECT seconds FROM speech_clips WHERE key = ?`, key).Scan(&seconds)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("speech cache lookup: %w", err)
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := c.DB.ExecContext(ctx, `DELETE FROM speech_clips WHERE key = ?`, key); err != nil {
			return 0, false, fmt.Errorf("speech cache lookup: %w", err)
		}
		return 0, false, nil
	} else if err != nil {
		return 0, false, fmt.Errorf("speech cache lookup: %w", err)
	}
	if _, err := c.DB.ExecContext(ctx, `UPDATE speech_clips SET used_at = ? WHERE key = ?`, c.now(), key); err != nil {
		return 0, false, fmt.Errorf("speech cache lookup: %w", err)
	}
	return seconds, true, nil
}

// Put stores a clip's WAV (through a temporary file and a rename) and its
// row, replacing one of the same key, and then drops the least recently
// used clips, never the new one, until the total is within the cap.
func (c *Cache) Put(ctx context.Context, clip Clip, wav []byte) error {
	final, ok := c.Path(clip.Key)
	if !ok || len(wav) == 0 || len(clip.ModelSHA) != 64 || len(clip.VoiceSHA) != 64 || !(clip.Seconds >= 0) {
		return errors.New("speech cache: not a clip")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	dir := filepath.Dir(final)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("speech cache: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("speech cache: %w", err)
	}
	_, werr := tmp.Write(wav)
	cerr := tmp.Close()
	if werr == nil && cerr == nil {
		werr = os.Rename(tmp.Name(), final)
	}
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("speech cache: %w", errors.Join(werr, cerr))
	}
	gone, err := c.insertAndEvict(ctx, clip, int64(len(wav)))
	if err != nil {
		_ = os.Remove(final)
		return err
	}
	for _, k := range gone {
		if p, ok := c.Path(k); ok {
			if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("speech cache: remove an evicted clip: %w", err)
			}
		}
	}
	return nil
}

func (c *Cache) insertAndEvict(ctx context.Context, clip Clip, size int64) ([]string, error) {
	tx, err := dbx.BeginWrite(ctx, c.DB)
	if err != nil {
		return nil, fmt.Errorf("speech cache: %w", err)
	}
	defer tx.Rollback()
	now := c.now()
	if _, err := tx.ExecContext(ctx, `INSERT INTO speech_clips (key, bytes, seconds, model_sha, voice_sha, created_at, used_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET bytes = excluded.bytes, seconds = excluded.seconds, model_sha = excluded.model_sha,
			voice_sha = excluded.voice_sha, used_at = excluded.used_at`,
		clip.Key, size, clip.Seconds, clip.ModelSHA, clip.VoiceSHA, now, now); err != nil {
		return nil, fmt.Errorf("speech cache: store a clip: %w", err)
	}
	var total int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM speech_clips`).Scan(&total); err != nil {
		return nil, fmt.Errorf("speech cache: %w", err)
	}
	var gone []string
	if total > c.capBytes() {
		rows, err := tx.QueryContext(ctx, `SELECT key, bytes FROM speech_clips WHERE key <> ? ORDER BY used_at, key`, clip.Key)
		if err != nil {
			return nil, fmt.Errorf("speech cache: %w", err)
		}
		for total > c.capBytes() && rows.Next() {
			var k string
			var b int64
			if err := rows.Scan(&k, &b); err != nil {
				rows.Close()
				return nil, fmt.Errorf("speech cache: %w", err)
			}
			gone = append(gone, k)
			total -= b
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, fmt.Errorf("speech cache: %w", err)
		}
		for _, k := range gone {
			if _, err := tx.ExecContext(ctx, `DELETE FROM speech_clips WHERE key = ?`, k); err != nil {
				return nil, fmt.Errorf("speech cache: evict: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("speech cache: %w", err)
	}
	return gone, nil
}

// Bytes is the size of the cached clips, as their rows record it (Server
// admin → Speech).
func (c *Cache) Bytes(ctx context.Context) (int64, error) {
	return ClipTable{DB: c.DB, Dir: c.Dir}.Bytes(ctx)
}

// Reconcile runs at start, before any request: a file under Dir that is not
// a clip with a row (an orphan, a temporary file a crash left behind, or
// anything else) is removed, and a row whose file is gone (a restored
// backup leaves speech-cache/ out) is dropped. It answers how many files
// and rows went.
func (c *Cache) Reconcile(ctx context.Context) (files, rows int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := map[string]bool{}
	r, err := c.DB.QueryContext(ctx, `SELECT key FROM speech_clips`)
	if err != nil {
		return 0, 0, fmt.Errorf("speech cache reconcile: %w", err)
	}
	for r.Next() {
		var k string
		if err := r.Scan(&k); err != nil {
			r.Close()
			return 0, 0, fmt.Errorf("speech cache reconcile: %w", err)
		}
		keys[k] = false // not seen on disk yet
	}
	if err := errors.Join(r.Err(), r.Close()); err != nil {
		return 0, 0, fmt.Errorf("speech cache reconcile: %w", err)
	}
	err = filepath.WalkDir(c.Dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		key := strings.TrimSuffix(d.Name(), ".wav")
		if want, ok := c.Path(key); ok && want == p && d.Type().IsRegular() {
			if _, known := keys[key]; known {
				keys[key] = true
				return nil
			}
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		files++
		return nil
	})
	if err != nil {
		return files, 0, fmt.Errorf("speech cache reconcile: %w", err)
	}
	for k, onDisk := range keys {
		if onDisk {
			continue
		}
		if _, err := c.DB.ExecContext(ctx, `DELETE FROM speech_clips WHERE key = ?`, k); err != nil {
			return files, rows, fmt.Errorf("speech cache reconcile: %w", err)
		}
		rows++
	}
	return files, rows, nil
}

// Clear empties the cache (Server admin → Speech → Empty cache): the files,
// then the rows, while no clip is being stored. The service's map of recent
// Japanese keys is emptied with it (the generation moves on after the
// rows are gone, even when emptying failed half-way).
func (c *Cache) Clear(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	defer c.gen.Add(1)
	return ClipTable{DB: c.DB, Dir: c.Dir}.Clear(ctx)
}
