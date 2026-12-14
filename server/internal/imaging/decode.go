package imaging

import (
	"context"
	"image/color"
	"sync"
)

// MaxDecodedBytes caps a decoded picture, checked from the header before any
// pixel is decoded: 25 MP at 4 bytes a pixel, so a 16-bit picture (8 bytes a
// pixel) may have half as many pixels.
const MaxDecodedBytes = 100 << 20

// BytesPerPixel is what the standard decoders allocate per pixel for a
// colour model (YCbCr counted as 4:4:4, the largest).
func BytesPerPixel(m color.Model) int64 {
	switch m {
	case color.RGBA64Model, color.NRGBA64Model:
		return 8
	case color.Gray16Model:
		return 2
	case color.GrayModel, color.AlphaModel:
		return 1
	case color.YCbCrModel:
		return 3
	}
	if _, ok := m.(color.Palette); ok {
		return 1
	}
	return 4
}

// DecodeSlots is how many pictures the server decodes at once, for every
// caller together (journal photos, profile pictures, profile pictures in a
// restored archive): a 25 megapixel decode holds about 100 MB.
const DecodeSlots = 2

var slots = make(chan struct{}, DecodeSlots)

// AcquireDecode waits for a decode slot or for ctx to end. The release
// gives the slot back; calling it more than once is harmless.
func AcquireDecode(ctx context.Context) (release func(), err error) {
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	var once sync.Once
	return func() { once.Do(func() { <-slots }) }, nil
}
