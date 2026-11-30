// Package aispeech keeps the clips AI voices made for each user (#301,
// docs/contracts/audio/): keyed by a hash of the text and the voice, at most
// CapBytes per user, the least recently used dropped first. Rows hold no text;
// the audio lives in files under <data>/ai-speech/<user id>/.
package aispeech

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/unicode/norm"
)

// The rules of docs/contracts/audio/ai-voice.json.
const (
	// Prefix starts every hashed key (cacheKey.prefix).
	Prefix = "qinqin-ai-speech-1"
	// CapBytes is one user's cache (limits.capBytes: the owner's 200 MB).
	CapBytes int64 = 200_000_000
	// MaxTextRunes caps the text of one request (limits.maxTextRunes).
	MaxTextRunes = 300
	// GenerationSpeed is the speed every clip is made at (limits.generationSpeed).
	GenerationSpeed = "1"
	// Dir is the folder under the data directory (auth.UserDirs names it too).
	Dir = "ai-speech"
)

// stampLayout keeps the time stamps of a fixed width, so text order is time order.
const stampLayout = "2006-01-02T15:04:05.000000000Z"

// Normalize is the text a key is made from: NFC, trimmed.
func Normalize(text string) string { return strings.TrimSpace(norm.NFC.String(text)) }

// Key is the cache key of a clip (cacheKey): lowercase hex sha256 over the
// prefix and the fields, one per line, the text normalised.
func Key(text, lang, provider, model, voice, speed string) string {
	sum := sha256.Sum256([]byte(Prefix + "\n" + lang + "\n" + provider + "\n" + model + "\n" + voice + "\n" + speed + "\n" + Normalize(text)))
	return hex.EncodeToString(sum[:])
}

// Clip describes a stored clip (never its text).
type Clip struct {
	Key, Provider, Model, Voice, Lang string
	MediaType, Ext                    string
}

// Store reads and writes the clips. Cap 0 is CapBytes.
type Store struct {
	DB      *sql.DB
	DataDir string
	Cap     int64
	Now     func() time.Time

	mu sync.Mutex // one writer at a time: the eviction sees every new clip
}

var errBadClip = errors.New("aispeech: bad clip")

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Store) capBytes() int64 {
	if s.Cap > 0 {
		return s.Cap
	}
	return CapBytes
}

func validKey(k string) bool {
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

func validExt(e string) bool { return e == "mp3" || e == "wav" }

// UserDir is the folder of one user's clips.
func (s *Store) UserDir(userID int64) string {
	return filepath.Join(s.DataDir, Dir, strconv.FormatInt(userID, 10))
}

func (s *Store) path(userID int64, key, ext string) string {
	return filepath.Join(s.UserDir(userID), key+"."+ext)
}

// Get answers the user's clip of key with its media type and refreshes its
// last use. A row whose file is gone (a server restored from a backup, which
// leaves the folder out) is removed and reads as a miss.
func (s *Store) Get(ctx context.Context, userID int64, key string) ([]byte, string, bool, error) {
	if !validKey(key) {
		return nil, "", false, nil
	}
	var mediaType, ext string
	err := s.DB.QueryRowContext(ctx, `SELECT media_type, ext FROM ai_speech_clips WHERE user_id = ? AND key = ?`, userID, key).Scan(&mediaType, &ext)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", false, nil
	}
	if err != nil {
		return nil, "", false, err
	}
	audio, err := os.ReadFile(s.path(userID, key, ext))
	if errors.Is(err, os.ErrNotExist) {
		_, derr := s.DB.ExecContext(ctx, `DELETE FROM ai_speech_clips WHERE user_id = ? AND key = ?`, userID, key)
		return nil, "", false, derr
	}
	if err != nil {
		return nil, "", false, err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE ai_speech_clips SET used_at = ? WHERE user_id = ? AND key = ?`,
		s.now().Format(stampLayout), userID, key); err != nil {
		return nil, "", false, err
	}
	return audio, mediaType, true, nil
}

// Put stores a clip (replacing one of the same key) and then drops the
// user's least recently used clips, never the new one, until the total is
// within the cap.
func (s *Store) Put(ctx context.Context, userID int64, c Clip, audio []byte) error {
	if !validKey(c.Key) || !validExt(c.Ext) || len(audio) == 0 {
		return errBadClip
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.UserDir(userID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(audio)
	cerr := tmp.Close()
	final := s.path(userID, c.Key, c.Ext)
	if werr == nil && cerr == nil {
		werr = os.Rename(tmp.Name(), final)
	}
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		return errors.Join(werr, cerr)
	}
	now := s.now().Format(stampLayout)
	gone, err := s.insertAndEvict(ctx, userID, c, int64(len(audio)), now)
	if err != nil {
		_ = os.Remove(final)
		return err
	}
	for _, g := range gone {
		if g.Key == c.Key {
			continue
		}
		if err := os.Remove(s.path(userID, g.Key, g.Ext)); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("aispeech: remove an evicted clip of user %d: %v", userID, err)
		}
	}
	return nil
}

func (s *Store) insertAndEvict(ctx context.Context, userID int64, c Clip, size int64, now string) ([]Clip, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// A replaced clip of another type leaves its old file behind: remove it with the evicted ones.
	var gone []Clip
	var oldExt string
	if err := tx.QueryRowContext(ctx, `SELECT ext FROM ai_speech_clips WHERE user_id = ? AND key = ?`, userID, c.Key).Scan(&oldExt); err == nil && oldExt != c.Ext {
		defer func() { _ = os.Remove(s.path(userID, c.Key, oldExt)) }()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ai_speech_clips (user_id, key, provider, model, voice, lang, media_type, ext, bytes, created_at, used_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET provider = excluded.provider, model = excluded.model, voice = excluded.voice,
			lang = excluded.lang, media_type = excluded.media_type, ext = excluded.ext, bytes = excluded.bytes,
			created_at = excluded.created_at, used_at = excluded.used_at`,
		userID, c.Key, c.Provider, c.Model, c.Voice, c.Lang, c.MediaType, c.Ext, size, now, now); err != nil {
		return nil, fmt.Errorf("store clip: %w", err)
	}
	var total int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM ai_speech_clips WHERE user_id = ?`, userID).Scan(&total); err != nil {
		return nil, err
	}
	if total > s.capBytes() {
		rows, err := tx.QueryContext(ctx, `SELECT key, ext, bytes FROM ai_speech_clips WHERE user_id = ? AND key <> ? ORDER BY used_at, key`, userID, c.Key)
		if err != nil {
			return nil, err
		}
		for rows.Next() && total > s.capBytes() {
			var g Clip
			var b int64
			if err := rows.Scan(&g.Key, &g.Ext, &b); err != nil {
				rows.Close()
				return nil, err
			}
			gone = append(gone, g)
			total -= b
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
		for _, g := range gone {
			if _, err := tx.ExecContext(ctx, `DELETE FROM ai_speech_clips WHERE user_id = ? AND key = ?`, userID, g.Key); err != nil {
				return nil, err
			}
		}
	}
	return gone, tx.Commit()
}

// Usage is the size and the number of the user's clips.
func (s *Store) Usage(ctx context.Context, userID int64) (int64, int, error) {
	var bytes int64
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0), COUNT(*) FROM ai_speech_clips WHERE user_id = ?`, userID).Scan(&bytes, &n)
	return bytes, n, err
}

// Clear removes every clip of the user, rows and files.
func (s *Store) Clear(ctx context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM ai_speech_clips WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return os.RemoveAll(s.UserDir(userID))
}

// Keys lists the user's clip keys, sorted (tests and the contract check).
func (s *Store) Keys(ctx context.Context, userID int64) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT key FROM ai_speech_clips WHERE user_id = ? ORDER BY key`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
