package api_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// #716: Russian is looked up and segmented once a form index pack is live
// (before, the routes refuse it as an unsupported language), and an
// inflected word leads to its lemma: GET /api/lookup (the Reader's popup and
// the browser add-on), GET /api/segment/at and POST /api/segment.
func TestRussianLookupsThroughTheFormIndex(t *testing.T) {
	t.Cleanup(func() { lemmaforms.SetLive() })
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{ID: "ru-test", Name: "Russian", Version: "1", Type: "dictionary", Language: "ru",
		License: "CC0-1.0", Attribution: "test", Format: "json"}, "dictionary.json", `{"entries": [
	 {"written": "книга", "kind": "word", "pos": ["noun"], "readings": [{"type": "stress", "value": "кни́га"}], "glosses": ["book"]},
	 {"written": "пойти", "kind": "word", "pos": ["verb"], "readings": [{"type": "stress", "value": "пойти́"}], "glosses": ["to go"]}]}`)
	tok := readerToken(t, ts.URL)
	lookupPath := "/api/lookup?" + url.Values{"lang": {"ru"}, "text": {"книгами"}, "offset": {"0"}}.Encode()
	if resp := doJSON(t, http.MethodGet, ts.URL, lookupPath, tok, nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Russian lookup without a form index = %d, want 400 (unsupported)", resp.StatusCode)
	}

	lookupImport(t, sqlDB, pack.Manifest{ID: "ru-forms", Name: "Forms", Version: "1", Type: lemmaforms.Type, Language: "ru",
		License: "CC BY-SA 4.0", Attribution: "test", Format: lemmaforms.Format}, lemmaforms.File,
		"книгами\tкнига\tnoun\tNOUN,plur,ablt\tкни́гами\nпошла\tпойти\tverb\tVERB,past,femn,sing\tпошла́\n")

	resp := doJSON(t, http.MethodGet, ts.URL, lookupPath, tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/lookup = %d, want 200", resp.StatusCode)
	}
	var lk struct {
		Results []struct {
			Term     string   `json:"term"`
			Reading  string   `json:"reading"`
			Reasons  []string `json:"reasons"`
			Stressed []struct {
				Text   string `json:"text"`
				Reason string `json:"reason"`
			} `json:"stressed"`
		} `json:"results"`
	}
	decodeJSON(t, resp, &lk)
	if len(lk.Results) != 1 || lk.Results[0].Term != "книга" || lk.Results[0].Reading != "кни́га" ||
		len(lk.Results[0].Reasons) != 1 || lk.Results[0].Reasons[0] != "instrumental plural" {
		t.Errorf("lookup книгами = %+v, want книга (кни́га) [instrumental plural]", lk.Results)
	}
	// #719: the matched form's own stress, with the forms it is.
	if r := lk.Results; len(r) != 1 || len(r[0].Stressed) != 1 || r[0].Stressed[0].Text != "кни́гами" || r[0].Stressed[0].Reason != "instrumental plural" {
		t.Errorf("lookup книгами stressed = %+v, want кни́гами (instrumental plural)", lk.Results)
	}

	resp = doJSON(t, http.MethodGet, ts.URL, segmentAtPath("ru", "Она пошла домой", "6"), tok, nil)
	var at struct {
		Match *segmentMatchBody `json:"match"`
	}
	decodeJSON(t, resp, &at)
	if m := at.Match; m == nil || m.Surface != "пошла" || m.Start != 4 || m.Lemma != "пойти" || m.Reason != "past feminine singular" {
		t.Errorf("segment/at пошла = %+v, want пойти", m)
	}

	resp = doJSON(t, http.MethodPost, ts.URL, "/api/segment", tok, map[string]string{"lang": "ru", "text": "Она пошла с книгами."})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/segment = %d, want 200", resp.StatusCode)
	}
	var seg struct {
		Matches []segmentMatchBody `json:"matches"`
	}
	decodeJSON(t, resp, &seg)
	if len(seg.Matches) != 2 || seg.Matches[0].Lemma != "пойти" || seg.Matches[1].Surface != "книгами" || seg.Matches[1].Lemma != "книга" {
		t.Errorf("segment = %+v, want пошла (пойти) and книгами (книга)", seg.Matches)
	}

	// #719: with readings, each match's reading is its own stressed spelling (the Reader draws it in the text).
	resp = doJSON(t, http.MethodPost, ts.URL, "/api/segment", tok, map[string]any{"lang": "ru", "text": "Она пошла с книгами.", "readings": true})
	var withReadings struct {
		Matches []struct {
			Surface string `json:"surface"`
			Reading *struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"reading"`
		} `json:"matches"`
	}
	decodeJSON(t, resp, &withReadings)
	var got []string
	for _, m := range withReadings.Matches {
		if m.Reading == nil {
			got = append(got, m.Surface+": -")
			continue
		}
		got = append(got, m.Surface+": "+m.Reading.Type+" "+m.Reading.Value)
	}
	if want := []string{"пошла: stress пошла́", "книгами: stress кни́гами"}; !slices.Equal(got, want) {
		t.Errorf("segment with readings = %v, want %v", got, want)
	}
}
