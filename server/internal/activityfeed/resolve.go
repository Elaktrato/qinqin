package activityfeed

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// resolver names milestone ids (docs/contracts/milestones/ "The catalogue")
// from the installed course and level packs, once per pack and request.
type resolver struct {
	db      *sql.DB
	courses map[string]*courseDoc // nil: not installed or unreadable
	levels  map[string]levelName  // level deck id → names; nil until loaded
}

func (s *Store) newResolver() *resolver {
	return &resolver{db: s.DB, courses: map[string]*courseDoc{}}
}

// courseDoc is the part of an installed course.json the titles need (the
// pack was checked on install).
type courseDoc struct {
	Title    map[string]string `json:"title"`
	Sections []struct {
		ID    string            `json:"id"`
		Title map[string]string `json:"title"`
		Units []struct {
			ID    string            `json:"id"`
			Title map[string]string `json:"title"`
		} `json:"units"`
	} `json:"sections"`
}

type levelName struct{ scheme, level string }

func (r *resolver) course(ctx context.Context, id string) (*courseDoc, error) {
	if c, ok := r.courses[id]; ok {
		return c, nil
	}
	var raw string
	err := r.db.QueryRowContext(ctx, `SELECT course_json FROM course_packs WHERE pack_id = ? AND deleted_at IS NULL`, id).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("activityfeed: course: %w", err)
	}
	var c *courseDoc
	if err == nil {
		var doc courseDoc
		if json.Unmarshal([]byte(raw), &doc) == nil && doc.Title != nil {
			c = &doc
		}
	}
	r.courses[id] = c
	return c, nil
}

func (r *resolver) level(ctx context.Context, deckID string) (levelName, bool, error) {
	if r.levels == nil {
		r.levels = map[string]levelName{}
		rows, err := r.db.QueryContext(ctx, `SELECT s.pack_id, s.name, l.name FROM levels l JOIN schemes s ON s.id = l.scheme_id
			WHERE s.deleted_at IS NULL AND l.deleted_at IS NULL`)
		if err != nil {
			return levelName{}, false, fmt.Errorf("activityfeed: levels: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var pack, scheme, lvl string
			if err := rows.Scan(&pack, &scheme, &lvl); err != nil {
				return levelName{}, false, err
			}
			r.levels[LevelDeckID(pack, lvl)] = levelName{scheme: scheme, level: lvl}
		}
		if err := rows.Err(); err != nil {
			return levelName{}, false, err
		}
	}
	n, ok := r.levels[deckID]
	return n, ok, nil
}

// milestone is the item of a seen milestone id: its kind and titles; ok
// false for a family that is never shared or an id the server cannot name.
func (r *resolver) milestone(ctx context.Context, id string) (Item, bool, error) {
	family, rest, _ := strings.Cut(id, ":")
	switch family {
	case "streak":
		n, err := strconv.Atoi(rest)
		if err != nil || n < MinStreak || strconv.Itoa(n) != rest {
			return Item{}, false, nil
		}
		return Item{Kind: KindStreak, Streak: &n}, true, nil
	case "course-unit", "course-section", "course-graduated":
		courseID, part, _ := strings.Cut(rest, ":")
		c, err := r.course(ctx, courseID)
		if err != nil || c == nil {
			return Item{}, false, err
		}
		it := Item{Kind: KindSection, Course: c.Title}
		switch family {
		case "course-graduated":
			return it, part == "", nil
		case "course-section":
			for _, sec := range c.Sections {
				if sec.ID == part {
					it.Part = sec.Title
					return it, true, nil
				}
			}
		default:
			it.Kind = KindUnit
			for _, sec := range c.Sections {
				for _, u := range sec.Units {
					if u.ID == part {
						it.Part = u.Title
						return it, true, nil
					}
				}
			}
		}
		return Item{}, false, nil
	case "level-complete":
		n, ok, err := r.level(ctx, rest)
		if err != nil || !ok {
			return Item{}, false, err
		}
		scheme, lvl := n.scheme, n.level
		return Item{Kind: KindLevel, Scheme: &scheme, Level: &lvl}, true, nil
	}
	return Item{}, false, nil
}
