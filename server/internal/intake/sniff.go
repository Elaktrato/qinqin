// Package intake is the one way an upload enters the server (#324,
// docs/contracts/uploads/README.md): the byte cap enforced while the body
// is read, the type decided by the content (never by the name or the
// client's Content-Type), the deadlines, the temp files, and the archive
// rules every zip passes before anything reads a member.
package intake

import (
	"bytes"
)

// Type is a content type decided by Sniff.
type Type string

// The types Sniff tells apart. TypeBinary is any other recognised binary
// signature (an executable, a PDF, a database, audio, video, another
// archive) and anything holding a NUL byte; TypeText is everything else.
const (
	TypeZip    Type = "zip"
	TypeGzip   Type = "gzip"
	TypePNG    Type = "png"
	TypeJPEG   Type = "jpeg"
	TypeGIF    Type = "gif"
	TypeWebP   Type = "webp"
	TypeWAV    Type = "wav"
	TypeText   Type = "text"
	TypeBinary Type = "binary"
)

// SniffLen is how many leading bytes Sniff looks at.
const SniffLen = 512

// binarySignatures are signatures of files no upload accepts, so they are
// never read as text (a PNG renamed .txt, an executable named .srt).
var binarySignatures = [][]byte{
	[]byte("%PDF-"),
	[]byte("\x7fELF"),
	{0xCF, 0xFA, 0xED, 0xFE},     // Mach-O 64
	{0xCE, 0xFA, 0xED, 0xFE},     // Mach-O 32
	{0xCA, 0xFE, 0xBA, 0xBE},     // Mach-O fat, Java class
	[]byte("7z\xbc\xaf\x27\x1c"), // 7z
	[]byte("Rar!\x1a\x07"),       // RAR
	{0xFD, '7', 'z', 'X', 'Z', 0x00},
	{0x28, 0xB5, 0x2F, 0xFD}, // zstd
	[]byte("SQLite format 3\x00"),
	[]byte("OggS"),
	[]byte("fLaC"),
	{0x1A, 0x45, 0xDF, 0xA3}, // Matroska, WebM
	[]byte("wOFF"),
	[]byte("wOF2"),
}

// bzip2Signature is "BZh", the block size digit, then the block magic.
func bzip2Signature(head []byte) bool {
	return len(head) >= 10 && bytes.HasPrefix(head, []byte("BZh")) && head[3] >= '1' && head[3] <= '9' &&
		string(head[4:10]) == "1AY&SY"
}

// Short signatures that could open a line of text (MZ, BM, ID3) are not
// listed: those formats always hold a NUL byte in their first bytes,
// which the NUL rule catches.

// Sniff decides the type of an upload from its first bytes (at most
// SniffLen are looked at).
func Sniff(head []byte) Type {
	if len(head) > SniffLen {
		head = head[:SniffLen]
	}
	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")), bytes.HasPrefix(head, []byte("PK\x05\x06")):
		return TypeZip
	case bytes.HasPrefix(head, []byte{0x1F, 0x8B}):
		return TypeGzip
	case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
		return TypePNG
	case bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF}):
		return TypeJPEG
	case bytes.HasPrefix(head, []byte("GIF87a")), bytes.HasPrefix(head, []byte("GIF89a")):
		return TypeGIF
	case len(head) >= 12 && bytes.HasPrefix(head, []byte("RIFF")) && string(head[8:12]) == "WEBP":
		return TypeWebP
	case len(head) >= 12 && bytes.HasPrefix(head, []byte("RIFF")) && string(head[8:12]) == "WAVE":
		return TypeWAV
	case bytes.HasPrefix(head, []byte("RIFF")):
		return TypeBinary // AVI
	case len(head) >= 12 && string(head[4:8]) == "ftyp":
		return TypeBinary // MP4, MOV, HEIC, AVIF
	}
	if bzip2Signature(head) {
		return TypeBinary
	}
	for _, sig := range binarySignatures {
		if bytes.HasPrefix(head, sig) {
			return TypeBinary
		}
	}
	// UTF-16 with a byte order mark holds NULs; the text import reads it.
	if bytes.HasPrefix(head, []byte{0xFF, 0xFE}) || bytes.HasPrefix(head, []byte{0xFE, 0xFF}) {
		return TypeText
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return TypeBinary
	}
	return TypeText
}
