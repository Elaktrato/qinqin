package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/deckpacks"
	"qinqin/internal/pack"
)

// #726: GET /api/deck-packs lists the installed deck packs with their decks
// (public, for the credits), and GET /api/deck-packs/{id} gives each deck's
// words resolved against the installed dictionary — by key, so the verb
// стать and not the noun — in deck order, a word no dictionary has left out.
// The words get no level badge: a deck pack is no level scheme.
func TestDeckPackRoutes(t *testing.T) {
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{ID: "ru-words", Name: "Russian", Version: "1", Type: "dictionary", Language: "ru",
		License: "CC BY-SA 4.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries": [
	 {"written": "стать", "key": "стать|noun", "kind": "word", "pos": ["noun"], "readings": [{"type": "stress", "value": "стать"}], "glosses": ["figure"]},
	 {"written": "стать", "key": "стать|verb", "kind": "word", "pos": ["verb"], "readings": [{"type": "stress", "value": "стать"}], "glosses": ["become"]},
	 {"written": "два", "key": "два|other", "kind": "word", "pos": ["other"], "readings": [{"type": "stress", "value": "два"}], "glosses": ["two"]}]}`)
	p := deckPackFixture(t)
	if _, err := deckpacks.Import(t.Context(), sqlDB, p); err != nil {
		t.Fatal(err)
	}

	resp := doJSON(t, http.MethodGet, ts.URL, "/api/deck-packs?language=ru", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/deck-packs = %d, want 200 (public)", resp.StatusCode)
	}
	var list struct {
		Packs []struct {
			PackID, License string
			Decks           []struct {
				ID    string
				Title map[string]string
				Note  map[string]string
				Size  int
			}
		}
	}
	decodeJSON(t, resp, &list)
	if len(list.Packs) != 1 || list.Packs[0].PackID != "ru-decks" || list.Packs[0].License != "CC BY 4.0" ||
		len(list.Packs[0].Decks) != 2 || list.Packs[0].Decks[0].Size != 3 || list.Packs[0].Decks[0].Title["de"] != "Verben" ||
		list.Packs[0].Decks[1].Note == nil || len(list.Packs[0].Decks[1].Note) != 0 {
		t.Fatalf("list = %+v", list)
	}
	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/deck-packs?language=de", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET ?language=de = %d", resp.StatusCode)
	} else {
		var other struct{ Packs []any }
		decodeJSON(t, resp, &other)
		if len(other.Packs) != 0 {
			t.Fatalf("de packs = %+v", other)
		}
	}

	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/deck-packs/ru-decks", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/deck-packs/{id} signed out = %d, want 401", resp.StatusCode)
	}
	tok := readerToken(t, ts.URL)
	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/deck-packs/nope", tok, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown pack = %d, want 404", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, ts.URL, "/api/deck-packs/ru-decks", tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/deck-packs/ru-decks = %d", resp.StatusCode)
	}
	var full struct {
		PackID string
		Decks  []struct {
			ID      string
			Entries []struct {
				ID      int64
				Written string
				Gloss   string
				Levels  []any
			}
		}
	}
	decodeJSON(t, resp, &full)
	if len(full.Decks) != 2 {
		t.Fatalf("decks = %+v", full)
	}
	words := full.Decks[0].Entries
	if len(words) != 2 || words[0].Written != "стать" || words[0].Gloss != "become" || words[1].Written != "два" {
		t.Fatalf("deck verbs = %+v, want стать (become) and два; the unknown word left out", words)
	}
	if e := full.Decks[1].Entries; len(e) != 1 || e[0].Written != "стать" || e[0].Gloss != "become" || e[0].Levels != nil {
		t.Fatalf("deck again = %+v, want the same verb in a second deck, without levels", e)
	}
}

func deckPackFixture(t *testing.T) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json": `{"id":"ru-decks","name":"Russian decks","version":"1","type":"decks","language":"ru",` +
			`"license":"CC BY 4.0","attribution":"qinqin contributors","format":"decks-json"}`,
		"decks.json": `{"version":1,"language":"ru","decks":[` +
			`{"id":"verbs","title":{"en":"Verbs","de":"Verben"},"note":{"en":"N"},"entries":[{"key":"стать|verb","form":"стать","reading":"стать"},{"form":"нет"},{"key":"два|other","form":"два"}]},` +
			`{"id":"again","title":{"en":"Again"},"entries":[{"key":"стать|verb","form":"стать"}]}]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
