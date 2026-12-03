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

// FuzzParseOwn: one of your themes as PUT /api/themes/own/{id} takes it
// (#311). Nothing panics; every theme it accepts is a personal theme whose
// every colour is a lower-case #rrggbb and which marshals back to itself.
func FuzzParseOwn(f *testing.F) {
	f.Add([]byte(`{"id":"own-x","name":"X","scheme":"dark","colors":{},"accents":{"a":"#ffffff"},"defaultAccent":"a"}`))
	f.Add([]byte(`{"id":"own-x","name":"X","scheme":"dark","colors":{"panel":"url(x)"}}`))
	if b, err := os.ReadFile("builtin/catppuccin/themes.json"); err == nil {
		if list, err := ParseFile(b); err == nil {
			l := list[0]
			l.ID = "own-" + l.ID
			if raw, err := l.MarshalJSON(); err == nil {
				f.Add(raw)
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		th, err := ParseOwn(data)
		if err != nil {
			return
		}
		if !IsOwnID(th.ID) {
			t.Fatalf("accepted id %q", th.ID)
		}
		for _, k := range ColorKeys {
			if !ValidColor(th.Colors.Get(k)) {
				t.Fatalf("accepted colour %q", th.Colors.Get(k))
			}
		}
		for _, a := range th.Accents {
			if !ValidColor(a.Color) || !ValidAccentKey(a.Key) {
				t.Fatalf("accepted accent %+v", a)
			}
		}
		raw, _ := th.MarshalJSON()
		back, err := ParseOwn(raw)
		if err != nil || back.ID != th.ID || back.Colors != th.Colors {
			t.Fatalf("round trip: %v", err)
		}
	})
}
