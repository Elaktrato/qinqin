// Package textimport turns a learner's own material into library
// chapters (#69, docs/contracts/library/import.json): pasted text, text
// files in UTF-8, UTF-16 or a detected legacy Chinese or Japanese
// encoding, epubs (library/epub), SRT, VTT and ASS/SSA subtitles, and
// web pages fetched through the network guard. Nothing here touches the
// filesystem; the caller stores the result with library.Store.Create.
package textimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"mime"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/intake"
	"qinqin/internal/library"
	"qinqin/internal/library/epub"
)

// MaxBytes caps one file, one paste and one fetched page.
const MaxBytes = 20 << 20

// PreviewChapters is how many chapters a preview lists.
const PreviewChapters = 50

// titleMaxChars caps a book's title.
const titleMaxChars = 200

// pasteTitleChars is how much of a paste's first paragraph titles it.
const pasteTitleChars = 30

// The form field kind's values.
const (
	KindPaste = "paste"
	KindFile  = "file"
	KindURL   = "url"
	// KindPDF is a PDF read on the device: its pages' text as JSON (#469, pdf.go).
	KindPDF = "pdf"
)

// Format is what the input was read as.
type Format string

// The formats, by the reader that took the input.
const (
	FormatText Format = "text"
	FormatEpub Format = "epub"
	FormatSRT  Format = "srt"
	FormatVTT  Format = "vtt"
	FormatASS  Format = "ass"
	FormatHTML Format = "html"
	FormatPDF  Format = "pdf"
)

var extensions = map[string]Format{
	".txt": FormatText, ".text": FormatText, ".md": FormatText,
	".epub": FormatEpub,
	".srt":  FormatSRT, ".vtt": FormatVTT, ".ass": FormatASS, ".ssa": FormatASS,
}

var (
	// ErrUnsupported: not a format this import reads (a binary file, a
	// page of another content type).
	ErrUnsupported = errors.New("textimport: unsupported format")
	// ErrEncoding: a text file in no encoding the detector recognises.
	ErrEncoding = errors.New("textimport: encoding not recognised")
	// ErrEmpty: no readable text: no Chinese or Japanese, or for a
	// workspace in another language no letters.
	ErrEmpty = errors.New("textimport: no readable text")
	// ErrTooLarge: over MaxBytes, or more chapters or paragraphs than a
	// book may have.
	ErrTooLarge = errors.New("textimport: too large")
	// ErrBlocked: the URL is not an http(s) address the server may fetch.
	ErrBlocked = errors.New("textimport: address blocked")
	// ErrFetch: the page could not be fetched.
	ErrFetch = errors.New("textimport: fetch failed")
	// ErrBadKind: kind is not paste, file, url or pdf.
	ErrBadKind = errors.New("textimport: unknown kind")
)

// Input is one import request.
type Input struct {
	Kind     string
	Filename string // the uploaded file's name (kind file)
	Data     []byte // the paste or the file
	URL      string // kind url
	// Title is the title the learner confirmed; empty = detected.
	Title string
	// WorkspaceLanguage is the language of the workspace the book goes to.
	WorkspaceLanguage string
	// Video, when set, makes a subtitle file a video text (#470): the book's
	// source is "video" and it keeps the video's name and length. Any other
	// format is ErrUnsupported.
	Video *library.Video
}

// Result is a parsed import, ready to be stored.
type Result struct {
	Title    string
	Author   string
	Language string
	// Detected is the language the text itself shows: "ja", "zh" or ""
	// (Han only, fits both). For an epub, its language.
	Detected  string
	Format    Format
	Encoding  string
	Chapters  []library.Chapter
	Source    string
	SourceID  string
	SourceURL string
	Video     *library.Video
}

// SourceVideo is the source of a video text (#470): a subtitle file
// imported with its video's name and length.
const SourceVideo = "video"

// CleanVideoName is a video file's name as a video text keeps it: control
// characters as spaces, bidi controls dropped, white space collapsed. ok is
// false for a blank name or one over library.MaxVideoName code points.
func CleanVideoName(s string) (string, bool) {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, library.StripBidi(s))), " ")
	n := utf8.RuneCountInString(s)
	return s, n > 0 && n <= library.MaxVideoName
}

// Importer parses inputs; Fetcher is used for kind url.
type Importer struct {
	Fetcher *Fetcher
}

// Import reads in into chapters with a title and a language. The
// language is the workspace's unless the text clearly is another (the
// store then refuses the book as a language mismatch).
func (im Importer) Import(ctx context.Context, in Input) (Result, error) {
	var (
		res    Result
		data   = in.Data
		format Format
		err    error
		ctype  string
	)
	switch in.Kind {
	case KindPaste:
		format = FormatText
	case KindFile:
		format = byName(in.Filename)
	case KindPDF:
		format = FormatPDF
	case KindURL:
		if im.Fetcher == nil {
			return Result{}, ErrBlocked
		}
		page, err := im.Fetcher.Fetch(ctx, in.URL)
		if err != nil {
			return Result{}, err
		}
		data, ctype = page.Body, page.ContentType
		res.SourceURL = page.URL
		format, err = byContentType(ctype, page.URL)
		if err != nil {
			return Result{}, err
		}
	default:
		return Result{}, ErrBadKind
	}
	if len(data) > MaxBytes {
		return Result{}, ErrTooLarge
	}
	if format == "" {
		format = sniff(data)
	}
	if err := contentAgrees(in.Kind, format, data); err != nil {
		return Result{}, err
	}
	if in.Video != nil && (in.Kind != KindFile || !isSubtitles(format)) {
		return Result{}, ErrUnsupported
	}
	res.Format = format
	res.Source = sourceFor(in.Kind, format)
	if in.Video != nil {
		res.Source, res.Video = SourceVideo, in.Video
	}
	sum := sha256.Sum256(data)
	res.SourceID = hex.EncodeToString(sum[:])

	var metaTitle string
	switch format {
	case FormatPDF:
		var meta pdfMeta
		res.Chapters, meta, err = pdfChapters(data)
		if err != nil {
			return Result{}, err
		}
		res.Encoding, res.Author, metaTitle = "UTF-8", meta.author, meta.title
		if res.Detected, err = detectLanguage(allText(res.Chapters), in.WorkspaceLanguage); err != nil {
			return Result{}, err
		}
		res.Language = in.WorkspaceLanguage
		if res.Detected != "" {
			res.Language = res.Detected
		}
		// Vertical text is Japanese only, as an epub's (reader/vertical.json).
		for i := range res.Chapters {
			res.Chapters[i].Vertical = meta.vertical && res.Language == "ja"
		}
		// A page's title is its label, never the book's: like a subtitle window's time.
		res.Title = chooseTitle(in.Title, in.Kind, in.Filename, metaTitle, res.Chapters, true)
		return res, nil
	case FormatEpub:
		meta, chs, err := epub.Parse(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return Result{}, err
		}
		res.Chapters, res.Author, metaTitle = chs, meta.Author, meta.Title
		res.Language = epubLanguage(meta.Language)
		if res.Language == "" {
			res.Language = in.WorkspaceLanguage
		}
		res.Detected = res.Language
		res.Title = chooseTitle(in.Title, in.Kind, in.Filename, metaTitle, res.Chapters, isSubtitles(format))
		return res, nil
	case FormatHTML:
		metaTitle, res.Chapters, err = article(data, ctype)
		if err != nil {
			return Result{}, err
		}
		res.Encoding = "UTF-8"
		if metaTitle == "" && res.SourceURL != "" {
			metaTitle = hostOf(res.SourceURL)
		}
	default:
		var text string
		text, res.Encoding, err = decodeDeclared(data, ctype, in.WorkspaceLanguage)
		if err != nil {
			return Result{}, err
		}
		if format == FormatText {
			res.Chapters, err = textChapters(text)
		} else {
			res.Chapters, err = subtitleChapters(text, format)
		}
		if err != nil {
			return Result{}, err
		}
	}
	res.Detected, err = detectLanguage(allText(res.Chapters), in.WorkspaceLanguage)
	if err != nil {
		return Result{}, err
	}
	res.Language = in.WorkspaceLanguage
	if res.Detected != "" {
		res.Language = res.Detected
	}
	res.Title = chooseTitle(in.Title, in.Kind, in.Filename, metaTitle, res.Chapters, isSubtitles(format))
	return res, nil
}

// contentAgrees refuses content the format does not match (#324): the
// content decides binary or text (intake.Sniff), the name or the page's
// type only picks among the text formats. An epub must be a zip and a zip
// must be an epub; any other binary content is refused; a paste is text.
func contentAgrees(kind string, f Format, data []byte) error {
	switch t := intake.Sniff(data); {
	case t != intake.TypeText && t != intake.TypeZip:
		return ErrUnsupported
	case (kind == KindPaste || kind == KindPDF) && t != intake.TypeText:
		return ErrUnsupported
	case (f == FormatEpub) != (t == intake.TypeZip):
		return ErrUnsupported
	}
	return nil
}

func isSubtitles(f Format) bool { return f == FormatSRT || f == FormatVTT || f == FormatASS }

// sourceFor names a book's source for the kind and format.
func sourceFor(kind string, f Format) string {
	switch {
	case kind == KindURL:
		return "web"
	case kind == KindPaste:
		return "paste"
	case kind == KindPDF:
		return "pdf"
	case f == FormatEpub:
		return "upload"
	case f == FormatSRT || f == FormatVTT || f == FormatASS:
		return "subtitles"
	}
	return "file"
}

// byName maps a file name's extension to a format; "" = sniff.
func byName(name string) Format {
	return extensions[strings.ToLower(path.Ext(strings.ReplaceAll(name, `\`, "/")))]
}

var srtStart = regexp.MustCompile(`^\d+[ \t]*\r?\n\d+:\d\d:\d\d[,.]\d+[ \t]*-->`)

// sniff judges a file of unknown extension by its first bytes.
func sniff(data []byte) Format {
	if bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return FormatEpub
	}
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	head = bytes.TrimPrefix(head, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimLeft(head, " \t\r\n")
	switch {
	case bytes.HasPrefix(trimmed, []byte("WEBVTT")):
		return FormatVTT
	case bytes.Contains(head, []byte("[Script Info]")):
		return FormatASS
	case srtStart.Match(trimmed):
		return FormatSRT
	}
	return FormatText
}

// byContentType maps a fetched page's media type to a format; text/plain
// and application/octet-stream fall back on the address's extension.
func byContentType(ctype, rawURL string) (Format, error) {
	mt, _, _ := mime.ParseMediaType(ctype)
	switch mt {
	case "text/html", "application/xhtml+xml":
		return FormatHTML, nil
	case "text/vtt":
		return FormatVTT, nil
	case "application/x-subrip", "text/srt":
		return FormatSRT, nil
	case "text/x-ssa", "text/x-ass":
		return FormatASS, nil
	case "application/epub+zip":
		return FormatEpub, nil
	case "text/plain", "application/octet-stream", "":
		if f := byName(pathOf(rawURL)); f != "" {
			return f, nil
		}
		if mt == "text/plain" {
			return FormatText, nil
		}
	}
	return "", ErrUnsupported
}

// epubLanguage maps a dc:language tag to zh or ja; another declared
// language keeps its primary subtag, so the store refuses it as a
// mismatch; none is "".
func epubLanguage(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	primary, _, _ := strings.Cut(strings.ReplaceAll(tag, "_", "-"), "-")
	return primary
}

// The language rule (docs/contracts/library/import.json "language").
const (
	kanaShare         = 0.05
	markerShare       = 0.01
	simplifiedMarkers = "们这说么时过还对发个为给让认话东见长门问间开关书车马应经现头实"
)

// detectLanguage: "ja" when kana are at least kanaShare of the Han and
// kana, "zh" when at least markerShare of the Han are simplified-only
// characters, otherwise "" (Han only fits both). Text with neither Han nor
// kana is "" too when it has letters and the workspace's language is
// another than Chinese or Japanese (German, Spanish: the workspace's
// language decides); ErrEmpty otherwise.
func detectLanguage(text, workspace string) (string, error) {
	han, kana, markers, letters := 0, 0, 0, 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		}
		switch {
		case unicode.Is(unicode.Han, r):
			han++
			if strings.ContainsRune(simplifiedMarkers, r) {
				markers++
			}
		case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			kana++
		}
	}
	switch {
	case han+kana == 0 && letters > 0 && alphabeticWorkspace(workspace):
		return "", nil
	case han+kana == 0:
		return "", ErrEmpty
	case float64(kana) >= kanaShare*float64(han+kana):
		return "ja", nil
	case han > 0 && float64(markers) >= markerShare*float64(han):
		return "zh", nil
	}
	return "", nil
}

// alphabeticWorkspace reports whether a workspace's language is one whose
// texts need no Han or kana: any but Chinese and Japanese ("" is unknown).
func alphabeticWorkspace(language string) bool {
	primary, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(language), "_", "-"), "-")
	return primary != "" && primary != "zh" && primary != "ja"
}

func allText(chs []library.Chapter) string {
	var b strings.Builder
	for _, c := range chs {
		for _, p := range c.Paragraphs {
			for _, r := range p {
				b.WriteString(r.Text)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// cleanTitle collapses white space, drops control characters and caps
// the length.
func cleanTitle(s string) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r):
			return ' '
		}
		return r
	}, library.StripBidi(s))), " ") // #324: a title never reorders the text around it
	if utf8.RuneCountInString(s) > titleMaxChars {
		s = string([]rune(s)[:titleMaxChars])
	}
	return s
}

// chooseTitle: the confirmed title; else the source's own (an epub's
// title, a page's); else a file's name without its extension; else the
// first chapter's title (never a subtitle window's time: timed) or the
// start of its first paragraph.
func chooseTitle(confirmed, kind, filename, meta string, chs []library.Chapter, timed bool) string {
	if t := cleanTitle(confirmed); t != "" {
		return t
	}
	if t := cleanTitle(meta); t != "" {
		return t
	}
	if (kind == KindFile || kind == KindPDF) && filename != "" {
		base := path.Base(strings.ReplaceAll(filename, `\`, "/"))
		if ext := path.Ext(base); ext != "" && len(ext) < len(base) {
			base = strings.TrimSuffix(base, ext)
		}
		if t := cleanTitle(base); t != "" && t != "." && t != "/" {
			return t
		}
	}
	if len(chs) == 0 {
		return ""
	}
	if t := cleanTitle(chs[0].Title); t != "" && !timed {
		return t
	}
	if len(chs[0].Paragraphs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, r := range chs[0].Paragraphs[0] {
		b.WriteString(r.Text)
	}
	t := cleanTitle(b.String())
	if utf8.RuneCountInString(t) > pasteTitleChars {
		t = string([]rune(t)[:pasteTitleChars]) + "…"
	}
	return t
}
