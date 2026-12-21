package api

import (
	"context"
	"net/http"
	"slices"
	"unicode/utf8"

	"qinqin/internal/freq"
	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lemmapack"
)

// lemmaPackBody is one installed lemma-rules pack as served by
// GET /api/lemma-packs, with the credits the Sources page shows.
type lemmaPackBody struct {
	PackID      string `json:"packId"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Language    string `json:"language"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
}

// handleListLemmaPacks serves GET /api/lemma-packs (#176) with every live
// lemmatizer rule-table pack's credits, by pack id. Public shared data, like
// /api/component-packs.
func (s *dictAPI) handleListLemmaPacks(w http.ResponseWriter, r *http.Request) {
	list, err := lemmapack.List(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]lemmaPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, lemmaPackBody{PackID: p.PackID, Name: p.Name, Version: p.Version, Language: p.Language,
			License: p.License, Attribution: p.Attribution, Notice: p.Notice})
	}
	writeJSON(w, http.StatusOK, out)
}

// maxOthersRunes bounds q of GET /api/lemma-forms/others: a typed answer is a
// word or a short phrase.
const maxOthersRunes = 64

// OthersBlockRank is how frequent a lemma must be for its inflected forms to
// count as another word in a typed answer (#741; Portuguese plan P3, teacher
// review): among the OthersBlockRank most frequent words of a frequency pack
// of the language. pratica (praticar) is another word than prática; numero
// (numerar) and historia (historiar) are not, for número and história.
const OthersBlockRank = 3000

// lemmaFormOthersBody is the answer of GET /api/lemma-forms/others.
type lemmaFormOthersBody struct {
	Others []string `json:"others"`
}

// handleLemmaFormOthers serves GET /api/lemma-forms/others?lang=&q= (#741,
// docs/contracts/cards/typed-answers.json): the inflected forms of the
// language's form index that differ from q only in their accents, tilde or
// cedilla and may count as another word in a typed answer — those whose
// lemma is among the OthersBlockRank most frequent words of a frequency pack
// of the language — as {"others": [form, ...]}, each once, in the index's
// order. Empty for a language whose profile does not fold diacritics, without
// a form index, or without a frequency pack of the language. lang and q are
// required (400), q at most 64 code points (413).
func (s *dictAPI) handleLemmaFormOthers(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	language, q := params.Get("lang"), params.Get("q")
	if language == "" || q == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Lang and q required.")
		return
	}
	if utf8.RuneCountInString(q) > maxOthersRunes {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "q too long.")
		return
	}
	ctx := r.Context()
	forms, err := lemmaforms.Others(ctx, s.db, language, q)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := lemmaFormOthersBody{Others: []string{}}
	if len(forms) == 0 {
		writeJSON(w, http.StatusOK, out)
		return
	}
	ranks, err := lemmaRanks(ctx, freq.Store{DB: s.db}, language, forms)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, f := range forms {
		if rank, ok := ranks[f.Lemma]; ok && rank <= OthersBlockRank && !slices.Contains(out.Others, f.Form) {
			out.Others = append(out.Others, f.Form)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// lemmaRanks is each lemma's best rank among the frequency packs of language
// (by primary subtag) the caller may see; a lemma without one is absent.
func lemmaRanks(ctx context.Context, store freq.Store, language string, forms []lemmaforms.Other) (map[string]int, error) {
	packs, err := store.Packs(ctx)
	if err != nil {
		return nil, err
	}
	ofLanguage := map[int64]bool{}
	for _, p := range packs {
		if lang.ProfileOf(p.Language).Code == lang.ProfileOf(language).Code && lang.ProfileOf(language).Code != "*" {
			ofLanguage[p.ID] = true
		}
	}
	ranks := map[string]int{}
	if len(ofLanguage) == 0 {
		return ranks, nil
	}
	terms := make([]string, 0, len(forms))
	for _, f := range forms {
		terms = append(terms, f.Lemma)
	}
	rows, err := store.Rows(ctx, terms)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if !ofLanguage[row.PackID] || row.Rank <= 0 {
			continue
		}
		if cur, ok := ranks[row.Term]; !ok || row.Rank < cur {
			ranks[row.Term] = row.Rank
		}
	}
	return ranks, nil
}
