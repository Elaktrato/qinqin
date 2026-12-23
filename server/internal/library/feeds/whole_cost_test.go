package feeds

import (
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/library/textimport"
)

// An item's HTML is parsed for its related-link lists only while it is cheap to build: within the tag cap, with
// few formatting elements (however they are closed, written or hidden) and no element over the attribute cap.
// Otherwise it is kept as it came.
func TestDropRelatedLinksOnlyParsesCheapItems(t *testing.T) {
	related := `<p>Текст статьи.</p><h3>Читайте также</h3><ul><li><a href="/1">Один</a></li><li><a href="/2">Два</a></li></ul>`
	if got := dropRelatedLinks(related); strings.Contains(got, "Читайте") {
		t.Fatalf("an ordinary item keeps its link list: %q", got)
	}
	var attrs strings.Builder
	for i := range textimport.PageMaxAttrs + 1 {
		attrs.WriteString(" a" + strconv.Itoa(i))
	}
	for name, s := range map[string]string{
		"many open formatting elements": "<p>" + strings.Repeat("<b x=1>", 480) + strings.Repeat("<p>x", 400) + related,
		"self-closing formatting tags":  "<p>" + strings.Repeat(`<b id="k"/>`, 480) + strings.Repeat("<p>x", 400) + related,
		"stray end tags":                "<p>" + strings.Repeat("<b id=k>"+"</a>", 480) + strings.Repeat("<p>x", 400) + related,
		"tags hidden in raw text":       "<p><svg><style>" + strings.Repeat("<b id=k>", 480) + strings.Repeat("<p>x", 1000) + related,
		"CDATA in svg":                  "<svg><![CDATA[><!--]]><p>" + strings.Repeat("<b id=k>", 480) + strings.Repeat("<p>x", 800) + related,
		"attributes beside raw text":    "<style></style><p><b" + attrs.String() + "></p>" + strings.Repeat("<p>x", 150) + related,
		"many tags":                     strings.Repeat("<p>x</p>", fragmentMaxTags) + related,
		"many attributes":               "<p" + attrs.String() + ">x</p>" + related,
	} {
		if fragmentCheap(s) {
			t.Errorf("%s: counted as cheap", name)
		}
		if got := dropRelatedLinks(s); got != s {
			t.Errorf("%s: the item was rewritten", name)
		}
	}
	links := strings.Repeat(`<li><a href="/n">Ссылка</a></li>`, 40)
	paragraphs := strings.Repeat(`<p>Абзац <a href="/x">ссылка</a> и <strong>слово</strong>.</p>`, 30)
	for _, embed := range []string{"", `<iframe src="https://video.example/embed/1"></iframe>`, `<blockquote>твит</blockquote><script src="https://x.example/w.js"></script>`} {
		if !fragmentCheap(paragraphs + embed + "<ul>" + links + "</ul>") {
			t.Errorf("an item with links and %q is not parsed", embed)
		}
	}
}
