package journal

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func TestOCRLanguages(t *testing.T) {
	for in, want := range map[string]string{"zh": "chi_sim+chi_tra", "ja": "jpn", "es": "eng", "en": "eng", "ko": "", "": ""} {
		if got := OCRLanguages(in); got != want {
			t.Errorf("OCRLanguages(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectTesseractMissing(t *testing.T) {
	tess := DetectTesseract(context.Background(), "/nonexistent/tesseract", os.Getenv("TESSDATA_PREFIX"))
	if tess.Available() || tess.HasLanguages("eng") {
		t.Fatal("a missing binary must be unavailable")
	}
	if _, err := tess.Recognize(context.Background(), []byte("x"), "eng"); !errors.Is(err, ErrOCRUnavailable) {
		t.Fatalf("Recognize: %v", err)
	}
	var nilT *Tesseract
	if nilT.Available() || nilT.HasLanguages("eng") {
		t.Fatal("nil receiver")
	}
	if _, err := nilT.Recognize(context.Background(), nil, "eng"); !errors.Is(err, ErrOCRUnavailable) {
		t.Fatalf("nil Recognize: %v", err)
	}
}

func fakeTesseract(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tesseract")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDetectTesseractParsesLanguages(t *testing.T) {
	bin := fakeTesseract(t, `echo 'List of available languages in "/usr/share/tessdata/" (3):'; echo chi_sim; echo eng; echo osd`)
	tess := DetectTesseract(context.Background(), bin, os.Getenv("TESSDATA_PREFIX"))
	if !tess.Available() || !tess.HasLanguages("eng") || !tess.HasLanguages("chi_sim+eng") || tess.HasLanguages("chi_sim+jpn") || tess.HasLanguages("") {
		t.Fatalf("languages: %+v", tess)
	}
	if _, err := tess.Recognize(context.Background(), []byte("x"), "jpn"); !errors.Is(err, ErrOCRLanguageMissing) {
		t.Fatalf("missing model: %v", err)
	}
}

// TestTesseractInvocation pins the exact argument vector, the environment and the
// temp file lifecycle with a script that records them.
func TestTesseractInvocation(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("SECRET_ENV_VALUE", "leak")
	rec := filepath.Join(t.TempDir(), "rec")
	bin := fakeTesseract(t, `if [ "$1" = "--list-langs" ]; then echo header; echo eng; exit 0; fi
echo "$#|$1|$2|$3|$4|$5|$6|$OMP_THREAD_LIMIT|$SECRET_ENV_VALUE|$(cat)" > `+rec+`
echo "  hello world  "`)
	tess := DetectTesseract(context.Background(), bin, os.Getenv("TESSDATA_PREFIX"))
	got, err := tess.Recognize(context.Background(), []byte("jpegbytes"), "eng")
	if err != nil || got != "hello world" {
		t.Fatalf("Recognize = %q, %v", got, err)
	}
	b, _ := os.ReadFile(rec)
	// The photo comes in on stdin (a helper user could not read a file of
	// the server's, #574) and no temp file is written.
	if want := "6|stdin|stdout|-l|eng|--psm|3|1||jpegbytes\n"; string(b) != want {
		t.Fatalf("invocation = %q, want %q", b, want)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("temp files left: %v", left)
	}
}

func TestTesseractTimeout(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	bin := fakeTesseract(t, `if [ "$1" = "--list-langs" ]; then echo header; echo eng; exit 0; fi
exec sleep 10`)
	tess := DetectTesseract(context.Background(), bin, os.Getenv("TESSDATA_PREFIX"))
	tess.timeout = 100 * time.Millisecond
	start := time.Now()
	if _, err := tess.Recognize(context.Background(), []byte("x"), "eng"); err == nil {
		t.Fatal("want a timeout error")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("the process was not killed")
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("temp files left after a timeout: %v", left)
	}
}

func TestTesseractBusyAndConcurrencyCap(t *testing.T) {
	bin := fakeTesseract(t, `if [ "$1" = "--list-langs" ]; then echo header; echo eng; exit 0; fi
exec sleep 3`)
	tess := DetectTesseract(context.Background(), bin, os.Getenv("TESSDATA_PREFIX"))
	tess.timeout = 10 * time.Second
	tess.wait = 100 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for i := 0; i < 2; i++ {
		go tess.Recognize(ctx, []byte("x"), "eng")
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := tess.Recognize(ctx, []byte("x"), "eng"); !errors.Is(err, ErrOCRBusy) {
		t.Fatalf("third reader: %v, want ErrOCRBusy", err)
	}
}

func TestTesseractRecognizesFixture(t *testing.T) {
	path, err := exec.LookPath("tesseract")
	if err != nil {
		if os.Getenv("QINQIN_REQUIRE_TESSERACT") == "1" {
			t.Fatal("QINQIN_REQUIRE_TESSERACT=1 but tesseract is not installed")
		}
		t.Skip("tesseract not installed")
	}
	src := image.NewRGBA(image.Rect(0, 0, 96, 30))
	draw.Draw(src, src.Bounds(), image.White, image.Point{}, draw.Src)
	d := font.Drawer{Dst: src, Src: image.NewUniform(color.Black), Face: basicfont.Face7x13, Dot: fixed.P(8, 19)}
	d.DrawString("QINQIN 2026")
	// The 7x13 bitmap font is tiny: scale it up with smoothing so the glyph
	// edges look like a scanned page rather than a staircase.
	big := image.NewRGBA(image.Rect(0, 0, 96*12, 30*12))
	xdraw.CatmullRom.Scale(big, big.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, big, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	tess := DetectTesseract(context.Background(), path, os.Getenv("TESSDATA_PREFIX"))
	if !tess.Available() || !tess.HasLanguages("eng") {
		t.Fatalf("tesseract at %s has no eng model", path)
	}
	got, err := tess.Recognize(context.Background(), buf.Bytes(), "eng")
	if err != nil {
		t.Fatal(err)
	}
	if norm := strings.ReplaceAll(strings.ToUpper(got), " ", ""); !strings.Contains(norm, "QINQIN") {
		t.Fatalf("read %q, want it to contain QINQIN", got)
	}
}

func TestOCRModels(t *testing.T) {
	for _, c := range []struct{ lang, layout, want string }{
		{"ja", "", "jpn"},
		{"ja", "horizontal", "jpn"},
		{"ja", "vertical", "jpn_vert"},
		{"zh", "", "chi_sim+chi_tra"},
		{"zh", "vertical", ""},
		{"es", "vertical", ""},
		{"ko", "", ""},
		{"ja", "diagonal", ""},
	} {
		if got := OCRModels(c.lang, c.layout); got != c.want {
			t.Errorf("OCRModels(%q, %q) = %q, want %q", c.lang, c.layout, got, c.want)
		}
	}
}

func TestValidLayout(t *testing.T) {
	for _, c := range []struct {
		lang, layout string
		ok           bool
	}{
		{"ja", "", true}, {"zh", "", true}, {"ko", "horizontal", true},
		{"ja", "vertical", true}, {"zh", "vertical", false}, {"es", "vertical", false},
		{"ja", "Vertical", false}, {"ja", "auto", false},
	} {
		if got := ValidLayout(c.lang, c.layout); got != c.ok {
			t.Errorf("ValidLayout(%q, %q) = %v, want %v", c.lang, c.layout, got, c.ok)
		}
	}
}

// TestTesseractReadsVertical reads the committed vertical fixture with the
// jpn_vert model, the way a vertical offline read runs (#152). CI installs
// tesseract-ocr-jpn-vert; with QINQIN_REQUIRE_TESSERACT=1 a missing model fails.
func TestTesseractReadsVertical(t *testing.T) {
	path, err := exec.LookPath("tesseract")
	if err != nil {
		if os.Getenv("QINQIN_REQUIRE_TESSERACT") == "1" {
			t.Fatal("QINQIN_REQUIRE_TESSERACT=1 but tesseract is not installed")
		}
		t.Skip("tesseract not installed")
	}
	tess := DetectTesseract(context.Background(), path, os.Getenv("TESSDATA_PREFIX"))
	models := OCRModels("ja", "vertical")
	if !tess.HasLanguages(models) {
		if os.Getenv("QINQIN_REQUIRE_TESSERACT") == "1" {
			t.Fatalf("QINQIN_REQUIRE_TESSERACT=1 but tesseract has no %s model", models)
		}
		t.Skipf("tesseract has no %s model", models)
	}
	img, err := os.ReadFile(filepath.Join("testdata", "vertical-ja.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := tess.Recognize(context.Background(), img, models)
	if err != nil {
		t.Fatal(err)
	}
	// One line per column, right to left.
	want := []string{"きょうは雨でした。", "あしたは晴れると", "いいです。"}
	lines := strings.Split(got, "\n")
	if len(lines) != len(want) {
		t.Fatalf("read %q, want the lines %q", got, want)
	}
	for i := range want {
		if strings.TrimSpace(lines[i]) != want[i] {
			t.Errorf("line %d = %q, want %q (all: %q)", i+1, lines[i], want[i], got)
		}
	}
}

// The operator's TESSDATA_PREFIX (handed in, #420) reaches both runs of the
// binary; without one the child gets none.
func TestTesseractGetsTessdataPrefix(t *testing.T) {
	for _, prefix := range []string{"/opt/tessdata", ""} {
		rec := filepath.Join(t.TempDir(), "rec")
		bin := fakeTesseract(t, `echo "$1|${TESSDATA_PREFIX-unset}" >> `+rec+`
if [ "$1" = "--list-langs" ]; then echo header; echo eng; exit 0; fi
echo text`)
		tess := DetectTesseract(context.Background(), bin, prefix)
		if _, err := tess.Recognize(context.Background(), []byte("jpeg"), "eng"); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(rec)
		want := prefix
		if want == "" {
			want = "unset"
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) != 2 || !strings.HasSuffix(lines[0], "|"+want) || !strings.HasSuffix(lines[1], "|"+want) {
			t.Errorf("prefix %q: runs saw %q", prefix, lines)
		}
	}
}
