package feeds

import (
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/library/textimport"
)

// An item's HTML is parsed for its related-link lists only while it is cheap to build: within the tag cap, with
// few formatting elements open at once and no element over the attribute cap. Otherwise it is kept as it came.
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
		"many open formatting elements": strings.Repeat("<b x=1>", fragmentMaxFormatting+1) + "</p>" + strings.Repeat("<p>x</p>", 10) + related,
		"many tags":                     strings.Repeat("<p>x</p>", fragmentMaxTags) + related,
		"many attributes":               "<p" + attrs.String() + ">x</p>" + related,
	} {
		if got := dropRelatedLinks(s); got != s {
			t.Errorf("%s: the item was rewritten", name)
		}
	}
	if !fragmentCheap(strings.Repeat("<b>x</b>", 500)) {
		t.Error("closed formatting elements count as open")
	}
}
