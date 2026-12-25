package api_test

import (
	"net/http"
	"testing"

	"qinqin/internal/pack"
	"qinqin/internal/phrasebooks"
)

// GET /api/phrasebooks lists the installed phrasebooks with their credits, hash and phrase count (public, for the
// credits); GET /api/phrasebooks/{id} serves every situation and phrase to a signed-in learner.
func TestPhrasebookRoutes(t *testing.T) {
	ts, sqlDB := newServer(t)
	p, err := pack.LoadPack("../../../plugins/data/ja-phrasebook")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := phrasebooks.Import(t.Context(), sqlDB, p); err != nil {
		t.Fatal(err)
	}

	resp := doJSON(t, http.MethodGet, ts.URL, "/api/phrasebooks?language=ja", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/phrasebooks = %d, want 200 (public)", resp.StatusCode)
	}
	var list struct {
		Packs []struct {
			PackID, License, Hash string
			Translations          []string
			Phrases               int
		}
	}
	decodeJSON(t, resp, &list)
	if len(list.Packs) != 1 {
		t.Fatalf("list = %+v", list)
	}
	if got := list.Packs[0]; got.PackID != "ja-phrasebook" || got.License != "CC-BY-SA-4.0" || got.Hash == "" ||
		len(got.Translations) != 1 || got.Phrases < 100 {
		t.Fatalf("pack = %+v", got)
	}
	var none struct{ Packs []any }
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, "/api/phrasebooks?language=zh", "", nil), &none)
	if len(none.Packs) != 0 {
		t.Fatalf("zh packs = %+v", none)
	}

	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/phrasebooks/ja-phrasebook", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/phrasebooks/{id} signed out = %d, want 401", resp.StatusCode)
	}
	tok := readerToken(t, ts.URL)
	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/phrasebooks/nope", tok, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown phrasebook = %d, want 404", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, ts.URL, "/api/phrasebooks/ja-phrasebook", tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/phrasebooks/ja-phrasebook = %d", resp.StatusCode)
	}
	var full struct {
		PackID     string
		Phrases    int
		Situations []struct {
			ID      string
			Tip     map[string]string
			Phrases []struct {
				Text, Reading string
				Translation   map[string]string
				Hear          bool
			}
		}
	}
	decodeJSON(t, resp, &full)
	if full.PackID != "ja-phrasebook" || len(full.Situations) != len(phrasebooks.Situations) || full.Situations[0].ID != "essentials" {
		t.Fatalf("full = %+v", full.Situations)
	}
	first := full.Situations[0].Phrases[0]
	if first.Text == "" || first.Reading == "" || first.Translation["en"] == "" {
		t.Fatalf("first phrase = %+v", first)
	}
}
