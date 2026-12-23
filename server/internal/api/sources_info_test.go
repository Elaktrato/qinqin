package api

import (
	"testing"

	"qinqin/internal/library/sources/gutenberg"
)

// Every language the sources list shows for Project Gutenberg is one its adapter serves: a language listed but not
// served would show a tab that is always empty.
func TestGutenbergListedLanguagesAreServed(t *testing.T) {
	for _, language := range sourceInfo["gutenberg"].languages {
		if !gutenberg.Serves(language) {
			t.Errorf("sources list shows %q, which the Gutenberg adapter does not serve", language)
		}
	}
}
