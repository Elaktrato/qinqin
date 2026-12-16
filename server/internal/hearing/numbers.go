package hearing

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// HasUnits reports whether text has at least one unit to compare (a
// character or a word, not only punctuation, symbols or emoji).
func HasUnits(text string) bool { return len(units(text)) > 0 }

// ReadingFits reports whether reading can stand for text in Compare: for
// Chinese, numbered pinyin with one syllable for each Han character of a
// text written only in Han; for Japanese, kana. A reading that does not
// fit would make Compare fall back to the written form.
func ReadingFits(language, text, reading string) bool {
	switch baseLanguage(language) {
	case "zh":
		_, ok := zhUnits(units(text), reading)
		return ok
	case "ja":
		_, ok := jaUnits(Text{Reading: reading})
		return ok
	}
	return false
}

func baseLanguage(language string) string {
	return strings.ToLower(strings.SplitN(language, "-", 2)[0])
}

// SpellNumbers writes the digit runs of heard as Han numerals (25 → 二十五)
// for Chinese and Japanese, so a recogniser that writes numbers as digits
// still matches a target written in Han. heard is left as it is when target
// itself has digits, when the language is another one, or for a run of
// more than four digits or with a leading zero (a code, a year said digit
// by digit: no one way to say it).
func SpellNumbers(language, target, heard string) string {
	lang := baseLanguage(language)
	if lang != "zh" && lang != "ja" || strings.IndexFunc(norm.NFKC.String(target), isDigit) >= 0 {
		return heard
	}
	heard = norm.NFKC.String(heard)
	// 两 is how 2 is said before a measure word, 百, 千 or 万: when the
	// target says it so, a leading 2 is written 两 (2个 → 两个, 2000 → 两千).
	liang := ""
	for _, form := range []string{"两", "兩"} {
		if lang == "zh" && strings.Contains(target, form) {
			liang = form
		}
	}
	var b strings.Builder
	for i := 0; i < len(heard); {
		j := i
		for j < len(heard) && isDigit(rune(heard[j])) {
			j++
		}
		if j == i {
			r := []rune(heard[i:])[0]
			b.WriteRune(r)
			i += len(string(r))
			continue
		}
		b.WriteString(spellRun(lang, heard[i:j], liang))
		i = j
	}
	return b.String()
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

var hanDigits = []string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

// spellRun is one digit run as Han numerals, or the run itself when it is
// longer than four digits or has a leading zero; liang, when set, is how a
// leading 2 is written.
func spellRun(lang, run, liang string) string {
	if run == "0" {
		if lang == "zh" {
			return "零"
		}
		return run
	}
	if len(run) > 4 || run[0] == '0' {
		return run
	}
	places := []string{"千", "百", "十", ""}[4-len(run):]
	var b strings.Builder
	zero := false
	for k, c := range run {
		d := int(c - '0')
		if d == 0 {
			zero = true
			continue
		}
		if zero && lang == "zh" {
			b.WriteString("零") // 一百零一
		}
		zero = false
		place := places[k]
		// No 一 before 十 at the start (十五), and none before 十, 百 or 千
		// anywhere in Japanese (千百十).
		bare := d == 1 && place != "" && (lang == "ja" || k == 0 && place == "十")
		switch {
		case bare:
		case liang != "" && k == 0 && d == 2 && place != "十":
			b.WriteString(liang)
		default:
			b.WriteString(hanDigits[d])
		}
		b.WriteString(place)
	}
	return b.String()
}
