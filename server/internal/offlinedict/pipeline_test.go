package offlinedict

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A chunk the packer cannot create fails the build: a later line or finish answers the error, and nothing hangs.
func TestPackingErrorFailsTheBuild(t *testing.T) {
	for _, end := range []string{"finish", "abort"} {
		t.Run(end, func(t *testing.T) {
			cw := newChunkWriter(filepath.Join(t.TempDir(), "missing"), dictionarySubject(1), 64)
			var err error
			for i := 0; i < 20000 && err == nil; i++ {
				err = cw.line(i, "a line long enough to fill batches soon")
			}
			if end == "abort" {
				cw.abort() // ends the stages and closes the chunk; it must not hang or panic
				if cw.work != nil {
					t.Fatal("abort left the stages running")
				}
				return
			}
			if _, _, _, ferr := cw.finish(); err == nil {
				err = ferr
			}
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("error %v, want the missing directory's", err)
			}
		})
	}
}

// A panic of the estimator comes back as the build's error instead of ending the process.
func TestEstimatorPanicFailsTheBuild(t *testing.T) {
	cw := newChunkWriter(t.TempDir(), dictionarySubject(1), ChunkTarget)
	cw.device = nil // the estimator panics on its first batch
	for i := 0; i < 5000; i++ {
		if err := cw.line(i, "a line long enough to fill batches soon"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, _, err := cw.finish(); err == nil || !strings.Contains(err.Error(), "device estimate") {
		t.Fatalf("finish after an estimator panic answered %v", err)
	}
}

// A file of many batches keeps every line's chunk and place: the writer's estimate is the one of the same lines fed
// one by one, at the places the chunks hold them.
func TestManyBatchesKeepChunkPlaces(t *testing.T) {
	var lines []string
	for i := 1; len(strings.Join(lines, "\n")) < 5*batchBytes; i++ {
		lines = append(lines,
			fmt.Sprintf(`["e",%d,"word",0,false,{},[["中文%d",[],1]],[["pinyin","zhōng wén","zhongwen",[],0]]]`, i, i),
			fmt.Sprintf(`["s",%d,0,["n"],[],["meaning number %d","another gloss"],[],""]`, i, i))
	}
	sub := dictionarySubject(1)
	chunks, got := chunked(t, sub, lines, 1<<10)
	if len(chunks) < 5 {
		t.Fatalf("%d chunks, want many", len(chunks))
	}
	want := newDeviceEstimate(sub)
	for c, part := range chunks {
		for i, l := range part {
			want.add([]byte(l+"\n"), c, i)
		}
	}
	if w := want.bytes(); got != w || w == 0 {
		t.Errorf("device bytes %d, one by one %d", got, w)
	}
}

// A panic of the packer comes back as the build's error too, and the half-written chunk is not touched again.
func TestPackerPanicFailsTheBuild(t *testing.T) {
	dir := t.TempDir()
	cw := newChunkWriter(dir, dictionarySubject(1), 64)
	f, err := os.Create(filepath.Join(dir, chunkName(0)))
	if err != nil {
		t.Fatal(err)
	}
	cw.packer.f = f // an open chunk without its gzip writer: the first write panics
	for i := 0; i < 5000 && err == nil; i++ {
		err = cw.line(i, "a line long enough to fill batches soon")
	}
	if _, _, _, ferr := cw.finish(); err == nil {
		err = ferr
	}
	if err == nil || !strings.Contains(err.Error(), "packing a chunk") {
		t.Fatalf("error %v, want the packer's panic", err)
	}
	if cw.packer.f != nil || len(cw.packer.chunks) != 0 {
		t.Fatal("the half-written chunk was kept or closed as a chunk")
	}
}
