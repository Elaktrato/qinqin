package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// lockName is the pinned list of the packs shipped as release assets, in the
// pack root (plugins/data/remote-packs.tsv). seed ignores it: it is a file,
// not a pack directory.
const lockName = "remote-packs.tsv"

// lockHeader opens the written list. Lines starting with # are comments.
const lockHeader = `# The bundled data packs that are not in git (#421): each is a zip on a GitHub release, pinned here by its
# size and SHA-256. Written by ` + "`go run ./tools/datapacks pack`" + ` (from server/), never edited by hand.
# Download and check them with ` + "`make data`" + ` (or ` + "`go run ./tools/datapacks fetch`" + `); docs/wiki/Data-and-licences.md.
# id	version	bytes	sha256	url
`

// entry is one pinned pack: its id (the directory and the zip's top folder),
// the version its manifest states, and the archive's size, SHA-256 and URL.
type entry struct {
	ID      string
	Version string
	Bytes   int64
	SHA256  string
	URL     string
}

var (
	idRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	hexRe = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// validate checks one entry: an id a directory may have, a SHA-256 in hex,
// a positive size and an https URL whose last segment is <id>.zip.
func (e entry) validate() error {
	if !idRe.MatchString(e.ID) {
		return fmt.Errorf("pack id %q is not a lowercase id", e.ID)
	}
	if e.Version == "" || strings.ContainsAny(e.Version, "\t\r\n") {
		return fmt.Errorf("%s: bad version %q", e.ID, e.Version)
	}
	if e.Bytes <= 0 {
		return fmt.Errorf("%s: size %d is not positive", e.ID, e.Bytes)
	}
	if !hexRe.MatchString(e.SHA256) {
		return fmt.Errorf("%s: %q is not a SHA-256 in lowercase hex", e.ID, e.SHA256)
	}
	u, err := url.Parse(e.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%s: URL %q is not a plain https URL", e.ID, e.URL)
	}
	if path.Base(u.Path) != e.ID+".zip" {
		return fmt.Errorf("%s: URL %q does not end in /%s.zip", e.ID, e.URL, e.ID)
	}
	return nil
}

// readLock reads a pinned list. A missing file is an empty list.
func readLock(file string) ([]entry, error) {
	raw, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseLock(raw, file)
}

func parseLock(raw []byte, name string) ([]entry, error) {
	var out []entry
	seen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 5 {
			return nil, fmt.Errorf("%s:%d: want 5 tab-separated fields (id, version, bytes, sha256, url), got %d", name, n, len(f))
		}
		size, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: size %q: %v", name, n, f[2], err)
		}
		e := entry{ID: f[0], Version: f[1], Bytes: size, SHA256: f[3], URL: f[4]}
		if err := e.validate(); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", name, n, err)
		}
		if seen[e.ID] {
			return nil, fmt.Errorf("%s:%d: %s is listed twice", name, n, e.ID)
		}
		seen[e.ID] = true
		out = append(out, e)
	}
	return out, sc.Err()
}

// formatLock writes the list, sorted by id, under lockHeader.
func formatLock(entries []entry) []byte {
	sorted := append([]entry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	var b strings.Builder
	b.WriteString(lockHeader)
	for _, e := range sorted {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%s\t%s\n", e.ID, e.Version, e.Bytes, e.SHA256, e.URL)
	}
	return []byte(b.String())
}

// selectEntries returns the entries named by ids, in list order, or all of
// them when ids is empty. An unknown id is an error.
func selectEntries(entries []entry, ids []string) ([]entry, error) {
	if len(ids) == 0 {
		return entries, nil
	}
	byID := map[string]entry{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	var out []entry
	for _, id := range ids {
		e, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("%s is not in %s", id, lockName)
		}
		out = append(out, e)
	}
	return out, nil
}
