package strokes_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/strokes"
)

const contractDir = "../../../docs/contracts/handwriting/"

// TestEncodeShapeFixture: every case of the handwriting contract's shapes.json (contract 69) encodes to its shape.
func TestEncodeShapeFixture(t *testing.T) {
	raw, err := os.ReadFile(contractDir + "shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Points   int    `json:"points"`
		Alphabet string `json:"alphabet"`
		Cases    []struct {
			Name    string          `json:"name"`
			Medians [][][]float64   `json:"medians"`
			Shape   string          `json:"shape"`
			Extra   json.RawMessage `json:"extra"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Points != strokes.ShapePoints || fx.Alphabet != strokes.ShapeAlphabet {
		t.Fatalf("points %d alphabet %q, want %d %q", fx.Points, fx.Alphabet, strokes.ShapePoints, strokes.ShapeAlphabet)
	}
	if len(fx.Cases) < 5 {
		t.Fatalf("%d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		if got := strokes.EncodeShape(c.Medians); got != c.Shape {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Shape)
		}
	}
}

// TestMatchFixtureShapes: the candidates of match.json are well-formed shape strings (12 alphabet characters per
// stroke) and its constants name the server's points.
func TestMatchFixtureShapes(t *testing.T) {
	raw, err := os.ReadFile(contractDir + "match.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Params     struct{ Points int } `json:"params"`
		Candidates map[string]string    `json:"candidates"`
		Cases      []struct {
			Name string      `json:"name"`
			Ink  [][]float64 `json:"ink"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Params.Points != strokes.ShapePoints {
		t.Errorf("params.points = %d", fx.Params.Points)
	}
	if len(fx.Candidates) < 20 || len(fx.Cases) < 20 {
		t.Fatalf("%d candidates, %d cases", len(fx.Candidates), len(fx.Cases))
	}
	for ch, shape := range fx.Candidates {
		if len(shape) == 0 || len(shape)%(2*strokes.ShapePoints) != 0 || strings.Trim(shape, strokes.ShapeAlphabet) != "" {
			t.Errorf("%s: malformed shape %q", ch, shape)
		}
	}
	for _, c := range fx.Cases {
		for _, s := range c.Ink {
			if len(s)%2 != 0 {
				t.Errorf("%s: a stroke of odd length", c.Name)
			}
		}
	}
}

// TestShapesForLanguage: the candidates of a language are the characters of the packs listing it, each in the
// shape of the pack made for the language (fewest languages, then registration order); a line without usable
// medians is left out; the version follows installs and uninstalls.
func TestShapesForLanguage(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	v0, err := strokes.ShapesVersion(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	shared := line("一", `{"strokes":["M"],"medians":[[[0,900],[1024,900]]]}`) +
		line("人", `{"strokes":["M","M"],"medians":[[[512,900],[0,-124]],[[512,500],[1024,-124]]]}`) +
		line("口", `{"strokes":["M"]}`) +
		line("丁", `{"strokes":["M"],"medians":[[]]}`) +
		line("七", `{"strokes":["M"],"medians":[[[1]]]}`)
	if _, err := strokes.Import(ctx, sqlDB, writePack(t, "shared", "1", []string{"zh", "ja"}, shared)); err != nil {
		t.Fatal(err)
	}
	ja := line("一", `{"strokes":["M"],"medians":[[[0,-124],[0,900]]]}`) + line("あ", `{"strokes":["M"],"medians":[[[512,388]]]}`)
	if _, err := strokes.Import(ctx, sqlDB, writePack(t, "ja-only", "1", []string{"ja"}, ja)); err != nil {
		t.Fatal(err)
	}
	v1, err := strokes.ShapesVersion(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if v1 == v0 {
		t.Error("the version did not move with the installs")
	}
	got := func(lang string) map[string]string {
		t.Helper()
		m, err := strokes.Shapes(ctx, sqlDB, lang)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	yiFlat := strokes.EncodeShape([][][]float64{{{0, 900}, {1024, 900}}})
	yiJa := strokes.EncodeShape([][][]float64{{{0, -124}, {0, 900}}})
	ren := strokes.EncodeShape([][][]float64{{{512, 900}, {0, -124}}, {{512, 500}, {1024, -124}}})
	a := strokes.EncodeShape([][][]float64{{{512, 388}}})
	if zh := got("zh"); len(zh) != 2 || zh["一"] != yiFlat || zh["人"] != ren {
		t.Errorf("zh = %v", zh)
	}
	if j := got("ja"); len(j) != 3 || j["一"] != yiJa || j["人"] != ren || j["あ"] != a {
		t.Errorf("ja = %v", j)
	}
	if ko := got("ko"); len(ko) != 0 {
		t.Errorf("ko = %v", ko)
	}

	if err := strokes.Uninstall(ctx, sqlDB, "ja-only"); err != nil {
		t.Fatal(err)
	}
	if v2, _ := strokes.ShapesVersion(ctx, sqlDB); v2 == v1 {
		t.Error("the version did not move with the uninstall")
	}
	if j := got("ja"); len(j) != 2 || j["一"] != yiFlat {
		t.Errorf("ja after the uninstall = %v", j)
	}
}
