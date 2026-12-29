package backup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"

	"qinqin/internal/avatar"
	"qinqin/internal/sentences"
)

// readManifest reads manifest.json, checks its format and version, and
// answers the entries it lists, which must be exactly the archive's.
func (a *Archive) readManifest() (map[string]FileEntry, error) {
	mf, ok := a.files[NameManifest]
	if !ok {
		return nil, invalid("manifest.json is missing")
	}
	raw, err := a.readAll(mf, capManifest, "manifest.json", nil)
	if err != nil {
		return nil, err
	}
	var head struct {
		Format        string          `json:"format"`
		FormatVersion json.RawMessage `json:"formatVersion"`
	}
	if json.Unmarshal(raw, &head) != nil || head.Format != FormatName {
		return nil, invalid("this is not a qinqin personal backup")
	}
	if string(bytes.TrimSpace(head.FormatVersion)) != strconv.Itoa(FormatVersion) {
		return nil, &InvalidError{Code: CodeVersion, Detail: "this backup has a format version this server cannot read"}
	}
	if err := decodeStrict(raw, &a.Manifest); err != nil {
		return nil, invalid("manifest.json is malformed")
	}
	listed := map[string]FileEntry{}
	for _, fe := range a.Manifest.Files {
		if _, dup := listed[fe.Name]; dup || fe.Name == NameManifest {
			return nil, invalid("the manifest lists an entry twice")
		}
		if _, present := a.files[fe.Name]; !present {
			return nil, invalid("the manifest lists an entry the archive does not hold")
		}
		listed[fe.Name] = fe
	}
	for name := range a.files {
		if _, ok := listed[name]; !ok && name != NameManifest {
			return nil, invalid("an archive entry is not listed in the manifest")
		}
	}
	if a.Manifest.Counts["events"] > capEvents {
		return nil, &InvalidError{Code: CodeTooManyEvents, Detail: fmt.Sprintf("the backup holds more than %d study events", capEvents)}
	}
	return listed, nil
}

// indexParts lists the part files of each family in name order (the
// iteration order is the name order).
func (a *Archive) indexParts() {
	a.parts = map[string][]string{}
	for name := range a.files {
		if k, _, _ := KnownName(name); k == KindPart {
			fam := FamilyOf(name)
			a.parts[fam] = append(a.parts[fam], name)
		}
	}
	for _, names := range a.parts {
		sort.Strings(names)
	}
}

// entryReader reads the archive's entries once while it is validated:
// within their caps, against the manifest's sizes and checksums, and
// counting every byte against the archive's total.
type entryReader struct {
	a      *Archive
	listed map[string]FileEntry
	total  int64
}

func (v *entryReader) hashed(name string) (*hashingReader, error) {
	rc, err := v.a.files[name].Open()
	if err != nil {
		return nil, zipErr(err)
	}
	return &hashingReader{rc: rc, h: sha256.New(), c: &capReader{r: nil, max: perEntryCap(name), total: &v.total, what: name}}, nil
}

func (v *entryReader) finish(name string, hr *hashingReader) error {
	hr.rc.Close()
	fe := v.listed[name]
	if hr.c.n != fe.Bytes || hex.EncodeToString(hr.h.Sum(nil)) != fe.SHA256 {
		return invalid("an entry does not match the manifest checksum")
	}
	v.a.sizes[name] = hr.c.n
	return nil
}

// read hands a present entry to fn: caps first, hash on the side. An
// absent entry is not an error here.
func (v *entryReader) read(name string, fn func(io.Reader) error) error {
	if _, present := v.a.files[name]; !present {
		return nil
	}
	hr, err := v.hashed(name)
	if err != nil {
		return err
	}
	hr.c.r = hr.rc
	if err := fn(io.TeeReader(hr.c, hr.h)); err != nil {
		hr.rc.Close()
		if hr.c.over != nil {
			err = hr.c.over
		}
		return zipErr(err)
	}
	// drain what the parser left (e.g. a trailing newline) so the hash covers every byte
	if _, err := io.Copy(io.Discard, io.TeeReader(hr.c, hr.h)); err != nil {
		hr.rc.Close()
		return zipErr(err)
	}
	return v.finish(name, hr)
}

// jsonArray decodes a JSON file that must be there, with nothing unknown
// and nothing after it.
func (v *entryReader) jsonArray(name string, dst any) error {
	if _, present := v.a.files[name]; !present {
		return invalid("%s is missing", name)
	}
	return v.read(name, func(r io.Reader) error {
		dec := json.NewDecoder(r)
		dec.DisallowUnknownFields()
		if err := dec.Decode(dst); err != nil {
			var ie *InvalidError
			if errors.As(err, &ie) {
				return err
			}
			return invalid("%s is malformed", name)
		}
		if _, err := dec.Token(); err != io.EOF {
			return invalid("%s has trailing data", name)
		}
		return nil
	})
}

// readJSONFiles reads and checks the account, the workspaces, the books
// and the references, and answers the workspace and book ids.
func (v *entryReader) readJSONFiles() (wsIDs, bookIDs map[int64]bool, err error) {
	a := v.a
	if err := v.jsonArray(NameAccount, &a.Account); err != nil {
		return nil, nil, err
	}
	if err := a.checkAccount(); err != nil {
		return nil, nil, err
	}
	if err := v.jsonArray(NameWorkspaces, &a.Workspaces); err != nil {
		return nil, nil, err
	}
	if wsIDs, err = a.checkWorkspaces(); err != nil {
		return nil, nil, err
	}
	if err := v.jsonArray(NameBooks, &a.Books); err != nil {
		return nil, nil, err
	}
	if bookIDs, err = a.checkBooks(wsIDs); err != nil {
		return nil, nil, err
	}
	if err := v.jsonArray(NameRefEntries, &a.Entries); err != nil {
		return nil, nil, err
	}
	if err := v.jsonArray(NameRefDicts, &a.Dicts); err != nil {
		return nil, nil, err
	}
	if err := v.jsonArray(NameRefSentences, &a.SentRefs); err != nil {
		return nil, nil, err
	}
	if err := a.checkRefs(); err != nil {
		return nil, nil, err
	}
	return wsIDs, bookIDs, nil
}

// checkEvents checks every event part and answers how many events there are.
func (v *entryReader) checkEvents(wsIDs map[int64]bool) (int, error) {
	evCount := 0
	for _, name := range v.a.parts[FamEvents] {
		n := 0
		err := v.read(name, func(r io.Reader) error {
			return scanLines(r, name, func(b []byte) error {
				var e Event
				if err := decodeStrict(b, &e); err != nil {
					return invalid("%s holds a malformed line", name)
				}
				n++
				if evCount+n > capEvents {
					return &InvalidError{Code: CodeTooManyEvents, Detail: fmt.Sprintf("the backup holds more than %d study events", capEvents)}
				}
				return checkEvent(e, wsIDs)
			})
		})
		if err != nil {
			return 0, err
		}
		if n > EventsPerFile {
			return 0, invalid("%s holds too many events", name)
		}
		evCount += n
	}
	return evCount, nil
}

// checkLines checks the line files (rows, overlays, own sentences,
// bookmarks, highlights, explanations) and counts them into counts.
func (v *entryReader) checkLines(wsIDs, bookIDs map[int64]bool, counts map[string]int) error {
	a := v.a
	var err error
	seenRows := map[string]struct{}{}
	if counts["rows"], err = a.countLines(v.read, NameRows, func(b []byte) error {
		var r Row
		if err := decodeStrict(b, &r); err != nil {
			return invalid("%s holds a malformed line", NameRows)
		}
		return checkRow(r, wsIDs, seenRows)
	}); err != nil {
		return err
	}
	seenEdit := map[int64]struct{}{}
	if counts["overlays"], err = a.countLines(v.read, NameOverlays, func(b []byte) error {
		var o Overlay
		if err := decodeStrict(b, &o); err != nil || o.EntryID <= 0 {
			return invalid("%s holds a malformed line", NameOverlays)
		}
		if _, dup := seenEdit[o.EntryID]; dup {
			return invalid("%s names an entry twice", NameOverlays)
		}
		seenEdit[o.EntryID] = struct{}{}
		return nil
	}); err != nil {
		return err
	}
	seenSent := map[int64]struct{}{}
	aiPerEntry := map[int64]int{}
	if counts["sentences"], err = a.countLines(v.read, NameSentences, func(b []byte) error {
		var s OwnSentence
		if !ownSentenceLineOK(b) || decodeStrict(b, &s) != nil {
			return invalid("%s holds a malformed line", NameSentences)
		}
		if _, dup := seenSent[s.ID]; dup {
			return invalid("%s names a sentence twice", NameSentences)
		}
		if src := s.Source; src != nil && src.BookID != nil && !bookIDs[*src.BookID] {
			return invalid("%s holds a source of a book the archive does not have", NameSentences)
		}
		seenSent[s.ID] = struct{}{}
		if s.AI != nil {
			if aiPerEntry[s.EntryID]++; aiPerEntry[s.EntryID] > sentences.MaxKeptPerEntry {
				return invalid("%s holds more than %d AI examples of one entry", NameSentences, sentences.MaxKeptPerEntry)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	seenMark := map[string]struct{}{}
	if counts["bookmarks"], err = a.countLines(v.read, NameBookmarks, func(b []byte) error {
		var m Bookmark
		if err := decodeStrict(b, &m); err != nil || !bookIDs[m.BookID] || m.Position == "" || len(m.Position) > 64 || len(m.Label) > 1024 {
			return invalid("%s holds a malformed line", NameBookmarks)
		}
		k := strconv.FormatInt(m.BookID, 10) + "|" + m.Position
		if _, dup := seenMark[k]; dup {
			return invalid("%s holds a bookmark twice", NameBookmarks)
		}
		seenMark[k] = struct{}{}
		return nil
	}); err != nil {
		return err
	}
	if counts["highlights"], err = a.countLines(v.read, NameHighlights, func(b []byte) error {
		var h Highlight
		if err := decodeStrict(b, &h); err != nil || !bookIDs[h.BookID] || h.Chapter < 0 || h.Paragraph < 0 ||
			h.StartCP < 0 || h.EndCP < h.StartCP || len(h.Text) > 65536 || len(h.Note) > 65536 || len(h.Color) > 32 {
			return invalid("%s holds a malformed line", NameHighlights)
		}
		return nil
	}); err != nil {
		return err
	}
	// The saved explanations are read for their count only: a restore keeps this server's.
	counts["explanations"], err = a.countLines(v.read, NameExplanations, func(b []byte) error {
		var e Explanation
		if err := decodeStrict(b, &e); err != nil || e.Sentence == "" || len(e.Sentence) > 4096 || len(e.Answer) > 1<<20 {
			return invalid("%s holds a malformed line", NameExplanations)
		}
		return nil
	})
	return err
}

// checkBookFiles checks the book content: only for books listed in
// books.json, decoded chapter by chapter as the reader's chapter list
// within the EPUB import's limits.
func (v *entryReader) checkBookFiles(bookIDs map[int64]bool) error {
	for name := range v.a.files {
		kind, id, _ := KnownName(name)
		if kind != KindBook {
			continue
		}
		if !bookIDs[id] {
			return invalid("a book file belongs to no book of the archive")
		}
		if err := v.read(name, func(r io.Reader) error { return checkBookStream(r, name) }); err != nil {
			return err
		}
		v.a.bookFiles[id] = true
	}
	return nil
}

// checkAvatar reads the profile picture within its cap and checks it
// exactly like an upload; only the re-encoded files are ever written. It
// answers how many pictures the archive has.
func (v *entryReader) checkAvatar() (int, error) {
	if _, ok := v.a.files[NameAvatar]; !ok {
		return 0, nil
	}
	var pic []byte
	if err := v.read(NameAvatar, func(r io.Reader) error {
		b, err := io.ReadAll(r)
		pic = b
		return err
	}); err != nil {
		return 0, err
	}
	// Decoded in one of the server's shared decode slots, like an upload.
	img, err := avatar.Normalize(context.Background(), pic)
	if err != nil {
		return 0, invalid("%s is not a usable picture", NameAvatar)
	}
	v.a.Avatar = &img
	return 1, nil
}
