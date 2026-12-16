package hearing

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The vowel rows of hiragana (a mora's vowel is its last kana's).
var jaVowels = map[rune]rune{}

func init() {
	rows := map[rune]string{
		'あ': "あかさたなはまやらわがざだばぱぁゃゎゕ",
		'い': "いきしちにひみりぎじぢびぴぃゐ",
		'う': "うくすつぬふむゆるぐずづぶぷぅゅゔ",
		'え': "えけせてねへめれげぜでべぺぇゑゖ",
		'お': "おこそとのほもよろをごぞどぼぽぉょ",
	}
	for v, row := range rows {
		for _, r := range row {
			jaVowels[r] = v
		}
	}
}

// jaSmall are the small kana that join the kana before them in one mora.
const jaSmall = "ゃゅょぁぃぅぇぉゎ"

// toHiragana maps katakana to hiragana (ー and the rest unchanged).
func toHiragana(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ァ' && r <= 'ヶ' {
			return r - 0x60
		}
		return r
	}, s)
}

// isKana: hiragana, katakana or ー only (spaces and punctuation are
// dropped before).
func isKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r != 'ー' && !unicode.Is(unicode.Hiragana, r) && !unicode.Is(unicode.Katakana, r) {
			return false
		}
	}
	return true
}

// kanaOnly drops everything but kana and ー (spaces, punctuation), NFKC
// first (half-width katakana).
func kanaOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 'ー' || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			return r
		}
		return -1
	}, norm.NFKC.String(s))
}

// jaMorae splits kana into morae: a small kana joins the one before it;
// ー becomes the vowel of the mora before it (コーヒー → こ お ひ い).
func jaMorae(kana string) []unit {
	var out []unit
	for _, r := range toHiragana(kana) {
		switch {
		case r == 'ー':
			if len(out) == 0 {
				continue
			}
			v := moraVowel(out[len(out)-1].text)
			if v == 0 {
				continue
			}
			out = append(out, unit{text: string(v), sound: string(v)})
		case strings.ContainsRune(jaSmall, r) && len(out) > 0 && moraVowel(out[len(out)-1].text) != 0 && !strings.ContainsRune("っん", lastRune(out[len(out)-1].text)):
			out[len(out)-1].text += string(r)
			out[len(out)-1].sound = out[len(out)-1].text
		default:
			out = append(out, unit{text: string(r), sound: string(r)})
		}
	}
	return out
}

func lastRune(s string) rune {
	r := []rune(s)
	if len(r) == 0 {
		return 0
	}
	return r[len(r)-1]
}

// moraVowel is the vowel (あいうえお) a mora ends in, 0 for っ, ん and
// anything else.
func moraVowel(m string) rune {
	return jaVowels[lastRune(m)]
}

// jaUnits gives the morae of a side: its reading when that is kana, else
// its written text when that is kana; ok false when neither is.
func jaUnits(t Text) ([]unit, bool) {
	for _, s := range []string{t.Reading, t.Written} {
		if !isKana(stripPunct(s)) {
			continue
		}
		if m := jaMorae(kanaOnly(s)); len(m) > 0 {
			return m, true
		}
	}
	return nil, false
}

// stripPunct keeps letters (any script), digits and ー.
func stripPunct(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 'ー' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, norm.NFKC.String(s))
}

// voicingPair reports whether morae a and b differ only in voicing: one
// has the dakuten the other lacks (が/か), or one has the handakuten where
// the other has the dakuten (ぱ/ば, p against b). ぱ against は is not one:
// p against h is another sound.
func voicingPair(a, b string) bool {
	if a == b {
		return false
	}
	a, b = norm.NFD.String(a), norm.NFD.String(b)
	if stripDakuten(a) == stripDakuten(b) {
		return true
	}
	toDakuten := func(s string) string { return strings.ReplaceAll(s, "\u309a", "\u3099") }
	return toDakuten(a) == b || toDakuten(b) == a
}

// stripDakuten drops the combining dakuten (U+3099) of an NFD string.
func stripDakuten(s string) string { return strings.ReplaceAll(s, "\u3099", "") }

func jaCost(t, h unit) float64 {
	switch {
	case t.text == h.text:
		return 0
	case voicingPair(t.text, h.text):
		return 0.6
	case moraVowel(t.text) != 0 && moraVowel(t.text) == moraVowel(h.text):
		return 0.8
	}
	return 1
}

// longAfter reports whether vowel mora v lengthens the mora before it:
// the same vowel, or う after an o-row mora, い after an e-row one.
func longAfter(prev *unit, v string) bool {
	if prev == nil {
		return false
	}
	pv, vv := moraVowel(prev.text), []rune(v)
	if len(vv) != 1 || jaVowels[vv[0]] != vv[0] || pv == 0 {
		return false
	}
	return pv == vv[0] || (pv == 'お' && vv[0] == 'う') || (pv == 'え' && vv[0] == 'い')
}

// jaDropHint is the hint of a mora missed (expected) or added (heard).
func jaDropHint(m string, prev *unit, missed bool) []Hint {
	kind := ""
	switch {
	case m == "っ":
		kind = "geminate"
	case m == "ん":
		kind = "moraic_n"
	case longAfter(prev, m):
		kind = "length"
	default:
		return nil
	}
	h := Hint{Kind: kind, Tip: kind}
	if missed {
		h.Expected = m
	} else {
		h.Heard = m
	}
	return []Hint{h}
}

func jaHints(t, h, prev *unit) (Status, []Hint) {
	switch {
	case h == nil:
		return StatusMissed, jaDropHint(t.text, prev, true)
	case t == nil:
		return StatusExtra, jaDropHint(h.text, prev, false)
	case t.text == h.text:
		return StatusOK, nil
	case voicingPair(t.text, h.text):
		return StatusDifferent, []Hint{{Kind: "voicing", Expected: t.text, Heard: h.text, Tip: "voicing"}}
	}
	return StatusDifferent, []Hint{{Kind: "sound", Expected: t.text, Heard: h.text}}
}
