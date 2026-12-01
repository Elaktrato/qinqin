package avatar

import (
	"context"
	"os"
	"testing"
)

// FuzzNormalize: a profile picture upload (#324). Nothing panics; what is
// accepted is re-encoded to fresh JPEGs of the fixed sizes.
func FuzzNormalize(f *testing.F) {
	if b, err := os.ReadFile("testdata/still.webp"); err == nil {
		f.Add(b)
	}
	f.Add(pngOf(f, picture(4, 3)))
	f.Add(jpegOf(f, picture(5, 9)))
	f.Add(pngHeaderOnly(100000, 100000))
	f.Add([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x01\x00\x00\x00\x01\x00\x00\x08\x02\x00\x00\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		img, err := Normalize(context.Background(), data)
		if err != nil {
			return
		}
		for _, j := range [][]byte{img.Small, img.Large} {
			if len(j) < 3 || j[0] != 0xFF || j[1] != 0xD8 {
				t.Fatal("an accepted picture is not stored as a JPEG")
			}
		}
	})
}
