package offlinedict

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"qinqin/internal/realdict"
)

// TestRealPackSizes builds the offline files of the shipped dictionaries (plugins/data: CC-CEDICT, JMdict and
// KANJIDIC2, whole) and logs their sizes; the numbers are the plan's sizes table
// (docs/superpowers/plans/2026-12-07-455-offline.md). It holds the limits the device side is designed for: about 1
// MiB per chunk, and downloads within twice the plan's estimates. With QINQIN_OFFLINE_FILES_OUT set to a directory it
// also writes each file there (<pack>/<n>.ndjson.gz and <pack>/chunks.json), for the web's measure of the space the
// files take on a device (apps/web/src/lib/offline/deviceSize.real.test.ts, QINQIN_OFFLINE_FILES), with the
// builder's device estimate (deviceBytes in chunks.json) that the web test compares with its measure.
func TestRealPackSizes(t *testing.T) {
	cases := []struct {
		pack     string
		maxBytes int64
	}{
		{"cedict", 12 << 20},
		{"jmdict", 24 << 20},
		{"kanjidic2", 2 << 20},
	}
	for _, c := range cases {
		t.Run(c.pack, func(t *testing.T) {
			w := newWorld(t)
			start := time.Now()
			id := realdict.ImportAll(t, w.db, c.pack)
			imported := time.Since(start)
			start = time.Now()
			w.build(dictionarySubject(id))
			took := time.Since(start)
			cur, _, err := w.store.current(context.Background(), dictionarySubject(id))
			if err != nil || cur == nil {
				t.Fatalf("no file: %v", err)
			}
			var largest int64
			for _, ch := range cur.chunks {
				largest = max(largest, ch.Bytes)
			}
			var plain int64
			for _, l := range w.lines(dictionarySubject(id), cur.revision) {
				plain += int64(len(l)) + 1
			}
			t.Logf("%s: %d entries, NDJSON %d bytes, download %d bytes in %d chunks (largest %d), device estimate %d bytes; import %v, build %v",
				c.pack, cur.items, plain, cur.bytes, len(cur.chunks), largest, cur.deviceBytes, imported.Round(time.Millisecond), took.Round(time.Millisecond))
			if out := os.Getenv("QINQIN_OFFLINE_FILES_OUT"); out != "" {
				dir := filepath.Join(out, c.pack)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for i := range cur.chunks {
					raw, err := os.ReadFile(filepath.Join(w.store.revisionDir(dictionarySubject(id), cur.revision), chunkName(i)))
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, chunkName(i)), raw, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				meta, _ := json.Marshal(map[string]any{"pack": c.pack, "entries": cur.items, "bytes": cur.bytes, "deviceBytes": cur.deviceBytes, "chunks": cur.chunks})
				if err := os.WriteFile(filepath.Join(dir, "chunks.json"), meta, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if cur.deviceBytes <= cur.bytes {
				t.Errorf("device estimate %d bytes, not more than the %d bytes download", cur.deviceBytes, cur.bytes)
			}
			if cur.bytes > c.maxBytes {
				t.Errorf("download %d bytes, more than %d", cur.bytes, c.maxBytes)
			}
			if largest > ChunkTarget+ChunkTarget/2 {
				t.Errorf("a chunk of %d bytes, more than 1.5 MiB", largest)
			}
		})
	}
}
