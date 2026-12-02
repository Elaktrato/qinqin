package webdist

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"

	"golang.org/x/net/html"
)

// InlineScriptHashes returns the content security policy sources
// ('sha256-<base64>') of the inline scripts of the build's index.html, in
// document order: SvelteKit's bootstrap, which adapter-static cannot move
// into a file (#326). The hash is of the script's text as the browser reads
// it (raw text, CR LF read as LF). No index.html (a bare Go build) is no
// hashes; any other read failure is an error.
func InlineScriptHashes(fsys fs.FS) ([]string, error) {
	data, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		if absent(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("webdist: read index.html: %w", err)
	}
	var out []string
	z := html.NewTokenizer(bytes.NewReader(data))
	for {
		switch z.Next() {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return out, nil
			}
			return nil, fmt.Errorf("webdist: parse index.html: %w", z.Err())
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			if string(name) != "script" || hasSrc(z, hasAttr) {
				continue
			}
			if z.Next() != html.TextToken {
				continue // an empty script: nothing runs
			}
			sum := sha256.Sum256(z.Text())
			out = append(out, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
		}
	}
}

func hasSrc(z *html.Tokenizer, more bool) bool {
	for more {
		var key []byte
		key, _, more = z.TagAttr()
		if string(key) == "src" {
			return true
		}
	}
	return false
}
