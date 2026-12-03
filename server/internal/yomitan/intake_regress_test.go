package yomitan_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/intake"
	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// rawZip writes members in order, duplicates included.
func rawZip(t *testing.T, members ...[2]string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, m := range members {
		w, err := zw.Create(m[0])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(m[1]))
	}
	zw.Close()
	path := filepath.Join(t.TempDir(), "dict.zip")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// #324: a Yomitan zip passes the intake's archive rules: a second
// term_bank_1.json (which the fs view would hide behind the first) and a
// deflate bomb are refused when the zip is opened.
func TestOpenZipRefusesDuplicatesAndBombs(t *testing.T) {
	index := `{"title":"t","format":3,"revision":"1"}`
	cases := map[string]struct {
		path   string
		reason intake.Reason
	}{
		"duplicate": {rawZip(t, [2]string{"index.json", index}, [2]string{"term_bank_1.json", `[]`}, [2]string{"term_bank_1.json", `[["x"]]`}), intake.ReasonDuplicate},
		"bomb":      {rawZip(t, [2]string{"index.json", index}, [2]string{"term_bank_1.json", string(make([]byte, 8<<20))}), intake.ReasonRatio},
	}
	for name, c := range cases {
		_, err := yomitan.OpenZip(c.path)
		var ae *intake.ArchiveError
		if !errors.Is(err, pack.ErrInvalidPack) || !errors.As(err, &ae) || ae.Reason != c.reason {
			t.Errorf("%s: %v, want an invalid pack with reason %s", name, err, c.reason)
		}
	}
}
