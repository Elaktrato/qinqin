package epub_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/library/epub"
)

// peakHeap runs f and answers the most heap in use above the start while
// it ran, sampled every millisecond.
func peakHeap(f func()) uint64 {
	runtime.GC()
	var start runtime.MemStats
	runtime.ReadMemStats(&start)
	var peak uint64
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapInuse)
			select {
			case <-done:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	f()
	close(done)
	<-stopped
	return peak - min(peak, start.HeapInuse)
}

// A chapter's tags and text runs are tokenized with a capped buffer: one
// that is over it makes the epub unreadable, one at the cap still reads.
func TestParseTokenCap(t *testing.T) {
	lowered(t, func(l *epub.Limits) { l.Token = 256 })
	wantInvalid(t, "long tag", simple(t, `<p>你好</p><b`+strings.Repeat(" a", 200)+`>x</b>`))
	wantInvalid(t, "long text run", simple(t, `<p>`+strings.Repeat("你", 200)+`</p>`))
	wantInvalid(t, "long tag in the head", buildEpub(t, "zh", map[string]string{
		"a": `<html><head><link rel="stylesheet"` + strings.Repeat(" a", 200) + `/></head><body><p>你好</p></body></html>`,
	}, []string{"a"}, []string{"a"}))
	_, chs, err := parse(t, simple(t, `<p class="x" id="y">`+strings.Repeat("你", 40)+`</p>`))
	if err != nil || len(chs) != 1 {
		t.Fatalf("a chapter under the cap: %d chapters, err %v", len(chs), err)
	}
}

// One tag with millions of short attributes in a chapter within the upload
// cap is refused without holding a span for each of them.
func TestParseManyAttributesMemoryIsBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<p>你好</p><b`)
	for i := 0; b.Len() < 45<<20; i++ {
		b.WriteString(" " + strconv.FormatInt(int64(i), 36))
	}
	b.WriteString(`>x</b>`)
	data := simple(t, b.String())
	b.Reset()
	if len(data) > 20<<20 {
		t.Fatalf("the epub is %d bytes, over the upload cap", len(data))
	}
	var err error
	grew := peakHeap(func() { _, _, err = parse(t, data) })
	t.Logf("a %d KiB epub: err=%v, peak heap %d MiB", len(data)>>10, err, grew>>20)
	if err == nil {
		t.Error("an epub with a 45 MiB tag was read")
	}
	if grew > 512<<20 {
		t.Errorf("a %d KiB epub needed %d MiB of heap, more than 512 MiB", len(data)>>10, grew>>20)
	}
}

// A picture written into the chapter as a data address of a few MiB is one
// long tag, still under the cap: the chapter reads.
func TestParseInlinePictureReads(t *testing.T) {
	const b64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	data := make([]byte, 3<<20)
	x := uint32(1)
	for i := range data {
		x = x*1664525 + 1013904223 // a picture's bytes do not compress
		data[i] = b64[x>>26]
	}
	img := `<img src="data:image/png;base64,` + string(data) + `"/>`
	_, chs, err := parse(t, simple(t, `<p>你好</p>`+img+`<p>再见</p>`))
	if err != nil || len(chs) != 1 {
		t.Fatalf("a chapter with an inline picture: %d chapters, err %v", len(chs), err)
	}
}
