package webdist_test

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"qinqin/internal/webdist"
)

func sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// The hashes are those of the browser: the exact text of each inline
// script (entities are not decoded inside <script>; CR LF is read as LF),
// in document order; a script with src, or an empty one, has none.
func TestInlineScriptHashes(t *testing.T) {
	boot := "\n\t\t\t{\n\t\t\t\t__sveltekit_x = { base: \"\" };\n\t\t\t\tconst element = document.currentScript.parentElement;\n\t\t\t}\n\t\t"
	index := "<!doctype html><html><head><script src=\"/boot/theme.js\"></script>" +
		"<script type=\"module\">a &amp;&& b</script>" +
		"</head><body><div id=\"qq-root\"><script>" + boot + "</script></div>" +
		"<script>x\r\ny</script><SCRIPT>z</SCRIPT><script></script></body></html>"
	got, err := webdist.InlineScriptHashes(fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte(index)}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{sha("a &amp;&& b"), sha(boot), sha("x\ny"), sha("z")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hashes =\n%v\nwant\n%v", got, want)
	}
}

func TestInlineScriptHashesWithoutBuild(t *testing.T) {
	got, err := webdist.InlineScriptHashes(fstest.MapFS{})
	if err != nil || len(got) != 0 {
		t.Errorf("no index.html: %v, %v; want none, nil", got, err)
	}
}

type failingFS struct{}

func (failingFS) Open(string) (fs.File, error) { return nil, errors.New("disk on fire") }

func TestInlineScriptHashesReadError(t *testing.T) {
	if _, err := webdist.InlineScriptHashes(failingFS{}); err == nil {
		t.Error("a read error was swallowed")
	}
}
