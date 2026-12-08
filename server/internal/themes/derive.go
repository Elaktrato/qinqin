package themes

import (
	"fmt"
	"math"
	"strconv"
)

// Mark is a line drawn under text: its colour and style (solid, dotted, wavy).
type Mark struct {
	Color string `json:"color"`
	Style string `json:"style"`
}

// Derived are the tokens computed from a theme and the person's accent
// (docs/contracts/themes/README.md, "Derived tokens"). They are never
// stored in a theme file.
type Derived struct {
	AccentKey       string            `json:"accentKey"`
	Accent          string            `json:"accent"`
	OnAccent        string            `json:"onAccent"`
	Hair            string            `json:"hair"`
	AccentTints     map[string]string `json:"accentTints"` // "14", "32", "58", "100"
	PrimaryWash     string            `json:"primaryWash"`
	SelectedWash    string            `json:"selectedWash"`
	Stages          Stages            `json:"stages"` // the study stages' colours (docs/contracts/stages/)
	Charts          []string          `json:"charts"` // the four chart series, fixed per scheme
	ReadingAccent   string            `json:"readingAccent"`
	ReadableBad     string            `json:"readableBad"`    // error text: bad when it reads on panel, else text
	ReadableMuted   string            `json:"readableMuted"`  // secondary text: muted when it reads on panel, else text
	ReadableGrades  Grades            `json:"readableGrades"` // grade names as text: each grade when it reads on panel, else text
	FocusRing       string            `json:"focusRing"`      // accent when 3:1 on panel, raised and chrome, else text
	FloatEdge       string            `json:"floatEdge"`      // the 1px outline of a floating layer: hair (light), 3:1 on panel, raised and chrome (dark)
	HighlightWash   string            `json:"highlightWash"`
	Highlights      Highlights        `json:"highlights"`
	WordMarks       map[string]Mark   `json:"wordMarks"`       // new, learning (known: none)
	CorrectionMarks map[string]Mark   `json:"correctionMarks"` // mistake, suggestion
	AccentChoices   []string          `json:"accentChoices"`
}

// Stages are the colours of the study stages: None is an outline (hair),
// New .. Mature the accent tints 14, 32, 58 and 100, Mastered the accent
// mixed toward text.
type Stages struct {
	None     string `json:"none"`
	New      string `json:"new"`
	Learning string `json:"learning"`
	Young    string `json:"young"`
	Mature   string `json:"mature"`
	Mastered string `json:"mastered"`
}

// ChartSeries are the validated chart colours for charts with several
// series (design §6), by scheme: never themed, every theme of a scheme
// paints the same four.
var ChartSeries = map[string][4]string{
	"light": {"#0077b3", "#f47230", "#00b894", "#f2a600"},
	"dark":  {"#338ced", "#e76624", "#00a888", "#d28e05"},
}

// Mix moves each channel of a toward b by p percent:
// a + floor(((b - a)*p + 50) / 100), so both directions round half up.
func Mix(a, b string, p int) string {
	var out [3]int
	for i := range out {
		x, _ := strconv.ParseUint(a[1+2*i:3+2*i], 16, 8)
		y, _ := strconv.ParseUint(b[1+2*i:3+2*i], 16, 8)
		out[i] = int(x) + int(math.Floor(float64((int(y)-int(x))*p+50)/100))
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

// hairOf is the separator colour: alpha(line, 55) when line reaches 7:1 on
// panel (the high-contrast themes keep strong lines), else alpha(line, 41)
// on a light theme and alpha(muted, 16) on a dark one.
func hairOf(t Theme) string {
	c := t.Colors
	switch {
	case Ratio(c.Line, c.Panel) >= 7:
		return WithAlpha(c.Line, 55)
	case t.Scheme == "light":
		return WithAlpha(c.Line, 41)
	default:
		return WithAlpha(c.Muted, 16)
	}
}

// floatEdgeOf is the 1px outline of a floating layer (menu, popup, sheet,
// dialog, toast): hair on a light theme, where the float shadow sets the
// layer apart; on a dark theme, where a shadow does not show, line when it
// reaches 3:1 on panel, raised and chrome, else the first mix(panel, text, p)
// for p = 5, 10, .., 100 that does, else text.
func floatEdgeOf(t Theme, hair string) string {
	c := t.Colors
	if t.Scheme == "light" {
		return hair
	}
	ok := func(color string) bool {
		for _, s := range []string{c.Panel, c.Raised, c.Chrome} {
			if Ratio(color, s) < MinGraph {
				return false
			}
		}
		return true
	}
	if ok(c.Line) {
		return c.Line
	}
	for p := 5; p <= 100; p += 5 {
		if m := Mix(c.Panel, c.Text, p); ok(m) {
			return m
		}
	}
	return c.Text
}

// masteredOf is the Mastered stage colour: the accent mixed toward text,
// 65 % on a light theme and 90 % on a dark one; text when that mix is below
// 3:1 on panel.
func masteredOf(t Theme, accent string) string {
	p := 90
	if t.Scheme == "light" {
		p = 65
	}
	m := Mix(accent, t.Colors.Text, p)
	if Ratio(m, t.Colors.Panel) < MinGraph {
		return t.Colors.Text
	}
	return m
}

// Grades are one colour per grade (again, hard, good, easy).
type Grades struct {
	Again string `json:"again"`
	Hard  string `json:"hard"`
	Good  string `json:"good"`
	Easy  string `json:"easy"`
}

// Highlights are the reader's highlight colours, named by their hue.
type Highlights struct {
	Yellow string `json:"yellow"`
	Green  string `json:"green"`
	Blue   string `json:"blue"`
	Pink   string `json:"pink"`
}

// Hue is color with its largest and smallest channel kept (HSL saturation
// and lightness stay) and its spread put on hue deg; channels round half up.
func Hue(color string, deg float64) string {
	var ch [3]int
	for i := range ch {
		v, _ := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
		ch[i] = int(v)
	}
	hi := max(ch[0], ch[1], ch[2])
	lo := min(ch[0], ch[1], ch[2])
	h := deg / 60
	x := lo + int(math.Floor(float64(hi-lo)*(1-math.Abs(math.Mod(h, 2)-1))+0.5))
	rgb := [6][3]int{
		{hi, x, lo}, {x, hi, lo}, {lo, hi, x}, {lo, x, hi}, {x, lo, hi}, {hi, lo, x},
	}[int(math.Floor(h))%6]
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
}

// WithAlpha appends the alpha of percent p to "#rrggbb":
// floor((p*255 + 50) / 100) as two lower-case hex digits.
func WithAlpha(color string, p int) string {
	return color + fmt.Sprintf("%02x", (p*255+50)/100)
}

// onAccent is the text colour on a filled accent: chrome when it contrasts
// at least as much as white, else white.
func onAccent(chrome, accent string) string {
	if Ratio(chrome, accent) >= Ratio("#ffffff", accent) {
		return chrome
	}
	return "#ffffff"
}

// AccentChoices are the accents offered in the picker: those at least 3:1
// on panel, in file order; never empty (the default accent alone).
func AccentChoices(t Theme) []string {
	var out []string
	for _, a := range t.Accents {
		if Ratio(a.Color, t.Colors.Panel) >= MinGraph {
			out = append(out, a.Key)
		}
	}
	if len(out) == 0 {
		out = []string{t.DefaultAccent}
	}
	return out
}

// Derive computes the derived tokens of t with the requested accent key
// ("" or a key not offered = the theme's default accent).
func Derive(t Theme, accent string) Derived {
	choices := AccentChoices(t)
	key := t.DefaultAccent
	for _, k := range choices {
		if k == accent {
			key = accent
		}
	}
	acc, _ := t.Accent(key)
	c := t.Colors
	on := onAccent(c.Chrome, acc)
	tints := map[string]string{}
	for _, p := range []int{14, 32, 58, 100} {
		tints[fmt.Sprint(p)] = WithAlpha(acc, p)
	}
	hair := hairOf(t)
	reading := c.Text
	if Ratio(acc, c.Panel) >= MinText {
		reading = acc
	}
	readableBad := c.Text
	if Ratio(c.Bad, c.Panel) >= MinText {
		readableBad = c.Bad
	}
	readableMuted := c.Text
	if Ratio(c.Muted, c.Panel) >= MinText {
		readableMuted = c.Muted
	}
	readable := func(color string) string {
		if Ratio(color, c.Panel) >= MinText {
			return color
		}
		return c.Text
	}
	series := ChartSeries[t.Scheme]
	charts := series[:]
	focusRing := acc
	for _, s := range []string{c.Panel, c.Raised, c.Chrome} {
		if Ratio(acc, s) < MinGraph {
			focusRing = c.Text
		}
	}
	return Derived{
		AccentKey: key, Accent: acc, OnAccent: on, Hair: hair, AccentTints: tints,
		PrimaryWash: tints["14"], SelectedWash: tints["14"],
		Stages: Stages{
			None: hair, New: tints["14"], Learning: tints["32"], Young: tints["58"], Mature: tints["100"],
			Mastered: masteredOf(t, acc),
		},
		Charts:        charts,
		ReadingAccent: reading,
		ReadableBad:   readableBad,
		ReadableMuted: readableMuted,
		ReadableGrades: Grades{
			Again: readable(c.GradeAgain), Hard: readable(c.GradeHard),
			Good: readable(c.GradeGood), Easy: readable(c.GradeEasy),
		},
		FocusRing:     focusRing,
		FloatEdge:     floatEdgeOf(t, hair),
		HighlightWash: WithAlpha(c.Warn, 24),
		Highlights: Highlights{
			Yellow: c.Warn, Green: Hue(c.Warn, 135), Blue: Hue(c.Warn, 225), Pink: Hue(c.Warn, 330),
		},
		WordMarks: map[string]Mark{
			"new":      {Color: acc, Style: "solid"},
			"learning": {Color: c.Warn, Style: "dotted"},
		},
		CorrectionMarks: map[string]Mark{
			"mistake":    {Color: c.GradeAgain, Style: "wavy"},
			"suggestion": {Color: c.GradeEasy, Style: "dotted"},
		},
		AccentChoices: choices,
	}
}
