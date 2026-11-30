package aispeech

import (
	"context"
	"os"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	return &Store{DB: dbtest.Open(t), DataDir: t.TempDir(), Now: time.Now}
}

func clipFor(text string) Clip {
	return Clip{Key: Key(text, "zh", "openai", "tts-1", "nova", GenerationSpeed), Provider: "openai", Model: "tts-1", Voice: "nova", Lang: "zh", MediaType: "audio/mpeg", Ext: "mp3"}
}

func TestStoreRoundTripAndIsolation(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	c := clipFor("你好")
	if _, _, ok, err := s.Get(ctx, 1, c.Key); ok || err != nil {
		t.Fatalf("empty store: %v %v", ok, err)
	}
	if err := s.Put(ctx, 1, c, []byte("mp3-bytes")); err != nil {
		t.Fatal(err)
	}
	audio, mt, ok, err := s.Get(ctx, 1, c.Key)
	if err != nil || !ok || string(audio) != "mp3-bytes" || mt != "audio/mpeg" {
		t.Fatalf("get = %q %q %v %v", audio, mt, ok, err)
	}
	// Another user has nothing under the same key.
	if _, _, ok, _ := s.Get(ctx, 2, c.Key); ok {
		t.Error("user 2 reads user 1's clip")
	}
	if b, n, _ := s.Usage(ctx, 1); b != 9 || n != 1 {
		t.Errorf("usage = %d, %d", b, n)
	}
	if b, n, _ := s.Usage(ctx, 2); b != 0 || n != 0 {
		t.Errorf("usage of user 2 = %d, %d", b, n)
	}
	// Clearing user 2 leaves user 1 alone; clearing user 1 removes rows and files.
	if err := s.Clear(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, _ := s.Get(ctx, 1, c.Key); !ok {
		t.Error("user 2's clear removed user 1's clip")
	}
	if err := s.Clear(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if b, n, _ := s.Usage(ctx, 1); b != 0 || n != 0 {
		t.Errorf("after clear = %d, %d", b, n)
	}
	if _, err := os.Stat(s.UserDir(1)); !os.IsNotExist(err) {
		t.Errorf("folder left after clear: %v", err)
	}
}

func TestStoreMissingFileIsAMiss(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	c := clipFor("再见")
	if err := s.Put(ctx, 1, c, []byte("x")); err != nil {
		t.Fatal(err)
	}
	// A server restore brings the row back without the folder.
	if err := os.RemoveAll(s.UserDir(1)); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := s.Get(ctx, 1, c.Key); ok || err != nil {
		t.Fatalf("missing file = %v %v", ok, err)
	}
	if _, n, _ := s.Usage(ctx, 1); n != 0 {
		t.Errorf("the stale row stayed: %d", n)
	}
}

func TestStoreRefusesBadClips(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for _, c := range []Clip{{Key: "short", Ext: "mp3"}, {Key: clipFor("a").Key, Ext: "exe"}, {Key: "../" + clipFor("a").Key[3:], Ext: "mp3"}} {
		if err := s.Put(ctx, 1, c, []byte("x")); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	if err := s.Put(ctx, 1, clipFor("a"), nil); err == nil {
		t.Error("accepted an empty clip")
	}
	if _, _, ok, err := s.Get(ctx, 1, "../../etc/passwd"); ok || err != nil {
		t.Errorf("bad key get = %v %v", ok, err)
	}
}

func TestStoreReplaceKeepsOneFile(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	c := clipFor("同じ")
	if err := s.Put(ctx, 1, c, []byte("first")); err != nil {
		t.Fatal(err)
	}
	c.Ext, c.MediaType = "wav", "audio/wav"
	if err := s.Put(ctx, 1, c, []byte("second!")); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(s.UserDir(1))
	if len(entries) != 1 || entries[0].Name() != c.Key+".wav" {
		t.Errorf("files = %v", entries)
	}
	if b, n, _ := s.Usage(ctx, 1); b != 7 || n != 1 {
		t.Errorf("usage = %d, %d", b, n)
	}
}
