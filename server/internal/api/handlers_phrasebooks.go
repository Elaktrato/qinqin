package api

import (
	"errors"
	"net/http"

	"qinqin/internal/phrasebooks"
)

// phrasebookPackBody is one installed phrasebook pack as GET /api/phrasebooks serves it: its credits, its content
// hash (the sha256 of its phrasebook.json, which changes with every new version of the phrases), its explanation languages and
// how many phrases it holds. The counts are recorded at import, so the list reads no phrasebook.
type phrasebookPackBody struct {
	PackID       string   `json:"packId"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Language     string   `json:"language"`
	License      string   `json:"license"`
	Attribution  string   `json:"attribution"`
	Notice       string   `json:"notice"`
	Hash         string   `json:"hash"`
	Mark         string   `json:"mark"`
	Translations []string `json:"translations"`
	Phrases      int      `json:"phrases"`
}

func phrasebookPackBodyOf(p phrasebooks.Pack) phrasebookPackBody {
	return phrasebookPackBody{PackID: p.ID, Name: p.Name, Version: p.Version, Language: p.Language, License: p.License,
		Attribution: p.Attribution, Notice: p.Notice, Hash: p.Hash, Mark: p.Mark, Translations: p.Translations,
		Phrases: p.Phrases}
}

// handleListPhrasebooks serves GET /api/phrasebooks?language=: the installed phrasebook packs of the language, or of
// every language without one, by pack id, each with its credits, content hash, explanation languages and phrase
// count, from the registry rows alone. Public, like the other pack lists: a pack's credits are public.
func (s *dictAPI) handleListPhrasebooks(w http.ResponseWriter, r *http.Request) {
	list, err := phrasebooks.List(r.Context(), s.db, r.URL.Query().Get("language"))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]phrasebookPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, phrasebookPackBodyOf(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"packs": out})
}

// phrasebookBody is GET /api/phrasebooks/{id}: the pack as the list shows it and every situation with its phrases
// (docs/contracts/phrasebooks/README.md).
type phrasebookBody struct {
	phrasebookPackBody
	Situations []phrasebooks.Situation `json:"situations"`
}

// handlePhrasebook serves GET /api/phrasebooks/{id}: the phrasebook pack with the manifest id `id` and all its
// situations and phrases, read whole so the app keeps it for offline use. Signed in. A pack whose stored file this
// server cannot read answers with no situations.
func (s *dictAPI) handlePhrasebook(w http.ResponseWriter, r *http.Request) {
	p, err := phrasebooks.Get(r.Context(), s.db, r.PathValue("id"))
	if errors.Is(err, phrasebooks.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such phrasebook.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	situations := []phrasebooks.Situation{}
	if p.File != nil {
		situations = p.File.Situations
	}
	writeJSON(w, http.StatusOK, phrasebookBody{phrasebookPackBody: phrasebookPackBodyOf(p), Situations: situations})
}
