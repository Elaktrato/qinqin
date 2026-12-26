package freq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"qinqin/internal/lexicon"
)

// Resolver resolves a word as a list gives it (written form, optional
// reading) to one word entry id; lexicon.Store implements it.
type Resolver interface {
	BestWordReadingID(ctx context.Context, language, form, reading string) (int64, error)
}

// StarterResolver is the resolution of starter decks: a kana row (no
// reading, or the reading equal to the term, the term written only in
// hiragana, katakana and the prolonged mark) first takes the kana-only
// word with a priority (lexicon.Store.KanaOnlyWordID), then, like every
// other row, the level-word rule (BestWordReadingID). Without the first
// step の, で resolve to the usually-kana 乃, 出 and the particles never
// appear; levels keep the level-word rule unchanged.
type StarterResolver struct{ Lexicon lexicon.Store }

// BestWordReadingID implements Resolver.
func (r StarterResolver) BestWordReadingID(ctx context.Context, language, form, reading string) (int64, error) {
	if (reading == "" || reading == form) && lexicon.AllKana(form) {
		id, err := r.Lexicon.KanaOnlyWordID(ctx, language, form)
		if !errors.Is(err, lexicon.ErrNotFound) {
			return id, err
		}
	}
	return r.Lexicon.BestWordReadingID(ctx, language, form, reading)
}

// TopEntry is one word of a starter deck: the entry, the rank of the
// pack row that took it and that row's term (how the list writes it).
type TopEntry struct {
	EntryID int64
	Rank    int
	Term    string
	row     int // position of that row in the rank walk, 0-based
}

// Written is the form a starter deck word is shown and snapshotted as:
// the entry's display form with the row's term as the list form, so a
// kana row shows its kana (contract: frequency/display-form.json).
func Written(e lexicon.Entry, t TopEntry) string { return e.DisplayForm(t.Term) }

// rowCap is how many pack rows a deck of size entries walks at most.
func rowCap(size int) int { return 4 * size }

// untaughtVarieties are the values of the entry attr variety that mark a
// word or spelling of a variety the language does not teach: BR (Brazilian
// only) and pre1990 (a spelling from before the 1990 agreement), the
// Portuguese dictionary's (Portuguese plan §4 and ruling 8.7; #737), and US
// (an English word or spelling of North America only: English teaches
// British English), regional (the Romance packs' word of a region only,
// such as Tuscan babbo; Italian teaches the Italian of Italy, French the
// French of France) and old (a spelling or form no longer used, such as
// giuoco for gioco). The attr is generic: any language's dictionary may
// mark a word so.
var untaughtVarieties = []string{"BR", "pre1990", "US", "regional", "old"}

const varietyQuery = `SELECT COALESCE(json_extract(attrs, '$.variety'), '') FROM entries WHERE id = ?`

// twinResolver is a Resolver that can also find a word entry of a taught
// variety (lexicon.Store.TaughtWordID).
type twinResolver interface {
	TaughtWordID(ctx context.Context, language, form, reading string, untaught []string) (int64, error)
}

// TaughtWordID is the lexicon's TaughtWordID.
func (r StarterResolver) TaughtWordID(ctx context.Context, language, form, reading string, untaught []string) (int64, error) {
	return r.Lexicon.TaughtWordID(ctx, language, form, reading, untaught)
}

// taughtTwin is another word entry of the row that is of a taught variety,
// 0 when there is none or r cannot tell.
func taughtTwin(ctx context.Context, r Resolver, language, term, reading string) (int64, error) {
	tr, ok := r.(twinResolver)
	if !ok {
		return 0, nil
	}
	id, err := tr.TaughtWordID(ctx, language, term, reading, untaughtVarieties)
	if errors.Is(err, lexicon.ErrNotFound) {
		return 0, nil
	}
	return id, err
}

// taught reports whether the entry is of a variety the language teaches
// (untaughtVarieties).
func (s Store) taught(ctx context.Context, id int64) (bool, error) {
	var v sql.NullString
	err := s.DB.QueryRowContext(ctx, varietyQuery, id).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return !slices.Contains(untaughtVarieties, v.String), nil
}

// Top resolves the pack's first size distinct word entries by rank, then
// row position, stopping after 4*size rows; unresolved rows and entries
// already taken by a better row are skipped, and so is a row whose entry
// is of a variety not taught (untaughtVarieties) unless another word
// entry written so is taught: that one takes the place. A deck can hold fewer than size
// entries. Contract: docs/contracts/frequency/starter-resolution.json and
// starter-variety.json.
func (s Store) Top(ctx context.Context, r Resolver, pack PackInfo, size int) ([]TopEntry, error) {
	if size <= 0 {
		return nil, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT term, reading, rank FROM frequency WHERE pack_id = ?
		ORDER BY rank, rowid LIMIT ?`, pack.ID, rowCap(size))
	if err != nil {
		return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
	}
	type termRow struct {
		term, reading string
		rank          int
	}
	var walk []termRow
	for rows.Next() {
		var tr termRow
		if err := rows.Scan(&tr.term, &tr.reading, &tr.rank); err != nil {
			rows.Close()
			return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
		}
		walk = append(walk, tr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
	}

	language := strings.ToLower(pack.Language)
	taken := map[int64]bool{}
	out := []TopEntry{}
	for i, tr := range walk {
		id, err := r.BestWordReadingID(ctx, language, tr.term, tr.reading)
		if errors.Is(err, lexicon.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
		}
		if taken[id] {
			continue
		}
		taken[id] = true
		if ok, err := s.taught(ctx, id); err != nil {
			return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
		} else if !ok {
			// The best entry is of a variety not taught, but another word entry written so may be taught (when a
			// US slang adjective sorts before the noun of the same spelling).
			if id, err = taughtTwin(ctx, r, language, tr.term, tr.reading); err != nil {
				return nil, fmt.Errorf("top of frequency pack %s: %w", pack.PackID, err)
			}
			if id == 0 || taken[id] {
				continue
			}
			taken[id] = true
		}
		out = append(out, TopEntry{EntryID: id, Rank: tr.rank, Term: tr.term, row: i})
		if len(out) == size {
			break
		}
	}
	return out, nil
}

// MaxTopSize is the largest starter deck; TopCache resolves it once per
// pack content and answers every smaller size from it.
const MaxTopSize = 2000

type topKey struct {
	pack    int64
	hash    string
	lexicon string
}

type topSlot struct {
	done    chan struct{}
	entries []TopEntry
	err     error
}

// TopCache memoises Top(…, MaxTopSize) per (pack id, content hash,
// lexicon version — lexicon.Store.CharactersVersion: a dictionary install
// changes what the rows resolve to) and
// answers a smaller size from it exactly as Top(size) would (the first
// size entries taken within 4*size rows). A re-import with other rows
// or a dictionary change changes the key, so the next Get recomputes; concurrent Gets of one
// key share one computation. The zero value is ready; safe for
// concurrent use.
type TopCache struct {
	mu    sync.Mutex
	slots map[topKey]*topSlot
}

// Get returns the pack's top size entries.
func (c *TopCache) Get(ctx context.Context, s Store, r Resolver, pack PackInfo, lexiconVersion string, size int) ([]TopEntry, error) {
	if size > MaxTopSize {
		return s.Top(ctx, r, pack, size)
	}
	key := topKey{pack.ID, pack.ContentHash, lexiconVersion}
	c.mu.Lock()
	if c.slots == nil {
		c.slots = map[topKey]*topSlot{}
	}
	slot, ok := c.slots[key]
	if !ok {
		for k := range c.slots {
			if k.pack == pack.ID {
				delete(c.slots, k) // an older content of the pack or the lexicon
			}
		}
		slot = &topSlot{done: make(chan struct{})}
		c.slots[key] = slot
		c.mu.Unlock()
		c.compute(ctx, slot, key, func(ctx context.Context) ([]TopEntry, error) {
			return s.Top(ctx, r, pack, MaxTopSize)
		})
	} else {
		c.mu.Unlock()
	}
	select {
	case <-slot.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if slot.err != nil {
		return nil, slot.err
	}
	out := []TopEntry{}
	for _, e := range slot.entries {
		if len(out) == size || e.row >= rowCap(size) {
			break
		}
		out = append(out, e)
	}
	return out, nil
}

// errTopAborted is what waiters of a computation that panicked get.
var errTopAborted = errors.New("starter deck resolution aborted")

// compute fills slot; the computation is shared, so it runs to completion
// even if this caller goes away. Whatever happens — an error or a panic,
// which still reaches this caller — the waiters are released and a failed
// slot is dropped so the next Get computes afresh.
func (c *TopCache) compute(ctx context.Context, slot *topSlot, key topKey, top func(context.Context) ([]TopEntry, error)) {
	slot.err = errTopAborted
	defer func() {
		if slot.err != nil {
			c.mu.Lock()
			if c.slots[key] == slot {
				delete(c.slots, key)
			}
			c.mu.Unlock()
		}
		close(slot.done)
	}()
	slot.entries, slot.err = top(context.WithoutCancel(ctx))
}
