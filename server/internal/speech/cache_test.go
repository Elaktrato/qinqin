package speech

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

// The clip key is cache.json's: the derived key and every case's message
// and key, under the test secret.
func TestClipKeyContract(t *testing.T) {
	var fx struct {
		Label         string `json:"label"`
		SecretHex     string `json:"secretHex"`
		DerivedKeyHex string `json:"derivedKeyHex"`
		Keys          []struct {
			Name        string `json:"name"`
			ModelSHA256 string `json:"modelSha256"`
			VoiceSHA256 string `json:"voiceSha256"`
			Speed       string `json:"speed"`
			IDs         []int  `json:"ids"`
			Message     string `json:"message"`
			Key         string `json:"key"`
		} `json:"keys"`
	}
	contract(t, "cache.json", &fx)
	if fx.Label != CacheLabel {
		t.Errorf("label %q, want %q", fx.Label, CacheLabel)
	}
	secret, _ := hex.DecodeString(fx.SecretHex)
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(CacheLabel))
	if got := hex.EncodeToString(m.Sum(nil)); got != fx.DerivedKeyHex {
		t.Errorf("derived key %s, want %s", got, fx.DerivedKeyHex)
	}
	s := testSealer(t)
	for _, c := range fx.Keys {
		speed, err := strconv.ParseFloat(c.Speed, 64)
		if err != nil {
			t.Fatal(err)
		}
		if got := ClipKey(s, c.ModelSHA256, c.VoiceSHA256, speed, c.IDs); got != c.Key {
			t.Errorf("%s: key %s, want %s", c.Name, got, c.Key)
		}
		if !ValidKey(c.Key) {
			t.Errorf("%s: %s is not a valid key", c.Name, c.Key)
		}
	}
	for _, bad := range []string{"", "abc", strings.Repeat("A", 64), strings.Repeat("g", 64), strings.Repeat("a", 63) + "/", "../" + strings.Repeat("a", 61)} {
		if ValidKey(bad) {
			t.Errorf("ValidKey(%q) = true", bad)
		}
	}
}

// The rows hold exactly cache.json's columns: no text and no user.
func TestClipRowsHoldNoTextAndNoUser(t *testing.T) {
	var fx struct {
		Row struct {
			Columns   []string `json:"columns"`
			Forbidden []string `json:"forbidden"`
		} `json:"row"`
	}
	contract(t, "cache.json", &fx)
	sqlDB := dbtest.Open(t)
	rows, err := sqlDB.Query(`SELECT name FROM pragma_table_info('speech_clips') ORDER BY cid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		cols = append(cols, c)
	}
	if !slices.Equal(cols, fx.Row.Columns) {
		t.Errorf("columns %v, want %v", cols, fx.Row.Columns)
	}
	for _, c := range cols {
		if slices.Contains(fx.Row.Forbidden, c) || strings.Contains(c, "user") || strings.Contains(c, "text") {
			t.Errorf("speech_clips has the column %s", c)
		}
	}
}

// fixedKey turns a case's one-letter key into a valid key of the same
// order.
func fixedKey(k string) string { return strings.Repeat(k, 64) }

var testSHA = strings.Repeat("0", 64)

// The eviction cases of cache.json: the least recently used clips go
// first (then the smaller key), never the new one, and a hit keeps a clip.
func TestCacheEvictionContract(t *testing.T) {
	var fx struct {
		Eviction struct {
			Cases []struct {
				Name   string `json:"name"`
				Cap    int64  `json:"cap"`
				Stored []struct {
					Key    string `json:"key"`
					Bytes  int    `json:"bytes"`
					UsedAt string `json:"usedAt"`
				} `json:"stored"`
				Hits []struct {
					Key    string `json:"key"`
					UsedAt string `json:"usedAt"`
				} `json:"hits"`
				New struct {
					Key    string `json:"key"`
					Bytes  int    `json:"bytes"`
					UsedAt string `json:"usedAt"`
				} `json:"new"`
				Expect []string `json:"expect"`
			} `json:"cases"`
		} `json:"eviction"`
	}
	contract(t, "cache.json", &fx)
	ctx := context.Background()
	for _, c := range fx.Eviction.Cases {
		t.Run(c.Name, func(t *testing.T) {
			sqlDB := dbtest.Open(t)
			cache := NewCache(sqlDB, t.TempDir(), c.Cap)
			at := func(s string) func() time.Time {
				ts, err := time.Parse(time.RFC3339, s)
				if err != nil {
					t.Fatal(err)
				}
				return func() time.Time { return ts }
			}
			for _, st := range c.Stored {
				cache.Now = at(st.UsedAt)
				if err := cache.Put(ctx, Clip{Key: fixedKey(st.Key), Seconds: 0.5, ModelSHA: testSHA, VoiceSHA: testSHA}, make([]byte, st.Bytes)); err != nil {
					t.Fatal(err)
				}
			}
			for _, h := range c.Hits {
				cache.Now = at(h.UsedAt)
				if _, ok, err := cache.Lookup(ctx, fixedKey(h.Key)); err != nil || !ok {
					t.Fatalf("hit %s: %v %v", h.Key, ok, err)
				}
			}
			cache.Now = at(c.New.UsedAt)
			if err := cache.Put(ctx, Clip{Key: fixedKey(c.New.Key), Seconds: 0.5, ModelSHA: testSHA, VoiceSHA: testSHA}, make([]byte, c.New.Bytes)); err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, k := range c.Expect {
				want = append(want, fixedKey(k))
			}
			rows, err := sqlDB.Query(`SELECT key FROM speech_clips ORDER BY key`)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for rows.Next() {
				var k string
				if err := rows.Scan(&k); err != nil {
					t.Fatal(err)
				}
				got = append(got, k)
			}
			rows.Close()
			if !slices.Equal(got, want) {
				t.Errorf("rows %v, want %v", short(got), short(want))
			}
			// The files follow the rows.
			for _, k := range []string{"a", "b", "c", "d"} {
				p, _ := cache.Path(fixedKey(k))
				_, err := os.Stat(p)
				if exists := err == nil; exists != slices.Contains(c.Expect, k) {
					t.Errorf("file of %s exists %v, want %v", k, exists, !exists)
				}
			}
		})
	}
}

func short(keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k[:1]
	}
	return out
}

// The files live at <data>/speech-cache/<k[:2]>/<k>.wav with no temporary
// file left; a row whose file is gone is a miss and is dropped; Clear
// empties files and rows; Bytes sums the rows.
func TestCacheFilesAndClear(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	data := t.TempDir()
	cache := NewCache(sqlDB, data, 0)
	key := fixedKey("e")
	if err := cache.Put(ctx, Clip{Key: key, Seconds: 1.25, ModelSHA: testSHA, VoiceSHA: testSHA}, []byte("RIFF....")); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(data, CacheDir, key[:2], key+".wav")
	if p, _ := cache.Path(key); p != want {
		t.Errorf("path %s, want %s", p, want)
	}
	entries, err := os.ReadDir(filepath.Dir(want))
	if err != nil || len(entries) != 1 || entries[0].Name() != key+".wav" {
		t.Errorf("files %v %v, want only the clip", entries, err)
	}
	if n, err := cache.Bytes(ctx); err != nil || n != 8 {
		t.Errorf("Bytes = %d %v, want 8", n, err)
	}
	if s, ok, err := cache.Lookup(ctx, key); err != nil || !ok || s != 1.25 {
		t.Errorf("Lookup = %v %v %v", s, ok, err)
	}
	if _, ok, err := cache.Lookup(ctx, "not a key"); err != nil || ok {
		t.Errorf("an invalid key: %v %v", ok, err)
	}
	if err := os.Remove(want); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cache.Lookup(ctx, key); err != nil || ok {
		t.Errorf("a clip whose file is gone: %v %v, want a miss", ok, err)
	}
	if n, _ := cache.Bytes(ctx); n != 0 {
		t.Errorf("the row of the gone file stays: %d bytes", n)
	}
	if err := cache.Put(ctx, Clip{Key: key, Seconds: 1, ModelSHA: testSHA, VoiceSHA: testSHA}, []byte("RIFF")); err != nil {
		t.Fatal(err)
	}
	if err := cache.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if n, _ := cache.Bytes(ctx); n != 0 {
		t.Errorf("after Clear: %d bytes", n)
	}
	if _, err := os.Stat(filepath.Join(data, CacheDir)); !os.IsNotExist(err) {
		t.Errorf("after Clear the folder stays: %v", err)
	}
	if err := cache.Put(ctx, Clip{Key: "bad", ModelSHA: testSHA, VoiceSHA: testSHA}, []byte("x")); err == nil {
		t.Error("a clip with a bad key was stored")
	}
}

// The start-up reconcile removes every file that is not a clip with a row
// (an orphan, a temporary file, a clip in the wrong folder, anything else)
// and drops every row whose file is gone; a clip with both stays.
func TestCacheReconcile(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	data := t.TempDir()
	cache := NewCache(sqlDB, data, 0)
	kept, rowOnly, fileOnly := fixedKey("a"), fixedKey("b"), fixedKey("c")
	for _, k := range []string{kept, rowOnly} {
		if err := cache.Put(ctx, Clip{Key: k, Seconds: 1, ModelSHA: testSHA, VoiceSHA: testSHA}, []byte("RIFF")); err != nil {
			t.Fatal(err)
		}
	}
	rowOnlyPath, _ := cache.Path(rowOnly)
	if err := os.Remove(rowOnlyPath); err != nil {
		t.Fatal(err)
	}
	fileOnlyPath, _ := cache.Path(fileOnly)
	dir := filepath.Join(data, CacheDir)
	strays := []string{
		fileOnlyPath,
		filepath.Join(dir, kept[:2], ".tmp-123"),
		filepath.Join(dir, "zz", kept+".wav"), // a clip in the wrong folder
		filepath.Join(dir, "notes.txt"),
	}
	for _, p := range strays {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files, rows, err := cache.Reconcile(ctx)
	if err != nil || files != len(strays) || rows != 1 {
		t.Fatalf("Reconcile = %d files, %d rows, %v; want %d, 1", files, rows, err, len(strays))
	}
	for _, p := range strays {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s stays", p)
		}
	}
	if _, ok, err := cache.Lookup(ctx, kept); err != nil || !ok {
		t.Errorf("the kept clip: %v %v", ok, err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM speech_clips`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d rows, %v; want the kept clip's only", n, err)
	}
	// An empty data directory (no cache yet) is nothing to do.
	if files, rows, err := NewCache(sqlDB, t.TempDir(), 0).Reconcile(ctx); err != nil || files != 0 || rows != 1 {
		t.Errorf("no folder: %d %d %v (the kept row's file is not in that folder)", files, rows, err)
	}
}
