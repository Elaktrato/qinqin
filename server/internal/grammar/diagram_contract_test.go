package grammar

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// docs/contracts/aids/diagrams.json (#276): the roles of a grammar diagram,
// its limits and which diagrams a pack may carry. The web decodes the same
// cases (apps/web/src/lib/aids/diagrams.test.ts).
func TestDiagramsContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/aids/diagrams.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Rule          string `json:"rule"`
		MaxParts      int    `json:"maxParts"`
		MaxPartLength int    `json:"maxPartLength"`
		Roles         []struct {
			Role string `json:"role"`
		} `json:"roles"`
		Validate []struct {
			Name    string        `json:"name"`
			Text    string        `json:"text"`
			Diagram []DiagramPart `json:"diagram"`
			Valid   bool          `json:"valid"`
			Error   string        `json:"error"`
		} `json:"validate"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Rule != "aids/diagrams" || fx.MaxParts != maxDiagramParts || fx.MaxPartLength != maxDiagramPart || len(fx.Validate) < 5 {
		t.Fatalf("fixture: rule %q, maxParts %d, maxPartLength %d, %d cases", fx.Rule, fx.MaxParts, fx.MaxPartLength, len(fx.Validate))
	}
	var roles []string
	for _, r := range fx.Roles {
		roles = append(roles, r.Role)
	}
	if !slices.Equal(roles, DiagramRoles) {
		t.Fatalf("roles = %v, want %v", DiagramRoles, roles)
	}
	for _, c := range fx.Validate {
		err := validateDiagram("example.diagram", c.Text, c.Diagram)
		switch {
		case c.Valid && err != nil:
			t.Errorf("%s: %v, want valid", c.Name, err)
		case !c.Valid && err == nil:
			t.Errorf("%s: valid, want a %s error", c.Name, c.Error)
		case !c.Valid && !strings.Contains(err.Error(), "diagram"):
			t.Errorf("%s: %v does not name the diagram", c.Name, err)
		}
	}
}
