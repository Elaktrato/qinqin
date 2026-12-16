package lexicon

import (
	"strings"
	"testing"
)

// decodeList names the list's size in its error, never its text.
func TestDecodeListQuotesNoText(t *testing.T) {
	var list []string
	err := decodeList(`["隱私PRIVACY-MARKER`, &list)
	if err == nil || strings.Contains(err.Error(), "PRIVACY-MARKER") || strings.Contains(err.Error(), "隱私") {
		t.Errorf("decodeList error %v: want one that quotes no text", err)
	}
}
