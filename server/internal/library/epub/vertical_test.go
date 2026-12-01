package epub_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The declaration cases of docs/contracts/reader/vertical.json (#150): a
// book declares vertical by its spine's page-progression-direction or a
// root-level writing-mode, and then every chapter carries the flag.
const verticalFixture = "../../../../docs/contracts/reader/vertical.json"

type declaredCase struct {
	Name   string `json:"name"`
	Spine  string `json:"spine"`
	HTML   string `json:"html"`
	CSS    string `json:"css"`
	Expect bool   `json:"expect"`
}

func declaredCases(t *testing.T) []declaredCase {
	t.Helper()
	raw, err := os.ReadFile(verticalFixture)
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Rule     string         `json:"rule"`
		Declared []declaredCase `json:"declared"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Rule != "reader/vertical" || len(f.Declared) == 0 {
		t.Fatalf("fixture: rule %q, %d cases", f.Rule, len(f.Declared))
	}
	return f.Declared
}

// verticalEpub is a two-chapter epub: c1 is the case's document, c2 a plain
// one; style.css (when given) is a text/css manifest item next to them.
func verticalEpub(t *testing.T, c declaredCase) []byte {
	t.Helper()
	var opf strings.Builder
	opf.WriteString(`<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0">`)
	opf.WriteString(`<metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>縦</dc:title><dc:language>ja</dc:language></metadata><manifest>`)
	opf.WriteString(`<item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`)
	opf.WriteString(`<item id="c2" href="text/c2.xhtml" media-type="application/xhtml+xml"/>`)
	if c.CSS != "" {
		opf.WriteString(`<item id="css" href="style.css" media-type="text/css"/>`)
	}
	opf.WriteString(`</manifest><spine`)
	if c.Spine != "" {
		fmt.Fprintf(&opf, ` page-progression-direction="%s"`, c.Spine)
	}
	opf.WriteString(`><itemref idref="c1"/><itemref idref="c2"/></spine></package>`)
	files := map[string]string{
		"META-INF/container.xml": containerXML,
		"OEBPS/content.opf":      opf.String(),
		"OEBPS/c1.xhtml":         c.HTML,
		"OEBPS/text/c2.xhtml":    `<html><body><p>二</p></body></html>`,
	}
	order := []string{"META-INF/container.xml", "OEBPS/content.opf", "OEBPS/c1.xhtml", "OEBPS/text/c2.xhtml"}
	if c.CSS != "" {
		files["OEBPS/style.css"] = c.CSS
		order = append(order, "OEBPS/style.css")
	}
	return buildZip(t, files, order)
}

func TestParseDeclaresVertical(t *testing.T) {
	for _, c := range declaredCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			_, chapters, err := parse(t, verticalEpub(t, c))
			if err != nil {
				t.Fatal(err)
			}
			if len(chapters) != 2 {
				t.Fatalf("got %d chapters", len(chapters))
			}
			for i, ch := range chapters {
				if ch.Vertical != c.Expect {
					t.Errorf("chapter %d: vertical %v, want %v", i, ch.Vertical, c.Expect)
				}
			}
		})
	}
}

// A stylesheet linked from a document in another folder resolves against
// that document, and a link to a missing file is ignored.
func TestParseVerticalLinkedFromSubfolder(t *testing.T) {
	c := declaredCase{
		HTML: `<html><head><link rel="stylesheet" href="missing.css"/></head><body><p>一</p></body></html>`,
		CSS:  `body { writing-mode: vertical-rl }`,
	}
	data := verticalEpub(t, c)
	_, chapters, err := parse(t, data)
	if err != nil {
		t.Fatal(err)
	}
	if chapters[0].Vertical {
		t.Fatal("a missing stylesheet declared vertical")
	}
	c.HTML = `<html><body><p>一</p></body></html>`
	files := map[string]string{
		"META-INF/container.xml": containerXML,
		"OEBPS/content.opf": `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata/><manifest>` +
			`<item id="c2" href="text/c2.xhtml" media-type="application/xhtml+xml"/><item id="css" href="style.css" media-type="text/css"/>` +
			`</manifest><spine><itemref idref="c2"/></spine></package>`,
		"OEBPS/text/c2.xhtml": `<html><head><link rel="stylesheet" type="text/css" href="../style.css"/></head><body><p>二</p></body></html>`,
		"OEBPS/style.css":     c.CSS,
	}
	_, chapters, err = parse(t, buildZip(t, files, []string{"META-INF/container.xml", "OEBPS/content.opf", "OEBPS/text/c2.xhtml", "OEBPS/style.css"}))
	if err != nil {
		t.Fatal(err)
	}
	if !chapters[0].Vertical {
		t.Fatal("../style.css on body was not read")
	}
}

// A horizontal chapter's JSON has no vertical key (older content files and
// every other source look the same).
func TestChapterVerticalOmittedWhenFalse(t *testing.T) {
	_, chapters, err := parse(t, verticalEpub(t, declaredCase{HTML: `<html><body><p>一</p></body></html>`}))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(chapters[0])
	if strings.Contains(string(raw), "vertical") {
		t.Fatalf("got %s", raw)
	}
	_, chapters, _ = parse(t, verticalEpub(t, declaredCase{Spine: "rtl", HTML: `<html><body><p>一</p></body></html>`}))
	raw, _ = json.Marshal(chapters[0])
	if !strings.Contains(string(raw), `"vertical":true`) {
		t.Fatalf("got %s", raw)
	}
}
