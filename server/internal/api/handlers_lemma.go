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

// OthersBlockRank is how frequent a word must be for its inflected forms to
// count as another word in a typed answer (#741; Portuguese plan P3, teacher
// review): among the OthersBlockRank most frequent words of a decontaminated
// frequency pack of the language (OthersFrequencyPacks).
const OthersBlockRank = 5000

// OthersFrequencyPacks are the frequency packs, by pack id, whose ranks the
// typed-answer check may read (teacher review, Portuguese plan P3.9): packs
// whose lemma counts leave out every form that is another word's form
// without its marks (historia is história written without its accent, not a
// form of historiar to count). A pack whose counts include them would rank
// historiar among frequent words and fail historia for história.
// pt-frequency counts so since #812.
var OthersFrequencyPacks = map[string]bool{"pt-frequency": true}

// OthersReviewed is the teachers' verdict on the blocking pairs ranked 2,000
// to 8,000 (#812, lemmaforms.Reviewed), by primary subtag: where a pair of
// the answer, the form and its lemma has one, it stands over OthersBlockRank
// (true blocks, false lets the form be a slip of the answer's marks).
var OthersReviewed = mustReviewed()

func mustReviewed() map[string]map[lemmaforms.ReviewedPair]bool {
	r, err := lemmaforms.Reviewed()
	if err != nil {
		panic(err) // the embedded list is checked by lemmaforms' tests
	}
	return r
}

// lemmaFormOthersBody is the answer of GET /api/lemma-forms/others.
type lemmaFormOthersBody struct {
	// Others are the forms that count as another word.
	Others []string `json:"others"`
	// Known: q itself is a form of the index (pedia, the one word pedi-a
	// typed without its hyphen could be).
	Known bool `json:"known"`
}

// handleLemmaFormOthers serves GET /api/lemma-forms/others?lang=&q= (#741,
// docs/contracts/cards/typed-answers.json): the forms of the language's form
// index that differ from q only in their accents, tilde or cedilla and count
// as another word in a typed answer — every other form of q's own word
// (mantém for mantêm; not the same form spelled with other marks, lêem for
// leem), and a form of another word when that word is among the
// OthersBlockRank most frequent of a frequency pack in OthersFrequencyPacks
// (pratica of praticar for prática; not numero of the rare numerar for
// número), or, for a ranked word, as the teachers' verdict on the pair says
// (OthersReviewed, #812) — as {"others": [form, ...], "known": bool}, each once, in the
// index's order; known says whether q itself is a form of the index. Empty
// for a language whose profile does not fold diacritics or without a form
// index. lang and q are required (400), q at most 64 code points (413).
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
	out := lemmaFormOthersBody{Others: []string{}}
	key := lemmaforms.Key(language, q)
	own, err := lemmaforms.ByKeys(ctx, s.db, language, []string{key})
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out.Known = len(own[key]) > 0
	forms, err := lemmaforms.Others(ctx, s.db, language, q)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if len(forms) == 0 {
		writeJSON(w, http.StatusOK, out)
		return
	}
	ranks, err := lemmaRanks(ctx, freq.Store{DB: s.db}, language, forms)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	reviewed := OthersReviewed[lang.ProfileOf(language).Code]
	for _, f := range forms {
		// Another form of q's own word, not a spelling of the same form (lêem and leem, both ler's present 3rd
		// person plural: the older spelling of the same form; teacher review).
		ownWord := slices.ContainsFunc(own[key], func(l lemmaforms.Lemma) bool {
			return l.Lemma == f.Lemma && l.POS == f.POS && !slices.ContainsFunc(l.Forms, func(o lemmaforms.Form) bool {
				return slices.Equal(o.Tags, f.Tags)
			})
		})
		rank, ranked := ranks[f.Lemma]
		block := ranked && rank <= OthersBlockRank
		if verdict, ok := reviewed[lemmaforms.ReviewedPair{Answer: key, Form: f.Form, Lemma: f.Lemma}]; ok && ranked {
			block = verdict
		}
		if (ownWord || block) && !slices.Contains(out.Others, f.Form) {
			out.Others = append(out.Others, f.Form)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// lemmaRanks is each lemma's best rank among the frequency packs of language
// (by primary subtag) in OthersFrequencyPacks that the caller may see; a
// lemma without one is absent.
func lemmaRanks(ctx context.Context, store freq.Store, language string, forms []lemmaforms.Other) (map[string]int, error) {
	ranks := map[string]int{}
	if len(OthersFrequencyPacks) == 0 {
		return ranks, nil
	}
	packs, err := store.Packs(ctx)
	if err != nil {
		return nil, err
	}
	ofLanguage := map[int64]bool{}
	for _, p := range packs {
		if OthersFrequencyPacks[p.PackID] && lang.ProfileOf(p.Language).Code == lang.ProfileOf(language).Code && lang.ProfileOf(language).Code != "*" {
			ofLanguage[p.ID] = true
		}
	}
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
