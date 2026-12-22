package lookup_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// deSeparable is a small German dictionary as the German packs write it:
// verbs, a separable verb, the form line of its irregular past, a noun
// spelled like that past, and the particles' own entries.
const deSeparable = `{"entries": [
 {"written": "er", "kind": "word", "glosses": ["on"]},
 {"written": "ich", "kind": "word", "glosses": ["ja"]},
 {"written": "um", "kind": "word", "glosses": ["u"]},
 {"written": "sieben", "kind": "word", "glosses": ["sedam"]},
 {"written": "auf", "kind": "word", "glosses": ["na"]},
 {"written": "zu", "kind": "word", "glosses": ["k"]},
 {"written": "stehen", "kind": "word", "glosses": ["stajati"]},
 {"written": "stand", "kind": "word", "glosses": ["preterit glagola „stehen“ – stajati"]},
 {"written": "aufstehen", "kind": "word", "glosses": ["ustati"]},
 {"written": "aufstand", "kind": "word", "glosses": ["preterit glagola „aufstehen“ – ustati"]},
 {"written": "Aufstand", "kind": "word", "glosses": ["ustanak"]},
 {"written": "Tür", "kind": "word", "glosses": ["vrata"]},
 {"written": "die", "kind": "word", "glosses": ["ta"]},
 {"written": "machen", "kind": "word", "glosses": ["raditi"]},
 {"written": "zumachen", "kind": "word", "glosses": ["zatvoriti"]},
 {"written": "Morgen", "kind": "word", "glosses": ["jutro"]},
 {"written": "jeden", "kind": "word", "glosses": ["svaki"]},
 {"written": "geht", "kind": "word", "glosses": ["ide"]}
]}`

func deSeparableService(t *testing.T) lookup.Service {
	t.Helper()
	raw, err := os.ReadFile("../../../plugins/data/de-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	lemma.SetInstalled(map[string]*lemma.Table{"de": tb})
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	sqlDB := dbtest.Open(t)
	importPack(t, sqlDB, pack.Manifest{
		ID: "de-sep-test", Name: "de", Version: "1", Type: "dictionary", Language: "de",
		License: "CC0-1.0", Attribution: "test", Format: "json",
	}, "dictionary.json", deSeparable)
	return service(sqlDB)
}

// TestSeparableVerbs: in a clause that ends in a separable particle, a verb
// of the clause and the particle also find the verb written with it, first,
// over the word looked up, with the reason "separable verb" last; a noun, a
// clause without the particle at its end, and a word of the next clause do
// not.
func TestSeparableVerbs(t *testing.T) {
	s := deSeparableService(t)
	cases := []struct {
		text, at string
		want     string // the first result's term and reasons, "" for no separable verb first
	}{
		{"Er steht um sieben auf.", "steht", "aufstehen[present " + lookup.ReasonSeparable + "]"},
		{"Er steht um sieben auf.", "auf", "aufstehen[present " + lookup.ReasonSeparable + "]"},
		{"Ich stand jeden Morgen um sieben auf", "stand", "aufstand[" + lookup.ReasonSeparable + "]"},
		{"Ich stand jeden Morgen um sieben auf", "auf", "aufstand[" + lookup.ReasonSeparable + "]"},
		{"Er macht die Tür zu!", "macht", "zumachen[present " + lookup.ReasonSeparable + "]"},
		{"Er macht die Tür zu!", "zu", "zumachen[present " + lookup.ReasonSeparable + "]"},
		{"Er steht auf dem Tisch.", "steht", ""},
		{"Er steht. Um sieben auf", "steht", ""},
		{"Er steht und geht auf", "steht", ""},
		{"Er steht um sieben auf.", "sieben", ""},
		{"Der Aufstand auf", "Aufstand", ""},
	}
	for _, c := range cases {
		offset := len([]rune(c.text[:strings.Index(c.text, c.at)]))
		rs := run(t, s, "de", c.text, offset)
		if len(rs) == 0 {
			t.Errorf("%q at %s: no results", c.text, c.at)
			continue
		}
		first := terms(rs)[0]
		sep := slices.Contains(rs[0].Reasons, lookup.ReasonSeparable)
		if c.want == "" && sep || c.want != "" && first != c.want {
			t.Errorf("%q at %s: first %s (all %v), want %q", c.text, c.at, first, terms(rs), c.want)
		}
		if n := len([]rune(c.at)); rs[0].Start != offset || rs[0].End != offset+n || rs[0].Matched != c.at {
			t.Errorf("%q at %s: first at [%d,%d) %q, want the word", c.text, c.at, rs[0].Start, rs[0].End, rs[0].Matched)
		}
	}
}
