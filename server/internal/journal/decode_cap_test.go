package journal

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
)

// A small 16-bit PNG decodes to 8 bytes a pixel: 25 MP is 200 MB before the
// canvas, past the 100 MiB a decode slot budgets for (#424). The header
// check refuses it before any pixel is decoded, as the avatar path does.
func TestNormalizePhotoRefusesPicturesTooLargeOnceDecoded(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewNRGBA64(image.Rect(0, 0, 4000, 4000)) // 16 MP, 128 MB decoded
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if _, err := NormalizePhoto(buf.Bytes()); !errors.Is(err, ErrImageTooLarge) {
		t.Errorf("16-bit 4000×4000 PNG: err = %v, want ErrImageTooLarge", err)
	}
}
