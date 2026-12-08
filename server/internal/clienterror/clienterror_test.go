package clienterror

import (
	"encoding/json"
	"os"
	"testing"
)

// The scrub cases both sides pass (docs/contracts/client-errors/scrub.json); scrubbing twice changes nothing.
func TestScrubContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/client-errors/scrub.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		MaxMessage int `json:"maxMessage"`
		Cases      []struct{ Name, In, Out string }
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.MaxMessage != MaxMessage || len(fx.Cases) == 0 {
		t.Fatalf("fixture: max %d, %d cases", fx.MaxMessage, len(fx.Cases))
	}
	for _, c := range fx.Cases {
		if got := Scrub(c.In); got != c.Out {
			t.Errorf("%s: Scrub(%q) = %q, want %q", c.Name, c.In, got, c.Out)
		}
		if got := Scrub(c.Out); got != c.Out {
			t.Errorf("%s: scrubbing again gives %q", c.Name, got)
		}
	}
}

func TestValid(t *testing.T) {
	ok := Report{Route: "/grammar/[...rest]", Name: "TypeError", Message: "x", Version: "abc.1", Client: "web"}
	if !ok.Valid() {
		t.Fatal("a good report is refused")
	}
	for name, r := range map[string]Report{
		"query":       {Route: "/a?b", Name: "E", Version: "1", Client: "web"},
		"no slash":    {Route: "grammar", Name: "E", Version: "1", Client: "web"},
		"bad utf-8":   {Route: "/", Name: "E", Message: "\xff", Version: "1", Client: "web"},
		"long route":  {Route: "/" + string(make([]byte, 200)), Name: "E", Version: "1", Client: "web"},
		"version gap": {Route: "/", Name: "E", Version: "1 2", Client: "web"},
	} {
		if r.Valid() {
			t.Errorf("%s: accepted", name)
		}
	}
}
