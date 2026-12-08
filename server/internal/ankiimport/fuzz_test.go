package ankiimport

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzReadText: the text reader never panics; what it reads stays within
// its limits and is valid UTF-8.
func FuzzReadText(f *testing.F) {
	for _, s := range []string{
		"#separator:tab\n#html:true\n#deck column:1\n#columns:Deck\tFront\tBack\nA\t学习\tstudy\n",
		"Word,Reading\n水,shuǐ\n",
		"\"a,b\",\"c\nd\"\n\"unterminated\n",
		"#separator:x\n#tags column:99\n#guid column:-1\n1x2x3\n",
		"\xff\xfe,\x00\n",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		col, err := ReadText(bytes.NewReader(data))
		if err != nil {
			if _, ok := IsError(err); !ok {
				t.Fatalf("not a refusal: %v", err)
			}
			return
		}
		if len(col.Notes) == 0 || len(col.Notes) > MaxNotes || len(col.NoteTypes) != 1 || len(col.NoteTypes[0].Fields) > MaxColumns {
			t.Fatalf("limits: %d notes", len(col.Notes))
		}
		for _, n := range col.Notes {
			if len(n.Fields) != len(col.NoteTypes[0].Fields) {
				t.Fatalf("a note has %d fields, its type %d", len(n.Fields), len(col.NoteTypes[0].Fields))
			}
			for _, s := range n.Fields {
				if !utf8.ValidString(s) {
					t.Fatalf("invalid UTF-8 %q", s)
				}
			}
		}
	})
}

// FuzzReadPackage: any bytes as an uploaded package are refused or read,
// never a panic or a non-refusal error.
func FuzzReadPackage(f *testing.F) {
	seed := func(path string) []byte {
		b, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		return b
	}
	f.Add(seed(legacyPackage(f, sampleCollection(), 1)))
	f.Add(seed(modernPackage(f, sampleCollection())))
	f.Add([]byte("PK\x05\x06" + strings.Repeat("\x00", 18)))
	f.Fuzz(func(t *testing.T, data []byte) {
		dir := t.TempDir()
		path := filepath.Join(dir, "in.apkg")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		col, err := ReadPackage(context.Background(), path, dir)
		if err != nil {
			if _, ok := IsError(err); !ok {
				t.Fatalf("not a refusal: %v", err)
			}
			return
		}
		if len(col.Notes) == 0 || len(col.Notes) > MaxNotes {
			t.Fatalf("%d notes", len(col.Notes))
		}
	})
}

// FuzzCleanField: cleaning is idempotent on its own output and leaves no
// control characters; the furigana split never panics.
func FuzzCleanField(f *testing.F) {
	for _, s := range []string{"<b>学习</b>", "日本[にほん] 語[ご]", "<ruby>漢<rt>かん</rt></ruby>", "{{c1::水::hint}}", "a\x00b\u202ec"} {
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, s string, isHTML bool) {
		out := CleanField(s, isHTML)
		if again := CleanField(out, false); again != out {
			t.Fatalf("not stable: %q -> %q", out, again)
		}
		for _, r := range out {
			if r < 0x20 || r == 0x7f {
				t.Fatalf("control character in %q", out)
			}
		}
		SplitFurigana(out)
		ClozeAnswer(s)
	})
}
