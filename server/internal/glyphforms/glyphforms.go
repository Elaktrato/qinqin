// Package glyphforms holds the historical forms of Han characters (#312):
// drawings of a character in oracle bone, bronze, seal and clerical script,
// each with the credit and licence of its file. The pack type is
// glyph-forms (format glyph-forms-svg, docs/contracts/glyph-forms/); the
// bundled pack is a snapshot of Wikimedia Commons' Ancient Chinese
// characters project, built by server/tools/glyphforms.
//
// A pack is a directory of
//
//	manifest.json   type glyph-forms, format glyph-forms-svg, no language
//	forms.tsv       char, script, file, of, author, license, page, revised
//	forms/<hex>-<script>.svg   the drawings, checked and stored in canonical
//	                           form (images.CanonicalSVG)
//
// and the pack's LICENSE and ATTRIBUTION.md. A pack file is untrusted: it is
// read with caps and every row and drawing is checked before anything is
// written.
package glyphforms

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/internal/images"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// The pack's manifest type and format, its index file and drawing folder.
const (
	Type   = pack.TypeGlyphForms
	Format = pack.FormatGlyphFormsSVG
	File   = "forms.tsv"
	Dir    = "forms"
)

// Header is the first line of forms.tsv.
const Header = "char\tscript\tfile\tof\tauthor\tlicense\tpage\trevised"

// Scripts are the historical scripts, oldest first: the order a client
// shows them in (docs/contracts/glyph-forms/forms.json "scripts").
var Scripts = []string{"oracle", "bronze", "seal", "clerical"}

// Limits (docs/contracts/glyph-forms/forms.json "limits"). Variables so
// tests can lower them.
var (
	maxRows       = 60_000
	maxIndexBytes = 16 << 20
	maxTotalBytes = 96 << 20 // all drawings of one pack, canonical
)

const maxAuthorBytes = 300

// Anonymous is the credit of a public-domain or CC0 drawing whose page names
// no author: the project that made the drawings.
const Anonymous = "Ancient Chinese characters project contributors"

// boilerplate is Wikimedia Commons' placeholder in the Artist field of the
// project's files ("Digital file creation, see the contributor names shown in
// the “ User ” column of the “ File history ” section below."): it points at a
// file page section, names nobody, and reads as nonsense beside a drawing.
var boilerplate = regexp.MustCompile(`(?i)^digital file creation\b.*\bfile history\b`)

// IsBoilerplate reports whether a credit is Commons' "see the file history"
// placeholder rather than a name.
func IsBoilerplate(credit string) bool { return boilerplate.MatchString(strings.TrimSpace(credit)) }

// CleanAuthor is the credit to show for a drawing: Anonymous in place of
// Commons' placeholder of a public-domain or CC0 file (packs built before the
// builder skipped it carry it), otherwise the credit as written.
func CleanAuthor(credit, licence string) string {
	l := strings.ToLower(strings.TrimSpace(licence))
	if IsBoilerplate(credit) && (l == "public domain" || strings.HasPrefix(l, "cc0")) {
		return Anonymous
	}
	return credit
}

// CommonsFilePage is the prefix of every file page a pack may link.
const CommonsFilePage = "https://commons.wikimedia.org/wiki/File:"

// licencePattern is the licences a bundled drawing may carry: public
// domain, CC0 and CC BY or CC BY-SA 2.0 to 4.0 (a national port of 2.0 to
// 3.0 included; 4.0 has none),
// as Commons names them in LicenseShortName. NC and ND licences are not
// among them.
var licencePattern = regexp.MustCompile(`^(?i:public domain|cc0( 1\.0)?|cc by(-sa)? (2\.0|2\.5|3\.0)( [a-z]{2,3})?|cc by(-sa)? 4\.0)$`)

// AllowedLicence reports whether a drawing with Commons licence name
// may be bundled.
func AllowedLicence(name string) bool { return licencePattern.MatchString(name) }

// Row is one form of a character: the drawing of Of (the character itself
// or the variant Commons draws it under) in Script, with its credit.
type Row struct {
	Char, Script, File, Of, Author, License, Page, Revised string
}

// FileName is the drawing's path in a pack: forms/<hex code point of
// of>-<script>.svg.
func FileName(of, script string) string {
	r, _ := utf8.DecodeRuneInString(of)
	return fmt.Sprintf("%s/%x-%s.svg", Dir, r, script)
}

// PageURL is the Commons file page of the drawing of char in script, as
// the Ancient Chinese characters project names its files.
func PageURL(char, script string) string {
	return CommonsFilePage + url.PathEscape(char+"-"+script+".svg")
}

// Validate checks a row against the contract.
func (r Row) Validate() error {
	switch {
	case !lexicon.IsHan(r.Char):
		return fmt.Errorf("char %q is not one Han character", r.Char)
	case !slices.Contains(Scripts, r.Script):
		return fmt.Errorf("script %q is not one of %v", r.Script, Scripts)
	case !lexicon.IsHan(r.Of):
		return fmt.Errorf("of %q is not one Han character", r.Of)
	case r.File != FileName(r.Of, r.Script):
		return fmt.Errorf("file %q must be %s", r.File, FileName(r.Of, r.Script))
	case !cleanText(r.Author, maxAuthorBytes):
		return fmt.Errorf("author is empty, longer than %d bytes or has control characters", maxAuthorBytes)
	case !AllowedLicence(r.License):
		return fmt.Errorf("license %q is not public domain, CC0, CC BY or CC BY-SA 2.0-4.0", r.License)
	case r.Page != PageURL(r.Of, r.Script):
		return fmt.Errorf("page %q must be %s", r.Page, PageURL(r.Of, r.Script))
	}
	if t, err := time.Parse(time.RFC3339, r.Revised); err != nil || t.UTC().Format(time.RFC3339) != r.Revised {
		return fmt.Errorf("revised %q is not a UTC time like 2024-05-01T12:00:00Z", r.Revised)
	}
	return nil
}

// cleanText: non-empty, trimmed, at most limit bytes of valid UTF-8, no
// control or bidi formatting characters.
func cleanText(s string, limit int) bool {
	if s == "" || len(s) > limit || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return false
		}
	}
	return true
}

// Line is the row as a forms.tsv line (no newline).
func (r Row) Line() string {
	return strings.Join([]string{r.Char, r.Script, r.File, r.Of, r.Author, r.License, r.Page, r.Revised}, "\t")
}

// SortRows puts rows in the order forms.tsv keeps: by character (code
// point), then script in Scripts order.
func SortRows(rows []Row) {
	slices.SortStableFunc(rows, func(a, b Row) int {
		ra, _ := utf8.DecodeRuneInString(a.Char)
		rb, _ := utf8.DecodeRuneInString(b.Char)
		if ra != rb {
			return int(ra) - int(rb)
		}
		return slices.Index(Scripts, a.Script) - slices.Index(Scripts, b.Script)
	})
}

// ParseIndex reads forms.tsv: the header, then one valid row per line,
// sorted (SortRows), each (char, script) once. A trailing newline and CRLF
// line ends are accepted. Every error names the line.
func ParseIndex(raw []byte) ([]Row, error) {
	if len(raw) > maxIndexBytes {
		return nil, fmt.Errorf("%s: %d bytes, at most %d", File, len(raw), maxIndexBytes)
	}
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("%s: not UTF-8", File)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if lines[0] != Header {
		return nil, fmt.Errorf("%s: the first line must be the header %q", File, strings.ReplaceAll(Header, "\t", `\t`))
	}
	lines = lines[1:]
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return nil, fmt.Errorf("%s: no forms", File)
	}
	if len(lines) > maxRows {
		return nil, fmt.Errorf("%s: more than %d forms", File, maxRows)
	}
	out := make([]Row, 0, len(lines))
	for i, line := range lines {
		at := fmt.Sprintf("%s line %d", File, i+2)
		f := strings.Split(line, "\t")
		if len(f) != 8 {
			return nil, fmt.Errorf("%s: %d fields, want 8", at, len(f))
		}
		r := Row{Char: f[0], Script: f[1], File: f[2], Of: f[3], Author: CleanAuthor(f[4], f[5]), License: f[5], Page: f[6], Revised: f[7]}
		if err := r.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %v", at, err)
		}
		if n := len(out); n > 0 {
			prev := out[n-1]
			pr, _ := utf8.DecodeRuneInString(prev.Char)
			cr, _ := utf8.DecodeRuneInString(r.Char)
			switch {
			case pr == cr && prev.Script == r.Script:
				return nil, fmt.Errorf("%s: %s %s listed twice", at, r.Char, r.Script)
			case pr > cr || (pr == cr && slices.Index(Scripts, prev.Script) > slices.Index(Scripts, r.Script)):
				return nil, fmt.Errorf("%s: rows must be sorted by character, then script (%v)", at, Scripts)
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// Content is a pack's parsed and checked data: its rows and each drawing
// they name, in canonical form, by file.
type Content struct {
	Rows []Row
	SVGs map[string][]byte
}

// Hash fingerprints the content: the stored value that tells an unchanged
// re-import from a changed one.
func (c Content) Hash() string {
	h := sha256.New()
	for _, r := range c.Rows {
		h.Write([]byte(r.Line()))
		h.Write([]byte{'\n'})
	}
	files := make([]string, 0, len(c.SVGs))
	for f := range c.SVGs {
		files = append(files, f)
	}
	slices.Sort(files)
	for _, f := range files {
		fmt.Fprintf(h, "F\t%s\t%d\n", f, len(c.SVGs[f]))
		h.Write(c.SVGs[f])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Load reads and checks the data of the pack in dir: forms.tsv, then each
// drawing it names once, through the picture gate (images.CanonicalSVG).
// Every error names the file (and line).
func Load(dir string) (Content, error) {
	raw, err := readCapped(filepath.Join(dir, File), maxIndexBytes)
	if err != nil {
		return Content{}, fmt.Errorf("%s: %w", File, err)
	}
	rows, err := ParseIndex(raw)
	if err != nil {
		return Content{}, err
	}
	svgs := map[string][]byte{}
	idFile := map[string]string{}
	total := 0
	for _, r := range rows {
		if _, done := svgs[r.File]; done {
			continue
		}
		b, err := readCapped(filepath.Join(dir, filepath.FromSlash(r.File)), images.MaxSVGBytes)
		if err != nil {
			return Content{}, fmt.Errorf("%s: %w", r.File, err)
		}
		canon, err := images.CanonicalSVG(b)
		if err != nil {
			return Content{}, fmt.Errorf("%s: %w", r.File, err)
		}
		if total += len(canon); total > maxTotalBytes {
			return Content{}, fmt.Errorf("%s: the drawings are larger than %d MiB together", Dir, maxTotalBytes>>20)
		}
		// A page shows several drawings inline, so an id in two of them would
		// let one drawing's url(#id) reach into the other.
		for _, m := range idRe.FindAllSubmatch(canon, -1) {
			if other, ok := idFile[string(m[1])]; ok && other != r.File {
				return Content{}, fmt.Errorf("%s: id %q is also in %s: ids must be unique across the drawings of a pack", r.File, m[1], other)
			}
			idFile[string(m[1])] = r.File
		}
		svgs[r.File] = canon
	}
	return Content{Rows: rows, SVGs: svgs}, nil
}

// idRe finds the ids of a canonical drawing, which writes every attribute
// as ` name="value"` with quotes in values escaped.
var idRe = regexp.MustCompile(` id="([^"]*)"`)

// readCapped reads a regular pack file of at most limit bytes.
func readCapped(path string, limit int) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("%d bytes exceeds the %d byte limit", info.Size(), limit)
	}
	return os.ReadFile(path)
}

// CheckPack validates the glyph-forms pack p as Import would and returns
// its content. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) (Content, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return Content{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return Content{}, fmt.Errorf("%w: %q is a %s pack, not a glyph-forms pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return Content{}, fmt.Errorf("%w: glyph-forms pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	c, err := Load(p.Dir)
	if err != nil {
		return Content{}, fmt.Errorf("%w: glyph-forms pack %s: %w", pack.ErrInvalidPack, m.ID, err)
	}
	return c, nil
}
