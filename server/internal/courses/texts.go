package courses

import (
	"context"
	"fmt"

	"qinqin/internal/dbx"
)

// ReadingText is one unit's reading text of a live course, with the course pack's content hash (a cache key).
type ReadingText struct {
	Course    string
	Hash      string
	Unit      string
	UnitTitle Title
	Title     string
	Body      string
	// Translation is the text's translations by language code (#307 reads its lines).
	Translation Title
	// CourseTitle is the course's own title.
	CourseTitle Title
}

// ReadingTexts lists the unit texts of the live courses of language, by course pack id, then in path order
// (#183: "read next" counts them). A stored course this binary cannot read is left out.
func ReadingTexts(ctx context.Context, q dbx.Querier, language string) ([]ReadingText, error) {
	rows, err := q.QueryContext(ctx, `SELECT pack_id, content_hash, course_json FROM course_packs
		WHERE deleted_at IS NULL AND language = ? ORDER BY pack_id`, language)
	if err != nil {
		return nil, fmt.Errorf("courses: texts: %w", err)
	}
	defer rows.Close()
	out := []ReadingText{}
	for rows.Next() {
		var id, hash, raw string
		if err := rows.Scan(&id, &hash, &raw); err != nil {
			return nil, fmt.Errorf("courses: texts: %w", err)
		}
		c, err := Parse([]byte(raw))
		if err != nil {
			continue
		}
		for _, s := range c.Sections {
			for _, u := range s.Units {
				if u.Text == nil || u.Text.Body == "" {
					continue
				}
				out = append(out, ReadingText{Course: id, Hash: hash, Unit: u.ID, UnitTitle: u.Title, Title: u.Text.Title, Body: u.Text.Body,
					Translation: u.Text.Translation, CourseTitle: c.Title})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: texts: %w", err)
	}
	return out, nil
}
