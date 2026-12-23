package api

import (
	"context"
	"errors"
	"net/http"

	"qinqin/internal/deckpacks"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
)

// deckPackDeckBody is one deck of a deck pack in GET /api/deck-packs: its id,
// title and note per interface language and how many words it lists.
type deckPackDeckBody struct {
	ID    string            `json:"id"`
	Title map[string]string `json:"title"`
	Note  map[string]string `json:"note"`
	Size  int               `json:"size"`
}

// deckPackBody is one installed deck pack as GET /api/deck-packs serves it,
// with the credits the Sources page and the decks show.
type deckPackBody struct {
	PackID      string             `json:"packId"`
	Name        string             `json:"name"`
	Version     string             `json:"version"`
	Language    string             `json:"language"`
	License     string             `json:"license"`
	Attribution string             `json:"attribution"`
	Notice      string             `json:"notice"`
	Decks       []deckPackDeckBody `json:"decks"`
}

func deckPackBodyOf(p deckpacks.Pack) deckPackBody {
	b := deckPackBody{PackID: p.ID, Name: p.Name, Version: p.Version, Language: p.Language, License: p.License,
		Attribution: p.Attribution, Notice: p.Notice, Decks: []deckPackDeckBody{}}
	if p.File != nil {
		for _, d := range p.File.Decks {
			note := map[string]string(d.Note)
			if note == nil {
				note = map[string]string{}
			}
			b.Decks = append(b.Decks, deckPackDeckBody{ID: d.ID, Title: d.Title, Note: note, Size: len(d.Entries)})
		}
	}
	return b
}

// handleListDeckPacks serves GET /api/deck-packs?language=: the installed deck packs (#726) of the language, or of
// every language without one, by pack id, each with its credits and its decks' ids, titles, notes and word counts.
// Public, like the other pack lists: the Sources page credits them.
func (s *dictAPI) handleListDeckPacks(w http.ResponseWriter, r *http.Request) {
	list, err := deckpacks.List(r.Context(), s.db, r.URL.Query().Get("language"))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]deckPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, deckPackBodyOf(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"packs": out})
}

// deckEntryBody is one word of a ready-made deck: the base fields of
// GET /api/schemes/{id}/entries and the entry's one gloss (firstGloss).
type deckEntryBody struct {
	model.EntryBase
	Gloss string `json:"gloss"`
}

// deckBody is one deck of GET /api/deck-packs/{id} with its resolved words.
type deckBody struct {
	ID      string            `json:"id"`
	Title   map[string]string `json:"title"`
	Note    map[string]string `json:"note"`
	Entries []deckEntryBody   `json:"entries"`
}

// handleDeckPack serves GET /api/deck-packs/{id}: the deck pack with the manifest id `id` and every deck's words,
// resolved against the installed server dictionaries (deckpacks.Resolve: the entry key first, then the form and
// reading), in deck order; a word no dictionary has is left out. Signed in, like a frequency pack's starter decks.
func (s *dictAPI) handleDeckPack(w http.ResponseWriter, r *http.Request) {
	p, err := deckpacks.Get(r.Context(), s.db, r.PathValue("id"))
	if errors.Is(err, deckpacks.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such deck pack.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	head := deckPackBodyOf(p)
	decks := []deckBody{}
	if p.File != nil {
		// A server pack: its words come from the server dictionaries, the same for everyone who sees it.
		ctx := pack.WithViewer(r.Context(), func() *pack.Viewer { return &pack.Viewer{} })
		store := lexicon.Store{DB: s.db}
		ids, err := deckpacks.Resolve(ctx, store, p.File)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		gloss := s.sharedGlossPreference(r, userOf(r).ID, true)
		varyGlossPreference(w)
		for i, d := range p.File.Decks {
			entries, err := deckEntries(ctx, store, ids[i], gloss)
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			decks = append(decks, deckBody{ID: d.ID, Title: head.Decks[i].Title, Note: head.Decks[i].Note, Entries: entries})
		}
	}
	writeJSON(w, http.StatusOK, deckPackDecksBody{PackID: head.PackID, Name: head.Name, Version: head.Version,
		Language: head.Language, License: head.License, Attribution: head.Attribution, Notice: head.Notice, Decks: decks})
}

// deckPackDecksBody is GET /api/deck-packs/{id}: the pack's credits and its decks with their words.
type deckPackDecksBody struct {
	PackID      string     `json:"packId"`
	Name        string     `json:"name"`
	Version     string     `json:"version"`
	Language    string     `json:"language"`
	License     string     `json:"license"`
	Attribution string     `json:"attribution"`
	Notice      string     `json:"notice"`
	Decks       []deckBody `json:"decks"`
}

// deckEntries loads the base fields and gloss of ids, in their order.
func deckEntries(ctx context.Context, store lexicon.Store, ids []int64, gloss string) ([]deckEntryBody, error) {
	byID := map[int64]deckEntryBody{}
	for start := 0; start < len(ids); start += maxEntryBasesIDs {
		es, err := store.GetMany(ctx, ids[start:min(start+maxEntryBasesIDs, len(ids))])
		if err != nil {
			return nil, err
		}
		bases, err := entryBases(ctx, store, es)
		if err != nil {
			return nil, err
		}
		for i, b := range bases {
			byID[b.ID] = deckEntryBody{EntryBase: b, Gloss: firstGloss(es[i], gloss)}
		}
	}
	out := make([]deckEntryBody, 0, len(ids))
	for _, id := range ids {
		if b, ok := byID[id]; ok {
			out = append(out, b)
		}
	}
	return out, nil
}
