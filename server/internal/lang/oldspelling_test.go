package lang

import (
	"slices"
	"testing"
)

func TestOlderSpellings(t *testing.T) {
	for s, want := range map[string][]string{
		"pharmacia":  {"farmacia"},
		"Pharmacia":  {"Farmacia"},
		"PHILOSOPHO": {"FILOSOFO"},
		"theatro":    {"teatro"},
		"rhetorica":  {"retorica"},
		"lyrio":      {"lirio"},
		"elle":       {"ele"},
		"commercio":  {"comercio"},
		"acção":      {"ação"},
		"attracção":  {"atracção", "attração", "atração"},
		"estylo":     {"estilo"},
		"the":        nil, // English words of a modern text stay as written
		"them":       nil,
		"pay":        nil,
		"boy":        nil,
		"carro":      nil, // rr and ss are still written
		"casa":       nil,
		"chama-se":   nil,
	} {
		if got := OlderSpellings("pt", s); !slices.Equal(got, want) {
			t.Errorf("OlderSpellings(%q) = %q, want %q", s, got, want)
		}
	}
	if got := OlderSpellings("de", "Theater"); got != nil {
		t.Errorf("de: %q", got)
	}
}
