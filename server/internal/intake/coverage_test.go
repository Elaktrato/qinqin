package intake

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The milestone rule (#331): every upload goes through the intake, and
// every zip the server reads passes CheckZip. This test reads the
// server's own sources so a new route or reader cannot bypass them.
var (
	formReaders = regexp.MustCompile(`\.ParseMultipartForm\(|\.FormFile\(|\.MultipartReader\(|multipart\.NewReader\(`)
	zipOpeners  = regexp.MustCompile(`\bzip\.(NewReader|OpenReader)\(`)
	zipChecked  = regexp.MustCompile(`intake\.(CheckZip|NewZipReader)\(`)
)

// zipDetectOnly are files that open a zip only to decide which checked
// reader handles it (they never read a member).
var zipDetectOnly = map[string]string{
	"api/handlers_packs.go":       "yomitan.IsPlainZip picks the Yomitan stager (yomitan.OpenZip) or pack.ExtractZipAt",
	"api/handlers_dict_scoped.go": "yomitan.IsPlainZip admits only a plain Yomitan zip, then read by the Yomitan stager (yomitan.OpenZip)",
}

func TestEveryUploadAndZipGoesThroughTheIntake(t *testing.T) {
	root := ".."
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "intake" || d.Name() == "aitest" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		code := string(src)
		if formReaders.MatchString(code) {
			t.Errorf("%s reads a multipart form itself: use intake.Receive", rel)
		}
		if zipOpeners.MatchString(code) && !zipChecked.MatchString(code) {
			if _, ok := zipDetectOnly[rel]; !ok {
				t.Errorf("%s opens a zip without intake.CheckZip", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
