package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDecks: the check passes when every deck word is a dictionary word and
// names each word that is not, or whose key is not its form.
func TestDecks(t *testing.T) {
	_, dict, _ := levelsInput(t, "")
	decks := filepath.Join(t.TempDir(), "decks.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(decks, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version":1,"language":"ms","decks":[{"id":"a","title":{"en":"A"},"entries":[{"key":"saya","form":"saya"},{"key":"rumah","form":"rumah"}]}]}`)
	var log bytes.Buffer
	if err := run([]string{"decks", "--dict", dict, "--decks", decks}, &log); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "1 decks, 2 words") {
		t.Errorf("log %q", log.String())
	}
	write(`{"version":1,"language":"ms","decks":[{"id":"a","title":{"en":"A"},"entries":[{"key":"kereta","form":"kereta"},{"key":"saya","form":"Saya"}]}]}`)
	err := run([]string{"decks", "--dict", dict, "--decks", decks}, &log)
	if err == nil || !strings.Contains(err.Error(), `"kereta" is no word`) || !strings.Contains(err.Error(), `key "saya" is not its form "Saya"`) {
		t.Fatalf("err = %v", err)
	}
	write(`{"version":1,"language":"id","decks":[]}`)
	if err := run([]string{"decks", "--dict", dict, "--decks", decks}, &log); err == nil {
		t.Fatal("an Indonesian file passed")
	}
}
