package recognize

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"qinqin/internal/journal"
)

// TestTesseractReadsTheSigns reads the photo lookup's sign fixtures (#467,
// apps/web/e2e/fixtures/photo-lookup) with the installed Tesseract the way
// POST /api/recognize does: decoded and re-encoded (journal.NormalizePhoto),
// read with the language's models, cleaned. CI installs the models; with
// QINQIN_REQUIRE_TESSERACT=1 a missing binary or model fails.
func TestTesseractReadsTheSigns(t *testing.T) {
	path, err := exec.LookPath("tesseract")
	if err != nil {
		if os.Getenv("QINQIN_REQUIRE_TESSERACT") == "1" {
			t.Fatal("QINQIN_REQUIRE_TESSERACT=1 but tesseract is not installed")
		}
		t.Skip("tesseract not installed")
	}
	tess := journal.DetectTesseract(context.Background(), path, os.Getenv("TESSDATA_PREFIX"))
	for _, c := range []struct {
		file, lang, want string
	}{
		// chi_sim+chi_tra together read 烟 as its traditional form; both are in the dictionary.
		{"zh-sign.jpg", "zh", "禁止吸煙\n出口"},
		{"ja-sign.jpg", "ja", "東京駅\n出口はこちら"},
	} {
		opts, err := ParseOptions(c.lang, EngineOffline, "")
		if err != nil {
			t.Fatal(err)
		}
		if !tess.HasLanguages(opts.Models) {
			if os.Getenv("QINQIN_REQUIRE_TESSERACT") == "1" {
				t.Fatalf("QINQIN_REQUIRE_TESSERACT=1 but tesseract has no %s model", opts.Models)
			}
			t.Skipf("tesseract has no %s model", opts.Models)
		}
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "apps", "web", "e2e", "fixtures", "photo-lookup", c.file))
		if err != nil {
			t.Fatal(err)
		}
		img, err := journal.NormalizePhoto(raw)
		if err != nil {
			t.Fatal(err)
		}
		text, err := tess.Recognize(context.Background(), img, opts.Models)
		if err != nil {
			t.Fatal(err)
		}
		if got := Clean(text); got.Text != c.want {
			t.Errorf("%s: read %q, want %q", c.file, got.Text, c.want)
		}
	}
}
