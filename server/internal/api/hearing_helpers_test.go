package api_test

import "encoding/binary"

// testWAV is a 16 kHz mono 16-bit WAV of ms milliseconds holding a quiet
// square wave: what the web app sends POST /api/hearing (#430).
func testWAV(ms int) []byte {
	b := silentWAV(ms)
	for i := 44; i+1 < len(b); i += 2 {
		if (i/40)%2 == 0 {
			b[i] = 0x40
		}
	}
	return b
}

// silentWAV is testWAV with every sample zero (the fake hears nothing).
func silentWAV(ms int) []byte {
	data := ms * 16000 / 1000 * 2
	b := make([]byte, 44+data)
	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+data))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(data))
	return b
}
