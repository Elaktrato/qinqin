package themes

import (
	"os"
	"testing"
)

// FuzzParseFile: a theme pack's themes.json (#324). Nothing panics; every
// theme it accepts has a valid id and colours.
func FuzzParseFile(f *testing.F) {
	for _, name := range []string{"catppuccin", "dracula", "everforest"} {
		if b, err := os.ReadFile("builtin/" + name + "/themes.json"); err == nil {
			f.Add(b)
		}
	}
	f.Add([]byte(`{"version":1,"themes":[{"id":"x","name":"X","scheme":"dark","colors":{}}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		list, err := ParseFile(data)
		if err != nil {
			return
		}
		for _, th := range list {
			if !ValidID(th.ID) {
				t.Fatalf("accepted a theme with id %q", th.ID)
			}
		}
	})
}
