package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strconv"
	"unicode/utf8"

	"qinqin/internal/corrections"
	"qinqin/internal/dict"
	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/pack"
)

// lookupKinds are the values of the repeatable kind parameter.
var lookupKinds = []string{"word", "character"}

type lookupForm struct {
	Text  string   `json:"text"`
	Flags []string `json:"flags"`
}

type lookupReading struct {
	Type  string   `json:"type"`
	Value string   `json:"value"`
	Plain string   `json:"plain"`
	Flags []string `json:"flags"` // JMdict re_inf (sk, ik, ...): input of the display form rule
}

type lookupFrequency struct {
	PackID   int64  `json:"packId"`
	PackName string `json:"packName"`
	Rank     int    `json:"rank"`
	Display  string `json:"display,omitempty"`
}

type lookupLevel struct {
	Scheme string `json:"scheme"`
	Level  string `json:"level"`
}

type lookupSense struct {
	DictionaryID   int64    `json:"dictionaryId"`
	DictionaryName string   `json:"dictionaryName"`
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
	// Scope (#318, #381): "group" or "personal" for a group or personal
	// dictionary's sense (the popup labels it); absent for a server one.
	Scope string `json:"scope,omitempty"`
	// Corrected (#333, #381): "server" or "group" when an approved
	// correction changed or added this sense; absent otherwise.
	Corrected string `json:"corrected,omitempty"`
}

// richOf is a stored rich column as raw JSON, nil for none (or a value
// that is not JSON, which an import never writes).
func richOf(s string) json.RawMessage {
	if s == "" || !json.Valid([]byte(s)) {
		return nil
	}
	return json.RawMessage(s)
}

// lookupResult is the wire form of lookup.Result; its slices are never nil.
type lookupResult struct {
	EntryID     int64             `json:"entryId"`
	Kind        string            `json:"kind"`
	Term        string            `json:"term"`
	Reading     string            `json:"reading"`
	Forms       []lookupForm      `json:"forms"`
	Readings    []lookupReading   `json:"readings"`
	Matched     string            `json:"matched"`
	Start       int               `json:"start"`
	End         int               `json:"end"`
	Reasons     []string          `json:"reasons"`
	Tags        []string          `json:"tags"`
	Frequencies []lookupFrequency `json:"frequencies"`
	Senses      []lookupSense     `json:"senses"`
	Pri         int               `json:"pri"`
	// Levels: the entry's lowest level per installed levels scheme.
	Levels []lookupLevel `json:"levels"`
	// Stressed (#719): an inflected match's stressed spellings from the form
	// index, each with the reason of its forms; absent when it gives none.
	Stressed []lookupStressed `json:"stressed,omitempty"`
}

// lookupStressed is one stressed spelling of the matched text (lemma/README.md, "Form index packs").
type lookupStressed struct {
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

// lookupAnswer is GET /api/lookup's answer.
type lookupAnswer struct {
	Results []lookupResult `json:"results"`
}

// nonNil returns s, or an empty slice for nil, so it encodes as [].
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// senseLabels are what the popup labels on a result's senses (#381): each
// dictionary's scope, and per entry the senses a correction touched (by
// index into the entry's senses, which the result keeps in order).
type senseLabels struct {
	scopes    map[int64]string         // dictionary id: scopeLabel
	corrected map[int64]map[int]string // entry id, sense index: server or group
}

func toLookupResult(r lookup.Result, labels senseLabels) lookupResult {
	out := lookupResult{
		EntryID: r.EntryID, Kind: r.Kind, Term: r.Term, Reading: r.Reading,
		Forms:    make([]lookupForm, 0, len(r.Forms)),
		Readings: make([]lookupReading, 0, len(r.Readings)),
		Matched:  r.Matched, Start: r.Start, End: r.End,
		Reasons: nonNil(r.Reasons), Tags: nonNil(r.Tags),
		Frequencies: make([]lookupFrequency, 0, len(r.Frequencies)),
		Senses:      make([]lookupSense, 0, len(r.Senses)),
		Pri:         r.Pri,
		Levels:      make([]lookupLevel, 0, len(r.Levels)),
	}
	for _, f := range r.Stressed {
		out.Stressed = append(out.Stressed, lookupStressed{Text: f.Text, Reason: f.Reason})
	}
	for _, l := range r.Levels {
		out.Levels = append(out.Levels, lookupLevel{Scheme: l.SchemeName, Level: l.LevelName})
	}
	for _, f := range r.Forms {
		out.Forms = append(out.Forms, lookupForm{Text: f.Text, Flags: nonNil(f.Flags)})
	}
	for _, rd := range r.Readings {
		out.Readings = append(out.Readings, lookupReading{Type: rd.Type, Value: rd.Value, Plain: rd.Plain, Flags: nonNil(rd.Flags)})
	}
	for _, f := range r.Frequencies {
		out.Frequencies = append(out.Frequencies, lookupFrequency{PackID: f.PackID, PackName: f.PackName, Rank: f.Rank, Display: f.Display})
	}
	for i, s := range r.Senses {
		out.Senses = append(out.Senses, lookupSense{
			DictionaryID: s.DictionaryID, DictionaryName: s.DictionaryName,
			POS: nonNil(s.POS), Tags: nonNil(s.Tags), Glosses: nonNil(s.Glosses), Xrefs: nonNil(s.Xrefs),
			GlossLanguage: senseGlossLanguage(lexicon.Sense{GlossLanguage: s.GlossLanguage}), Rich: richOf(s.Rich), Scope: labels.scopes[s.DictionaryID], Corrected: labels.corrected[r.EntryID][i],
		})
	}
	return out
}

// handleLookup serves GET /api/lookup?lang=&text=&offset=&kind= with the
// ranked dictionary entries for the text at the code-point offset, as
// {"results": [...]}, for a signed-in caller. lang, text and an integer
// offset are required and kind (word or character, repeatable) is
// optional, otherwise 400; text over maxLookupRunes is 413. An offset
// outside the text is not an error: it finds nothing. At a Latin, Greek or
// Cyrillic letter outside Chinese and Japanese the whole word around the
// offset is read (the part of a compound holding it; lemma/README.md,
// "Alphabetic languages"); in a language with separable verbs (German) the
// text is the clause around the word, and a clause ending in a particle
// also finds the verb written with it ("Separable verbs").
func (s *dictAPI) handleLookup(w http.ResponseWriter, r *http.Request) {
	if !s.allowLookup(w, r) {
		return
	}
	params := r.URL.Query()
	language, text := params.Get("lang"), params.Get("text")
	offset, err := strconv.Atoi(params.Get("offset"))
	if language == "" || text == "" || err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Lang, text and integer offset required.")
		return
	}
	if !segmentable(language) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unsupported language.")
		return
	}
	kinds := params["kind"]
	for _, k := range kinds {
		if !slices.Contains(lookupKinds, k) {
			writeError(w, http.StatusBadRequest, "bad_request", "kind must be word or character.")
			return
		}
	}
	if utf8.RuneCountInString(text) > maxLookupRunes {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "text too long.")
		return
	}
	svc := s.lookupService()
	svc.WithLevels = true
	labels := senseLabels{corrected: map[int64]map[int]string{}}
	svc.Correct = func(ctx context.Context, es []lexicon.Entry) ([]lexicon.Entry, error) {
		fixed, applied, err := s.correctEntries(ctx, es)
		for id, list := range applied {
			labels.corrected[id] = correctedSenses(list)
		}
		return fixed, err
	}
	found, err := svc.Lookup(r.Context(), language, text, offset, kinds)
	if err == nil {
		labels.scopes, err = s.dictionaryScopes(r.Context(), found)
	}
	if err != nil {
		log.Printf("lookup %s: %v", language, err)
		writeInternal(w, r, err)
		return
	}
	results := make([]lookupResult, 0, len(found))
	for _, f := range found {
		results = append(results, toLookupResult(f, labels))
	}
	writeJSON(w, http.StatusOK, lookupAnswer{Results: results})
}

// lookupService is the lookup engine over the server's database.
func (s *server) lookupService() lookup.Service {
	return lookup.Service{Lexicon: lexicon.Store{DB: s.db}, Freq: freq.Store{DB: s.db}, DB: s.db}
}

// correctedSenses maps the sense index of each applied correction to its
// scope label: server, or group for a group's correction.
func correctedSenses(applied []corrections.Applied) map[int]string {
	out := map[int]string{}
	for _, a := range applied {
		if a.SenseIndex < 0 {
			continue
		}
		out[a.SenseIndex] = pack.ScopeServer
		if a.GroupID != nil {
			out[a.SenseIndex] = pack.ScopeGroup
		}
	}
	return out
}

// dictionaryScopes is the scope label of each dictionary the results'
// senses come from (#381): "" for a server dictionary.
func (s *dictAPI) dictionaryScopes(ctx context.Context, found []lookup.Result) (map[int64]string, error) {
	var ids []int64
	for _, f := range found {
		for _, sn := range f.Senses {
			ids = append(ids, sn.DictionaryID)
		}
	}
	credits, err := dict.Credits(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(credits))
	for id, d := range credits {
		out[id] = scopeLabel(d.Scope)
	}
	return out, nil
}
