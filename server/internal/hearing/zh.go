package hearing

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/pinyin"
)

// zhInitials are the pinyin initials, two-letter ones first. y and w are
// not among them: they only spell a final that begins with i, u or ü.
var zhInitials = []string{"zh", "ch", "sh", "b", "p", "m", "f", "d", "t", "n", "l", "g", "k", "h", "j", "q", "x", "r", "z", "c", "s"}

// zhSyllable is a numbered syllable split: initial ("" none), final and
// tone (1-5). The final is written one way whatever spells it: ü as ü
// (also after j, q and x), y and w spelled out (yan → ian, wei → ui, yu →
// ü), and iou, uei and uen shortened as after an initial (iu, ui, un).
type zhSyllable struct {
	initial, final string
	tone           byte
}

// splitZh splits "shi4" (pinyin.ToNumbered's form); ok false for
// anything else.
func splitZh(s string) (zhSyllable, bool) {
	if len(s) < 2 {
		return zhSyllable{}, false
	}
	tone := s[len(s)-1]
	if tone < '1' || tone > '5' {
		return zhSyllable{}, false
	}
	body := s[:len(s)-1]
	var sy zhSyllable
	sy.tone = tone
	switch body {
	case "m", "n", "ng", "hm", "hng": // syllabic nasals (嗯, 哼): no initial
		sy.final = body
		return sy, true
	}
	for _, in := range zhInitials {
		if strings.HasPrefix(body, in) && len(body) > len(in) {
			sy.initial = in
			break
		}
	}
	sy.final = body[len(sy.initial):]
	if sy.initial == "" {
		sy.final = glideFinal(sy.final)
	}
	switch sy.initial {
	case "j", "q", "x":
		if strings.HasPrefix(sy.final, "u") {
			sy.final = "v" + sy.final[1:]
		}
	}
	sy.final = strings.ReplaceAll(sy.final, "v", "ü")
	switch sy.final {
	case "iou":
		sy.final = "iu"
	case "uei":
		sy.final = "ui"
	case "uen":
		sy.final = "un"
	}
	return sy, true
}

// glideFinal spells out the y or w of a syllable with no initial: yi, yin
// and ying drop the y; yu… is ü…; other y… are i…; wu is u; other w… are
// u… (ya → ia, you → iou, wan → uan, wei → uei).
func glideFinal(f string) string {
	switch {
	case f == "yi" || f == "yin" || f == "ying":
		return f[1:]
	case strings.HasPrefix(f, "yu"), strings.HasPrefix(f, "yv"):
		return "v" + f[2:]
	case strings.HasPrefix(f, "y"):
		return "i" + f[1:]
	case f == "wu":
		return "u"
	case strings.HasPrefix(f, "w"):
		return "u" + f[1:]
	}
	return f
}

func (s zhSyllable) toneless() string { return s.initial + s.final }

// zhUnits gives each Han character of us its syllable from reading
// (pinyin with marks or numbers, one syllable per Han character, in
// order); every unit must be a Han character. ok false when the counts
// differ or the reading does not parse.
func zhUnits(us []unit, reading string) ([]unit, bool) {
	if strings.TrimSpace(reading) == "" || len(us) == 0 {
		return nil, false
	}
	for _, u := range us {
		r, _ := utf8.DecodeRuneInString(u.text)
		if utf8.RuneCountInString(u.text) != 1 || !unicode.Is(unicode.Han, r) {
			return nil, false
		}
	}
	syls, err := pinyin.ToNumbered(reading)
	if err != nil || len(syls) != len(us) {
		return nil, false
	}
	out := make([]unit, len(us))
	for i, u := range us {
		if _, ok := splitZh(syls[i]); !ok {
			return nil, false
		}
		out[i] = unit{text: u.text, sound: syls[i]}
	}
	return out, true
}

func zhCost(t, h unit) float64 {
	if t.text == h.text {
		return 0
	}
	a, aok := splitZh(t.sound)
	b, bok := splitZh(h.sound)
	switch {
	case !aok || !bok:
		return 1
	case a == b:
		return 0.1
	case a.toneless() == b.toneless():
		return 0.4
	case a.initial == b.initial || a.final == b.final:
		return 0.8
	}
	return 1
}

func zhHints(t, h, _ *unit) (Status, []Hint) {
	switch {
	case h == nil:
		return StatusMissed, nil
	case t == nil:
		return StatusExtra, nil
	case t.text == h.text:
		return StatusOK, nil
	}
	a, aok := splitZh(t.sound)
	b, bok := splitZh(h.sound)
	if !aok || !bok {
		return StatusDifferent, nil
	}
	if a == b {
		return StatusSameSound, nil
	}
	var hints []Hint
	if a.initial != b.initial {
		hints = append(hints, Hint{Kind: "initial", Expected: a.initial, Heard: b.initial, Tip: zhInitialTip(a.initial, b.initial)})
	}
	if a.final != b.final {
		hints = append(hints, Hint{Kind: "final", Expected: a.final, Heard: b.final, Tip: zhFinalTip(a.final, b.final)})
	}
	if a.tone != b.tone {
		hints = append(hints, Hint{Kind: "tone", Expected: string(a.tone), Heard: string(b.tone), Tip: "tone"})
	}
	if a.toneless() == b.toneless() {
		return StatusTone, hints
	}
	return StatusDifferent, hints
}

// pairIn reports whether {a, b} is one of pairs (either order).
func pairIn(a, b string, pairs ...[2]string) bool {
	for _, p := range pairs {
		if (a == p[0] && b == p[1]) || (a == p[1] && b == p[0]) {
			return true
		}
	}
	return false
}

// zhInitialTip names the known difficulty of two initials ("" none).
func zhInitialTip(a, b string) string {
	switch {
	case pairIn(a, b, [2]string{"zh", "z"}, [2]string{"ch", "c"}, [2]string{"sh", "s"}):
		return "retroflex"
	case pairIn(a, b, [2]string{"j", "zh"}, [2]string{"q", "ch"}, [2]string{"x", "sh"}, [2]string{"j", "z"}, [2]string{"q", "c"}, [2]string{"x", "s"}):
		return "palatal"
	case pairIn(a, b, [2]string{"b", "p"}, [2]string{"d", "t"}, [2]string{"g", "k"}, [2]string{"j", "q"}, [2]string{"z", "c"}, [2]string{"zh", "ch"}):
		return "aspiration"
	case pairIn(a, b, [2]string{"n", "l"}):
		return "n_l"
	case pairIn(a, b, [2]string{"r", "l"}):
		return "r_l"
	case pairIn(a, b, [2]string{"f", "h"}):
		return "f_h"
	}
	return ""
}

// fullFinal undoes the shortening of a final where it hides a nasal pair:
// un is uen and ong is ueng.
func fullFinal(f string) string {
	switch f {
	case "un":
		return "uen"
	case "ong":
		return "ueng"
	}
	return f
}

// zhFinalTip names the known difficulty of two finals ("" none).
func zhFinalTip(a, b string) string {
	fa, fb := fullFinal(a), fullFinal(b)
	switch {
	case strings.HasSuffix(fa, "ng") != strings.HasSuffix(fb, "ng") && strings.TrimSuffix(fa, "g") == strings.TrimSuffix(fb, "g"):
		return "nasal" // an and ang, in and ing, en and eng, un (uen) and ong (ueng)
	case strings.ReplaceAll(a, "ü", "u") == strings.ReplaceAll(b, "ü", "u"):
		return "umlaut"
	}
	return ""
}
