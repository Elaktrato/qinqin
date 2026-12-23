package api

import (
	"slices"
	"testing"

	"qinqin/internal/library/sources/gutenberg"
)

// The sources list shows Project Gutenberg for exactly the languages its adapter serves: a language listed but not
// served would show a tab that is always empty, one served but not listed no tab at all. Spanish is served but not
// listed until its Reader takes books (#207).
func TestGutenbergListedLanguagesAreServed(t *testing.T) {
	listed := sourceInfo["gutenberg"].languages
	for _, language := range listed {
		if !gutenberg.Serves(language) {
			t.Errorf("sources list shows %q, which the Gutenberg adapter does not serve", language)
		}
	}
	for _, language := range gutenberg.Languages() {
		if language != "es" && !slices.Contains(listed, language) {
			t.Errorf("the Gutenberg adapter serves %q, which the sources list does not show", language)
		}
	}
}
