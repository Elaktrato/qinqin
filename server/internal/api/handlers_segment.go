package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"unicode/utf8"

	"qinqin/internal/corrections"
	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
	"qinqin/internal/overlay"
	"qinqin/internal/segment"
)

// segmentable reports whether /api/segment, /api/segment/at and
// /api/lookup serve language: a language with a code pack (zh, ja), or one
// with a lemmatizer rule table in effect — an installed lemma-rules pack
// gives a data-only language segmentation and lookups with no code change
// (#176) — or with a live form index pack (lemma-forms, #716: Russian).
func segmentable(language string) bool {
	return lang.Registered(language) || lemma.For(language) != nil || lemmaforms.Live(language)
}

// handleSegmentAt serves GET /api/segment/at?lang=&text=&offset= with the
// longest dictionary match starting at the code-point offset, as
// {"match": Match|null}, for a signed-in caller. lang and text are required
// and offset must be an integer, otherwise 400. At a Latin, Greek or Cyrillic
// letter outside Chinese and Japanese the match is the word (or compound
// part) holding the offset, which may start before it.
func (s *dictAPI) handleSegmentAt(w http.ResponseWriter, r *http.Request) {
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
	if utf8.RuneCountInString(text) > maxSegmentAtRunes {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "text too long.")
		return
	}
	svc := s.segmenter()
	m, err := svc.MatchAt(r.Context(), language, text, offset)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]*segment.Match{"match": m})
}

// segmentRequest is the body of POST /api/segment.
type segmentRequest struct {
	Lang string `json:"lang"`
	Text string `json:"text"`
	// Readings asks for Match.Reading, with the caller's overlay applied.
	Readings bool `json:"readings"`
}

// handleSegment serves POST /api/segment {lang, text} with every match of
// the text in order, as {"matches": Match[]}. It needs a signed-in user
// (one request can run thousands of lookups; the reader calls it, in
// chunks, only when readings are on); the body is capped at maxSegmentBody.
// With "readings": true each match carries the caller's reading.
func (s *dictAPI) handleSegment(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	release, ok := s.segments.acquire(u.ID, MaxSegmentsInFlight)
	if !ok {
		w.Header().Set("Retry-After", "1")
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many texts are being segmented at once. Try again in a moment.")
		return
	}
	defer release()
	if s.test.segmentHook != nil {
		s.test.segmentHook()
	}
	var req segmentRequest
	if !decodeBody(w, r, &req, maxSegmentBody, true) {
		return
	}
	if req.Lang == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "lang required.")
		return
	}
	if !segmentable(req.Lang) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unsupported language.")
		return
	}
	if utf8.RuneCountInString(req.Text) > maxSegmentRunes {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "text too long.")
		return
	}
	svc := s.segmenter()
	svc.WithReadings = req.Readings
	matches, err := svc.Segment(r.Context(), req.Lang, req.Text)
	if err == nil && req.Readings {
		// Layer order (#333): the approved corrections, then the
		// caller's own overlay (#381: furigana follow corrections too).
		err = s.correctReadings(r.Context(), matches)
		if err == nil {
			err = s.overlayReadings(r.Context(), u.ID, matches)
		}
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]segment.Match{"matches": matches})
}

// segmenter is the tokenizer over the lookup engine.
func (s *server) segmenter() segment.Service {
	return segment.Service{Lookup: s.lookupService()}
}

// overlayReadings replaces each match's reading by the caller's saved
// readings of its best entry: the matched reading when the overlay still
// lists it, else the first overlay reading of the same type (any type
// when none has it). Other users' overlays never apply.
func (s *server) overlayReadings(ctx context.Context, userID int64, matches []segment.Match) error {
	ids := make([]int64, 0, len(matches))
	for _, m := range matches {
		if len(m.Entries) > 0 {
			ids = append(ids, m.Entries[0].ID)
		}
	}
	patched, err := overlay.Readings(ctx, s.db, userID, ids)
	if err != nil || len(patched) == 0 {
		return err
	}
	for i := range matches {
		m := &matches[i]
		if len(m.Entries) == 0 || m.Reading == nil {
			continue
		}
		rs := make([]segment.Reading, 0, len(patched[m.Entries[0].ID]))
		for _, r := range patched[m.Entries[0].ID] {
			rs = append(rs, segment.Reading{Type: r.Type, Value: r.Value})
		}
		repick(m, rs)
	}
	return nil
}

// repick replaces m's reading by one of rs: the matched reading when rs
// still lists it, else the first of the same type (any type when none has
// it). No readings leave it as it is.
func repick(m *segment.Match, rs []segment.Reading) {
	if len(rs) == 0 {
		return
	}
	pick := rs[0]
	for _, r := range rs {
		if r == *m.Reading {
			pick = r
			break
		}
		if pick.Type != m.Reading.Type && r.Type == m.Reading.Type {
			pick = r
		}
	}
	m.Reading = &segment.Reading{Type: pick.Type, Value: pick.Value}
}

// correctReadings applies the approved reading corrections the request's
// viewer sees (#333) to each match's reading (#381): an entry whose
// reading was corrected shows the corrected one, picked like an overlay.
func (s *server) correctReadings(ctx context.Context, matches []segment.Match) error {
	ids := make([]int64, 0, len(matches))
	for _, m := range matches {
		if len(m.Entries) > 0 && m.Reading != nil {
			ids = append(ids, m.Entries[0].ID)
		}
	}
	layer, err := s.correctionLayer(ctx, ids)
	if err != nil {
		return err
	}
	var touched []int64
	for id, list := range layer {
		if slices.ContainsFunc(list, func(c corrections.Correction) bool { return c.Kind == corrections.KindReading }) {
			touched = append(touched, id)
		}
	}
	if len(touched) == 0 {
		return nil
	}
	entries, err := lexicon.Store{DB: s.db}.GetMany(ctx, touched)
	if err != nil {
		return err
	}
	fixed := map[int64][]segment.Reading{}
	for _, e := range entries {
		out, applied, _ := corrections.Apply(e, layer[e.ID])
		if !slices.ContainsFunc(applied, func(a corrections.Applied) bool { return a.Kind == corrections.KindReading }) {
			continue // a conflict: the pack's reading stays
		}
		for _, r := range out.Readings {
			fixed[e.ID] = append(fixed[e.ID], segment.Reading{Type: r.Type, Value: r.Value})
		}
	}
	for i := range matches {
		m := &matches[i]
		if len(m.Entries) > 0 && m.Reading != nil {
			repick(m, fixed[m.Entries[0].ID])
		}
	}
	return nil
}

// MaxSegmentsInFlight is how many POST /api/segment one user may have
// running at once: the reader runs two chunks in parallel and a book count
// two more (#176). One more is 429 rate_limited.
const MaxSegmentsInFlight = 6

// allowLookup spends one token of the client address's "lookup" bucket
// (GET /api/lookup and /api/segment/at) or answers 429 rate_limited. Search's
// form step spends from the same bucket without answering 429 (withFormHits).
func (s *server) allowLookup(w http.ResponseWriter, r *http.Request) bool {
	if ok, retry := s.authLimiter("lookup").Allow(clientKeyString(s.clientIP(r))); !ok {
		writeRateLimitedAs(w, retry, "lookups")
		return false
	}
	return true
}
