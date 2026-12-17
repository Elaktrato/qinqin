package deckexport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/dict"
	"qinqin/internal/events"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/sentences"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// Formats an export can take.
const (
	FormatCSV  = "csv"
	FormatAPKG = "apkg"
)

// Request is the body of POST /api/export/cards (export/README.md).
type Request struct {
	WorkspaceID int64         `json:"workspaceId"`
	Format      string        `json:"format"`
	Scheduling  bool          `json:"scheduling"`
	GeneralDeck string        `json:"generalDeck"`
	Cards       []RequestCard `json:"cards"`
	// GlossLanguage is the exporter's gloss preference (not in the body:
	// the server sets it); the meanings come from dictionaries glossed in
	// it, else in English, else the rest (Exportable).
	GlossLanguage string `json:"-"`
}

// RequestCard is one card of a request: its id and, with scheduling, the
// client's schedule of it (null: never reviewed).
type RequestCard struct {
	ID       string          `json:"id"`
	Schedule json.RawMessage `json:"schedule"`
}

// ErrBadRequest is a request outside the contract; the message says why.
var ErrBadRequest = errors.New("deckexport: bad request")

// ParseRequest reads and checks a request body: a known format, a
// workspace, 1 to MaxCards card ids (1 to 128 characters each), a general
// deck name of at most 100 characters ("General" when empty).
func ParseRequest(body []byte) (Request, error) {
	var r Request
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&r); err != nil {
		return Request{}, fmt.Errorf("%w: the body is not a JSON object of the export request", ErrBadRequest)
	}
	switch {
	case r.Format != FormatCSV && r.Format != FormatAPKG:
		return Request{}, fmt.Errorf("%w: format must be csv or apkg", ErrBadRequest)
	case r.WorkspaceID <= 0:
		return Request{}, fmt.Errorf("%w: workspaceId must be one of your workspaces", ErrBadRequest)
	case len(r.Cards) == 0 || len(r.Cards) > MaxCards:
		return Request{}, fmt.Errorf("%w: cards must hold 1 to %d cards", ErrBadRequest, MaxCards)
	case len([]rune(r.GeneralDeck)) > 100:
		return Request{}, fmt.Errorf("%w: generalDeck is longer than 100 characters", ErrBadRequest)
	}
	for _, c := range r.Cards {
		if c.ID == "" || len(c.ID) > 128 {
			return Request{}, fmt.Errorf("%w: every card needs an id of 1 to 128 characters", ErrBadRequest)
		}
	}
	if strings.TrimSpace(r.GeneralDeck) == "" {
		r.GeneralDeck = "General"
	}
	return r, nil
}

// SelectCards returns the caller's live cards of the request in its order,
// each once; ids that are not the caller's live cards in the workspace are
// left out (another user's card simply does not exist for the caller). all
// are every live card of the workspace.
func SelectCards(ctx context.Context, db *sql.DB, userID int64, r Request) (chosen, all []rows.Card, err error) {
	all, err = study.ListCards(ctx, db, userID, r.WorkspaceID)
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[string]int, len(all))
	for i, c := range all {
		byID[c.ID] = i
	}
	seen := map[string]bool{}
	for _, rc := range r.Cards {
		i, ok := byID[rc.ID]
		if !ok || seen[rc.ID] {
			continue
		}
		seen[rc.ID] = true
		chosen = append(chosen, all[i])
	}
	return chosen, all, nil
}

// Prepare reads what the export of request r needs: the cards, decks,
// schedules and (with scheduling) reviews; Load reads the entries and
// sentences a chunk at a time.
func Prepare(ctx context.Context, db *sql.DB, userID int64, r Request, now time.Time) (*Export, error) {
	chosen, all, err := SelectCards(ctx, db, userID, r)
	if err != nil {
		return nil, err
	}
	x := &Export{
		Cards: chosen,
		Options: Options{Scheduling: r.Scheduling, GeneralDeck: r.GeneralDeck, Decks: map[string]string{},
			Schedules: map[string]*Schedule{}},
		Now: now,
	}
	if x.Decks, err = deckNames(ctx, db, userID, r.WorkspaceID); err != nil {
		return nil, err
	}
	if r.Scheduling {
		for _, rc := range r.Cards {
			if s, ok := ParseSchedule(rc.Schedule); ok {
				x.Schedules[rc.ID] = s
			}
		}
		if x.Reviews, err = loadReviews(ctx, db, userID, r.WorkspaceID, chosen, all); err != nil {
			return nil, err
		}
	}
	installed, err := dict.List(ctx, db)
	if err != nil {
		return nil, err
	}
	dicts := make(map[int64]Dictionary, len(installed))
	for _, d := range installed {
		dicts[d.ID] = Dictionary{ID: d.ID, Name: d.Name, License: d.License, Local: d.Local}
	}
	packList, err := sentences.ListPacks(ctx, db)
	if err != nil {
		return nil, err
	}
	packs := make(map[string]sentences.PackInfo, len(packList))
	for _, p := range packList {
		packs[p.PackID] = p
	}
	x.Load = func(ctx context.Context, cards []rows.Card) (Book, error) {
		return loadBook(ctx, db, userID, cards, dicts, packs, r.GlossLanguage)
	}
	return x, nil
}

func deckNames(ctx context.Context, db *sql.DB, userID, workspaceID int64) (map[string]string, error) {
	rs, err := db.QueryContext(ctx, `SELECT `+study.SelectColumns(rows.Decks)+` FROM `+study.TableOf(rows.Decks)+`
		WHERE user_id = ? AND workspace_id = ? AND deleted_at IS NULL`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("deckexport: decks: %w", err)
	}
	defer rs.Close()
	out := map[string]string{}
	for rs.Next() {
		r, err := study.ScanRow(rows.Decks, rs)
		if errors.Is(err, study.ErrUnreadableStored) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("deckexport: decks: %w", err)
		}
		d := r.(*rows.Deck)
		out[d.ID] = d.Name
	}
	return out, rs.Err()
}

// cardKey is the duplicate key of cards/README.md: kind and entry, and the
// sentence for sentence and read cards.
func cardKey(c rows.Card) string {
	k := c.Kind + ":" + strconv.FormatInt(c.EntryID, 10)
	if c.Kind == "sentence" || c.Kind == "read" {
		k += ":"
		if c.SentenceID != nil {
			k += strconv.FormatInt(*c.SentenceID, 10)
		}
	}
	return k
}

type reviewPayload struct {
	CardID any `json:"cardId"`
	Grade  any `json:"grade"`
	Meta   *struct {
		DurationMs any `json:"durationMs"`
	} `json:"meta"`
}

// loadReviews reads the counted reviews of the chosen cards: review events
// of the workspace whose card is a chosen card or a stored duplicate of one
// (same cardKey: the read-time merge re-points them), replaced reviews
// (events.Replaced) and reviews at or before the card's reset left out.
// More than MaxReviews is ErrTooLarge.
func loadReviews(ctx context.Context, db *sql.DB, userID, workspaceID int64, chosen, all []rows.Card) (map[string][]Review, error) {
	byKey := map[string]string{}
	resets := map[string]time.Time{}
	for _, c := range chosen {
		byKey[cardKey(c)] = c.ID
		if at, ok := ResetAt(c); ok {
			resets[c.ID] = at
		}
	}
	owner := map[string]string{}
	for _, c := range all {
		if id, ok := byKey[cardKey(c)]; ok {
			owner[c.ID] = id
		}
	}
	for _, c := range chosen {
		owner[c.ID] = c.ID
	}
	rs, err := db.QueryContext(ctx, `SELECT id, workspace_id, ts, type, payload FROM study_events
		WHERE user_id = ? AND type = 'review' AND workspace_id = ? ORDER BY ts, id`, userID, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("deckexport: reviews: %w", err)
	}
	defer rs.Close()
	type kept struct {
		ev    events.Review
		card  string
		at    time.Time
		grade int
		ms    int
	}
	var list []kept
	for rs.Next() {
		var ev events.Review
		var payload string
		if err := rs.Scan(&ev.ID, &ev.WorkspaceID, &ev.TS, &ev.Type, &payload); err != nil {
			return nil, fmt.Errorf("deckexport: reviews: %w", err)
		}
		var p reviewPayload
		if json.Unmarshal([]byte(payload), &p) != nil {
			continue
		}
		cardID, _ := p.CardID.(string)
		id, ok := owner[cardID]
		if !ok {
			continue
		}
		grade, isNum := p.Grade.(float64)
		at, err := time.Parse(time.RFC3339, ev.TS)
		if !isNum || grade != float64(int(grade)) || grade < 1 || grade > 4 || err != nil {
			continue
		}
		if len(list) == MaxReviews {
			return nil, fmt.Errorf("%w: more than %d reviews", ErrTooLarge, MaxReviews)
		}
		ms := 0
		if p.Meta != nil {
			if d, ok := p.Meta.DurationMs.(float64); ok {
				ms = int(min(max(d, 0), 3600000))
			}
		}
		ev.Payload = json.RawMessage(payload)
		list = append(list, kept{ev: ev, card: id, at: at, grade: int(grade), ms: ms})
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("deckexport: reviews: %w", err)
	}
	evs := make([]events.Review, len(list))
	for i, k := range list {
		evs[i] = k.ev
	}
	replaced := events.Replaced(evs)
	out := map[string][]Review{}
	for _, k := range list {
		if replaced[k.ev.ID] {
			continue
		}
		if reset, ok := resets[k.card]; ok && !k.at.After(reset) {
			continue
		}
		out[k.card] = append(out[k.card], Review{TS: k.at, Grade: k.grade, DurationMs: k.ms})
	}
	return out, nil
}

// loadBook reads the entries (with the caller's overlay) and sentences of
// a chunk of cards, the meanings in glossLang (Exportable).
func loadBook(ctx context.Context, db *sql.DB, userID int64, cards []rows.Card, dicts map[int64]Dictionary, packs map[string]sentences.PackInfo, glossLang string) (Book, error) {
	b := Book{Entries: map[int64]Entry{}, Sentences: map[int64]Sentence{}, EntrySentences: map[int64][]Sentence{}}
	var ids []int64
	seen := map[int64]bool{}
	for _, c := range cards {
		if !seen[c.EntryID] {
			seen[c.EntryID] = true
			ids = append(ids, c.EntryID)
		}
	}
	es, err := lexicon.Store{DB: db}.GetMany(ctx, ids)
	if err != nil {
		return Book{}, err
	}
	own, err := overlays(ctx, db, userID, ids)
	if err != nil {
		return Book{}, err
	}
	for _, e := range es {
		o := own[e.ID]
		b.Entries[e.ID] = Exportable(e, dicts, o.written, o.readings, glossLang)
	}
	clozeDone := map[int64]bool{}
	for _, c := range cards {
		switch {
		case (c.Kind == "sentence" || c.Kind == "read") && c.SentenceID != nil:
			if _, ok := b.Sentences[*c.SentenceID]; ok {
				continue
			}
			s, err := sentences.Get(ctx, db, *c.SentenceID, userID)
			if errors.Is(err, sentences.ErrSentenceNotFound) {
				continue
			}
			if err != nil {
				return Book{}, err
			}
			b.Sentences[s.ID] = sentenceOf(s, packs)
		case c.Kind == "cloze" && !clozeDone[c.EntryID]:
			clozeDone[c.EntryID] = true
			list, err := sentences.ForEntry(ctx, db, c.EntryID, userID)
			if err != nil {
				return Book{}, err
			}
			for _, s := range list {
				b.EntrySentences[c.EntryID] = append(b.EntrySentences[c.EntryID], sentenceOf(s, packs))
			}
		}
	}
	return b, nil
}

type overlay struct {
	written  *string
	readings []string
}

// overlays reads the caller's own written forms and readings of entries
// (the overlay; overlay.Apply's rule), one query per 500 ids.
func overlays(ctx context.Context, db *sql.DB, userID int64, ids []int64) (map[int64]overlay, error) {
	out := map[int64]overlay{}
	for start := 0; start < len(ids); start += 500 {
		part := ids[start:min(start+500, len(ids))]
		args := []any{userID}
		for _, id := range part {
			args = append(args, id)
		}
		rs, err := db.QueryContext(ctx, `SELECT entry_id, written, readings FROM user_edits
			WHERE user_id = ? AND entry_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(part)), ",")+`)`, args...)
		if err != nil {
			return nil, fmt.Errorf("deckexport: overlays: %w", err)
		}
		for rs.Next() {
			var id int64
			var written, readings sql.NullString
			if err := rs.Scan(&id, &written, &readings); err != nil {
				rs.Close()
				return nil, fmt.Errorf("deckexport: overlays: %w", err)
			}
			var o overlay
			if written.Valid {
				w := written.String
				o.written = &w
			}
			if readings.Valid {
				var rs []model.Reading
				if json.Unmarshal([]byte(readings.String), &rs) == nil {
					o.readings = []string{}
					for _, r := range rs {
						o.readings = append(o.readings, r.Value)
					}
				}
			}
			out[id] = o
		}
		err = rs.Err()
		rs.Close()
		if err != nil {
			return nil, fmt.Errorf("deckexport: overlays: %w", err)
		}
	}
	return out, nil
}

func sentenceOf(s model.Sentence, packs map[string]sentences.PackInfo) Sentence {
	return Sentence{ID: s.ID, EntryID: s.EntryID, Text: s.Hanzi, Translation: s.Translation, Credit: CreditLine(s, packs)}
}

// CreditLine is the source line of a sentence: a pack sentence names its
// author (Tatoeba: the sentence and translation ids and owners) and the
// pack's licence; the learner's own sentences need none.
func CreditLine(s model.Sentence, packs map[string]sentences.PackInfo) string {
	if s.UserID != nil {
		return ""
	}
	p, known := packs[s.SourcePack]
	licence := ""
	if known && p.License != "" {
		licence = " (" + p.License + ")"
	}
	if c := s.Credit; c != nil && c.Source != "" {
		line := fmt.Sprintf("%s #%d by %s", c.Source, c.ID, c.Owner)
		if c.TranslationID != 0 && s.Translation != "" {
			line += fmt.Sprintf(", translation #%d by %s", c.TranslationID, c.TranslationOwner)
		}
		return line + licence
	}
	if known && p.Name != "" {
		return p.Name + licence
	}
	return s.SourcePack
}
