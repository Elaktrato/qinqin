package yomitan_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/yomitan"
)

// The Yomitan readers (#324): index, term and kanji rows, structured
// content, and a whole zip through Open. Nothing panics; sanitised content
// never carries a tag outside the whitelist's output.

func FuzzParseIndex(f *testing.F) {
	b, _ := os.ReadFile(filepath.Join(fixtureDir, "index.json"))
	f.Add(b)
	f.Add([]byte(`{"title":"t","format":3,"revision":"1","sourceLanguage":"ja"}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		ix, err := yomitan.ParseIndex(raw)
		if err == nil {
			yomitan.ManifestFor(ix, "ja")
		}
	})
}

func FuzzParseTerm(f *testing.F) {
	b, _ := os.ReadFile(filepath.Join(fixtureDir, "term_bank_1.json"))
	var rows []json.RawMessage
	json.Unmarshal(b, &rows)
	for _, r := range rows {
		f.Add([]byte(r), 3)
	}
	f.Add([]byte(`["日","にち","n","",0,["day"],1,""]`), 1)
	f.Add([]byte(`["日","にち","n","",0,[{"type":"structured-content","content":{"tag":"a","href":"javascript:x","content":"x"}}],1,""]`), 3)
	isImage := func(p string) bool { return p == "img/a.png" }
	f.Fuzz(func(t *testing.T, row []byte, format int) {
		yomitan.ParseTerm(row, format, yomitan.Tags{}, isImage)
	})
}

func FuzzParseKanji(f *testing.F) {
	b, _ := os.ReadFile(filepath.Join(fixtureDir, "kanji_bank_1.json"))
	var rows []json.RawMessage
	json.Unmarshal(b, &rows)
	for _, r := range rows {
		f.Add([]byte(r), 3)
	}
	f.Fuzz(func(t *testing.T, row []byte, format int) {
		yomitan.ParseKanji(row, format, yomitan.Tags{}, "")
	})
}

func FuzzSanitize(f *testing.F) {
	f.Add([]byte(`{"type":"structured-content","content":[{"tag":"ruby","content":["漢",{"tag":"rt","content":"かん"}]},{"tag":"img","path":"img/a.png"},{"tag":"script","content":"alert(1)"}]}`))
	f.Add([]byte(`{"tag":"a","href":"?query=x","content":"x"}`))
	f.Add([]byte(`"plain"`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		nodes := yomitan.Sanitize(raw, func(p string) bool { return true })
		out, err := json.Marshal(nodes)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{`"script"`, `"style"`, `"iframe"`, `javascript:`} {
			if bytes.Contains(bytes.ToLower(out), []byte(bad)) && !bytes.Contains(bytes.ToLower(raw), []byte(bad)) {
				t.Fatalf("Sanitize made %s out of nothing", bad)
			}
		}
		yomitan.PlainText(nodes)
	})
}

// FuzzOpenZip: a whole Yomitan zip, its banks read.
func FuzzOpenZip(f *testing.F) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"index.json", "term_bank_1.json", "kanji_bank_1.json", "tag_bank_1.json"} {
		b, _ := os.ReadFile(filepath.Join(fixtureDir, name))
		w, _ := zw.Create(name)
		w.Write(b)
	}
	zw.Close()
	f.Add(buf.Bytes())
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(t.TempDir(), "d.zip")
		os.WriteFile(path, data, 0o600)
		s, err := yomitan.OpenZip(path)
		if err != nil {
			return
		}
		defer s.Close()
		ix, err := s.ReadIndex()
		if err != nil {
			return
		}
		tags, _ := s.ReadTags()
		s.EachTerm(ix.FormatVersion(), tags, s.Has, nil, func(yomitan.Term) error { return nil })
		s.EachKanji(ix.FormatVersion(), tags, nil, nil, func(yomitan.Kanji) error { return nil })
	})
}
