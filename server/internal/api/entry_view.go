package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"qinqin/internal/dict"
	"qinqin/internal/grammar"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// entryResponse is the body of GET and PUT /api/entries/{id}: a lexicon
// entry's base fields (headword, flattened readings, attrs, radical)
// with its written forms, its senses twice — Senses one row per gloss
// (the flat shape the web's entry page and flashcards read), SenseGroups
// one row per sense with part of speech, tags and cross-references — and
// its variants, scheme badges and example sentences. Senses are ordered
// by dictionary, then sense order, then gloss order. A user's overlay
// patches the embedded EntryBase only (written and readings); Forms,
// Senses and SenseGroups always show the SHARED dictionary values, so
// a patched written form need not appear among forms.
type entryResponse struct {
	model.EntryBase
	Forms       []formView        `json:"forms"`
	Senses      []model.SenseView `json:"senses"`
	SenseGroups []senseGroup      `json:"senseGroups"`
	Variants    []model.EntryBase `json:"variants"`
	Badges      []model.Badge     `json:"badges"`
	Sentences   []model.Sentence  `json:"sentences"`
	Characters  []entryCharacter  `json:"characters"`
	// PictureTargets are the strings the entry's picture is looked up by
	// (pictureTargets, docs/contracts/images/): a client that answers
	// pictures offline from the images packages asks the same ones (#274).
	PictureTargets []string `json:"pictureTargets"`
	// Corrections (#333) are the dictionary corrections applied to this
	// answer (docs/contracts/corrections/): the page labels them.
	Corrections []appliedCorrection `json:"corrections,omitempty"`
	// Grammar lists the installed grammar lessons that name the entry among
	// their key words (its headword or one of its forms, when the word names
	// this entry: grammar.LessonsNaming,
	// docs/contracts/grammar/README.md "Key words"); never nil.
	Grammar []grammar.WordLesson `json:"grammar"`
}

// formView is one written form of an entry: its text, its source flags
// (rK, oK, trad, ...) and its ranking score when it has one.
type formView struct {
	Text  string   `json:"text"`
	Flags []string `json:"flags"`
	Pri   int      `json:"pri,omitempty"`
}

// senseGroup is one sense of an entry as one dictionary gives it, with
// the dictionary's credit line.
type senseGroup struct {
	DictionaryID   int64    `json:"dictionaryId"`
	DictionaryName string   `json:"dictionaryName"`
	PackID         string   `json:"packId"`
	License        string   `json:"license"`
	Attribution    string   `json:"attribution"`
	POS            []string `json:"pos"`
	Tags           []string `json:"tags"`
	Glosses        []string `json:"glosses"`
	Xrefs          []string `json:"xrefs"`
	// GlossLanguage is the language of the glosses: the dictionary's
	// gloss language (en when it states none).
	GlossLanguage string `json:"glossLanguage"`
	// Rich: a Yomitan sense's structured content and tag notes
	// (docs/contracts/yomitan/); absent for every other sense.
	Rich json.RawMessage `json:"rich,omitempty"`
	// Scope (#318): "group" or "personal" for a group or personal
	// dictionary's sense (the page labels it); absent for a server one.
	Scope string `json:"scope,omitempty"`
	// Corrected (#333): "server" or "group" when an approved correction
	// changed or added this sense, with its id; absent otherwise.
	Corrected    string `json:"corrected,omitempty"`
	CorrectionID int64  `json:"correctionId,omitempty"`
}

// searchGloss is the first gloss of one dictionary for a search hit.
type searchGloss struct {
	DictionaryID int64  `json:"dictionaryId"`
	Gloss        string `json:"gloss"`
	// GlossLanguage is the language of the gloss (its dictionary's).
	GlossLanguage string `json:"glossLanguage"`
}

// searchHit is one element of GET /api/search: the entry's base fields,
// why it matched ("written", "gloss", a reading type, or "form": the query
// is an inflected form of the entry's word, #835), the rude mark of a
// meaning match, the first gloss of each dictionary and the lowest level per
// scheme.
type searchHit struct {
	model.EntryBase
	Source string `json:"source"`
	// Mark is "slur", "vulg" or "derog" on a gloss hit found only by rude meanings
	// (#789: it ranks after the other gloss hits); absent otherwise.
	Mark    string        `json:"mark,omitempty"`
	Glosses []searchGloss `json:"glosses"`
	Levels  []lookupLevel `json:"levels"`
}

// senseGlossLanguage is the language a sense's glosses are written in: its
// dictionary's gloss language, en when it states none.
func senseGlossLanguage(s lexicon.Sense) string {
	if s.GlossLanguage == "" {
		return pack.DefaultGlossLanguage
	}
	return s.GlossLanguage
}

// entryBase maps a lexicon entry onto the API's base view: Written is
// the display form (lexicon.Entry.Headword), readings keep their
// stored order, attrs are never nil, and radicalID is the radical entry
// a character is classified under (nil for none).
func entryBase(e lexicon.Entry, radicalID *int64) model.EntryBase {
	b := model.EntryBase{
		ID:        e.ID,
		Language:  e.Language,
		Kind:      e.Kind,
		Written:   e.Headword(),
		Readings:  make([]model.Reading, 0, len(e.Readings)),
		Attrs:     e.Attrs,
		RadicalID: radicalID,
		UpdatedAt: e.UpdatedAt,
	}
	if b.Attrs == nil {
		b.Attrs = map[string]string{}
	}
	for _, r := range e.Readings {
		b.Readings = append(b.Readings, model.Reading{Type: r.Type, Value: r.Value, Plain: r.Plain, Ord: r.Ord})
	}
	return b
}

// entryBases maps lexicon entries onto base views in order, filling each
// character's radical with one query. It returns a non-nil slice.
func entryBases(ctx context.Context, store lexicon.Store, es []lexicon.Entry) ([]model.EntryBase, error) {
	ids := make([]int64, len(es))
	for i, e := range es {
		ids[i] = e.ID
	}
	radicals, err := store.Radicals(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]model.EntryBase, 0, len(es))
	for _, e := range es {
		var rad *int64
		if r, ok := radicals[e.ID]; ok {
			rad = &r
		}
		out = append(out, entryBase(e, rad))
	}
	return out, nil
}

// buildEntryResponse assembles the full entry body of e: base fields,
// forms, senses and sense groups (with their dictionaries' credit
// lines), variants, badges and the sentences viewerID may see (pack
// sentences plus the viewer's own; 0 for an anonymous caller). A user's
// overlay is applied by the caller on the returned EntryBase.
func buildEntryResponse(ctx context.Context, sqlDB *sql.DB, e *lexicon.Entry, viewerID int64, glossLanguage string) (*entryResponse, error) {
	store := lexicon.Store{DB: sqlDB}
	bases, err := entryBases(ctx, store, []lexicon.Entry{*e})
	if err != nil {
		return nil, fmt.Errorf("entry %d: %w", e.ID, err)
	}
	resp := &entryResponse{
		EntryBase:      bases[0],
		Forms:          make([]formView, 0, len(e.Forms)),
		Senses:         []model.SenseView{},
		SenseGroups:    make([]senseGroup, 0, len(e.Senses)),
		PictureTargets: pictureTargets(e),
	}
	for _, f := range e.Forms {
		resp.Forms = append(resp.Forms, formView{Text: f.Text, Flags: f.Flags, Pri: f.Pri})
	}

	ids := make([]int64, 0, len(e.Senses))
	for _, sn := range e.Senses {
		ids = append(ids, sn.DictionaryID)
	}
	dicts, err := dict.Credits(ctx, sqlDB, ids)
	if err != nil {
		return nil, fmt.Errorf("entry %d: %w", e.ID, err)
	}
	for _, sn := range e.Senses {
		d := dicts[sn.DictionaryID]
		gl := senseGlossLanguage(sn)
		resp.SenseGroups = append(resp.SenseGroups, senseGroup{
			DictionaryID: d.ID, DictionaryName: d.Name, PackID: d.PackID, License: d.License, Attribution: d.Attribution,
			POS: sn.POS, Tags: sn.Tags, Glosses: sn.Glosses, Xrefs: sn.Xrefs, GlossLanguage: gl, Rich: richOf(sn.Rich),
			Scope: scopeLabel(d.Scope),
		})
		for _, g := range sn.Glosses {
			resp.Senses = append(resp.Senses, model.SenseView{
				DictionaryID: d.ID, DictionaryName: d.Name, PackID: d.PackID, License: d.License, Attribution: d.Attribution,
				Gloss: g, GlossLanguage: gl,
			})
		}
	}

	variants, err := store.Variants(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	if resp.Variants, err = entryBases(ctx, store, variants); err != nil {
		return nil, fmt.Errorf("variants of entry %d: %w", e.ID, err)
	}
	if resp.Badges, err = levels.ForEntry(ctx, sqlDB, e.ID); err != nil {
		return nil, err
	}
	if resp.Sentences, err = sentences.ForEntryIn(ctx, sqlDB, e.ID, viewerID, glossLanguage); err != nil {
		return nil, err
	}
	if resp.Characters, err = entryCharacters(ctx, sqlDB, e, glossLanguage); err != nil {
		return nil, err
	}
	forms := []string{e.Headword()}
	for _, f := range e.Forms {
		forms = append(forms, f.Text)
	}
	if resp.Grammar, err = grammar.LessonsNaming(ctx, sqlDB, e.Language, e.ID, forms); err != nil {
		return nil, err
	}
	return resp, nil
}

// scopeLabel is a dictionary's scope as the entry and lookup answers carry
// it: "" for a server dictionary (#318).
func scopeLabel(scope string) string {
	if scope == pack.ScopeServer {
		return ""
	}
	return scope
}
