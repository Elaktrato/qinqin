package api

import (
	"net/http"

	"qinqin/internal/glyphforms"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
)

// glyphFormsAnswer is GET /api/entries/{id}/glyph-forms
// (docs/contracts/glyph-forms/, answer.json): the historical forms of the
// entry's character, oldest script first; [] when it has none.
type glyphFormsAnswer struct {
	Forms []glyphFormBody `json:"forms"`
}

// glyphFormBody is one form: its script, the character the drawing is of,
// the drawing in canonical form and its credit.
type glyphFormBody struct {
	Script  string `json:"script"`
	Of      string `json:"of"`
	SVG     string `json:"svg"`
	Author  string `json:"author"`
	License string `json:"license"`
	Page    string `json:"page"`
	PackID  string `json:"packId"`
}

// glyphFormPackBody is one installed glyph-forms pack as GET
// /api/glyph-form-packs serves it, for the Sources page.
type glyphFormPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
	Forms       int    `json:"forms"`
	Characters  int    `json:"characters"`
}

// handleEntryGlyphForms serves GET /api/entries/{id}/glyph-forms (#312):
// for an entry whose headword is one Han character of a Han-script
// language, the forms of the first of the headword, its other written forms
// and its variants' headwords that an installed glyph-forms pack has.
func (s *dictAPI) handleEntryGlyphForms(w http.ResponseWriter, r *http.Request) {
	e, ok := s.entryFromPath(w, r)
	if !ok {
		return
	}
	ans := glyphFormsAnswer{Forms: []glyphFormBody{}}
	written := e.Headword()
	if lang.ProfileOf(e.Language).Script != lang.ScriptHan || !lexicon.IsHan(written) {
		writeJSON(w, http.StatusOK, ans)
		return
	}
	ctx := r.Context()
	chars := []string{written}
	for _, f := range e.Forms {
		if lexicon.IsHan(f.Text) {
			chars = append(chars, f.Text)
		}
	}
	variants, err := lexicon.Store{DB: s.db}.Variants(ctx, e.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, v := range variants {
		if c := v.Headword(); lexicon.IsHan(c) {
			chars = append(chars, c)
		}
	}
	forms, _, err := glyphforms.Lookup(ctx, s.db, chars)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, f := range forms {
		ans.Forms = append(ans.Forms, glyphFormBody{Script: f.Script, Of: f.Of, SVG: f.SVG, Author: f.Author,
			License: f.License, Page: f.Page, PackID: f.PackID})
	}
	writeJSON(w, http.StatusOK, ans)
}

// handleListGlyphFormPacks serves GET /api/glyph-form-packs with every
// installed glyph-forms pack's credits and counts, by pack id.
func (s *dictAPI) handleListGlyphFormPacks(w http.ResponseWriter, r *http.Request) {
	list, err := glyphforms.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]glyphFormPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, glyphFormPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, License: p.License,
			Attribution: p.Attribution, Notice: p.Notice, Forms: p.Forms, Characters: p.Characters})
	}
	writeJSON(w, http.StatusOK, out)
}
