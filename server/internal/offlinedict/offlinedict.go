// Package offlinedict builds and serves the offline dictionary files (#455, docs/contracts/offline/README.md): each
// dictionary a person may see, and the stroke data of a language, as chunks of gzip-compressed NDJSON that the web
// app writes into IndexedDB one chunk at a time. Underneath it is the data package machinery of #93
// (internal/datapkg): the content hash stream, the revision rule, the builder goroutine and its lock, the 7-day
// retention of replaced files and the purge of interrupted builds.
//
// A server dictionary is built after a pack import or uninstall and at startup (reconcile); a group or personal
// dictionary is built on its first request (the catalogue kicks it) and after a re-import. Only people who may see
// a dictionary (the #318 viewer rule, pack.VisibleCondition) get it in their catalogue or can download its chunks.
// Corrections (#333) are not in the files: they travel per viewer as an overlay (Overlay).
package offlinedict

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FormatVersion is the line format of the files (docs/contracts/offline/chunks.json).
const FormatVersion = 1

// CatalogueFormat is the catalogue's format.
const CatalogueFormat = 1

// ChunkTarget is the compressed size after which a chunk is closed: about 1 MiB, so a phone holds one chunk in
// memory and a dropped connection costs at most one chunk.
const ChunkTarget = 1 << 20

// The states of a file row (migration 120's CHECK). A catalogue row is ready, building or failed.
const (
	StateBuilding = "building"
	StateReady    = "ready"
	StateFailed   = "failed"
)

// ErrNotFound reports a subject, revision or chunk the server does not have (or may not show).
var ErrNotFound = errors.New("offlinedict: not found")

// ErrGone reports a replaced revision whose files were purged.
var ErrGone = errors.New("offlinedict: revision gone")

// keyPrefix starts the builder keys of this package (datapkg.Extra).
const keyPrefix = "offline:"

// Store is the offline dictionary files: the rows of offline_dictionary_files and the files under Dir
// (<data>/offline/<subject dir>/r<revision>/<n>.ndjson.gz). Builds and reconciles hold <Dir>/.lock
// (datapkg.LockDir); Catalogue and Open are safe anywhere.
type Store struct {
	DB  *sql.DB
	Dir string           // <data>/offline
	Now func() time.Time // nil: time.Now
	// Kick queues builder keys (the datapkg builder's Kick); nil: the catalogue kicks nothing (a test builds
	// itself).
	Kick func(keys ...string)
	// Logf hears what a reconcile purged; nil: silent.
	Logf func(string, ...any)
}

func (s Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// language is a language code as the catalogue and the strokes route take it.
var language = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]+)*$`)

// ValidLanguage reports whether code is a language code a subject may name.
func ValidLanguage(code string) bool { return len(code) <= 35 && language.MatchString(code) }

// subject is one offline file's subject: a dictionary (by its id) or a language's stroke data.
type subject struct {
	dictionary int64  // > 0: a dictionary file
	language   string // a strokes file (and a dictionary's language, when known)
}

func dictionarySubject(id int64) subject { return subject{dictionary: id} }
func strokesSubject(lang string) subject { return subject{language: lang} }
func (s subject) isDictionary() bool     { return s.dictionary > 0 }
func (s subject) key() string            { return keyPrefix + s.String() }
func (s subject) formatType() string {
	if s.isDictionary() {
		return "dictionary"
	}
	return "strokes"
}

// String is the subject column: dictionary:<id> or strokes:<language>.
func (s subject) String() string {
	if s.isDictionary() {
		return "dictionary:" + strconv.FormatInt(s.dictionary, 10)
	}
	return "strokes:" + s.language
}

// dir is the subject's directory name under Store.Dir: d<id> or s-<language>, built from the validated id or code
// only.
func (s subject) dir() string {
	if s.isDictionary() {
		return "d" + strconv.FormatInt(s.dictionary, 10)
	}
	return "s-" + s.language
}

// parseSubject reads a subject column (or a builder key without its prefix).
func parseSubject(v string) (subject, error) {
	kind, ref, ok := strings.Cut(v, ":")
	switch {
	case ok && kind == "dictionary":
		id, err := strconv.ParseInt(ref, 10, 64)
		if err == nil && id > 0 && strconv.FormatInt(id, 10) == ref {
			return dictionarySubject(id), nil
		}
	case ok && kind == "strokes" && ValidLanguage(ref):
		return strokesSubject(ref), nil
	}
	return subject{}, fmt.Errorf("offlinedict: not a subject: %q", v)
}

// parseDir reads a subject directory name (dir); false for anything else.
func parseDir(name string) (subject, bool) {
	if id, ok := strings.CutPrefix(name, "d"); ok {
		s, err := parseSubject("dictionary:" + id)
		return s, err == nil
	}
	if lang, ok := strings.CutPrefix(name, "s-"); ok {
		s, err := parseSubject("strokes:" + lang)
		return s, err == nil
	}
	return subject{}, false
}

func (s Store) revisionDir(sub subject, revision int) string {
	return filepath.Join(s.Dir, sub.dir(), "r"+strconv.Itoa(revision))
}

func chunkName(n int) string { return strconv.Itoa(n) + ".ndjson.gz" }

// Accepts reports whether key is a builder key of this package (datapkg.Extra).
func (s Store) Accepts(key string) bool {
	rest, ok := strings.CutPrefix(key, keyPrefix)
	if !ok {
		return false
	}
	_, err := parseSubject(rest)
	return err == nil
}

// Build builds the file of one builder key (datapkg.Extra).
func (s Store) Build(ctx context.Context, key string) error {
	rest, _ := strings.CutPrefix(key, keyPrefix)
	sub, err := parseSubject(rest)
	if err != nil {
		return err
	}
	return s.build(ctx, sub)
}

// DictionaryKey is the builder key of a dictionary's file.
func DictionaryKey(id int64) string { return dictionarySubject(id).key() }

// StrokesKey is the builder key of a language's stroke file.
func StrokesKey(lang string) string { return strokesSubject(lang).key() }

// chunkTarget is ChunkTarget; tests make it small to get several chunks.
var chunkTarget int64 = ChunkTarget
