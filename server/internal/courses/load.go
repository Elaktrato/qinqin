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
	if c, err, ok := parsed.kept(packID, hash); ok {
		return c, err
	}
	// Not parsed yet: the hash and the bytes in one read, so a re-import in
	// between cannot pair them wrongly.
	var raw string
	err = q.QueryRowContext(ctx, `SELECT content_hash, course_json FROM course_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).
		Scan(&hash, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("courses: %s: %w", packID, err)
	}
	return parsed.parse(packID, hash, raw)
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

// of returns the course of packID stored with hash and raw, parsing it once.
func (p *parsedCourses) of(packID, hash, raw string) (*Course, error) {
	if c, err, ok := p.kept(packID, hash); ok {
		return c, err
	}
	return p.parse(packID, hash, raw)
}

// kept returns the course parsed for packID at hash, if any.
func (p *parsedCourses) kept(packID, hash string) (*Course, error, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.byID[packID+"\x00"+hash]
	return e.c, e.err, ok
}

// parse parses raw, the course.json of packID stored with hash, and keeps
// the result.
func (p *parsedCourses) parse(packID, hash, raw string) (*Course, error) {
	var e parsedCourse
	e.c, e.err = Parse([]byte(raw))
	if e.err != nil {
		e.c, e.err = nil, fmt.Errorf("%w: %v", ErrUnreadable, e.err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.byID == nil || len(p.byID) >= maxParsed {
		p.byID = map[string]parsedCourse{}
	}
	p.byID[packID+"\x00"+hash] = e
	return e.c, e.err
}
