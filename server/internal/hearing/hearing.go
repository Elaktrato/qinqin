// Package hearing is pronunciation feedback stages 3 and 4 (#430,
// docs/contracts/hearing/): was a recording understood as the text the
// learner meant to say, and where it was not, which sound differed.
//
// A speech recogniser (the person's AI provider or a Whisper server, see
// internal/ai) turns the recording into text; this package checks the
// recording before it is sent (CheckWAV), cleans what came back (Clean)
// and compares it with the target (Compare): unit by unit (a Chinese
// syllable, a Japanese mora, a word elsewhere), with sound-level hints
// where both sides have readings. It tests intelligibility, not
// native-likeness, and a recogniser can be wrong: the web app says so.
// Nothing is stored; the recording and both texts live in the request.
package hearing

import (
	"encoding/binary"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// The limits of one check (docs/contracts/hearing/hearing.json "limits").
const (
	// SampleRate, Channels and BitsPerSample are the only WAV the route
	// takes: what the web app encodes a take as (16 kHz is what speech
	// recognisers work at).
	SampleRate    = 16000
	Channels      = 1
	BitsPerSample = 16
	// MinMillis and MaxMillis bound a recording's length.
	MinMillis = 300
	MaxMillis = 15000
	// MaxBytes is the largest WAV: the header room and MaxMillis of audio.
	MaxBytes = 1024 + MaxMillis*SampleRate*2/1000
	// MaxTextRunes caps the target text.
	MaxTextRunes = 100
	// MaxReadingRunes caps its reading: pinyin takes up to about six code
	// points a character, so a full-length target's reading still fits.
	MaxReadingRunes = 8 * MaxTextRunes
	// MaxHeardRunes caps what is kept of a recogniser's answer.
	MaxHeardRunes = 200
	// MaxSpokenMillis, MaxSpokenBytes and MaxSpokenRunes are the limits of
	// a plain transcription (POST /api/hearing/transcribe): a reply spoken
	// in a conversation with the AI partner, so up to a minute of speech
	// and as many code points as a conversation message holds.
	MaxSpokenMillis = 60000
	MaxSpokenBytes  = 1024 + MaxSpokenMillis*SampleRate*2/1000
	MaxSpokenRunes  = 1000
)

// The limits of one piece of an audio file sent for automatic subtitles
// (docs/contracts/hearing/hearing.json "subtitles"): the web app cuts the
// sound at pauses into pieces of at most PieceMaxMillis.
const (
	PieceMaxMillis = 30000
	// PieceMaxBytes is the largest piece: the header room and
	// PieceMaxMillis of audio.
	PieceMaxBytes = 1024 + PieceMaxMillis*SampleRate*2/1000
	// MaxPieceRunes caps what is kept of a recogniser's answer for a piece
	// (half a minute of fast speech is about 400 characters).
	MaxPieceRunes = 1000
)

// ErrBadAudio is a recording that is not the WAV the route takes.
var ErrBadAudio = errors.New("hearing: not a 16 kHz mono 16-bit PCM WAV")

// ErrTooShort and ErrTooLong are a WAV outside MinMillis..MaxMillis.
var (
	ErrTooShort = errors.New("hearing: recording too short")
	ErrTooLong  = errors.New("hearing: recording too long")
)

// CheckWAV checks a recording: a RIFF WAVE file whose fmt chunk is PCM,
// mono, 16 kHz, 16-bit, with one data chunk of MinMillis to MaxMillis.
// It answers the length in milliseconds.
func CheckWAV(b []byte) (int, error) {
	return checkWAV(b, MaxMillis, MaxBytes)
}

// CheckSpokenWAV is CheckWAV for a plain transcription: the same format,
// MinMillis to MaxSpokenMillis long.
func CheckSpokenWAV(b []byte) (int, error) {
	return checkWAV(b, MaxSpokenMillis, MaxSpokenBytes)
}

// CheckPieceWAV is CheckWAV for a piece of an audio file sent for
// subtitles: the same WAV, MinMillis to PieceMaxMillis long.
func CheckPieceWAV(b []byte) (int, error) {
	return checkWAV(b, PieceMaxMillis, PieceMaxBytes)
}

func checkWAV(b []byte, maxMillis, maxBytes int) (int, error) {
	if len(b) < 12 || len(b) > maxBytes || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return 0, ErrBadAudio
	}
	fmtOK := false
	for off := 12; off+8 <= len(b); {
		id := string(b[off : off+4])
		size := int(binary.LittleEndian.Uint32(b[off+4 : off+8]))
		body := off + 8
		if size < 0 || size > len(b)-body {
			return 0, ErrBadAudio
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return 0, ErrBadAudio
			}
			f := b[body : body+16]
			if binary.LittleEndian.Uint16(f[0:2]) != 1 || binary.LittleEndian.Uint16(f[2:4]) != Channels ||
				binary.LittleEndian.Uint32(f[4:8]) != SampleRate || binary.LittleEndian.Uint16(f[14:16]) != BitsPerSample {
				return 0, ErrBadAudio
			}
			fmtOK = true
		case "data":
			if !fmtOK || size%2 != 0 {
				return 0, ErrBadAudio
			}
			ms := size / 2 * 1000 / SampleRate
			switch {
			case ms < MinMillis:
				return ms, ErrTooShort
			case ms > maxMillis:
				return ms, ErrTooLong
			}
			return ms, nil
		}
		off = body + size + size%2
	}
	return 0, ErrBadAudio
}

// Clean makes a recogniser's answer (untrusted text) safe to compare and
// show: valid UTF-8, NFC, no control, format or private-use characters,
// white space collapsed to one space and trimmed, at most MaxHeardRunes.
func Clean(s string) string {
	return clean(s, MaxHeardRunes)
}

// CleanSpoken is Clean for a plain transcription: at most MaxSpokenRunes.
func CleanSpoken(s string) string {
	return clean(s, MaxSpokenRunes)
}

// CleanPiece is Clean for the text of a piece sent for subtitles, at most
// MaxPieceRunes.
func CleanPiece(s string) string {
	return clean(s, MaxPieceRunes)
}

func clean(s string, limit int) string {
	s = norm.NFC.String(strings.ToValidUTF8(s, ""))
	var b strings.Builder
	space, n := false, 0
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			space = b.Len() > 0
			continue
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Co, r), r == utf8.RuneError:
			continue
		}
		if n >= limit {
			break
		}
		if space {
			if n+1 >= limit {
				break
			}
			b.WriteByte(' ')
			n++
			space = false
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

// Readable reports whether s is a target the route takes: valid UTF-8,
// 1 to MaxTextRunes code points after trimming, no control characters.
func Readable(s string) bool { return readable(s, MaxTextRunes) }

// ReadableReading is Readable for a reading, at most MaxReadingRunes.
func ReadableReading(s string) bool { return readable(s, MaxReadingRunes) }

func readable(s string, most int) bool {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) || s == "" || utf8.RuneCountInString(s) > most {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
