package lemma_test

import (
	"os"
	"testing"

	"qinqin/internal/lemma"
)

// FuzzParse: a lemma-rules pack's table (#324).
func FuzzParse(f *testing.F) {
	if b, err := os.ReadFile("../../../docs/contracts/lemma/ja.rules.json"); err == nil {
		f.Add(b)
	}
	f.Add([]byte(`{"version":1,"rules":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		lemma.Parse(data)
	})
}
