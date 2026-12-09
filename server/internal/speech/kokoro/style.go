package kokoro

import (
	"encoding/binary"
	"errors"
	"math"
)

const (
	// StyleRows is the number of rows of a voice file.
	StyleRows = 510
	// StyleDim is the length of one style vector.
	StyleDim = 256
	// VoiceBytes is the size of a voice file: StyleRows × StyleDim
	// little-endian float32.
	VoiceBytes = StyleRows * StyleDim * 4
)

// ErrVoice is a voice file of the wrong size.
var ErrVoice = errors.New("kokoro: a voice file is 510 x 256 float32")

// ParseVoice reads a voice file (510 rows of 256 little-endian float32).
func ParseVoice(raw []byte) ([]float32, error) {
	if len(raw) != VoiceBytes {
		return nil, ErrVoice
	}
	out := make([]float32, StyleRows*StyleDim)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
	}
	return out, nil
}

// StyleRow is the style vector for n ids (without the two pads): row
// min(n, 509) of voice. A voice of the wrong length gives nil.
func StyleRow(voice []float32, n int) []float32 {
	if len(voice) != StyleRows*StyleDim {
		return nil
	}
	row := max(0, min(n, StyleRows-1))
	return voice[row*StyleDim : (row+1)*StyleDim]
}
