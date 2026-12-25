package textimport

import (
	"iter"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/library"
)

const (
	// chapterMaxChars is the most code points a chapter holds before it
	// is cut at a paragraph boundary.
	chapterMaxChars = 10000
	// headingMaxChars is the longest line that can be a chapter heading.
	headingMaxChars = 40
	// The caps an epub has too (library/epub).
	maxChapters   = 2000
	maxParagraphs = 500_000
)

var (
	numberedHeading = regexp.MustCompile(`^第[0-9０-９一二三四五六七八九十百千万零〇两兩]+[章回話话节節卷巻部篇幕集]`)
	latinHeading    = regexp.MustCompile(`^(?i:chapter)\s+([0-9]+|[ivxlcdmIVXLCDM]+)\b`)
	// "Chapter n" in the other study and interface languages: Kapitel (de), Capítulo (es, pt), Глава (ru), Bab
	// (ms), Skyrius (lt, also "1 skyrius"), Poglavlje (hr), Chapitre (fr; the colon may follow a space, a no-break
	// space or a narrow no-break space, as French writes it: "Chapitre 5 : La fin"), Korean 제1장. Roman numerals in capitals only ("Bab di
	// rumah" is a sentence), and the number ends the line or a colon follows it ("Bab 2 menerangkan..." is one too).
	localHeading = regexp.MustCompile(`^(?i:kapitel|cap[ií]tulo|глава|bab|skyrius|poglavlje)\s+([0-9]+|[IVXLCDM]+)(:|$)` +
		`|^(?i:chapitre)[\s\x{00A0}\x{202F}]+([0-9]+|[IVXLCDM]+)([\s\x{00A0}\x{202F}]*:|$)` +
		`|^[0-9]+\s+(?i:skyrius)$|^제\s?[0-9]+\s?장(:|$)`)
	markdownHeading = regexp.MustCompile(`^#{1,3}\s+(.*?)[\s#]*$`)
	loneHeadings    = map[string]bool{
		"序章": true, "終章": true, "终章": true, "楔子": true, "序": true, "尾声": true, "尾聲": true,
		"あとがき": true, "まえがき": true, "プロローグ": true, "エピローグ": true,
	}
)

// heading reports whether a trimmed line is a chapter heading and gives
// its title: at most headingMaxChars code points, no sentence-ending
// punctuation, and a numbered heading (第一章), a lone one (序章),
// "Chapter n" (latinHeading) or its form in a study language (localHeading) or a Markdown heading
// up to ###.
func heading(line string) (string, bool) {
	if utf8.RuneCountInString(line) > headingMaxChars || strings.ContainsAny(line, "。！？!?") {
		return "", false
	}
	if m := markdownHeading.FindStringSubmatch(line); m != nil {
		return m[1], m[1] != ""
	}
	if numberedHeading.MatchString(line) || latinHeading.MatchString(line) || localHeading.MatchString(line) || loneHeadings[line] {
		return line, true
	}
	return "", false
}

// cleanLine drops control characters (a tab becomes a space) and trims
// white space, the ideographic space included.
func cleanLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case r == '\uFEFF' || unicode.IsControl(r):
			return -1
		}
		return r
	}, s)
	return strings.TrimFunc(s, unicode.IsSpace)
}

// lines yields the cleaned, non-empty lines of text (split at \n, \r\n
// and \r) one at a time, so a caller can stop at a cap before the rest
// is read.
func lines(text string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for l := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\n' || r == '\r' }) {
			if l = cleanLine(l); l != "" && !yield(l) {
				return
			}
		}
	}
}

// tally counts chapters and paragraphs while a text is built, so a text
// over maxChapters or maxParagraphs is refused as soon as it passes them
// instead of after it has been built in full.
type tally struct{ chapters, paras int }

// chapter counts one chapter (before any cut); ErrTooLarge past the cap.
func (t *tally) chapter() error {
	if t.chapters++; t.chapters > maxChapters {
		return ErrTooLarge
	}
	return nil
}

// para counts one paragraph; ErrTooLarge past the cap.
func (t *tally) para() error {
	if t.paras++; t.paras > maxParagraphs {
		return ErrTooLarge
	}
	return nil
}

// textChapters splits plain text into chapters: every non-empty line is
// a paragraph, a heading line starts a chapter and titles it, a chapter
// without paragraphs is left out, and a long chapter is cut.
func textChapters(text string) ([]library.Chapter, error) {
	var (
		chapters []library.Chapter
		cur      library.Chapter
		count    tally
	)
	push := func() error {
		if len(cur.Paragraphs) == 0 {
			return nil
		}
		chapters = append(chapters, cur)
		return count.chapter()
	}
	for l := range lines(text) {
		if title, ok := heading(l); ok {
			if err := push(); err != nil {
				return nil, err
			}
			cur = library.Chapter{Title: title}
			continue
		}
		if err := count.para(); err != nil {
			return nil, err
		}
		cur.Paragraphs = append(cur.Paragraphs, library.Paragraph{{Text: l}})
	}
	if err := push(); err != nil {
		return nil, err
	}
	return finish(chapters)
}

// finish cuts long chapters and enforces the caps.
func finish(chapters []library.Chapter) ([]library.Chapter, error) {
	var out []library.Chapter
	paras := 0
	for _, c := range chapters {
		paras += len(c.Paragraphs)
		out = append(out, split(c)...)
	}
	if len(out) == 0 {
		return nil, ErrEmpty
	}
	if len(out) > maxChapters || paras > maxParagraphs {
		return nil, ErrTooLarge
	}
	return out, nil
}

// split cuts a chapter longer than chapterMaxChars at paragraph
// boundaries; later parts carry the title with " (2)", " (3)"…
func split(c library.Chapter) []library.Chapter {
	var (
		parts []library.Chapter
		from  int // the first paragraph of the part being filled
		size  int
	)
	// A part is c's paragraphs [from, to), with their cues when c has them (#470).
	part := func(to int) library.Chapter {
		p := library.Chapter{Paragraphs: c.Paragraphs[from:to:to]}
		if len(c.Cues) == len(c.Paragraphs) && c.Cues != nil {
			p.Cues = c.Cues[from:to:to]
		}
		return p
	}
	for i, p := range c.Paragraphs {
		n := 0
		for _, r := range p {
			n += utf8.RuneCountInString(r.Text)
		}
		if i > from && size+n > chapterMaxChars {
			parts = append(parts, part(i))
			from, size = i, 0
		}
		size += n
	}
	if len(c.Paragraphs) > from {
		parts = append(parts, part(len(c.Paragraphs)))
	}
	for i := range parts {
		parts[i].Title, parts[i].Vertical, parts[i].Page = c.Title, c.Vertical, c.Page
		if i > 0 && c.Title != "" {
			parts[i].Title = c.Title + " (" + strconv.Itoa(i+1) + ")"
		}
	}
	return parts
}
