package lang

import (
	"slices"
	"strings"
	"testing"
)

// readingsOf writes each reading as "stem+pronoun+pronoun".
func readingsOf(language, word string) []string {
	var out []string
	for _, r := range EncliticReadings(language, word) {
		out = append(out, strings.Join(append([]string{r.Stem}, r.Pronouns...), "+"))
	}
	return out
}

// A Spanish word splits into a verb form and the pronouns joined to it, the
// accent the pronouns made it take removed, the accent rules kept; the
// lookup then keeps the readings whose stem is a verb form it knows.
func TestEncliticReadings(t *testing.T) {
	for word, want := range map[string]string{
		"dámelo":     "da+me+lo",
		"Dámelo":     "da+me+lo",
		"levantarse": "levantar+se",
		"diciéndole": "diciendo+le",
		"hazlo":      "haz+lo",
		"comérselo":  "comer+se+lo",
		"dime":       "di+me",
		"levántate":  "levanta+te",
		"vámonos":    "vamos+nos",
		"sentaos":    "sentad+os",
		"idos":       "id+os",
		"oírlo":      "oír+lo",
		"reírse":     "reír+se",
		"síguelo":    "sigue+lo",
		"léelo":      "lee+lo",
		"dándoselas": "dando+se+las",
		// A first person plural drops its s before se as before nos.
		"démoselo":    "demos+se+lo",
		"digámoselo":  "digamos+se+lo",
		"vendámoselo": "vendamos+se+lo",
		"dénoslo":     "dé+nos+lo",
		// An -ir verb's i keeps its accent before os.
		"vestíos":   "vestid+os",
		"divertíos": "divertid+os",
		"reíos":     "reíd+os",
	} {
		if got := readingsOf("es", word); !slices.Contains(got, want) {
			t.Errorf("%s: %q, want %s among them", word, got, want)
		}
	}
	// The accent rules: habla + se is háblase (hablase is a subjunctive),
	// comer + se is comerse (comérse breaks them), da + me is dame and
	// diciendo + le diciéndole.
	for word, not := range map[string]string{
		"hablase":    "habla+se",
		"comérse":    "comer+se",
		"dáme":       "da+me",
		"diciendole": "diciendo+le",
		// A d stays only in id + os: estados and dados are participles,
		// not estad + os and dad + os.
		"estados":   "estad+os",
		"dados":     "dad+os",
		"unidos":    "unid+os",
		"empleados": "emplead+os",
	} {
		if got := readingsOf("es", word); slices.Contains(got, not) {
			t.Errorf("%s: %q holds %s", word, got, not)
		}
	}
	// No pronoun ends dimes or pan, a pronoun alone has no stem, and a third
	// person does not come before another pronoun (dalalo is no da + la + lo).
	for _, word := range []string{"dimes", "pan", "me", "lo", "se"} {
		if got := readingsOf("es", word); got != nil {
			t.Errorf("%s: %q", word, got)
		}
	}
	if got := readingsOf("es", "dalalo"); slices.Contains(got, "da+la+lo") {
		t.Errorf("dalalo: %q", got)
	}
	// The most pronouns first.
	if got := readingsOf("es", "dámelo"); len(got) == 0 || got[0] != "da+me+lo" {
		t.Errorf("dámelo: %q", got)
	}
	// Other languages have none: Portuguese joins its pronouns by a hyphen.
	if got := EncliticReadings("pt", "dámelo"); got != nil {
		t.Errorf("pt: %+v", got)
	}
}
