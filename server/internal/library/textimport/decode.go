package textimport

import (
	"bytes"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

// encodingThreshold is the least share of an encoding's multi-byte
// characters that must fall in its common rows for the text to be read
// in it (docs/contracts/library/import.json "encodings").
const encodingThreshold = 0.6

// candidate is a legacy encoding the detector tries: scan walks the
// bytes and reports whether every sequence is valid, how many
// multi-byte characters there are and how many of them sit in the
// encoding's common rows.
type candidate struct {
	name string
	enc  encoding.Encoding
	scan func([]byte) (valid bool, multi, common int)
}

var (
	shiftJIS = candidate{"Shift_JIS", japanese.ShiftJIS, scanShiftJIS}
	eucJP    = candidate{"EUC-JP", japanese.EUCJP, scanEUCJP}
	gb18030  = candidate{"GB18030", simplifiedchinese.GB18030, scanGB18030}
	big5     = candidate{"Big5", traditionalchinese.Big5, scanBig5}
)

// order is the tie-break: the workspace's own encodings first.
func order(lang string) []candidate {
	if lang == "ja" {
		return []candidate{shiftJIS, eucJP, gb18030, big5}
	}
	return []candidate{gb18030, big5, shiftJIS, eucJP}
}

// decode turns a text file's bytes into a string and names the encoding
// it was read in. A byte order mark decides; valid UTF-8 is UTF-8;
// otherwise the legacy encodings are scored and the best one at or above
// encodingThreshold wins. ErrUnsupported: NUL bytes (a binary file);
// ErrEncoding: nothing reads it.
func decode(data []byte, lang string) (string, string, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		rest := data[3:]
		if !utf8.Valid(rest) {
			return "", "", ErrEncoding
		}
		return noNUL(string(rest), "UTF-8")
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return decodeWith(unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM), data, "UTF-16LE")
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return decodeWith(unicode.UTF16(unicode.BigEndian, unicode.ExpectBOM), data, "UTF-16BE")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", "", ErrUnsupported
	}
	if utf8.Valid(data) {
		return string(data), "UTF-8", nil
	}
	type scored struct {
		c     candidate
		score float64
	}
	var list []scored
	for _, c := range order(lang) {
		valid, multi, common := c.scan(data)
		if !valid || multi == 0 {
			continue
		}
		list = append(list, scored{c, float64(common) / float64(multi)})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	for _, s := range list {
		if s.score < encodingThreshold {
			break
		}
		out, err := s.c.enc.NewDecoder().Bytes(data)
		if err != nil || bytes.ContainsRune(out, utf8.RuneError) {
			continue
		}
		return string(out), s.c.name, nil
	}
	return "", "", ErrEncoding
}

func decodeWith(enc encoding.Encoding, data []byte, name string) (string, string, error) {
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return "", "", ErrEncoding
	}
	return noNUL(string(out), name)
}

func noNUL(s, name string) (string, string, error) {
	if strings.IndexByte(s, 0) >= 0 {
		return "", "", ErrUnsupported
	}
	return s, name, nil
}

func in(b, lo, hi byte) bool { return b >= lo && b <= hi }

// scanShiftJIS: single bytes, half-width katakana (A1-DF, rare in
// prose), and double bytes led by 81-9F or E0-FC; common are the rows of
// symbols and kana (81-83) and JIS level 1 kanji (88-98).
func scanShiftJIS(b []byte) (bool, int, int) {
	multi, common := 0, 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c < 0x80:
		case in(c, 0xA1, 0xDF):
			multi++
		case in(c, 0x81, 0x9F) || in(c, 0xE0, 0xFC):
			if i+1 >= len(b) {
				return false, 0, 0
			}
			t := b[i+1]
			if !in(t, 0x40, 0x7E) && !in(t, 0x80, 0xFC) {
				return false, 0, 0
			}
			multi++
			if in(c, 0x81, 0x83) || in(c, 0x88, 0x98) {
				common++
			}
			i++
		default:
			return false, 0, 0
		}
	}
	return true, multi, common
}

// scanEUCJP: double bytes A1-FE A1-FE, 8E half-width katakana, 8F
// three-byte JIS X 0212; common are symbols, alphanumerics and kana
// (A1-A5) and level 1 kanji (B0-CF).
func scanEUCJP(b []byte) (bool, int, int) {
	multi, common := 0, 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c < 0x80:
		case c == 0x8E:
			if i+1 >= len(b) || !in(b[i+1], 0xA1, 0xDF) {
				return false, 0, 0
			}
			multi++
			i++
		case c == 0x8F:
			if i+2 >= len(b) || !in(b[i+1], 0xA1, 0xFE) || !in(b[i+2], 0xA1, 0xFE) {
				return false, 0, 0
			}
			multi++
			i += 2
		case in(c, 0xA1, 0xFE):
			if i+1 >= len(b) || !in(b[i+1], 0xA1, 0xFE) {
				return false, 0, 0
			}
			multi++
			if in(c, 0xA1, 0xA5) || in(c, 0xB0, 0xCF) {
				common++
			}
			i++
		default:
			return false, 0, 0
		}
	}
	return true, multi, common
}

// scanGB18030: double bytes led by 81-FE (trail 40-7E, 80-FE) and four
// bytes (81-FE 30-39 81-FE 30-39); common are GB2312's symbol rows
// (A1-A3) and level 1 hanzi (B0-D7). The kana rows (A4, A5) are not
// common: Chinese prose does not use kana, Japanese EUC-JP looks like it.
func scanGB18030(b []byte) (bool, int, int) {
	multi, common := 0, 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c < 0x80:
		case in(c, 0x81, 0xFE):
			if i+1 >= len(b) {
				return false, 0, 0
			}
			t := b[i+1]
			if in(t, 0x30, 0x39) {
				if i+3 >= len(b) || !in(b[i+2], 0x81, 0xFE) || !in(b[i+3], 0x30, 0x39) {
					return false, 0, 0
				}
				multi++
				i += 3
				continue
			}
			if !in(t, 0x40, 0x7E) && !in(t, 0x80, 0xFE) {
				return false, 0, 0
			}
			multi++
			if t >= 0xA1 && (in(c, 0xA1, 0xA3) || in(c, 0xB0, 0xD7)) {
				common++
			}
			i++
		default:
			return false, 0, 0
		}
	}
	return true, multi, common
}

// scanBig5: double bytes led by A1-F9 (trail 40-7E, A1-FE); common are
// the symbols (A1-A3) and the frequently used characters (A4-C6).
func scanBig5(b []byte) (bool, int, int) {
	multi, common := 0, 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c < 0x80:
		case in(c, 0xA1, 0xF9):
			if i+1 >= len(b) {
				return false, 0, 0
			}
			t := b[i+1]
			if !in(t, 0x40, 0x7E) && !in(t, 0xA1, 0xFE) {
				return false, 0, 0
			}
			multi++
			if in(c, 0xA1, 0xC6) {
				common++
			}
			i++
		default:
			return false, 0, 0
		}
	}
	return true, multi, common
}
