package exampacks

import (
	"fmt"
	"regexp"
	"unicode"
	"unicode/utf8"
)

// The pinyin over every word of a low HSK paper (paper.pinyin, docs/contracts/exam-packs/README.md, "Pinyin"):
// each word of a stem, a choice, a bank option, a text or a label is written {汉字|hànzì}, and no Han character
// stands outside such a group. A paper without pinyin holds no group.

var (
	rubyRe        = regexp.MustCompile(`\{([^{}|]*)\|([^{}|]*)\}`)
	rubyReadingRe = regexp.MustCompile(`^[a-zA-ZāáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜüĀÁǍÀĒÉĚÈĪÍǏÌŌÓǑÒŪÚǓÙǕǗǙǛÜ' ]+$`)
)

const (
	maxRubyWord    = 16
	maxRubyReading = 96
)

// PinyinOf is whether the paper writes pinyin over every word: false unless it says so.
func (p Paper) PinyinOf() bool { return p.Pinyin != nil && *p.Pinyin }

// CheckPinyin checks an item's words against the paper: with pinyin, every Han character in a {word|reading} group
// and every group well formed; without, no group at all.
func CheckPinyin(it Item, pinyin bool) error {
	for _, s := range itemStrings(it) {
		if err := checkRuby(s, pinyin); err != nil {
			return fmt.Errorf("%q: %w", s, err)
		}
	}
	return nil
}

func itemStrings(it Item) []string {
	out := []string{it.Stem}
	out = append(out, it.Choices...)
	out = append(out, it.Bank...)
	if it.Passage != nil {
		for _, tx := range it.Passage.Texts {
			out = append(out, tx.Label, tx.Text)
		}
	}
	for _, q := range it.Questions {
		out = append(out, q.Stem)
		out = append(out, q.Choices...)
	}
	return out
}

func checkRuby(s string, pinyin bool) error {
	groups := rubyRe.FindAllStringSubmatch(s, -1)
	if !pinyin {
		if len(groups) > 0 {
			return fmt.Errorf("a {word|reading} group on a paper without pinyin")
		}
		return nil
	}
	for _, g := range groups {
		word, reading := g[1], g[2]
		if word == "" || utf8.RuneCountInString(word) > maxRubyWord || !allHan(word) {
			return fmt.Errorf("group %s: the word is 1 to %d Han characters", g[0], maxRubyWord)
		}
		if len(reading) > maxRubyReading || !rubyReadingRe.MatchString(reading) {
			return fmt.Errorf("group %s: the reading is pinyin of at most %d bytes", g[0], maxRubyReading)
		}
	}
	for _, r := range rubyRe.ReplaceAllString(s, "") {
		if r == '{' || r == '}' {
			return fmt.Errorf("a brace outside a {word|reading} group")
		}
		if unicode.Is(unicode.Han, r) {
			return fmt.Errorf("%c has no pinyin: write it inside a {word|reading} group", r)
		}
	}
	return nil
}

func allHan(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}
