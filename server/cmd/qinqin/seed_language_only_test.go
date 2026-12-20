package main

import (
	"context"
	"strings"
	"testing"
)

// #710: a meaning pack of one language pair (glosses-json, glossLanguage de)
// imports after the language-only words pack it attaches to, whatever their
// paths: the words first, then their meanings.
func TestSeedLanguageOnlyWordsBeforeMeanings(t *testing.T) {
	sqlDB, _ := openTestDB(t)
	root := t.TempDir()
	writeOrderPack(t, root, "0-openrussian-de", map[string]string{
		"manifest.json": `{"id":"xr-de","name":"xr-de","version":"1","type":"dictionary","language":"xr","glossLanguage":"de",` +
			`"license":"CC BY-SA 4.0","attribution":"Qinqin test fixtures","format":"glosses-json"}`,
		"glosses.json": `{"entries":[{"word":"дом","reading":"дом","key":"дом|noun","senses":[["Haus"],["Heim"]]}]}`,
	})
	writeOrderPack(t, root, "z-ru-words", map[string]string{
		"manifest.json": `{"id":"xr-words","name":"xr-words","version":"1","type":"dictionary","language":"xr",` +
			`"license":"CC BY-SA 4.0","attribution":"Qinqin test fixtures","format":"json"}`,
		"dictionary.json": `{"entries":[{"written":"дом","key":"дом|noun","kind":"word","pos":["noun"],"readings":[{"type":"stress","value":"дом"}]}]}`,
	})
	var out strings.Builder
	if err := seed(context.Background(), sqlDB, t.TempDir(), []string{root}, &out); err != nil {
		t.Fatalf("seed: %v\n%s", err, out.String())
	}
	words := strings.Index(out.String(), "xr-words")
	meanings := strings.Index(out.String(), "dictionary 1 entries, 2 senses\n")
	if words < 0 || meanings < 0 || meanings < words {
		t.Errorf("want xr-words, then xr-de attaching 2 senses to дом:\n%s", out.String())
	}
}
