package textimport

import (
	"fmt"
	"html"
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

type cue struct {
	start int64 // milliseconds
	text  string
}

var (
	tagPattern      = regexp.MustCompile(`<[^>]*>`)
	overridePattern = regexp.MustCompile(`\{[^}]*\}`)
	blankLine       = regexp.MustCompile(`\n[ \t]*\n`)
)

// subtitleChapters reads SRT, VTT or ASS/SSA subtitles: one cue per
// paragraph (empty and repeated cues dropped), sorted by start time,
// in chapters of 10-minute windows titled by the window's start.
func subtitleChapters(text string, f Format) ([]library.Chapter, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\uFEFF")
	var cues []cue
	switch f {
	case FormatSRT, FormatVTT:
		cues = parseBlocks(text, f == FormatVTT)
	case FormatASS:
		cues = parseASS(text)
	default:
		return nil, ErrUnsupported
	}
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].start < cues[j].start })

	var (
		chapters []library.Chapter
		window   int64 = -1
		last     string
	)
	for _, c := range cues {
		if c.text == "" || c.text == last {
			continue
		}
		last = c.text
		if w := c.start / chapterWindow; w != window || len(chapters) == 0 {
			window = w
			chapters = append(chapters, library.Chapter{Title: clock(w * chapterWindow)})
		}
		ch := &chapters[len(chapters)-1]
		ch.Paragraphs = append(ch.Paragraphs, library.Paragraph{{Text: c.text}})
	}
	return finish(chapters)
}

// clock formats milliseconds as H:MM:SS.
func clock(ms int64) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}

// parseTime reads [h:]mm:ss[.,]fff (SRT, VTT) and h:mm:ss.cc (ASS).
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
		if err != nil || n < 0 {
			return 0, false
		}
		total = total*60 + n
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
	return total*1000 + ms, true
}

// parseBlocks reads SRT and VTT: blocks between blank lines whose timing
// line holds "-->"; VTT's NOTE, STYLE and REGION blocks are skipped.
func parseBlocks(text string, vtt bool) []cue {
	var cues []cue
	for _, block := range blankLine.Split(text, -1) {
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
		before, _, _ := strings.Cut(ls[at], "-->")
		start, ok := parseTime(before)
		if !ok {
			continue
		}
		cues = append(cues, cue{start: start, text: cueText(ls[at+1:])})
	}
	return cues
}

// parseASS reads the [Events] section of ASS/SSA: Format names the
// fields, Dialogue lines are cues (Text is the last field and may hold
// commas), Comment lines are skipped.
func parseASS(text string) []cue {
	var (
		cues     []cue
		inEvents bool
		fields   []string
	)
	for _, l := range strings.Split(text, "\n") {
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
			startAt := -1
			for i, f := range fields {
				if f == "start" {
					startAt = i
				}
			}
			if startAt < 0 {
				continue
			}
			start, ok := parseTime(vals[startAt])
			if !ok {
				continue
			}
			t := overridePattern.ReplaceAllString(vals[len(vals)-1], "")
			t = strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, " ").Replace(t)
			cues = append(cues, cue{start: start, text: cueText(strings.Split(t, "\n"))})
		}
	}
	return cues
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
