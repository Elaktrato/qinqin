package shareddecks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"qinqin/internal/lexicon"
	"qinqin/internal/starter"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// Resolved is a word of a deck and the entry this server resolves it to
// (EntryID 0: no dictionary here has it; the import skips it).
type Resolved struct {
	Word
	EntryID int64
	// Character: the entry is a character entry (a single hanzi no
	// dictionary lists as a word).
	Character bool
}

// Resolve resolves the words of a deck in language, in order, by the
// starter-set rule (starter.Resolver: the written form and reading, a kana
// row the kana-only word first, a single character its character entry).
// An entry an earlier word already took resolves to nothing, so a deck
// never holds one entry twice.
func Resolve(ctx context.Context, r starter.Resolver, language string, words []Word) ([]Resolved, error) {
	taken := map[int64]bool{}
	out := make([]Resolved, 0, len(words))
	for _, w := range words {
		res := Resolved{Word: w}
		id, err := r.BestWordReadingID(ctx, language, w.Written, w.Reading)
		character := false
		if errors.Is(err, lexicon.ErrNotFound) && utf8.RuneCountInString(w.Written) == 1 {
			id, err = r.BestCharacterID(ctx, language, w.Written)
			character = err == nil
		}
		switch {
		case errors.Is(err, lexicon.ErrNotFound):
		case err != nil:
			return nil, fmt.Errorf("resolve %q: %w", w.Written, err)
		case !taken[id]:
			taken[id] = true
			res.EntryID, res.Character = id, character
		}
		out = append(out, res)
	}
	return out, nil
}

// ErrNoDeck is a deck id that is not a live deck of the workspace.
var ErrNoDeck = errors.New("shareddecks: no such deck")

// generalDeck is the system deck every workspace has (cards/README.md).
const generalDeck = "general"

// Snapshot reads what publishing deck deckID of the user's workspace
// shares: the words of its live vocab cards in the order they were added
// (the card's written snapshot, else the entry's first form; the card's
// pinned reading, else the entry's first reading; a local dictionary's
// headword gives its written form only), each once, and the deck's opt-in
// card kinds. ErrNoDeck when the deck is not a live deck of the workspace.
func Snapshot(ctx context.Context, db *sql.DB, userID, workspaceID int64, deckID string) ([]Word, []string, error) {
	if deckID != generalDeck {
		if _, ok, err := study.Get(ctx, db, userID, workspaceID, rows.Decks, deckID); err != nil {
			return nil, nil, err
		} else if !ok {
			return nil, nil, ErrNoDeck
		}
	}
	cards, err := study.ListCards(ctx, db, userID, workspaceID)
	if err != nil {
		return nil, nil, err
	}
	vocab := []rows.Card{}
	for _, c := range cards {
		if c.Kind == "vocab" && slices.Contains(c.DeckIDs, deckID) {
			vocab = append(vocab, c)
		}
	}
	slices.SortStableFunc(vocab, func(a, b rows.Card) int {
		if c := strings.Compare(a.CreatedAt, b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	ids := make([]int64, 0, len(vocab))
	for _, c := range vocab {
		ids = append(ids, c.EntryID)
	}
	entries := map[int64]lexicon.Entry{}
	store := lexicon.Store{DB: db}
	for start := 0; start < len(ids); start += 500 {
		es, err := store.GetMany(ctx, ids[start:min(start+500, len(ids))])
		if err != nil {
			return nil, nil, err
		}
		for _, e := range es {
			entries[e.ID] = e
		}
	}
	words := make([]Word, 0, len(vocab))
	seen := map[Word]bool{}
	for _, c := range vocab {
		e, known := entries[c.EntryID]
		local := strings.HasPrefix(e.Key, lexicon.LocalKeyPrefix)
		w := Word{}
		if c.Written != nil {
			w.Written = strings.TrimSpace(*c.Written)
		}
		if w.Written == "" && known && len(e.Forms) > 0 {
			w.Written = e.Forms[0].Text
		}
		w.Reading = pinnedReading(c.Extra)
		if w.Reading == "" && known && !local && len(e.Readings) > 0 {
			w.Reading = e.Readings[0].Value
		}
		if local {
			w.Reading = ""
		}
		if w.Written == "" || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
	}
	var cardTypes []string
	if r, ok, err := study.Get(ctx, db, userID, workspaceID, rows.DeckSettings, deckID); err != nil {
		return nil, nil, err
	} else if ok {
		cardTypes = r.(*rows.DeckSettingsRow).CardTypes
	}
	return words, CleanCardTypes(cardTypes), nil
}

// pinnedReading is a card's `extra.reading` ("" without one).
func pinnedReading(extra json.RawMessage) string {
	var x struct {
		Reading any `json:"reading"`
	}
	if json.Unmarshal(extra, &x) != nil {
		return ""
	}
	s, _ := x.Reading.(string)
	return strings.TrimSpace(s)
}
