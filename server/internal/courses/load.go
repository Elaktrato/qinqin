package courses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"qinqin/internal/dbx"
)

// ErrUnreadable reports a stored course this binary cannot parse (one a
// newer qinqin wrote); Load wraps the parse error with it.
var ErrUnreadable = errors.New("stored course does not parse")

// Load returns the parsed course of the live pack packID: ErrNotFound when
// it is not installed, ErrUnreadable when its stored course.json does not
// parse. A course is parsed once per pack and content hash and shared by every
// caller, so the returned course is read-only.
func Load(ctx context.Context, q dbx.Querier, packID string) (*Course, error) {
	var hash string
	err := q.QueryRowContext(ctx, `SELECT content_hash FROM course_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("courses: %s: %w", packID, err)
	}
	return parsed.get(packID+"\x00"+hash, func() (string, error) {
		var raw string
		err := q.QueryRowContext(ctx, `SELECT course_json FROM course_packs WHERE pack_id = ? AND content_hash = ?`, packID, hash).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) { // replaced since the hash was read
			return "", ErrNotFound
		}
		return raw, err
	})
}

// parsedCourses keeps the parsed course of each pack and content hash, so a
// course is parsed once however many requests read it. Import stores the
// hash of the bytes it stores (Hash), so a re-import with other bytes is a
// new entry and never served stale.
type parsedCourses struct {
	mu   sync.Mutex
	byID map[string]parsedCourse
}

type parsedCourse struct {
	c   *Course
	err error
}

// maxParsed bounds parsedCourses: a server has a handful of courses, and a
// new version of each adds an entry; past the bound it starts over.
const maxParsed = 64

var parsed parsedCourses

// get returns the course of key, reading its course.json with read and
// parsing it when it is not kept yet. A failed read is not kept.
func (p *parsedCourses) get(key string, read func() (string, error)) (*Course, error) {
	p.mu.Lock()
	e, ok := p.byID[key]
	p.mu.Unlock()
	if !ok {
		raw, err := read()
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, err
			}
			return nil, fmt.Errorf("courses: %w", err)
		}
		e.c, e.err = Parse([]byte(raw))
		if e.err != nil {
			e.err = fmt.Errorf("%w: %v", ErrUnreadable, e.err)
		}
		p.mu.Lock()
		if p.byID == nil || len(p.byID) >= maxParsed {
			p.byID = map[string]parsedCourse{}
		}
		p.byID[key] = e
		p.mu.Unlock()
	}
	return e.c, e.err
}
