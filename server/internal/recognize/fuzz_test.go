package recognize

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzClean: a recogniser's answer is untrusted text (#467). Clean never
// panics, answers valid UTF-8 within MaxRunes, with no empty line, no line
// end but \n, and none of the characters it drops; and cleaning its answer
// again changes nothing.
func FuzzClean(f *testing.F) {
	for _, c := range loadSeeds() {
		f.Add(c)
	}
	f.Fuzz(func(t *testing.T, in string) {
		got := Clean(in)
		if !utf8.ValidString(got.Text) || utf8.RuneCountInString(got.Text) > MaxRunes {
			t.Fatalf("Clean(%q) = %q: invalid or too long", in, got.Text)
		}
		if strings.ContainsRune(got.Text, '\r') || strings.Contains(got.Text, "\n\n") ||
			strings.HasPrefix(got.Text, "\n") || strings.HasSuffix(got.Text, "\n") {
			t.Fatalf("Clean(%q) = %q: an empty line or a stray line end", in, got.Text)
		}
		for _, r := range got.Text {
			if r != '\n' && dropped(r) {
				t.Fatalf("Clean(%q) kept %U", in, r)
			}
		}
		if again := Clean(got.Text); again.Text != got.Text || again.Truncated {
			t.Fatalf("Clean is not stable: %q then %q", got.Text, again.Text)
		}
	})
}

// FuzzParseOptions: the form fields of a read. Nothing panics; what is
// accepted names a known engine, and vertical only offline.
func FuzzParseOptions(f *testing.F) {
	f.Add("ja", "offline", "vertical")
	f.Add("zh", "ai", "")
	f.Add("ko", "offline", "horizontal")
	f.Fuzz(func(t *testing.T, lang, engine, layout string) {
		o, err := ParseOptions(lang, engine, layout)
		if err != nil {
			return
		}
		if o.Engine != EngineOffline && o.Engine != EngineAI {
			t.Fatalf("accepted engine %q", o.Engine)
		}
		if o.Layout == "vertical" && (o.Engine != EngineOffline || lang != "ja") {
			t.Fatalf("accepted vertical for %q %q", lang, o.Engine)
		}
		if o.Engine == EngineAI && o.Models != "" {
			t.Fatalf("the AI got models %q", o.Models)
		}
	})
}

// loadSeeds: the contract's own cases.
func loadSeeds() []string {
	return []string{
		"禁止 吸 烟\n\n出口\n",
		"東京駅\r\n\r\n出口はこちら\r",
		"  Exit   出口  here ",
		"出\u202E口\u0007\t東京",
		"\uFEFF本日\u200B休業",
		"本 日 休業\nまた 明 日\n",
		" \n\t\r\n\u3000 ",
		strings.Repeat("あ", 6000),
		"\xff\xfe出口",
	}
}
