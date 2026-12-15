package backup

// The library books of an archive: checked by Open (moved out of archive.go for its size budget, #470).

import (
	"strconv"

	"qinqin/internal/library"
)

// checkBooks is the live rule of library/books.json: ids, workspaces, text lengths, the video link (#470) and no
// book twice by its source; it returns the book ids.
func (a *Archive) checkBooks(ws map[int64]bool) (map[int64]bool, error) {
	ids := map[int64]bool{}
	src := map[string]bool{}
	for _, b := range a.Books {
		k := strconv.FormatInt(b.WorkspaceID, 10) + "|" + b.Source + "|" + b.SourceID
		if b.ID <= 0 || ids[b.ID] || !ws[b.WorkspaceID] || b.Title == "" || !okText(b.Title, 1024) || !okText(b.Author, 1024) ||
			!okText(b.Source, 256) || !okText(b.SourceID, 512) || !okText(b.SourceURL, 2048) || !okText(b.Attribution, 4096) ||
			!okText(b.LicenseNote, 4096) || !okText(b.Position, 64) || !okText(b.Language, 32) || b.ChapterCount < 0 ||
			!okText(b.VideoName, 1024) || b.VideoMs < 0 || b.VideoMs > library.MaxVideoMs {
			return nil, invalid("library/books.json is malformed")
		}
		if b.SourceID != "" {
			if src[k] {
				return nil, invalid("library/books.json holds a book twice")
			}
			src[k] = true
		}
		ids[b.ID] = true
	}
	return ids, nil
}
