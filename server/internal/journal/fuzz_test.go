package journal

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

// FuzzNormalizePhoto: a journal photo upload (#324). Nothing panics; what
// is accepted is re-encoded as a JPEG.
func FuzzNormalizePhoto(f *testing.F) {
	if b, err := os.ReadFile("testdata/photo.webp"); err == nil {
		f.Add(b)
	}
	var buf bytes.Buffer
	png.Encode(&buf, solid(6, 4))
	f.Add(buf.Bytes())
	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := NormalizePhoto(data)
		if err == nil && (len(out) < 3 || out[0] != 0xFF || out[1] != 0xD8) {
			t.Fatal("an accepted photo is not stored as a JPEG")
		}
	})
}
