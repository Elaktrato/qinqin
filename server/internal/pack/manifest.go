package pack

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"qinqin/internal/lang"
)

// typeList is the valid types for an error message: "a, b, or c".
func typeList() string { return orList(Types()) }

// formatList is the valid formats for an error message.
func formatList() string { return orList(Formats) }

func orList(items []string) string {
	return strings.Join(items[:len(items)-1], ", ") + ", or " + items[len(items)-1]
}

// manyTypes names the types that state several languages.
func manyTypes() string {
	var out []string
	for _, d := range All {
		if d.Languages == Many {
			out = append(out, d.Type)
		}
	}
	return strings.Join(out, ", ")
}

// lookupPackType reads the pack-type table (a variable so a test can add a
// type).
var lookupPackType = Lookup

// known reports whether typ is a type of the table.
func known(typ string) bool {
	_, ok := lookupPackType(typ)
	return ok
}

func ownFormatError(d Descriptor, m Manifest) error {
	own := d.Format
	if d.AltFormat != "" {
		own = d.Format + " or " + d.AltFormat
	}
	return fmt.Errorf("manifest: a %s pack has the format %s, and %s is for %s packs only (type %s, format %s)",
		d.Type, own, own, d.Type, m.Type, m.Format)
}

// ownFormat returns the type that has format as its own format (Descriptor.Format).
func ownFormat(format string) (Descriptor, bool) {
	for _, d := range All {
		if d.owns(format) {
			return d, true
		}
	}
	return Descriptor{}, false
}

// Manifest describes one pack: its identity, the language it teaches,
// and the license terms it ships under. Every pack must carry license
// and attribution, and every content pack a language — importers reject
// packs without them. A language code without a registered code pack
// auto-registers as a data-only language when the pack imports.
//
// A strokes pack serves several languages: it states them in Languages
// (one or more codes, each a valid language code, no duplicates) and no
// Language; no other type may state Languages. A theme or font pack
// states neither. Its languages do not
// auto-register: a strokes pack adds no language to the server.
//
// Notice is optional: a caveat the Sources page shows under the pack
// (what the licence leaves open, how a list was compiled). It is plain
// text, paragraphs separated by a blank line, links written
// [text](https://...) and no other markup; see ValidateNotice.
//
// GlossLanguage is optional and for dictionary, sentences and grammar
// packs only: the language a dictionary's meanings, a sentences pack's
// translations or a grammar pack's explanations are written in, a code
// like Language and normalised the same way. Absent means English (see
// Gloss); another type may not state it.
//
// TranslationOf is optional and for grammar packs only (#766): the id of
// the grammar pack whose lessons this pack explains in its own
// GlossLanguage, under the same lesson ids. A workspace shows one pack of
// such a group, the one in its explanation language, and a lesson run is
// recorded under the point of the pack named here, so switching keeps the
// progress.
//
// Files lists every file of a speech pack with its role, size and hash
// (docs/contracts/speech/manifest.json, validateSpeech); no other type may
// state files.
type Manifest struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Type      string   `json:"type"`
	Language  string   `json:"language"`
	Languages []string `json:"languages,omitempty"`
	// GlossLanguage is the language of a dictionary's meanings, of a
	// sentences pack's translations or of a grammar pack's explanations
	// ("" = en).
	GlossLanguage string `json:"glossLanguage,omitempty"`
	// TranslationOf names the grammar pack this one explains in another
	// language (grammar packs only, #766).
	TranslationOf string `json:"translationOf,omitempty"`
	// RudeLabels says a dictionary labels its vulgar, derogatory and slur
	// senses itself (the Wiktionary packs): the importer tags its senses
	// lexicon.TagLabelled, and topic words such as "penis" no longer mark
	// them vulgar (#799, docs/contracts/senses). Dictionaries only.
	RudeLabels  bool   `json:"rudeLabels,omitempty"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
	Format      string `json:"format"`
	Files       []File `json:"files,omitempty"`
}

// Validate reports whether m is a complete manifest: the identity,
// language, and license fields are present, and Type and Format are
// known enum values, and the optional notice is valid (ValidateNotice).
func (m Manifest) Validate() error {
	switch {
	case strings.TrimSpace(m.ID) == "":
		return errors.New("manifest: id is required")
	case strings.TrimSpace(m.Name) == "":
		return errors.New("manifest: name is required")
	case strings.TrimSpace(m.Version) == "":
		return errors.New("manifest: version is required")
	case strings.TrimSpace(m.License) == "":
		return errors.New("manifest: license is required — packs without license terms are rejected")
	case strings.TrimSpace(m.Attribution) == "":
		return errors.New("manifest: attribution is required — packs without attribution are rejected")
	case !known(m.Type):
		return fmt.Errorf("manifest: unknown type %q (want %s)", m.Type, typeList())
	case !slices.Contains(Formats, m.Format):
		return fmt.Errorf("manifest: unknown format %q (want %s)", m.Format, formatList())
	}
	// A type with a format of its own uses only it, and no other type uses
	// it; the manifest's type is checked first.
	if d, _ := lookupPackType(m.Type); d.Format != "" && !d.owns(m.Format) {
		return ownFormatError(d, m)
	}
	if d, ok := ownFormat(m.Format); ok && d.Type != m.Type {
		return ownFormatError(d, m)
	}
	if err := m.validateLanguages(); err != nil {
		return err
	}
	if err := m.validateGlossLanguage(); err != nil {
		return err
	}
	if err := m.validateTranslationOf(); err != nil {
		return err
	}
	if m.RudeLabels && m.Type != TypeDictionary {
		return fmt.Errorf("manifest: rudeLabels is for %s packs only", TypeDictionary)
	}
	if m.Type == TypeSpeech {
		if err := m.validateSpeech(); err != nil {
			return err
		}
	} else if m.Files != nil {
		return fmt.Errorf("manifest: files is for %s packs only; a %s pack states no files", TypeSpeech, m.Type)
	}
	if err := ValidateNotice(m.Notice); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	return nil
}

// validateLanguages checks the languages by the type's language shape in
// the pack-type table: one Language, several Languages (strokes), or
// neither (theme, font).
func (m Manifest) validateLanguages() error {
	d, _ := lookupPackType(m.Type)
	switch d.Languages {
	case None:
		if strings.TrimSpace(m.Language) != "" || len(m.Languages) > 0 {
			return fmt.Errorf("manifest: a %s pack states no language and no languages", m.Type)
		}
		return nil
	case Many:
	default:
		switch {
		case len(m.Languages) > 0:
			return fmt.Errorf("manifest: languages is for packs that serve several languages (%s); a %s pack states one language", manyTypes(), m.Type)
		case strings.TrimSpace(m.Language) == "":
			return errors.New("manifest: language is required")
		case !validLanguage(m.Language):
			return fmt.Errorf("manifest: language %q must be a code like es or pt-br", m.Language)
		}
		return nil
	}
	switch {
	case strings.TrimSpace(m.Language) != "":
		return fmt.Errorf("manifest: a %s pack states its languages in languages, not language", m.Type)
	case len(m.Languages) == 0:
		return fmt.Errorf("manifest: languages is required for a %s pack", m.Type)
	}
	seen := map[string]bool{}
	for _, code := range m.Languages {
		if !validLanguage(code) {
			return fmt.Errorf("manifest: language %q must be a code like es or pt-br", code)
		}
		if seen[code] {
			return fmt.Errorf("manifest: languages names %q twice", code)
		}
		seen[code] = true
	}
	return nil
}

// DefaultGlossLanguage is the gloss language of a dictionary whose
// manifest states none.
const DefaultGlossLanguage = "en"

// Gloss returns the language of the pack's meanings: GlossLanguage, or
// DefaultGlossLanguage when the manifest states none.
func (m Manifest) Gloss() string {
	if g := strings.ToLower(strings.TrimSpace(m.GlossLanguage)); g != "" {
		return g
	}
	return DefaultGlossLanguage
}

// validateGlossLanguage checks the optional glossLanguage: dictionary packs
// (the language of their meanings), sentences packs (the language of
// their translations, #720: one language pair per pack) and grammar packs
// (the language of their explanations, #766) only, a valid language code,
// and for a dictionary other than en only in a format that honours it
// (glossFormats).
func (m Manifest) validateGlossLanguage() error {
	if strings.TrimSpace(m.GlossLanguage) == "" {
		return nil
	}
	if m.Type != TypeDictionary && m.Type != TypeSentences && m.Type != TypeGrammar {
		return fmt.Errorf("manifest: glossLanguage is for %s, %s and %s packs only; a %s pack states none", TypeDictionary, TypeSentences, TypeGrammar, m.Type)
	}
	if !validLanguage(m.GlossLanguage) {
		return fmt.Errorf("manifest: glossLanguage %q must be a code like es or pt-br", m.GlossLanguage)
	}
	if m.Type == TypeDictionary && m.Gloss() != DefaultGlossLanguage && !slices.Contains(glossFormats, m.Format) {
		return fmt.Errorf("manifest: glossLanguage %q is for the %s formats only; a %s dictionary's meanings are English (a Yomitan file names its own, index.json targetLanguage)",
			m.GlossLanguage, orList(glossFormats), m.Format)
	}
	return nil
}

// ChoiceGloss is the meaning language a seed choice reads
// (seedchoice.Choice.Wants): GlossLanguage, except for a grammar pack,
// whose explanation language does not narrow which packs a server seeds
// (#766: a Russian server gets ru-grammar-de, as before the manifest named
// its language).
func (m Manifest) ChoiceGloss() string {
	if m.Type == TypeGrammar {
		return ""
	}
	return m.GlossLanguage
}

// translationOfPattern is the shape of a pack id translationOf may name.
var translationOfPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// validateTranslationOf checks the optional translationOf: grammar packs
// only, a pack id, not the pack's own, and only with a glossLanguage (a
// translation is in some other language than its source; the source may
// be uninstalled, so its language is not compared here).
func (m Manifest) validateTranslationOf() error {
	t := m.TranslationOf
	switch {
	case t == "":
		return nil
	case m.Type != TypeGrammar:
		return fmt.Errorf("manifest: translationOf is for %s packs only; a %s pack states none", TypeGrammar, m.Type)
	case !translationOfPattern.MatchString(t):
		return fmt.Errorf("manifest: translationOf %q is not a pack id", t)
	case t == m.ID:
		return errors.New("manifest: translationOf names the pack itself")
	case strings.TrimSpace(m.GlossLanguage) == "":
		return errors.New("manifest: a pack with translationOf states its glossLanguage")
	}
	return nil
}

// glossFormats are the dictionary formats that honour glossLanguage: the
// importer keeps (jmdict) or stores (cedict, json, glosses-json) the
// language of the meanings: a glosses-json pack of one language pair adds
// meanings in its language to another pack's words (#710). KANJIDIC2 and
// Unihan carry English meanings; a Yomitan file names its own language.
var glossFormats = []string{FormatJMdict, FormatCedict, FormatJSON, FormatGlossesJSON}

// validLanguage reports whether code is already in the normalized
// language code form (lowercase, "-" separators, e.g. es or pt-br).
func validLanguage(code string) bool {
	norm, ok := lang.ValidCode(code)
	return ok && norm == strings.ToLower(strings.TrimSpace(code))
}

// Normalize trims every field and lowercases the language code, so one
// pack always validates, keys, and stores identically however its
// manifest was written.
func (m *Manifest) Normalize() {
	m.ID = strings.TrimSpace(m.ID)
	m.Name = strings.TrimSpace(m.Name)
	m.Version = strings.TrimSpace(m.Version)
	m.Type = strings.TrimSpace(m.Type)
	m.Language = strings.ToLower(strings.TrimSpace(m.Language))
	if m.Languages != nil {
		langs := make([]string, len(m.Languages))
		for i, code := range m.Languages {
			langs[i] = strings.ToLower(strings.TrimSpace(code))
		}
		m.Languages = langs
	}
	m.GlossLanguage = strings.ToLower(strings.TrimSpace(m.GlossLanguage))
	m.License = strings.TrimSpace(m.License)
	m.Attribution = strings.TrimSpace(m.Attribution)
	m.Notice = strings.TrimSpace(m.Notice)
	m.Format = strings.TrimSpace(m.Format)
}
