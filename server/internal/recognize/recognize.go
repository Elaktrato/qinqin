// Package recognize reads the text of a photo for a lookup (#467,
// docs/contracts/recognize/): the options a request may name, and the
// cleaning of what a recogniser (the server's Tesseract or the person's AI
// provider) answered. It keeps nothing: the route reads the photo in memory
// and drops it with the request. The scanned pages of #469 are read the same
// way.
package recognize

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/journal"
)

// The limits of one read (docs/contracts/recognize/recognize.json "limits").
// The photo's size, pixels and the read's time are the journal's: the same
// decode (journal.NormalizePhoto) and the same Tesseract run.
const (
	MaxBytes         = 10 << 20
	MaxMegapixels    = 25
	MaxRunes         = 5000
	OfflineReadsHour = 60
	SecondsPerRead   = 60
)

// The engines a request may name: there is no fallback from one to the other.
const (
	EngineOffline = "offline"
	EngineAI      = "ai"
)

// ErrBadOptions is a request naming an engine or a layout it may not.
var ErrBadOptions = errors.New("recognize: bad engine or layout")

// Options is a checked request: Models is the Tesseract models of an offline
// read ("" when the language has none, or for the AI).
type Options struct {
	Engine string
	Layout string
	Models string
}

// ParseOptions checks engine and layout for a workspace language. Vertical
// text is Japanese and offline only (the AI reads either direction), as in
// the journal (#152).
func ParseOptions(lang, engine, layout string) (Options, error) {
	if engine != EngineOffline && engine != EngineAI {
		return Options{}, ErrBadOptions
	}
	if !journal.ValidLayout(lang, layout) || (layout == journal.LayoutVertical && engine != EngineOffline) {
		return Options{}, ErrBadOptions
	}
	o := Options{Engine: engine, Layout: layout}
	if engine == EngineOffline {
		o.Models = journal.OCRModels(lang, layout)
	}
	return o, nil
}

// Result is a recogniser's text after Clean.
type Result struct {
	Text      string
	Truncated bool
}

// dropped reports a character a read never keeps: controls (a tab and a line
// end are handled before), bidi controls, zero-width characters and the byte
// order mark, so the text cannot reorder or hide itself on the page.
func dropped(r rune) bool {
	switch {
	case r == '\u061C', r == '\u200E', r == '\u200F', r >= '\u202A' && r <= '\u202E', r >= '\u2066' && r <= '\u2069':
		return true
	case r == '\u200B', r == '\u200C', r == '\u200D', r == '\u2060', r == '\uFEFF':
		return true
	}
	return unicode.IsControl(r)
}

// isCJK reports a character written without spaces between words: Han, kana,
// Hangul and the CJK and fullwidth punctuation.
func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
		(r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF)
}

// cleanLine makes one line: every space (a tab, an ideographic space) one
// space, runs of them one, none at the ends, and none between two CJK
// characters (Tesseract's Chinese and Japanese models put one between every
// character).
func cleanLine(line string) string {
	var parts []string
	for _, f := range strings.FieldsFunc(line, unicode.IsSpace) {
		f = strings.Map(func(r rune) rune {
			if dropped(r) {
				return -1
			}
			return r
		}, f)
		if f != "" {
			parts = append(parts, f)
		}
	}
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			last, _ := utf8.DecodeLastRuneInString(parts[i-1])
			first, _ := utf8.DecodeRuneInString(p)
			if !isCJK(last) || !isCJK(first) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(p)
	}
	return b.String()
}

// Clean turns a recogniser's answer into the text a page shows: valid UTF-8,
// one line per line of the photo (a vertical read: one per column, right to
// left), no empty lines, each line cleaned (cleanLine), and at most MaxRunes
// code points in all, counting the line ends: lines are kept while they fit,
// and a first line longer than that is cut at it. Truncated says something
// was left out.
func Clean(s string) Result {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var out []string
	runes := 0
	truncated := false
	for _, raw := range strings.Split(s, "\n") {
		line := cleanLine(raw)
		if line == "" {
			continue
		}
		need := utf8.RuneCountInString(line)
		if len(out) > 0 {
			need++ // the line end before it
		}
		if runes+need > MaxRunes {
			truncated = true
			if len(out) == 0 {
				out = append(out, string([]rune(line)[:MaxRunes]))
			}
			break
		}
		out = append(out, line)
		runes += need
	}
	return Result{Text: strings.Join(out, "\n"), Truncated: truncated}
}

// Answer is what POST /api/recognize answers: the cleaned text, the engine
// that read it and, for the AI, the model that answered.
type Answer struct {
	Result
	Engine string
	Model  string
	// Unreadable: the AI said the photo has no text it can read; an empty
	// text says so too.
	Unreadable bool
}

// AnswerJSON is the answer's body (recognize.json "answer").
type AnswerJSON struct {
	Text       string `json:"text"`
	Engine     string `json:"engine"`
	Model      string `json:"model"`
	Unreadable bool   `json:"unreadable"`
	Truncated  bool   `json:"truncated"`
}

// JSON is the answer's body.
func (a Answer) JSON() AnswerJSON {
	return AnswerJSON{Text: a.Text, Engine: a.Engine, Model: a.Model, Unreadable: a.Unreadable || a.Text == "", Truncated: a.Truncated}
}
