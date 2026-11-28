// Package yomitan reads Yomitan dictionaries (index.json and the JSON
// banks, in a zip or a directory): the manifest written from the index,
// the term, kanji, tag and meta rows, and the sanitised structured
// content. It writes nothing; internal/dict imports what it reads into
// the lexicon (docs/contracts/yomitan/README.md).
package yomitan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"qinqin/internal/pack"
)

// License is the licence a manifest written from index.json states:
// Yomitan's index has no licence field.
const License = "Your own copy: the terms are those its attribution states"

// IndexFile is the index member of a Yomitan dictionary.
const IndexFile = "index.json"

// Index is the part of index.json qinqin reads.
type Index struct {
	Title          string `json:"title"`
	Revision       string `json:"revision"`
	Format         int    `json:"format"`
	Version        int    `json:"version"`
	Author         string `json:"author"`
	URL            string `json:"url"`
	Description    string `json:"description"`
	Attribution    string `json:"attribution"`
	SourceLanguage string `json:"sourceLanguage"`
	TargetLanguage string `json:"targetLanguage"`
	FrequencyMode  string `json:"frequencyMode"`
}

// FormatVersion is the index's format (or its older name, version).
func (ix Index) FormatVersion() int {
	if ix.Format != 0 {
		return ix.Format
	}
	return ix.Version
}

// ParseIndex decodes index.json.
func ParseIndex(raw []byte) (Index, error) {
	var ix Index
	if err := json.Unmarshal(raw, &ix); err != nil {
		// A field of the wrong type is as bad as broken JSON.
		return Index{}, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, IndexFile, err)
	}
	return ix, nil
}

// errLanguageRequired reports an index without a language and no choice.
var errLanguageRequired = errors.New("language_required: the dictionary names no study language; choose one")

// IsLanguageRequired reports the refusal of a dictionary that needs a
// language chosen at upload.
func IsLanguageRequired(err error) bool { return errors.Is(err, errLanguageRequired) }

var (
	notSlug    = regexp.MustCompile(`[^a-z0-9]+`)
	notVersion = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
)

// ManifestFor is the manifest of a plain Yomitan zip: written from its
// index, with language the upload's choice ("" none).
func ManifestFor(ix Index, language string) (pack.Manifest, error) {
	title := strings.TrimSpace(ix.Title)
	if title == "" {
		return pack.Manifest{}, fmt.Errorf("%w: %s: the title is required", pack.ErrInvalidPack, IndexFile)
	}
	if v := ix.FormatVersion(); v < 1 || v > 3 {
		return pack.Manifest{}, fmt.Errorf("%w: %s: format %d is not a Yomitan format (1, 2 or 3)", pack.ErrInvalidPack, IndexFile, v)
	}
	lang := strings.ToLower(strings.TrimSpace(language))
	if lang == "" {
		lang = strings.ToLower(strings.TrimSpace(ix.SourceLanguage))
	}
	if lang == "" {
		return pack.Manifest{}, fmt.Errorf("%w: %w", pack.ErrInvalidPack, errLanguageRequired)
	}
	id := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(id) > 48 {
		id = strings.Trim(id[:48], "-")
	}
	if id == "" {
		sum := sha256.Sum256([]byte(title))
		id = hex.EncodeToString(sum[:])[:12]
	}
	version := strings.Trim(notVersion.ReplaceAllString(strings.TrimSpace(ix.Revision), "-"), "-._")
	if version == "" {
		version = "1"
	}
	attribution := firstNonEmpty(ix.Attribution, ix.Author, title)
	m := pack.Manifest{
		ID:          "yomitan-" + id,
		Name:        title,
		Version:     version,
		Type:        pack.TypeDictionary,
		Language:    lang,
		License:     License,
		Attribution: attribution,
		Notice:      notice(ix),
		Format:      pack.FormatYomitan,
	}
	m.Normalize()
	if err := m.Validate(); err != nil {
		return pack.Manifest{}, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, IndexFile, err)
	}
	return m, nil
}

// notice is the description when it is a valid notice, then the url as a
// link when it is https.
func notice(ix Index) string {
	var parts []string
	if d := strings.TrimSpace(ix.Description); d != "" && pack.ValidateNotice(d) == nil {
		parts = append(parts, d)
	}
	if u := strings.TrimSpace(ix.URL); strings.HasPrefix(u, "https://") {
		if l := "[" + u + "](" + u + ")"; pack.ValidateNotice(l) == nil {
			parts = append(parts, l)
		}
	}
	n := strings.Join(parts, "\n\n")
	if pack.ValidateNotice(n) != nil {
		return ""
	}
	return n
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
