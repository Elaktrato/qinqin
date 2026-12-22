// Package activityfeed is the group activity feed (#335,
// docs/contracts/activity-feed/): a person's milestones, shown to the
// members of the groups they share with, opt-in per kind (all off). Items
// are never stored: they are read on request from the person's seen
// milestone rows (docs/contracts/milestones/, `milestone:<id>` keyed rows)
// and published shared decks (#142). One reaction (the clap) per person
// and item, no comments.
package activityfeed

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

// The kinds a person shares, each its own switch.
const (
	KindStreak  = "streak"
	KindUnit    = "unit"
	KindSection = "section"
	KindLevel   = "level"
	KindDeck    = "deck"
)

// Kinds are the kinds in display order.
var Kinds = []string{KindStreak, KindUnit, KindSection, KindLevel, KindDeck}

const (
	// WindowDays: items of the last 30 days (by the server's date) show.
	WindowDays = 30
	// MinStreak: shorter streaks are never shared.
	MinStreak = 7
	// MaxItems caps one feed answer.
	MaxItems = 100
	// MaxItemID caps an item id in a reaction.
	MaxItemID = 300
)

// Feed errors: ErrNotFound for an item or group the user may not see,
// ErrInput for a request the contract refuses.
var (
	ErrNotFound = errors.New("activityfeed: not found")
	ErrInput    = errors.New("activityfeed: invalid input")
)

// KindSet is one switch per kind.
type KindSet struct {
	Streak  bool `json:"streak"`
	Unit    bool `json:"unit"`
	Section bool `json:"section"`
	Level   bool `json:"level"`
	Deck    bool `json:"deck"`
}

// On reports whether kind is switched on.
func (k KindSet) On(kind string) bool {
	switch kind {
	case KindStreak:
		return k.Streak
	case KindUnit:
		return k.Unit
	case KindSection:
		return k.Section
	case KindLevel:
		return k.Level
	case KindDeck:
		return k.Deck
	}
	return false
}

// Sharing is what a person shares and with which groups.
type Sharing struct {
	Kinds  KindSet `json:"kinds"`
	Groups []int64 `json:"groups"`
}

// DeckRef names a shared deck.
type DeckRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Item is one milestone in a feed. Every member is always present (null
// where the kind has none).
type Item struct {
	ID        string            `json:"id"`
	UserID    int64             `json:"userId"`
	Username  string            `json:"username"`
	Kind      string            `json:"kind"`
	Day       string            `json:"day"`
	Language  string            `json:"language"`
	Streak    *int              `json:"streak"`
	Course    map[string]string `json:"course"`
	Part      map[string]string `json:"part"`
	Level     *string           `json:"level"`
	Scheme    *string           `json:"scheme"`
	Deck      *DeckRef          `json:"deck"`
	Reactions int               `json:"reactions"`
	Reacted   bool              `json:"reacted"`
}

// Store reads and writes the feed's tables.
type Store struct {
	DB  *sql.DB
	Now func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// ForgetMemberSQL drops a group from a member's sharing when they leave or
// are removed (?1 group, ?2 user).
const ForgetMemberSQL = `DELETE FROM activity_groups WHERE group_id = ?1 AND user_id = ?2`

// ForgetGroupSQL drops a deleted group from everyone's sharing (?1 group).
const ForgetGroupSQL = `DELETE FROM activity_groups WHERE group_id = ?1`

// Sharing is userID's switches (all off without a row).
func (s *Store) Sharing(ctx context.Context, userID int64) (Sharing, error) {
	out := Sharing{Groups: []int64{}}
	err := s.DB.QueryRowContext(ctx, `SELECT streak, unit, section, level, deck FROM activity_sharing WHERE user_id = ?`, userID).
		Scan(&out.Kinds.Streak, &out.Kinds.Unit, &out.Kinds.Section, &out.Kinds.Level, &out.Kinds.Deck)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, fmt.Errorf("activityfeed: sharing: %w", err)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT group_id FROM activity_groups WHERE user_id = ? ORDER BY group_id`, userID)
	if err != nil {
		return out, fmt.Errorf("activityfeed: sharing groups: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var g int64
		if err := rows.Scan(&g); err != nil {
			return out, err
		}
		out.Groups = append(out.Groups, g)
	}
	return out, rows.Err()
}

// SetSharing replaces userID's switches; every group must be one of their
// active memberships (else ErrInput).
func (s *Store) SetSharing(ctx context.Context, userID int64, in Sharing) (Sharing, error) {
	groups := slices.Clone(in.Groups)
	slices.Sort(groups)
	groups = slices.Compact(groups)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Sharing{}, err
	}
	defer tx.Rollback()
	for _, g := range groups {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'active'`, g, userID).Scan(&n); err != nil {
			return Sharing{}, err
		}
		if n == 0 {
			return Sharing{}, fmt.Errorf("%w: not a member of group %d", ErrInput, g)
		}
	}
	stamp := s.now().Format(time.RFC3339)
	k := in.Kinds
	if _, err := tx.ExecContext(ctx, `INSERT INTO activity_sharing (user_id, streak, unit, section, level, deck, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET streak = excluded.streak, unit = excluded.unit, section = excluded.section,
		level = excluded.level, deck = excluded.deck, updated_at = excluded.updated_at`,
		userID, k.Streak, k.Unit, k.Section, k.Level, k.Deck, stamp); err != nil {
		return Sharing{}, fmt.Errorf("activityfeed: save sharing: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity_groups WHERE user_id = ?`, userID); err != nil {
		return Sharing{}, err
	}
	for _, g := range groups {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity_groups (user_id, group_id, created_at) VALUES (?, ?, ?)`, userID, g, stamp); err != nil {
			return Sharing{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Sharing{}, err
	}
	return Sharing{Kinds: k, Groups: append([]int64{}, groups...)}, nil
}

// author is a member who shares with a group.
type author struct {
	id       int64
	username string
	kinds    KindSet
}

// sharers are the active members of groupID who share with it.
func (s *Store) sharers(ctx context.Context, groupID int64, only *int64) ([]author, error) {
	q := `SELECT a.user_id, u.username, COALESCE(sh.streak, 0), COALESCE(sh.unit, 0), COALESCE(sh.section, 0), COALESCE(sh.level, 0), COALESCE(sh.deck, 0)
		FROM activity_groups a
		JOIN group_members m ON m.group_id = a.group_id AND m.user_id = a.user_id AND m.status = 'active'
		JOIN users u ON u.id = a.user_id
		LEFT JOIN activity_sharing sh ON sh.user_id = a.user_id
		WHERE a.group_id = ?`
	args := []any{groupID}
	if only != nil {
		q += ` AND a.user_id = ?`
		args = append(args, *only)
	}
	rows, err := s.DB.QueryContext(ctx, q+` ORDER BY a.user_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("activityfeed: sharers: %w", err)
	}
	defer rows.Close()
	var out []author
	for rows.Next() {
		var a author
		k := &a.kinds
		if err := rows.Scan(&a.id, &a.username, &k.Streak, &k.Unit, &k.Section, &k.Level, &k.Deck); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Feed is groupID's feed for viewer: the items of every active member who
// shares with the group and whom keep allows (reach: blocks, permissions),
// newest day first, at most MaxItems. The caller checked that viewer is an
// active member.
func (s *Store) Feed(ctx context.Context, viewer, groupID int64, keep func(int64) bool) ([]Item, error) {
	authors, err := s.sharers(ctx, groupID, nil)
	if err != nil {
		return nil, err
	}
	r := s.newResolver()
	var all []Item
	for _, a := range authors {
		if !keep(a.id) {
			continue
		}
		items, err := s.itemsOf(ctx, r, a, groupID)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
	}
	sortItems(all)
	if len(all) > MaxItems {
		all = all[:MaxItems]
	}
	return all, s.reactions(ctx, viewer, all)
}

// Preview is every item of userID's, of every kind, as groupID would see it
// (whatever is switched on): the web shows the ones of the switched-on
// kinds, so the preview follows the switches before they are saved.
func (s *Store) Preview(ctx context.Context, userID, groupID int64) ([]Item, error) {
	var name string
	if err := s.DB.QueryRowContext(ctx, `SELECT username FROM users WHERE id = ?`, userID).Scan(&name); err != nil {
		return nil, fmt.Errorf("activityfeed: preview: %w", err)
	}
	all := KindSet{Streak: true, Unit: true, Section: true, Level: true, Deck: true}
	items, err := s.itemsOf(ctx, s.newResolver(), author{id: userID, username: name, kinds: all}, groupID)
	if err != nil {
		return nil, err
	}
	sortItems(items)
	if len(items) > MaxItems {
		items = items[:MaxItems]
	}
	return items, s.reactions(ctx, userID, items)
}

// React sets viewer's reaction on authorID's item as seen in groupID: the
// item must be in authorID's shared items of the group (else ErrNotFound);
// one's own item is ErrInput. It answers the count and viewer's reaction.
func (s *Store) React(ctx context.Context, viewer, groupID, authorID int64, itemID string, on bool) (int, bool, error) {
	if viewer == authorID {
		return 0, false, fmt.Errorf("%w: not on one's own item", ErrInput)
	}
	if itemID == "" || len(itemID) > MaxItemID {
		return 0, false, ErrNotFound
	}
	authors, err := s.sharers(ctx, groupID, &authorID)
	if err != nil {
		return 0, false, err
	}
	if len(authors) == 0 {
		return 0, false, ErrNotFound
	}
	items, err := s.itemsOf(ctx, s.newResolver(), authors[0], groupID)
	if err != nil {
		return 0, false, err
	}
	if !slices.ContainsFunc(items, func(it Item) bool { return it.ID == itemID }) {
		return 0, false, ErrNotFound
	}
	if on {
		_, err = s.DB.ExecContext(ctx, `INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING`,
			authorID, itemID, viewer, s.now().Format(time.RFC3339))
	} else {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM activity_reactions WHERE target_id = ? AND item_id = ? AND user_id = ?`, authorID, itemID, viewer)
	}
	if err != nil {
		return 0, false, fmt.Errorf("activityfeed: react: %w", err)
	}
	it := []Item{{ID: itemID, UserID: authorID}}
	if err := s.reactions(ctx, viewer, it); err != nil {
		return 0, false, err
	}
	return it[0].Reactions, it[0].Reacted, nil
}

func (s *Store) reactions(ctx context.Context, viewer int64, items []Item) error {
	for i := range items {
		var n, mine int
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(user_id = ?), 0) FROM activity_reactions WHERE target_id = ? AND item_id = ?`,
			viewer, items[i].UserID, items[i].ID).Scan(&n, &mine); err != nil {
			return fmt.Errorf("activityfeed: reactions: %w", err)
		}
		items[i].Reactions, items[i].Reacted = n, mine > 0
	}
	return nil
}

func sortItems(items []Item) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Day != b.Day {
			return a.Day > b.Day
		}
		if la, lb := strings.ToLower(a.Username), strings.ToLower(b.Username); la != lb {
			return la < lb
		}
		return a.ID < b.ID
	})
}

// window is the first and last day shown.
func (s *Store) window() (string, string) {
	today := s.now()
	return today.AddDate(0, 0, -(WindowDays - 1)).Format(time.DateOnly), today.AddDate(0, 0, 1).Format(time.DateOnly)
}

// itemsOf is a's items of the switched-on kinds as groupID sees them.
func (s *Store) itemsOf(ctx context.Context, r *resolver, a author, groupID int64) ([]Item, error) {
	from, to := s.window()
	var out []Item
	if a.kinds.Streak || a.kinds.Unit || a.kinds.Section || a.kinds.Level {
		rows, err := s.DB.QueryContext(ctx, `SELECT k.workspace_id, w.language, k.key, k.data FROM keyed_rows k JOIN workspaces w ON w.id = k.workspace_id
			WHERE k.user_id = ? AND k.key LIKE 'milestone:%' AND k.deleted_at IS NULL ORDER BY k.workspace_id, k.key`, a.id)
		if err != nil {
			return nil, fmt.Errorf("activityfeed: milestones: %w", err)
		}
		type seen struct {
			ws           int64
			language, id string
			day          string
		}
		var list []seen
		for rows.Next() {
			var sn seen
			var key, data string
			if err := rows.Scan(&sn.ws, &sn.language, &key, &data); err != nil {
				rows.Close()
				return nil, err
			}
			var d struct {
				ReachedDay string `json:"reachedDay"`
			}
			if json.Unmarshal([]byte(data), &d) != nil {
				continue
			}
			if _, err := time.Parse(time.DateOnly, d.ReachedDay); err != nil || d.ReachedDay < from || d.ReachedDay > to {
				continue
			}
			sn.id, sn.day = strings.TrimPrefix(key, "milestone:"), d.ReachedDay
			list = append(list, sn)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		for _, sn := range list {
			it, ok, err := r.milestone(ctx, sn.id)
			if err != nil {
				return nil, err
			}
			if !ok || !a.kinds.On(it.Kind) {
				continue
			}
			it.ID = "m:" + strconv.FormatInt(sn.ws, 10) + ":" + sn.id
			it.UserID, it.Username, it.Day, it.Language = a.id, a.username, sn.day, sn.language
			out = append(out, it)
		}
	}
	if a.kinds.Deck {
		rows, err := s.DB.QueryContext(ctx, `SELECT d.id, d.name, d.language, d.created_at FROM shared_decks d
			WHERE d.user_id = ? AND d.status = 'published' AND (d.group_id IS NULL OR d.group_id = ?)
			AND NOT EXISTS (SELECT 1 FROM hidden_content h WHERE h.content_kind = 'deck' AND h.content_id = d.id) ORDER BY d.id`, a.id, groupID)
		if err != nil {
			return nil, fmt.Errorf("activityfeed: decks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var d DeckRef
			var language, created string
			if err := rows.Scan(&d.ID, &d.Name, &language, &created); err != nil {
				return nil, err
			}
			if len(created) < 10 || created[:10] < from || created[:10] > to {
				continue
			}
			deck := d
			out = append(out, Item{ID: "deck:" + strconv.FormatInt(d.ID, 10), UserID: a.id, Username: a.username, Kind: KindDeck,
				Day: created[:10], Language: language, Deck: &deck})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// LevelDeckID is the decks contract's ownedLevelDeckId (pinned by
// docs/contracts/decks/system-deck-ids.json): the id a level-complete
// milestone names.
func LevelDeckID(packID, level string) string {
	slug := []rune(strings.ToLower(norm.NFC.String(packID)))
	for i, c := range slug {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			slug[i] = '-'
		}
	}
	h := uint32(0x811c9dc5)
	for _, b := range []byte(norm.NFC.String(packID + "\x00" + level)) {
		h ^= uint32(b)
		h *= 0x01000193
	}
	return fmt.Sprintf("d-lvl-%s-%08x", string(slug), h)
}
