package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
)

// A book's derived files: data computed from its content and kept beside it (<Dir>/<userID>/<bookID>.<kind>.json),
// removed with the content. They are caches: nothing in them is the user's own data, a backup leaves them out and
// whoever wrote one counts it again when it is missing.
const (
	// DerivedTally is the read-next tally of a book's chapters (#183, internal/readnext).
	DerivedTally = "tally"
)

// derivedKinds are every kind a store removes with a book.
var derivedKinds = []string{DerivedTally}

var kindRe = regexp.MustCompile(`^[a-z]+$`)

func (s Store) derivedPath(userID, id int64, kind string) (string, error) {
	if !kindRe.MatchString(kind) || !slices.Contains(derivedKinds, kind) {
		return "", fmt.Errorf("library: unknown derived file %q", kind)
	}
	return filepath.Join(s.Dir, strconv.FormatInt(userID, 10), strconv.FormatInt(id, 10)+"."+kind+".json"), nil
}

// ReadDerived returns a derived file of the user's book id; an error wrapping os.ErrNotExist when there is none
// (another user's book has none).
func (s Store) ReadDerived(userID, id int64, kind string) ([]byte, error) {
	path, err := s.derivedPath(userID, id, kind)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// WriteDerived replaces a derived file of the user's book id (temp file, then rename). The caller has checked that
// the book is the user's. A book whose content is gone by now (deleted while the caller counted) gets none:
// ErrNotFound, and a file that landed beside content removed meanwhile is removed again, so a delete never leaves
// an orphan behind (ids are never reused, so no later delete would remove it).
func (s Store) WriteDerived(userID, id int64, kind string, content []byte) error {
	path, err := s.derivedPath(userID, id, kind)
	if err != nil {
		return err
	}
	if _, err := os.Stat(s.path(userID, id)); errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	if err := writeFile(path, content); err != nil {
		return fmt.Errorf("library: write %s of %d: %w", kind, id, err)
	}
	if _, err := os.Stat(s.path(userID, id)); errors.Is(err, os.ErrNotExist) {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("library: remove %s of deleted %d: %w", kind, id, err)
		}
		return ErrNotFound
	}
	return nil
}

// removeDerived removes every derived file of a book; a missing one is not an error.
func (s Store) removeDerived(userID, id int64) error {
	var errs []error
	for _, kind := range derivedKinds {
		path, _ := s.derivedPath(userID, id, kind)
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("library: remove %s of %d: %w", kind, id, err))
		}
	}
	return errors.Join(errs...)
}

// Chapters returns every chapter of one of the user's books (one read of its content file); ErrNotFound as Get.
func (s Store) Chapters(userID, id int64) ([]Chapter, error) {
	data, err := os.ReadFile(s.path(userID, id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("library: read book %d: %w", id, err)
	}
	var chapters []Chapter
	if err := json.Unmarshal(data, &chapters); err != nil {
		return nil, fmt.Errorf("library: decode book %d: %w", id, err)
	}
	return chapters, nil
}
