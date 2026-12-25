package courses

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"unicode/utf8"
)

// The translations of the lines and texts in the course's language (courses/README.md): a title's rules, longer for a
// text, and in an English course (contract 322) into other languages only.

// checkLineTranslation checks the translation of an example or a sentence to build: a title, but in an English
// course (language en) it has no English, only other languages: an English line needs no English translation.
func (t Title) checkLineTranslation(language string) error {
	if language != "en" {
		return t.check()
	}
	if err := t.notEnglish(); err != nil {
		return err
	}
	return withEnglish(t).check()
}

// checkTextTranslation checks a unit text's translations as checkTranslation, without English in an English course.
func (t Title) checkTextTranslation(language string) error {
	if language != "en" {
		return t.checkTranslation()
	}
	if err := t.notEnglish(); err != nil {
		return fmt.Errorf("the text's translation: %w", err)
	}
	return withEnglish(t).checkTranslation()
}

// notEnglish: a translation in an English course has no "en" and at least one other language.
func (t Title) notEnglish() error {
	for k := range t {
		if k == "en" || strings.HasPrefix(k, "en-") {
			return errors.New("an English course translates into other languages, not into English")
		}
	}
	if len(t) == 0 {
		return errors.New("no translation")
	}
	return nil
}

// withEnglish is t with a stand-in English entry, so the other checks of a title run on it unchanged.
func withEnglish(t Title) Title {
	m := maps.Clone(t)
	m["en"] = "-"
	return m
}

// checkTranslation checks a text's translations: like a title, but each up to the text limit (#223: a translation is
// as long as its text).
func (t Title) checkTranslation() error {
	if t["en"] == "" {
		return fmt.Errorf("the text's translation: %w", errNoEnglish)
	}
	for k, v := range t {
		if !titleLanguage.MatchString(k) {
			return fmt.Errorf("the text's translation: %w", errTitleLocale)
		}
		if v == "" || !utf8.ValidString(v) {
			return errors.New("the text's translation is empty or not UTF-8")
		}
		if len(v) > maxTextBytes {
			return fmt.Errorf("the text's translation is longer than %d bytes", maxTextBytes)
		}
	}
	return nil
}
