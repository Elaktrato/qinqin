package freq_test

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/freq"
	"qinqin/internal/intake"
)

// #324: the Yomitan zip of a frequency pack passes the intake's archive
// rules: a second term_meta_bank_1.json (the fs view would read only one)
// is refused, and nothing is imported.
func TestImportRefusesADuplicateMemberInTheZip(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "dictionary.zip"))
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, m := range [][2]string{{"index.json", `{"title":"z"}`}, {"term_meta_bank_1.json", `[["日本","freq",5]]`}, {"term_meta_bank_1.json", `[["本","freq",1]]`}} {
		w, _ := zw.Create(m[0])
		w.Write([]byte(m[1]))
	}
	zw.Close()
	f.Close()
	os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest("yomi-dup", "yomitan-freq")), 0o644)
	p := loadPack(t, dir)
	_, err = freq.Import(context.Background(), dbtest.Open(t), p)
	var ae *intake.ArchiveError
	if !errors.As(err, &ae) || ae.Reason != intake.ReasonDuplicate {
		t.Fatalf("import = %v, want a duplicate refusal", err)
	}
}
