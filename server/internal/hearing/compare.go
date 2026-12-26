package hearing

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
)

// Status is how one unit of the target fared (docs/contracts/hearing/
// hearing.json "compare").
type Status string

const (
	// StatusOK: heard as written.
	StatusOK Status = "ok"
	// StatusSameSound: heard as another character with the same sound
	// (他 for 她): the recogniser chose the spelling, the sound was right.
	StatusSameSound Status = "same_sound"
	// StatusTone: the right syllable with another tone (Chinese).
	StatusTone Status = "tone"
	// StatusDifferent: heard as another sound.
	StatusDifferent Status = "different"
	// StatusMissed: nothing was heard for it.
	StatusMissed Status = "missed"
	// StatusExtra: heard, but not in the target (a unit of the answer).
	StatusExtra Status = "extra"
)

// Hint is one sound-level difference (stage 4): Kind says which part of
// the sound (initial, final, tone; length, geminate, moraic_n, voicing,
// sound), Expected and Heard name it, and Tip, when set, names a known
// learner difficulty the web app explains (retroflex, aspiration, ...).
type Hint struct {
	Kind     string `json:"kind"`
	Expected string `json:"expected"`
	Heard    string `json:"heard"`
	Tip      string `json:"tip"`
}

// Unit is one unit of the comparison, in spoken order: a unit of the
// target with its status, or an extra unit of the answer.
type Unit struct {
	Text   string `json:"text"`
	Status Status `json:"status"`
	// Heard is what was heard in its place ("" when missed).
	Heard string `json:"heard"`
	Hints []Hint `json:"hints"`
}

// Understood sums a comparison up: all units heard as meant (ok or
// same_sound), some of them, none, or nothing heard at all.
type Understood string

// The summaries; see Understood.
const (
	UnderstoodAll     Understood = "all"
	UnderstoodPartly  Understood = "partly"
	UnderstoodNone    Understood = "none"
	UnderstoodNothing Understood = "nothing_heard"
)

// Result is a comparison. ByReading is true when the units were compared
// by their sounds (both sides had readings) and hints are possible; false
// when they were compared as written only.
type Result struct {
	Units      []Unit     `json:"units"`
	Understood Understood `json:"understood"`
	ByReading  bool       `json:"byReading"`
}

// Text is one side of a comparison: the text as written and, when known,
// its reading: for Chinese numbered pinyin, one syllable per Han
// character ("shi4", ü written v as pinyin.ToNumbered does); for Japanese
// kana (hiragana or katakana, ー allowed).
type Text struct {
	Written string
	Reading string
}

// unit is a unit before alignment: what it shows and its sound key
// ("" none).
type unit struct {
	text, sound string
}

// Compare compares what was heard with the target in language (a client
// tag: "zh", "zh-TW", "ja", ...).
func Compare(language string, target, heard Text) Result {
	base := lang.Primary(language)
	tw, hw := units(target.Written), units(heard.Written)
	if len(hw) == 0 {
		res := Result{Units: make([]Unit, 0, len(tw)), Understood: UnderstoodNothing}
		for _, u := range tw {
			res.Units = append(res.Units, Unit{Text: u.text, Status: StatusMissed, Hints: []Hint{}})
		}
		return res
	}
	var ts, hs []unit
	var cost func(t, h unit) float64
	var hints func(t, h *unit, prev *unit) (Status, []Hint)
	byReading := false
	switch base {
	case "zh":
		if t, ok := zhUnits(tw, target.Reading); ok {
			if h, ok := zhUnits(hw, heard.Reading); ok {
				ts, hs, byReading = t, h, true
			}
		}
		cost, hints = zhCost, zhHints
	case "ja":
		if sameWritten(tw, hw) {
			break
		}
		t, tok := jaUnits(target)
		h, hok := jaUnits(heard)
		if tok && hok {
			ts, hs, byReading = t, h, true
		}
		cost, hints = jaCost, jaHints
	}
	if !byReading {
		ts, hs = tw, hw
		cost, hints = writtenCost, writtenHints
	}
	res := Result{Units: align(ts, hs, cost, hints), ByReading: byReading}
	meant := 0
	for _, u := range res.Units {
		if u.Status == StatusOK || u.Status == StatusSameSound {
			meant++
		}
	}
	switch {
	case meant == len(ts):
		res.Understood = UnderstoodAll
		for _, u := range res.Units {
			if u.Status == StatusExtra {
				res.Understood = UnderstoodPartly
			}
		}
	case meant == 0:
		res.Understood = UnderstoodNone
	default:
		res.Understood = UnderstoodPartly
	}
	return res
}

// units splits a written text into units: each Han character, kana or
// Hangul syllable block is one, a run of other letters and digits (a
// Latin word) one, case-folded; punctuation, symbols and spaces are
// dropped. NFKC first, so fullwidth Latin reads as Latin.
func units(s string) []unit {
	var out []unit
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			out = append(out, unit{text: word.String()})
			word.Reset()
		}
	}
	for _, r := range norm.NFKC.String(s) {
		switch {
		case unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r), unicode.Is(unicode.Katakana, r), unicode.Is(unicode.Hangul, r), r == 'ー':
			flush()
			out = append(out, unit{text: string(r)})
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.Is(unicode.Mn, r):
			word.WriteRune(unicode.ToLower(r))
		default:
			flush()
		}
	}
	flush()
	return out
}

func sameWritten(a, b []unit) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].text != b[i].text {
			return false
		}
	}
	return true
}

func writtenCost(t, h unit) float64 {
	if t.text == h.text {
		return 0
	}
	return 1
}

func writtenHints(t, h, _ *unit) (Status, []Hint) {
	switch {
	case h == nil:
		return StatusMissed, nil
	case t == nil:
		return StatusExtra, nil
	case t.text == h.text:
		return StatusOK, nil
	}
	return StatusDifferent, nil
}

// align lines the target up with the answer by the least total cost
// (substitution cost(t, h), a missed or extra unit 1; on a tie a
// substitution, then a missed unit, wins) and labels every step with
// hints. prev is the target unit before a missed or extra one (Japanese
// long vowels read it).
func align(ts, hs []unit, cost func(t, h unit) float64, hints func(t, h, prev *unit) (Status, []Hint)) []Unit {
	n, m := len(ts), len(hs)
	d := make([][]float64, n+1)
	for i := range d {
		d[i] = make([]float64, m+1)
		d[i][0] = float64(i)
	}
	for j := 0; j <= m; j++ {
		d[0][j] = float64(j)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			best := d[i-1][j-1] + cost(ts[i-1], hs[j-1])
			best = min(best, d[i-1][j]+1, d[i][j-1]+1)
			d[i][j] = best
		}
	}
	var rev []Unit
	const eps = 1e-9
	i, j := n, m
	for i > 0 || j > 0 {
		var prev *unit
		switch {
		case i > 0 && j > 0 && d[i][j] >= d[i-1][j-1]+cost(ts[i-1], hs[j-1])-eps:
			st, hn := hints(&ts[i-1], &hs[j-1], nil)
			rev = append(rev, mkUnit(ts[i-1].text, hs[j-1].text, st, hn))
			i, j = i-1, j-1
		case i > 0 && d[i][j] >= d[i-1][j]+1-eps:
			if i > 1 {
				prev = &ts[i-2]
			}
			st, hn := hints(&ts[i-1], nil, prev)
			rev = append(rev, mkUnit(ts[i-1].text, "", st, hn))
			i--
		default:
			if i > 0 {
				prev = &ts[i-1]
			}
			st, hn := hints(nil, &hs[j-1], prev)
			rev = append(rev, mkUnit(hs[j-1].text, hs[j-1].text, st, hn))
			j--
		}
	}
	out := make([]Unit, len(rev))
	for k := range rev {
		out[k] = rev[len(rev)-1-k]
	}
	return out
}

func mkUnit(text, heard string, st Status, hints []Hint) Unit {
	if hints == nil {
		hints = []Hint{}
	}
	return Unit{Text: text, Status: st, Heard: heard, Hints: hints}
}
