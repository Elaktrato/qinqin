package journal

import (
	"bytes"
	"context"
	"errors"

	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"qinqin/internal/helperproc"
	"qinqin/internal/lang"
)

// OCR reads the text of a photo offline.
type OCR interface {
	Available() bool
	HasLanguages(langs string) bool // every "+"-separated model installed
	Recognize(ctx context.Context, jpeg []byte, langs string) (string, error)
}

// Offline OCR errors: no Tesseract binary, no model for the language, or
// no free recognition slot within the wait.
var (
	ErrOCRUnavailable     = errors.New("journal: offline OCR is not available")
	ErrOCRLanguageMissing = errors.New("journal: offline OCR has no model for that language")
	ErrOCRBusy            = errors.New("journal: offline OCR is busy")
)

// OCRLanguages returns the Tesseract models for a workspace language, or ""
// when there is no offline reading for it.
func OCRLanguages(workspaceLang string) string {
	switch {
	case workspaceLang == "zh":
		return "chi_sim+chi_tra"
	case workspaceLang == "ja":
		return "jpn"
	case lang.LatinLanguage(workspaceLang):
		return "eng"
	}
	return ""
}

// The layouts of a photo's text the learner can name (#152). Horizontal is
// the default (also ""); vertical is Japanese only: tategaki, top to bottom
// and right to left.
const (
	LayoutHorizontal = "horizontal"
	LayoutVertical   = "vertical"
)

// ValidLayout reports whether a transcribe request may name layout for a
// workspace language: "" and "horizontal" always, "vertical" for Japanese.
func ValidLayout(workspaceLang, layout string) bool {
	switch layout {
	case "", LayoutHorizontal:
		return true
	case LayoutVertical:
		return workspaceLang == "ja"
	}
	return false
}

// OCRModels returns the Tesseract models for a workspace language and a
// layout, or "" when there is no offline reading for the pair. A vertical
// page is read with jpn_vert alone.
func OCRModels(workspaceLang, layout string) string {
	if !ValidLayout(workspaceLang, layout) {
		return ""
	}
	if layout == LayoutVertical {
		return "jpn_vert"
	}
	return OCRLanguages(workspaceLang)
}

const (
	ocrConcurrency = 2
	ocrTimeout     = 60 * time.Second
	ocrQueueWait   = 5 * time.Second
	ocrMaxOutput   = 1 << 20
)

var modelName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Tesseract runs the tesseract binary. There is no shell: the arguments are
// fixed, only the model list (checked against the installed models)
// varies; the photo goes in on stdin. At most two processes run at once.
type Tesseract struct {
	path    string
	langs   map[string]bool
	sem     chan struct{}
	timeout time.Duration
	wait    time.Duration
	// tessdata is TESSDATA_PREFIX as the operator set it ("" when unset),
	// handed in by the caller (config.Load reads it).
	tessdata string
}

// DetectTesseract asks "<path> --list-langs". A missing or broken binary
// yields a Tesseract whose Available is false; it never fails the server.
// tessdata is the operator's TESSDATA_PREFIX ("" when unset): every run of
// the binary gets it.
func DetectTesseract(ctx context.Context, path, tessdata string) *Tesseract {
	t := &Tesseract{langs: map[string]bool{}, sem: make(chan struct{}, ocrConcurrency), timeout: ocrTimeout, wait: ocrQueueWait, tessdata: tessdata}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var out capBuffer
	err := helperproc.Run(ctx, helperproc.Cmd{Tool: "tesseract", Path: path, Args: []string{"--list-langs"},
		Env: tesseractEnv(tessdata), Stdout: &out, Stderr: &out, WaitDelay: 2 * time.Second})
	if err != nil {
		return t
	}
	for _, line := range strings.Split(out.String(), "\n") {
		line = strings.TrimSpace(line)
		if modelName.MatchString(line) && !strings.HasPrefix(line, "List") {
			t.langs[line] = true
		}
	}
	if len(t.langs) > 0 {
		t.path = path
	}
	return t
}

// Languages lists the installed models, for the start-up log.
func (t *Tesseract) Languages() []string {
	if t == nil {
		return nil
	}
	var l []string
	for k := range t.langs {
		l = append(l, k)
	}
	slices.Sort(l)
	return l
}

// Available reports whether a Tesseract binary was found; a nil t has none.
func (t *Tesseract) Available() bool { return t != nil && t.path != "" }

// HasLanguages reports whether every "+"-separated model in langs is
// installed; false when OCR is unavailable or langs is empty.
func (t *Tesseract) HasLanguages(langs string) bool {
	if !t.Available() || langs == "" {
		return false
	}
	for _, m := range strings.Split(langs, "+") {
		if !t.langs[m] {
			return false
		}
	}
	return true
}

// tesseractEnv is the whole environment of the child: one OpenMP thread, and
// TESSDATA_PREFIX when the operator set it.
func tesseractEnv(tessdata string) []string {
	env := []string{"OMP_THREAD_LIMIT=1"}
	if tessdata != "" {
		env = append(env, "TESSDATA_PREFIX="+tessdata)
	}
	return env
}

type capBuffer struct {
	bytes.Buffer
	overflow bool
}

func (b *capBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > ocrMaxOutput {
		b.overflow = true
		return 0, errors.New("journal: OCR output too large")
	}
	return b.Buffer.Write(p)
}

// Recognize reads one JPEG with the given models ("chi_sim+chi_tra").
func (t *Tesseract) Recognize(ctx context.Context, jpeg []byte, langs string) (string, error) {
	if !t.Available() {
		return "", ErrOCRUnavailable
	}
	if !t.HasLanguages(langs) {
		return "", ErrOCRLanguageMissing
	}
	timer := time.NewTimer(t.wait)
	defer timer.Stop()
	select {
	case t.sem <- struct{}{}:
		defer func() { <-t.sem }()
	case <-timer.C:
		return "", ErrOCRBusy
	case <-ctx.Done():
		return "", ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	var out capBuffer
	// The photo goes in on stdin: a helper running as another user (#574)
	// could not read a file of the server's.
	err := helperproc.Run(ctx, helperproc.Cmd{Tool: "tesseract", Path: t.path, Args: []string{"stdin", "stdout", "-l", langs, "--psm", "3"},
		Env: tesseractEnv(t.tessdata), Stdin: bytes.NewReader(jpeg), Stdout: &out, WaitDelay: 2 * time.Second})
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("journal: tesseract failed")
	}
	if out.overflow {
		return "", errors.New("journal: OCR output too large")
	}
	return joinCJKSpaces(strings.TrimSpace(out.String())), nil
}

// isCJK reports whether r is written without spaces between words: Han, kana,
// Hangul and the CJK and fullwidth punctuation.
func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
		(r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF)
}

// joinCJKSpaces removes the spaces Tesseract's Chinese and Japanese models put
// between characters ("我 今 天") while keeping spaces next to Latin text.
func joinCJKSpaces(s string) string {
	rs := []rune(s)
	out := make([]rune, 0, len(rs))
	for i, r := range rs {
		if (r == ' ' || r == '\t') && len(out) > 0 && i+1 < len(rs) {
			next := i + 1
			for next < len(rs) && (rs[next] == ' ' || rs[next] == '\t') {
				next++
			}
			if next < len(rs) && isCJK(out[len(out)-1]) && isCJK(rs[next]) {
				continue
			}
		}
		out = append(out, r)
	}
	return string(out)
}
