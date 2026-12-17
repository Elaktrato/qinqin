package hearing

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

// A piece of an audio file sent for subtitles is the same WAV as a take,
// up to 30 s.
func TestCheckPieceWAV(t *testing.T) {
	if ms, err := CheckPieceWAV(wav(PieceMaxMillis, 16000, 1, 16)); err != nil || ms != PieceMaxMillis {
		t.Errorf("the longest piece = %d %v", ms, err)
	}
	if _, err := CheckWAV(wav(MaxMillis+1000, 16000, 1, 16)); err == nil {
		t.Error("a take longer than 15 s passed CheckWAV")
	}
	if _, err := CheckPieceWAV(wav(MaxMillis+1000, 16000, 1, 16)); err != nil {
		t.Errorf("a 16 s piece: %v", err)
	}
	if _, err := CheckPieceWAV(wav(MinMillis-10, 16000, 1, 16)); !errors.Is(err, ErrTooShort) {
		t.Errorf("too short: %v", err)
	}
	if _, err := CheckPieceWAV(wav(1000, 44100, 1, 16)); !errors.Is(err, ErrBadAudio) {
		t.Errorf("44.1 kHz: %v", err)
	}
	if _, err := CheckPieceWAV(wav(PieceMaxMillis+100, 16000, 1, 16)); !errors.Is(err, ErrBadAudio) {
		t.Errorf("over PieceMaxBytes: %v", err)
	}
}

// A piece's text is cleaned as a take's, with room for half a minute of speech.
func TestCleanPiece(t *testing.T) {
	long := strings.Repeat("你好。", 400)
	if got := CleanPiece(long); utf8.RuneCountInString(got) != MaxPieceRunes {
		t.Errorf("cut to %d runes", utf8.RuneCountInString(got))
	}
	if got := Clean(long); utf8.RuneCountInString(got) != MaxHeardRunes {
		t.Errorf("a take's answer cut to %d runes", utf8.RuneCountInString(got))
	}
	if got := CleanPiece(" 今日は\u200b\n いい天気。\x07 "); got != "今日は いい天気。" {
		t.Errorf("cleaned %q", got)
	}
}
