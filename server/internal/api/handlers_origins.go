package api

import (
	"net/http"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/origins"
)

// originAnswer is GET /api/entries/{id}/origin (docs/contracts/origins/,
// answer.json): the entry's character origin, or null.
type originAnswer struct {
	Origin *originBody `json:"origin"`
}

// originBody is one origin record as served: the record's fields, each
// component with the character entry it links to, and the pack it comes
// from. Char is the character the record is of: the entry's headword, or
// the variant whose record stands in for it.
type originBody struct {
	Char       string            `json:"char"`
	Kind       string            `json:"kind"`
	Components []originComponent `json:"components,omitempty"`
	Text       string            `json:"text"`
	Source     originSource      `json:"source"`
}

type originComponent struct {
	Char    string `json:"char"`
	Role    string `json:"role"`
	Gloss   string `json:"gloss,omitempty"`
	EntryID *int64 `json:"entryId,omitempty"`
}

// originSource is the credit a client shows with an origin: the pack, its
// licence and the Wiktionary section its page link names.
type originSource struct {
	PackID   string `json:"packId"`
	Name     string `json:"name"`
	Language string `json:"language"`
	License  string `json:"license"`
	Section  string `json:"section"`
}

// originPackBody is one installed origins pack as GET /api/origin-packs
// serves it, with the credits the Sources page shows.
type originPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleEntryOrigin serves GET /api/entries/{id}/origin (#230): the origin
// of an entry whose headword is one Han character, from the installed
// origins packs (the entry language's packs first, origins.Lookup); when
// the headword has none, the first of its variants that has one. Each
// component links to the character entry of the entry's language with that
// written form, when there is one. No origin is {"origin":null}.
func (s *server) handleEntryOrigin(w http.ResponseWriter, r *http.Request) {
	if s.requireUser(w, r) == nil {
		return
	}
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	written := e.Headword()
	if lang.ProfileOf(e.Language).Script != lang.ScriptHan || !lexicon.IsHan(written) {
		writeJSON(w, http.StatusOK, originAnswer{})
		return
	}
	store := lexicon.Store{DB: s.db}
	chars := []string{written}
	variants, err := store.Variants(ctx, e.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	for _, v := range variants {
		if c := v.Headword(); lexicon.IsHan(c) && c != written {
			chars = append(chars, c)
		}
	}
	found, err := origins.Lookup(ctx, s.db, e.Language, chars)
	if err != nil {
		writeInternal(w, r)
		return
	}
	var rec origins.Found
	ok = false
	for _, c := range chars {
		if rec, ok = found[c]; ok {
			break
		}
	}
	if !ok {
		writeJSON(w, http.StatusOK, originAnswer{})
		return
	}
	forms := make([]string, 0, len(rec.Components))
	for _, c := range rec.Components {
		forms = append(forms, c.Char)
	}
	byForm := map[string][]lexicon.Entry{}
	if len(forms) > 0 {
		if byForm, err = store.ByForm(ctx, e.Language, forms); err != nil {
			writeInternal(w, r)
			return
		}
	}
	body := &originBody{Char: rec.Char, Kind: rec.Kind, Text: rec.Text, Source: originSource{
		PackID: rec.Pack.PackID, Name: rec.Pack.Name, Language: rec.Pack.Language, License: rec.Pack.License,
		Section: origins.Section(rec.Pack.Language),
	}}
	for _, c := range rec.Components {
		item := originComponent{Char: c.Char, Role: c.Role, Gloss: c.Gloss}
		if picked := pickCharacter(byForm[c.Char], c.Char); picked != nil {
			id := picked.ID
			item.EntryID = &id
		}
		body.Components = append(body.Components, item)
	}
	writeJSON(w, http.StatusOK, originAnswer{Origin: body})
}

// handleListOriginPacks serves GET /api/origin-packs with every installed
// origins pack's credits, by pack id.
func (s *server) handleListOriginPacks(w http.ResponseWriter, r *http.Request) {
	list, err := origins.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := make([]originPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, originPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}
