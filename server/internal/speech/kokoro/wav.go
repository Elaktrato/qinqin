package kokoro

import (
	"encoding/binary"
	"math"
)

const (
	// SampleRate is Kokoro's output rate.
	SampleRate = 24000
	// SilenceLevel is the largest |x| that counts as silence for the trim.
	SilenceLevel = 0.001
	// KeepSilence is how much leading and trailing silence the trim keeps:
	// 50 ms at 24 kHz.
	KeepSilence = SampleRate / 20
)

// silent compares in float32, so a sample of exactly ±0.001 is silence.
func silent(x float32) bool { return x >= -SilenceLevel && x <= SilenceLevel }

// TrimSilence cuts leading and trailing silence to at most KeepSilence
// samples each; silence inside the clip stays. It returns a subslice.
func TrimSilence(samples []float32) []float32 {
	lead := 0
	for lead < len(samples) && silent(samples[lead]) {
		lead++
	}
	if lead == len(samples) {
		return samples[:min(len(samples), KeepSilence)]
	}
	trail := 0
	for trail < len(samples) && silent(samples[len(samples)-1-trail]) {
		trail++
	}
	return samples[lead-min(lead, KeepSilence) : len(samples)-trail+min(trail, KeepSilence)]
}

// WAV encodes samples as a WAV file: 16-bit PCM, mono, at rate. Each sample
// is clamped to [-1, 1], multiplied by 32767 and rounded half away from
// zero; a non-finite sample is 0.
func WAV(samples []float32, rate int) []byte {
	data := 2 * len(samples)
	out := make([]byte, 44+data)
	copy(out[0:], "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+data))
	copy(out[8:], "WAVE")
	copy(out[12:], "fmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:], 1) // mono
	binary.LittleEndian.PutUint32(out[24:], uint32(rate))
	binary.LittleEndian.PutUint32(out[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(out[32:], 2)
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(data))
	for i, x := range samples {
		f := float64(x)
		if !finite(x) {
			f = 0
		}
		f = math.Max(-1, math.Min(1, f))
		binary.LittleEndian.PutUint16(out[44+2*i:], uint16(int16(math.Round(f*32767))))
	}
	return out
}
