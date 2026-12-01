package fonts_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/fonts"
)

// FuzzParseFaces: a font pack's faces.json (#324).
func FuzzParseFaces(f *testing.F) {
	for _, file := range []string{"faces-valid.json", "faces-invalid.json"} {
		raw, err := os.ReadFile("../../../docs/contracts/fonts/" + file)
		if err != nil {
			f.Fatal(err)
		}
		var fx struct {
			Cases []struct {
				Faces json.RawMessage `json:"faces"`
			} `json:"cases"`
		}
		json.Unmarshal(raw, &fx)
		for _, c := range fx.Cases {
			f.Add([]byte(c.Faces))
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		fonts.ParseFaces(data)
	})
}

func FuzzParseUnicodeRange(f *testing.F) {
	f.Add("U+20-7E,U+3000-303F")
	f.Add("U+4E??")
	f.Fuzz(func(t *testing.T, s string) {
		fonts.ParseUnicodeRange(s)
		fonts.ParseWeight(s)
	})
}
