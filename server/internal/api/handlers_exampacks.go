package api

import (
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/deckpacks"
	"qinqin/internal/exampacks"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// examPaperTypeBody is one question type of an exam pack's paper in GET /api/exam-packs: its section, how many
// items a full and a short exam draw, the instruction per language and how many items the pack holds of it.
type examPaperTypeBody struct {
	Type        string            `json:"type"`
	Section     string            `json:"section"`
	Items       int               `json:"items"`
	Short       int               `json:"short"`
	Instruction map[string]string `json:"instruction"`
	Available   int               `json:"available"`
}

// examPackBody is one installed exam pack as GET /api/exam-packs serves it: its credits, level, the full and the
// short exam's minutes, how it is scored ("jlpt" or "hsk") and its paper. Minutes 0 and no types: a stored file this
// server cannot read.
type examPackBody struct {
	PackID       string              `json:"packId"`
	Name         string              `json:"name"`
	Version      string              `json:"version"`
	Language     string              `json:"language"`
	Level        string              `json:"level"`
	License      string              `json:"license"`
	Attribution  string              `json:"attribution"`
	Notice       string              `json:"notice"`
	Hash         string              `json:"hash"`
	Minutes      int                 `json:"minutes"`
	ShortMinutes int                 `json:"shortMinutes"`
	Scoring      string              `json:"scoring"`
	Types        []examPaperTypeBody `json:"types"`
}

func examPackBodyOf(p exampacks.Pack) examPackBody {
	b := examPackBody{PackID: p.ID, Name: p.Name, Version: p.Version, Language: p.Language, Level: p.Level,
		License: p.License, Attribution: p.Attribution, Notice: p.Notice, Hash: p.Hash, Scoring: exampacks.ScoringJLPT,
		Types: []examPaperTypeBody{}}
	if p.File == nil {
		return b
	}
	b.Minutes, b.ShortMinutes = p.File.Paper.Minutes, p.File.Paper.ShortMinutes
	if p.File.Paper.Scoring != "" {
		b.Scoring = p.File.Paper.Scoring
	}
	count := map[string]int{}
	for _, it := range p.File.Items {
		count[it.Type]++
	}
	for _, pt := range p.File.Paper.Types {
		t, _ := exampacks.TypeOf(pt.Type)
		b.Types = append(b.Types, examPaperTypeBody{Type: pt.Type, Section: t.Section, Items: pt.Items, Short: pt.Short,
			Instruction: pt.Instruction, Available: count[pt.Type]})
	}
	return b
}

// handleListExamPacks serves GET /api/exam-packs?language=: the installed exam packs (#659) of the language, or of
// every language without one, by pack id, each with its credits, level, minutes and paper (question types with
// their counts). Public, like the other pack lists: the Sources page credits them.
func (s *dictAPI) handleListExamPacks(w http.ResponseWriter, r *http.Request) {
	list, err := exampacks.List(r.Context(), s.db, r.URL.Query().Get("language"))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]examPackBody, 0, len(list))
	for _, p := range list {
		out = append(out, examPackBodyOf(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"packs": out})
}

// examPackItemsBody is GET /api/exam-packs/{id}: the pack as the list shows it and every item with its answers and
// explanations (docs/contracts/exam-packs/README.md, Items). The client draws and grades an exam from it.
type examPackItemsBody struct {
	examPackBody
	Items []exampacks.Item `json:"items"`
}

// handleExamPack serves GET /api/exam-packs/{id}: the exam pack with the manifest id `id` and all its items, with
// answers and explanations: a practice exam is drawn, timed and graded on the device, and its result is an `exam`
// event (docs/contracts/exam-packs/README.md, Exams). Signed in. A pack whose stored file this server cannot read
// answers with no items.
func (s *dictAPI) handleExamPack(w http.ResponseWriter, r *http.Request) {
	p, err := exampacks.Get(r.Context(), s.db, r.PathValue("id"))
	if errors.Is(err, exampacks.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No such exam pack.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	items := []exampacks.Item{}
	if p.File != nil {
		items = p.File.Items
	}
	writeJSON(w, http.StatusOK, examPackItemsBody{examPackBody: examPackBodyOf(p), Items: items})
}

// maxExamWords caps the words of one POST /api/exam-packs/words: more than an exam's questions can test.
const maxExamWords = 200

// examWordsBody is POST /api/exam-packs/words's answer: per word of POST /api/exam-packs/words: the word entry its form and reading resolve to with its
// one gloss (as a ready-made deck's word), or null when no installed dictionary has it.
type examWordsBody struct {
	Entries []*deckEntryBody `json:"entries"`
}

// handleExamWords serves POST /api/exam-packs/words {language, words: [{form, reading?}]}: the dictionary entry each
// word of a practice exam's report resolves to (the words the missed questions tested, docs/contracts/exam-packs/
// README.md, Reports), in order, null for a word no installed dictionary has; resolved as a deck pack's word without
// a key (deckpacks.Resolve). Signed in.
func (s *dictAPI) handleExamWords(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Language string `json:"language"`
		Words    []struct {
			Form    string `json:"form"`
			Reading string `json:"reading,omitempty"`
		} `json:"words"`
	}
	if !decodeBody(w, r, &in, 64<<10, true) {
		return
	}
	if in.Language == "" || !validLanguageParam(in.Language) {
		writeError(w, http.StatusBadRequest, "bad_request", "language must be a language code.")
		return
	}
	if len(in.Words) > maxExamWords {
		writeError(w, http.StatusBadRequest, "bad_request", "Too many words.")
		return
	}
	f := &deckpacks.File{Version: 1, Language: in.Language}
	for i, wd := range in.Words {
		if wd.Form == "" || len(wd.Form) > 200 || len(wd.Reading) > 200 {
			writeError(w, http.StatusBadRequest, "bad_request", "Every word needs a form of at most 200 bytes.")
			return
		}
		f.Decks = append(f.Decks, deckpacks.Deck{ID: strconv.Itoa(i), Entries: []deckpacks.Entry{{Form: wd.Form, Reading: wd.Reading}}})
	}
	ctx := pack.WithViewer(r.Context(), func() *pack.Viewer { return &pack.Viewer{} })
	store := lexicon.Store{DB: s.db}
	ids, err := deckpacks.Resolve(ctx, store, f)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var all []int64
	for _, d := range ids {
		all = append(all, d...)
	}
	gloss := s.sharedGlossPreference(r, userOf(r).ID, true)
	varyGlossPreference(w)
	entries, err := deckEntries(ctx, store, all, gloss)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	byID := map[int64]deckEntryBody{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	out := examWordsBody{Entries: make([]*deckEntryBody, len(ids))}
	for i, d := range ids {
		if len(d) == 1 {
			if e, ok := byID[d[0]]; ok {
				out.Entries[i] = &e
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}
