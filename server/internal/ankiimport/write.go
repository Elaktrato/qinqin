package ankiimport

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/events"
	"qinqin/internal/model"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
	"qinqin/internal/writehold"
)

// GeneralDeckID is the system deck every workspace has (no deck row).
const GeneralDeckID = "general"

// EventDevice is the device an imported review names.
const EventDevice = "anki"

// eventChunk is how many events one transaction appends.
const eventChunk = 2000

// beforeCommit, when set, runs after the rows are written and before they
// commit (tests run a sync pull there).
var beforeCommit func()

// DeckID is the id of the qinqin deck an Anki deck name becomes: the same
// name finds the same deck on a re-import, even renamed in qinqin.
func DeckID(name string) string {
	sum := sha256.Sum256([]byte("qinqin-anki-deck\x00" + name))
	return "d-anki-" + hex.EncodeToString(sum[:8])
}

// Result is what an import wrote (docs/contracts/anki-import/README.md).
type Result struct {
	DecksCreated    int `json:"decksCreated"`
	CardsCreated    int `json:"cardsCreated"`
	CardsJoined     int `json:"cardsJoined"`
	CardsAlready    int `json:"cardsAlready"`
	CardsUnreadable int `json:"cardsUnreadable"`
	ReviewsAdded    int `json:"reviewsAdded"`
	ReviewsKnown    int `json:"reviewsKnown"`
	Unmatched       int `json:"unmatched"`
	OtherCards      int `json:"otherCards"`
	WithoutHistory  int `json:"withoutHistory"`
	Media           int `json:"media"`
}

// Write applies plan p for o.UserID in o.WorkspaceID (the caller checked
// that the workspace and o.Deck are the learner's): deck rows, deck
// settings and cards in one transaction through the study store (stamped
// and pulled like the learner's own edits), then the review events in
// chunks (ids from EventID, so a retry or re-import stores nothing twice).
// The import holds its start in writehold until it returns, so a pull that
// runs meanwhile never hands out a cursor past rows not yet committed.
func Write(ctx context.Context, db *sql.DB, p *Plan, o Options) (Result, error) {
	res := Result{Unmatched: p.Counts.Unmatched, OtherCards: p.Counts.OtherCards, WithoutHistory: p.Counts.WithoutHistory,
		Media: p.Counts.Media}
	// A large import writes for longer than a pull's cursor margin: while it
	// runs, pulls keep their cursors before its first stamp (#806).
	defer writehold.Begin(db, o.UserID, time.Now())()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	ws := o.WorkspaceID
	live, err := study.ListCards(ctx, tx, o.UserID, ws)
	if err != nil {
		return res, err
	}
	byKey := map[string][]rows.Card{}
	for _, c := range live {
		k := c.Kind + ":" + strconv.FormatInt(c.EntryID, 10)
		byKey[k] = append(byKey[k], c)
	}
	// The target deck of every planned card, and the opt-in kinds per deck.
	deckOf := func(pc *Planned) string {
		if o.Deck != "" {
			return o.Deck
		}
		return DeckID(pc.Deck)
	}
	names := map[string]string{}
	optIn := map[string][]string{}
	var order []string
	for _, pc := range p.Cards {
		id := deckOf(pc)
		if _, seen := names[id]; !seen {
			names[id] = pc.Deck
			order = append(order, id)
		}
		if slices.Contains(rows.OptInKinds, pc.Kind) && !slices.Contains(optIn[id], pc.Kind) {
			optIn[id] = append(optIn[id], pc.Kind)
		}
	}
	now := o.Now.UTC()
	apply := func(r rows.Row) (study.Outcome, error) { return study.ApplyOutcome(ctx, tx, o.UserID, r, now, false) }
	for _, id := range order {
		if o.Deck == "" {
			created, err := ensureDeck(ctx, tx, o.UserID, ws, id, names[id], now, apply)
			if err != nil {
				return res, err
			}
			if created {
				res.DecksCreated++
			}
		}
		if len(optIn[id]) > 0 {
			if err := ensureKinds(ctx, tx, o.UserID, ws, id, optIn[id], apply); err != nil {
				return res, err
			}
		}
	}
	cardIDs := make([]string, len(p.Cards)) // "" for a card left alone
	for i, pc := range p.Cards {
		deck := deckOf(pc)
		if existing := byKey[pc.Key()]; len(existing) > 0 {
			id := existing[0].ID
			joined := false
			for _, c := range existing {
				if c.ID == canonicalID(pc) {
					id = c.ID
				}
				if slices.Contains(c.DeckIDs, deck) {
					continue
				}
				c.DeckIDs = append(slices.Clone(c.DeckIDs), deck)
				out, err := apply(&c)
				if err != nil {
					return res, err
				}
				joined = joined || out == study.Applied
			}
			if joined {
				res.CardsJoined++
			} else {
				res.CardsAlready++
			}
			cardIDs[i] = id
			continue
		}
		id := canonicalID(pc)
		if _, _, err := study.Load(ctx, tx, o.UserID, ws, rows.Cards, id); errors.Is(err, study.ErrUnreadableStored) {
			res.CardsUnreadable++ // a row this version cannot read is never overwritten
			continue
		} else if err != nil {
			return res, err
		}
		c := newCard(pc, id, deck, optIn[deck], ws, now)
		if _, err := apply(c); err != nil {
			return res, fmt.Errorf("anki import: card %s: %w", id, err)
		}
		res.CardsCreated++
		cardIDs[i] = id
	}
	if beforeCommit != nil {
		beforeCommit()
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	known, err := reviewSeconds(ctx, db, o.UserID, ws)
	if err != nil {
		return res, err
	}
	var batch []model.StudyEvent
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		accepted, dup, err := events.Append(ctx, db, batch)
		res.ReviewsAdded += accepted
		res.ReviewsKnown += dup
		batch = batch[:0]
		return err
	}
	for i, pc := range p.Cards {
		id := cardIDs[i]
		if id == "" {
			continue
		}
		for _, rv := range pc.Reviews {
			second := rv.At.UTC().Truncate(time.Second).Format(time.RFC3339)
			if known[id][second] {
				res.ReviewsKnown++ // the same review (a round trip through qinqin's export)
				continue
			}
			batch = append(batch, model.StudyEvent{ID: rv.EventID, UserID: o.UserID, WorkspaceID: ws, Device: EventDevice,
				TS: rv.At, Type: "review", Payload: reviewPayload(id, pc.Kind, rv)})
			if len(batch) == eventChunk {
				if err := flush(); err != nil {
					return res, err
				}
			}
		}
	}
	return res, flush()
}

func canonicalID(pc *Planned) string { return "c-" + pc.Kind + "-" + strconv.FormatInt(pc.EntryID, 10) }

// ensureDeck writes the deck row unless a live one exists (its name is the
// learner's) or the stored row cannot be read; a tombstone is revived.
func ensureDeck(ctx context.Context, q dbx.Execer, user, ws int64, id, name string, now time.Time,
	apply func(rows.Row) (study.Outcome, error)) (bool, error) {
	r, ok, err := study.Load(ctx, q, user, ws, rows.Decks, id)
	if errors.Is(err, study.ErrUnreadableStored) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if ok && r.M().DeletedAt == nil {
		return false, nil
	}
	d := &rows.Deck{ID: id, Name: name, CreatedAt: stampMs(now), Extra: json.RawMessage(`{}`)}
	d.WorkspaceID = ws
	if ok {
		d.Extra = r.(*rows.Deck).Extra
	}
	o, err := apply(d)
	return o == study.Applied, err
}

// ensureKinds adds kinds to the deck's settings (never removes one).
func ensureKinds(ctx context.Context, q dbx.Execer, user, ws int64, deck string, kinds []string,
	apply func(rows.Row) (study.Outcome, error)) error {
	r, ok, err := study.Load(ctx, q, user, ws, rows.DeckSettings, deck)
	if errors.Is(err, study.ErrUnreadableStored) {
		return nil
	}
	if err != nil {
		return err
	}
	s := &rows.DeckSettingsRow{DeckID: deck, CardTypes: []string{}, Extra: json.RawMessage(`{}`)}
	if ok && r.M().DeletedAt == nil {
		s = r.(*rows.DeckSettingsRow)
	}
	s.WorkspaceID = ws
	changed := false
	for _, k := range kinds {
		if !slices.Contains(s.CardTypes, k) {
			s.CardTypes = append(slices.Clone(s.CardTypes), k)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	_, err = apply(s)
	return err
}

func newCard(pc *Planned, id, deck string, deckKinds []string, ws int64, now time.Time) *rows.Card {
	extra := map[string]any{}
	if len(pc.Tags) > 0 {
		extra["tags"] = pc.Tags
	}
	if pc.Suspended {
		extra["suspended"] = map[string]string{"at": now.Format(time.RFC3339), "reason": "manual"}
	}
	if pc.Reset != nil {
		extra["reset"] = map[string]string{"at": stampMs(*pc.Reset)}
	}
	raw, _ := json.Marshal(extra)
	written := pc.Written
	c := &rows.Card{ID: id, Kind: pc.Kind, EntryID: pc.EntryID, Written: &written, DeckIDs: []string{deck},
		CreatedAt: stampMs(pc.CreatedAt), SkipKinds: []string{}, Extra: raw}
	if pc.Character {
		k := "character"
		c.EntryKind = &k
	}
	if pc.Kind == "vocab" {
		for _, k := range deckKinds {
			if !slices.Contains(pc.NoteKinds, k) {
				c.SkipKinds = append(c.SkipKinds, k)
			}
		}
	}
	c.WorkspaceID = ws
	return c
}

// reviewPayload is a review event's payload (events/review-parse.json):
// {cardId, mode, grade, meta?: {durationMs}}.
func reviewPayload(cardID, kind string, rv PlannedReview) json.RawMessage {
	type meta struct {
		DurationMs int `json:"durationMs"`
	}
	p := struct {
		CardID string `json:"cardId"`
		Mode   string `json:"mode"`
		Grade  int    `json:"grade"`
		Meta   *meta  `json:"meta,omitempty"`
	}{CardID: cardID, Mode: kind, Grade: rv.Grade}
	if rv.DurationMs > 0 {
		p.Meta = &meta{DurationMs: rv.DurationMs}
	}
	raw, _ := json.Marshal(p)
	return raw
}

// reviewSeconds are the whole seconds of the stored review events of the
// workspace, by card id.
func reviewSeconds(ctx context.Context, db *sql.DB, user, ws int64) (map[string]map[string]bool, error) {
	rs, err := db.QueryContext(ctx, `SELECT ts, payload FROM study_events WHERE user_id = ? AND workspace_id = ? AND type = 'review'`, user, ws)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := map[string]map[string]bool{}
	for rs.Next() {
		var ts, payload string
		if err := rs.Scan(&ts, &payload); err != nil {
			return nil, err
		}
		var p struct {
			CardID string `json:"cardId"`
		}
		if json.Unmarshal([]byte(payload), &p) != nil || p.CardID == "" {
			continue
		}
		if out[p.CardID] == nil {
			out[p.CardID] = map[string]bool{}
		}
		out[p.CardID][ts] = true
	}
	return out, rs.Err()
}
