package themes

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The built-in packs are listed in the contract's order, parse, carry a
// licence, and never repeat an id.
func TestBuiltinPacks(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/themes/themes-api.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		BuiltinPacks []struct {
			PackID string   `json:"packId"`
			Themes []string `json:"themes"`
		} `json:"builtinPacks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	got := Builtin()
	if len(got) != len(doc.BuiltinPacks) {
		t.Fatalf("%d built-in packs, the contract lists %d", len(got), len(doc.BuiltinPacks))
	}
	seenPack, seenTheme := map[string]bool{}, map[string]bool{}
	for i, p := range got {
		want := doc.BuiltinPacks[i]
		var ids []string
		for _, th := range p.Themes {
			ids = append(ids, th.ID)
			if seenTheme[th.ID] {
				t.Errorf("theme id %s twice", th.ID)
			}
			seenTheme[th.ID] = true
			if r := Ratio(th.Colors.Text, th.Colors.Panel); r < MinText {
				t.Errorf("%s: text on panel %.2f:1, a built-in theme needs %.1f", th.ID, r, MinText)
			}
			// Button text on the default accent (the one primary action).
			if d := Derive(th, ""); Ratio(d.OnAccent, d.Accent) < MinText {
				t.Errorf("%s: on-accent on %s %.2f:1, a built-in theme needs %.1f", th.ID, d.AccentKey, Ratio(d.OnAccent, d.Accent), MinText)
			}
		}
		if p.Manifest.ID != want.PackID || strings.Join(ids, ",") != strings.Join(want.Themes, ",") {
			t.Errorf("pack %d = %s %v, want %s %v", i, p.Manifest.ID, ids, want.PackID, want.Themes)
		}
		if seenPack[p.Manifest.ID] {
			t.Errorf("pack id %s twice", p.Manifest.ID)
		}
		seenPack[p.Manifest.ID] = true
		m := p.Manifest
		house := m.ID == "qinqin" || m.ID == "qinqin-extras"
		wantLicence := "MIT"
		if house {
			wantLicence = "CC-BY-SA-4.0" // the project's own work (#217); third-party palettes keep their MIT
		}
		if m.Type != "theme" || m.Format != "themes-json" || m.License != wantLicence || m.Attribution == "" || m.Notice == "" || m.Version == "" {
			t.Errorf("pack %s manifest %+v", m.ID, m)
		}
		if house {
			if !strings.Contains(p.License, "Attribution-ShareAlike 4.0 International") || !strings.Contains(p.License, "Creative Commons Corporation") ||
				!strings.Contains(m.Attribution, "qinqin contributors, CC BY-SA 4.0") {
				t.Errorf("pack %s: LICENSE or attribution is not the CC BY-SA 4.0 text and credit it states", m.ID)
			}
		} else if !strings.Contains(p.License, "Permission is hereby granted") || !strings.Contains(p.License, "Copyright") {
			t.Errorf("pack %s: LICENSE is not the MIT text it states", m.ID)
		}
	}
	// Builtin returns copies: a caller cannot change the embedded themes.
	got[0].Themes[0].Name = "changed"
	if Builtin()[0].Themes[0].Name == "changed" {
		t.Error("Builtin shares its slices with callers")
	}
}

// The house themes lead the picker (design §7a, issue #108): qinqin's three
// themes first, then the extras, before the third-party families.
func TestHouseThemesLead(t *testing.T) {
	got := Builtin()
	if len(got) < 2 || got[0].Manifest.ID != "qinqin" || got[1].Manifest.ID != "qinqin-extras" {
		var ids []string
		for _, p := range got {
			ids = append(ids, p.Manifest.ID)
		}
		t.Fatalf("built-in packs start %v, want qinqin then qinqin-extras", ids)
	}
	var house, extras []string
	for _, th := range got[0].Themes {
		house = append(house, th.ID)
	}
	for _, th := range got[1].Themes {
		extras = append(extras, th.ID)
	}
	if want := "qinqin-day,qinqin-night,qinqin-deep,qinqin-contrast-light,qinqin-contrast-dark"; strings.Join(house, ",") != want {
		t.Errorf("qinqin themes %v, want %s", house, want)
	}
	if want := "qinqin-neon-light,qinqin-neon-dark,qinqin-pigment-light,qinqin-pigment-dark,qinqin-pop-light,qinqin-pop-dark"; strings.Join(extras, ",") != want {
		t.Errorf("qinqin extras %v, want %s", extras, want)
	}
	if got[0].Themes[0].Family != "qinqin" || got[0].Themes[0].DefaultAccent != "azure" ||
		got[0].Themes[1].DefaultAccent != "cyan" {
		t.Errorf("house defaults changed: %+v %+v", got[0].Themes[0], got[0].Themes[1])
	}
}

// Every house theme passes the whole upload review, not just the two
// built-in minimums (design §7a: the files were checked against the
// contract on 2026-11-18).
func TestHouseThemesPassTheReview(t *testing.T) {
	house := map[string]bool{"qinqin": true, "qinqin-extras": true}
	seen := 0
	for _, p := range Builtin() {
		if !house[p.Manifest.ID] {
			continue
		}
		seen++
		for _, th := range p.Themes {
			if len(Review(th)) == 0 {
				t.Errorf("%s: the review has no checks", th.ID)
			}
			if checks := Review(th); Failing(checks) != 0 {
				for _, c := range checks {
					if !c.Pass {
						t.Errorf("%s: %s on %s %.2f:1, the review needs %.1f", th.ID, c.FG, c.BG, c.Ratio, c.Min)
					}
				}
			}
		}
	}
	if seen != 2 {
		t.Fatalf("%d house packs, want qinqin and qinqin-extras", seen)
	}
}

// The eight themes of the approved design take the mockup's values, except
// where the mockup used another variant's value for a role (corrected to
// the upstream palette; docs/sources.md "Themes").
func TestBuiltinMatchesTheMockup(t *testing.T) {
	raw, err := os.ReadFile("testdata/mockup-themes.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Themes map[string]map[string]json.RawMessage `json:"themes"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	corrected := map[string]string{
		"rose-pine/accent:pine": "#31748f", // the mockup has Moon's pine (#3e8fb0)
		"rose-pine-dawn/text":   "#464261", // the mockup has the palette's former Dawn text (#575279)
	}
	byID := map[string]Theme{}
	for _, p := range Builtin() {
		for _, th := range p.Themes {
			byID[th.ID] = th
		}
	}
	if len(doc.Themes) != 8 {
		t.Fatalf("%d mockup themes", len(doc.Themes))
	}
	for id, mock := range doc.Themes {
		th, ok := byID[id]
		if !ok {
			t.Errorf("mockup theme %s is not built in", id)
			continue
		}
		check := func(key, got string, raw json.RawMessage) {
			var want string
			json.Unmarshal(raw, &want)
			if c, ok := corrected[id+"/"+key]; ok {
				if got != c || want == c {
					t.Errorf("%s %s = %s, want the correction %s (mockup %s)", id, key, got, c, want)
				}
				return
			}
			if got != want {
				t.Errorf("%s %s = %s, mockup %s", id, key, got, want)
			}
		}
		for _, k := range ColorKeys {
			check(k, th.Colors.Get(k), mock[k])
		}
		check("scheme", th.Scheme, mock["scheme"])
		check("defaultAccent", th.DefaultAccent, mock["defaultAccent"])
		var accents map[string]string
		json.Unmarshal(mock["accents"], &accents)
		if len(accents) != len(th.Accents) {
			t.Errorf("%s: %d accents, mockup %d", id, len(th.Accents), len(accents))
		}
		for _, a := range th.Accents {
			b, _ := json.Marshal(accents[a.Key])
			check("accent:"+a.Key, a.Color, b)
		}
	}
}

// The high-contrast pair (#234) passes a stricter bar than the review: every
// text colour (text, muted, bad, the grades) and every accent reaches 7:1
// (WCAG AAA) on panel, chrome and raised, and button text on every accent
// reaches 7:1 too.
func TestHighContrastThemesReachAAA(t *testing.T) {
	const aaa = 7.0
	want := map[string]string{HighContrastLight: "light", HighContrastDark: "dark"}
	found := 0
	for _, p := range Builtin() {
		for _, th := range p.Themes {
			scheme, ok := want[th.ID]
			if !ok {
				continue
			}
			found++
			if p.Manifest.ID != "qinqin" || th.Scheme != scheme {
				t.Errorf("%s: pack %s scheme %s, want the qinqin pack, %s", th.ID, p.Manifest.ID, th.Scheme, scheme)
			}
			c := th.Colors
			fgs := map[string]string{"text": c.Text, "muted": c.Muted, "bad": c.Bad, "good": c.Good, "warn": c.Warn,
				"gradeAgain": c.GradeAgain, "gradeHard": c.GradeHard, "gradeGood": c.GradeGood, "gradeEasy": c.GradeEasy}
			for _, a := range th.Accents {
				fgs["accent:"+a.Key] = a.Color
				if d := Derive(th, a.Key); Ratio(d.OnAccent, d.Accent) < aaa {
					t.Errorf("%s: on-accent on %s %.2f:1, want %.0f", th.ID, a.Key, Ratio(d.OnAccent, d.Accent), aaa)
				}
			}
			for name, fg := range fgs {
				for bgName, bg := range map[string]string{"panel": c.Panel, "chrome": c.Chrome, "raised": c.Raised} {
					if r := Ratio(fg, bg); r < aaa {
						t.Errorf("%s: %s on %s %.2f:1, want %.0f", th.ID, name, bgName, r, aaa)
					}
				}
			}
		}
	}
	if found != 2 {
		t.Fatalf("%d high-contrast themes, want %s and %s", found, HighContrastLight, HighContrastDark)
	}
}

// The stage scale (#354): every built-in theme's Mastered colour is the
// accent mixed toward text (never the text fallback), at least 3:1 on panel
// with every accent the picker offers. The chart series are measured on
// panel and logged (design §6: validated for Day and Night; a chart never
// relies on colour alone).
func TestBuiltinStageAndChartTokens(t *testing.T) {
	for _, p := range Builtin() {
		for _, th := range p.Themes {
			for _, key := range AccentChoices(th) {
				d := Derive(th, key)
				if d.Stages.Mastered == th.Colors.Text {
					t.Errorf("%s/%s: Mastered fell back to text", th.ID, key)
				}
				if r := Ratio(d.Stages.Mastered, th.Colors.Panel); r < MinGraph {
					t.Errorf("%s/%s: Mastered %s is %.2f:1 on panel", th.ID, key, d.Stages.Mastered, r)
				}
			}
			d := Derive(th, "")
			var ratios []string
			for _, c := range d.Charts {
				ratios = append(ratios, fmt.Sprintf("%s %.2f", c, Ratio(c, th.Colors.Panel)))
			}
			t.Logf("%s charts on panel: %s", th.ID, strings.Join(ratios, ", "))
		}
	}
}

// The floating layer's edge: on every built-in dark theme at least 3:1 on
// panel, raised and chrome (WCAG 1.4.11, a menu or popup stands apart where
// the float shadow does not show) and never the text fallback; on a light
// theme the hairline it always had.
func TestBuiltinFloatEdge(t *testing.T) {
	for _, p := range Builtin() {
		for _, th := range p.Themes {
			d := Derive(th, "")
			if th.Scheme == "light" {
				if d.FloatEdge != d.Hair {
					t.Errorf("%s: float edge %s, want the hair %s", th.ID, d.FloatEdge, d.Hair)
				}
				continue
			}
			// The high-contrast dark theme's line is its text colour: that is line kept, not the fallback.
			if d.FloatEdge == th.Colors.Text && th.Colors.Line != th.Colors.Text {
				t.Errorf("%s: float edge fell back to text", th.ID)
			}
			for _, s := range []string{th.Colors.Panel, th.Colors.Raised, th.Colors.Chrome} {
				if r := Ratio(d.FloatEdge, s); r < MinGraph {
					t.Errorf("%s: float edge %s is %.2f:1 on %s", th.ID, d.FloatEdge, r, s)
				}
			}
		}
	}
}

// Solarized Light and Dark left the built-in themes (2026-12-06, owner: a
// built-in theme that fails a required contrast pair goes): the initial on a
// face stayed below 4.5:1 on its tints. The ids are not reserved (README,
// "Built-in themes"): a pack may bring them back.
func TestRemovedThemesAreNotBuiltIn(t *testing.T) {
	for _, p := range Builtin() {
		if p.Manifest.ID == "solarized" {
			t.Errorf("the solarized pack is still built in")
		}
		for _, th := range p.Themes {
			if th.ID == "solarized-light" || th.ID == "solarized-dark" {
				t.Errorf("%s is still built in (pack %s)", th.ID, p.Manifest.ID)
			}
		}
	}
	if builtinThemeID("solarized-light") || builtinThemeID("solarized-dark") {
		t.Error("a removed theme id still counts as built in")
	}
}
