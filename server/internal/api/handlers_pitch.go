package api

import (
	"context"
	"net/http"
	"slices"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pitch"
)

// pitchAnswer is GET /api/entries/{id}/pitch (docs/contracts/pitch/,
// answer.json): the pitch accent of each reading that has one.
type pitchAnswer struct {
	Pitch []pitchReading `json:"pitch"`
}

// pitchReading is one reading's pitch: the reading as stored (kana, never
// romanised), its morae, its accents and the pack they come from.
type pitchReading struct {
	Reading string             `json:"reading"`
	Morae   []string           `json:"morae"`
	Accents []pitch.AccentInfo `json:"accents"`
	Source  pitchSource        `json:"source"`
}

type pitchSource struct {
	PackID  string `json:"packId"`
	Name    string `json:"name"`
	License string `json:"license"`
}

// pitchPackBody is one installed pitch pack as GET /api/pitch-packs serves
// it, with the credits the Sources page shows.
type pitchPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleEntryPitch serves GET /api/entries/{id}/pitch (#182): for each kana
// reading of the entry (search-only readings left out), the accents of the
// first installed pitch pack of the entry's language that matches it
// (pitch.Lookup). Nothing matching is {"pitch":[]}.
func (s *dictAPI) handleEntryPitch(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	list, err := s.entryPitch(r.Context(), e, nil, nil)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, pitchAnswer{Pitch: list})
}

// entryPitch is the pitch of an entry's kana readings (search-only readings
// left out): the accents of the first installed pitch pack of the entry's
// language that matches each (pitch.Lookup); never nil. GET
// /api/entries/{id}/pitch serves it, and POST /api/entries/bases with
// "with": ["pitch"] for many entries at once.
//
// packs are the installed pitch packs (pitch.List) when the caller listed
// them once for many entries; nil lists them for this entry. shown, when not
// nil, are the readings the caller's row shows (the user's own edit applied):
// their kana readings are looked up instead of the entry's, search-only ones
// still left out.
func (s *dictAPI) entryPitch(ctx context.Context, e *lexicon.Entry, packs []pitch.PackInfo, shown []model.Reading) ([]pitchReading, error) {
	word := pitch.Word{Language: e.Language, UK: e.UK}
	for _, f := range e.Forms {
		word.Forms = append(word.Forms, f.Text)
	}
	searchOnly := map[string]bool{}
	for _, rd := range e.Readings {
		if rd.Type != "kana" {
			continue
		}
		if slices.Contains(rd.Flags, "sk") {
			searchOnly[rd.Value] = true
		} else if shown == nil {
			word.Readings = append(word.Readings, rd.Value)
		}
	}
	for _, rd := range shown {
		if rd.Type == "kana" && !searchOnly[rd.Value] {
			word.Readings = append(word.Readings, rd.Value)
		}
	}
	out := []pitchReading{}
	if len(word.Readings) == 0 {
		return out, nil
	}
	found, err := pitch.LookupIn(ctx, s.db, word, packs)
	if err != nil {
		return nil, err
	}
	for _, f := range found {
		out = append(out, pitchReading{Reading: f.Reading, Morae: f.Morae, Accents: f.Accents,
			Source: pitchSource{PackID: f.Pack.PackID, Name: f.Pack.Name, License: f.Pack.License}})
	}
	return out, nil
}

// handleListPitchPacks serves GET /api/pitch-packs with every installed
// pitch pack's credits, by pack id.
func (s *dictAPI) handleListPitchPacks(w http.ResponseWriter, r *http.Request) {
	list, err := pitch.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]pitchPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, pitchPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}
