package textimport

import (
	"fmt"
	"html"
	"iter"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/library"
)

// chapterWindow is the stretch of a subtitle timeline one chapter holds.
const chapterWindow = 10 * 60 * 1000 // milliseconds

// cueMaxMs: a cue time from 100 hours on is unreadable (import.json cueMaxMs).
const cueMaxMs = 100 * 60 * 60 * 1000

type cue struct {
	start, end int64 // milliseconds; end >= start
	text       string
}

// newCue is a cue from its parsed times: an end that is unreadable or
// before the start is the start.
func newCue(start int64, end string, text string) cue {
	e, ok := parseTime(end)
	if !ok || e < start {
		e = start
	}
	return cue{start: start, end: e, text: text}
}

var (
	tagPattern      = regexp.MustCompile(`<[^>]*>`)
	overridePattern = regexp.MustCompile(`\{[^}]*\}`)
	blankLine       = regexp.MustCompile(`\n[ \t]*\n`)
)

// subtitleChapters reads SRT, VTT or ASS/SSA subtitles: one cue per
// paragraph (empty cues dropped; a cue repeating the one before is
// dropped and the one before ends at the later end), sorted by start
// time, in chapters of 10-minute windows titled by the window's start.
// Each chapter's Cues hold its paragraphs' times (#470).
func subtitleChapters(text string, f Format) ([]library.Chapter, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\uFEFF")
	var (
		cues []cue
		err  error
	)
	switch f {
	case FormatSRT, FormatVTT:
		cues, err = parseBlocks(text, f == FormatVTT)
	case FormatASS:
		cues, err = parseASS(text)
	default:
		return nil, ErrUnsupported
	}
	if err != nil {
		return nil, err
	}
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].start < cues[j].start })

	var (
		chapters []library.Chapter
		window   int64 = -1
		last     string
	)
	for _, c := range cues {
		if c.text == "" {
			continue
		}
		if c.text == last {
			ch := &chapters[len(chapters)-1]
			prev := &ch.Cues[len(ch.Cues)-1]
			prev.End = max(prev.End, c.end)
			continue
		}
		last = c.text
		if w := c.start / chapterWindow; w != window || len(chapters) == 0 {
			window = w
			chapters = append(chapters, library.Chapter{Title: clock(w * chapterWindow)})
		}
		ch := &chapters[len(chapters)-1]
		ch.Paragraphs = append(ch.Paragraphs, library.Paragraph{{Text: c.text}})
		ch.Cues = append(ch.Cues, library.Cue{Start: c.start, End: c.end})
	}
	return finish(chapters)
}

// clock formats milliseconds as H:MM:SS.
func clock(ms int64) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}

// parseTime reads [h:]mm:ss[.,]fff (SRT, VTT) and h:mm:ss.cc (ASS); a
// time from cueMaxMs on is unreadable.
func parseTime(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	sec, frac, _ := strings.Cut(strings.Replace(parts[len(parts)-1], ",", ".", 1), ".")
	var total int64
	for _, p := range append(parts[:len(parts)-1:len(parts)-1], sec) {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil || n < 0 || n >= cueMaxMs {
			return 0, false
		}
		total = total*60 + n
		if total >= cueMaxMs {
			return 0, false
		}
	}
	ms := int64(0)
	if frac != "" {
		frac = (frac + "000")[:3]
		n, err := strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, false
		}
		ms = n
	}
	if total*1000+ms >= cueMaxMs {
		return 0, false
	}
	return total*1000 + ms, true
}

// maxCues bounds the cues read from one file: a cue becomes at most one
// paragraph, but repeated lines (layered or karaoke styles) are merged
// later, so the file may hold several cues per paragraph. finish still
// counts the paragraphs exactly.
const maxCues = 4 * maxParagraphs

// addCue appends c to cues when it has text; more than maxCues of them is
// ErrTooLarge, found while the file is read rather than after.
func addCue(cues []cue, c cue) ([]cue, error) {
	if c.text == "" {
		return cues, nil
	}
	if len(cues) >= maxCues {
		return nil, ErrTooLarge
	}
	return append(cues, c), nil
}

// blocks yields the blocks of text between blank lines, one at a time.
func blocks(text string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for {
			loc := blankLine.FindStringIndex(text)
			if loc == nil {
				yield(text)
				return
			}
			if !yield(text[:loc[0]]) {
				return
			}
			text = text[loc[1]:]
		}
	}
}

// parseBlocks reads SRT and VTT: blocks between blank lines whose timing
// line holds "-->"; VTT's NOTE, STYLE and REGION blocks are skipped.
// Cues without text are left out (ErrTooLarge: more cues than paragraphs
// a text may have).
func parseBlocks(text string, vtt bool) ([]cue, error) {
	var cues []cue
	for block := range blocks(text) {
		ls := strings.Split(strings.Trim(block, "\n"), "\n")
		if len(ls) == 0 {
			continue
		}
		if vtt {
			first := strings.TrimSpace(ls[0])
			if strings.HasPrefix(first, "NOTE") || first == "STYLE" || first == "REGION" || strings.HasPrefix(first, "WEBVTT") {
				continue
			}
		}
		at := -1
		for i, l := range ls {
			if i > 1 {
				break
			}
			if strings.Contains(l, "-->") {
				at = i
				break
			}
		}
		if at < 0 {
			continue
		}
		before, after, _ := strings.Cut(ls[at], "-->")
		start, ok := parseTime(before)
		if !ok {
			continue
		}
		// The end is the first field after the arrow (VTT's settings follow it).
		end := ""
		if f := strings.Fields(after); len(f) > 0 {
			end = f[0]
		}
		var err error
		if cues, err = addCue(cues, newCue(start, end, cueText(ls[at+1:]))); err != nil {
			return nil, err
		}
	}
	return cues, nil
}

// parseASS reads the [Events] section of ASS/SSA: Format names the
// fields, Dialogue lines are cues (Text is the last field and may hold
// commas), Comment lines are skipped. Cues without text are left out
// (ErrTooLarge: more cues than paragraphs a text may have).
func parseASS(text string) ([]cue, error) {
	var (
		cues     []cue
		inEvents bool
		fields   []string
	)
	for l := range strings.SplitSeq(text, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			inEvents = strings.EqualFold(l, "[Events]")
			continue
		}
		if !inEvents {
			continue
		}
		key, rest, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "Format":
			fields = nil
			for _, f := range strings.Split(rest, ",") {
				fields = append(fields, strings.ToLower(strings.TrimSpace(f)))
			}
		case "Dialogue":
			if len(fields) == 0 || fields[len(fields)-1] != "text" {
				continue
			}
			vals := strings.SplitN(rest, ",", len(fields))
			if len(vals) != len(fields) {
				continue
			}
			startAt, endAt := -1, -1
			for i, f := range fields {
				switch f {
				case "start":
					startAt = i
				case "end":
					endAt = i
				}
			}
			if startAt < 0 {
				continue
			}
			start, ok := parseTime(vals[startAt])
			if !ok {
				continue
			}
			end := ""
			if endAt >= 0 {
				end = vals[endAt]
			}
			t := withoutOverrides(vals[len(vals)-1])
			t = strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, " ").Replace(t)
			var err error
			if cues, err = addCue(cues, newCue(start, end, cueText(strings.Split(t, "\n")))); err != nil {
				return nil, err
			}
		}
	}
	return cues, nil
}

// drawingMode matches an ASS override's \p<scale>: from a scale above 0
// the text is drawing commands until \p0.
var drawingMode = regexp.MustCompile(`\\p(\d+)`)

// withoutOverrides drops an ASS line's override blocks {...} and the
// drawing commands that a {\p1} block starts (#470): only text is left.
func withoutOverrides(s string) string {
	var b strings.Builder
	drawing := false
	for {
		loc := overridePattern.FindStringIndex(s)
		if loc == nil {
			if !drawing {
				b.WriteString(s)
			}
			return b.String()
		}
		if !drawing {
			b.WriteString(s[:loc[0]])
		}
		for _, m := range drawingMode.FindAllStringSubmatch(s[loc[0]:loc[1]], -1) {
			drawing = strings.TrimLeft(m[1], "0") != ""
		}
		s = s[loc[1]:]
	}
}

// cueText cleans a cue's lines (tags, override blocks, entities) and
// joins them: directly where the join touches a CJK character, with a
// space otherwise.
func cueText(ls []string) string {
	var out string
	for _, l := range ls {
		l = tagPattern.ReplaceAllString(l, "")
		l = overridePattern.ReplaceAllString(l, "")
		l = html.UnescapeString(l)
		l = strings.Map(func(r rune) rune {
			switch r {
			case '\u00A0':
				return ' '
			case '\u200E', '\u200F':
				return -1
			}
			return r
		}, l)
		l = cleanLine(l)
		if l == "" {
			continue
		}
		if out == "" {
			out = l
			continue
		}
		a, _ := utf8.DecodeLastRuneInString(out)
		b, _ := utf8.DecodeRuneInString(l)
		if isCJK(a) || isCJK(b) {
			out += l
		} else {
			out += " " + l
		}
	}
	return out
}

// isCJK: Han, kana, CJK symbols and punctuation, full-width forms.
func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x30FF) || (r >= 0xFF00 && r <= 0xFFEF)
}

// Line is one line of a second subtitle (#554): its cue's times in
// milliseconds and its text.
type Line struct {
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Text  string `json:"text"`
}

// Lines is a subtitle file read into its lines (import.json subtitleLines):
// what POST /api/library/import answers with lines=1.
type Lines struct {
	Format   Format `json:"format"`
	Encoding string `json:"encoding"`
	Lines    []Line `json:"lines"`
}

// ReadSubtitleLines reads a video's second subtitle (#554): an SRT, VTT or
// ASS file by the same reader as a video text's subtitles, into its lines in
// time order. Unlike Import it asks for no language (a translation may be in
// any). Nothing is stored. Errors: ErrTooLarge, ErrUnsupported (not
// subtitles), ErrEncoding, ErrEmpty (no cue).
func ReadSubtitleLines(filename string, data []byte, workspaceLanguage string) (Lines, error) {
	if len(data) > MaxBytes {
		return Lines{}, ErrTooLarge
	}
	format := byName(filename)
	if format == "" {
		format = sniff(data)
	}
	if err := contentAgrees(KindFile, format, data); err != nil {
		return Lines{}, err
	}
	if !isSubtitles(format) {
		return Lines{}, ErrUnsupported
	}
	text, encoding, err := decodeDeclared(data, "", workspaceLanguage)
	if err != nil {
		return Lines{}, err
	}
	chapters, err := subtitleChapters(text, format)
	if err != nil {
		return Lines{}, err
	}
	out := Lines{Format: format, Encoding: encoding, Lines: []Line{}}
	for _, c := range chapters {
		for i, p := range c.Paragraphs {
			var b strings.Builder
			for _, r := range p {
				b.WriteString(r.Text)
			}
			out.Lines = append(out.Lines, Line{Start: c.Cues[i].Start, End: c.Cues[i].End, Text: b.String()})
		}
	}
	return out, nil
}
