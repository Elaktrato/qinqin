package offlinedict

import (
	"context"
	"testing"
	"time"

	"qinqin/internal/realdict"
)

// TestRealPackSizes builds the offline files of the shipped dictionaries (plugins/data: CC-CEDICT, JMdict and
// KANJIDIC2, whole) and logs their sizes; the numbers are the plan's sizes table
// (docs/superpowers/plans/2026-12-07-455-offline.md). It holds the limits the device side is designed for: about 1
// MiB per chunk, and downloads within twice the plan's estimates.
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
			t.Logf("%s: %d entries, NDJSON %d bytes, download %d bytes in %d chunks (largest %d); import %v, build %v",
				c.pack, cur.items, plain, cur.bytes, len(cur.chunks), largest, imported.Round(time.Millisecond), took.Round(time.Millisecond))
			if cur.bytes > c.maxBytes {
				t.Errorf("download %d bytes, more than %d", cur.bytes, c.maxBytes)
			}
			if largest > ChunkTarget+ChunkTarget/2 {
				t.Errorf("a chunk of %d bytes, more than 1.5 MiB", largest)
			}
		})
	}
}
