package fetchpack

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	"qinqin/internal/pack"
)

//go:embed recipes.json
var recipesJSON []byte

//go:embed licences
var licenceFS embed.FS

// licenceDir is the folder of the embedded licence texts.
const licenceDir = "licences"

// ErrRecipe reports a recipe that breaks the rules of
// docs/contracts/speech/fetch.json. A recipe with an empty value (a hash,
// a size, a licence text not committed yet) is also ErrUnpinned.
var ErrRecipe = errors.New("fetchpack: invalid recipe")

// ErrUnpinned reports a recipe that cannot be installed yet because a
// pinned value or a licence text is missing. Nothing is fetched for it.
var ErrUnpinned = errors.New("fetchpack: recipe not fully pinned")

// Recipe is one pack the server can fetch (fetch.json, recipe).
type Recipe struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Language    string `json:"language"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	License     string `json:"license"`
	Attribution string `json:"attribution"`
	Notice      string `json:"notice"`
	// Format is the pack's format: pack.FormatKokoroONNX when empty, or
	// pack.FormatPiperONNX for a Piper voice.
	Format       string       `json:"format,omitempty"`
	Files        []RemoteFile `json:"files"`
	Archives     []Archive    `json:"archives"`
	LicenceFiles []string     `json:"licenceFiles"`
}

// RemoteFile is one file downloaded as it is.
type RemoteFile struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Voice  string `json:"voice,omitempty"`
	URL    string `json:"url"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Archive is a downloaded .tar.gz whose pinned members are extracted.
type Archive struct {
	URL     string   `json:"url"`
	Bytes   int64    `json:"bytes"`
	SHA256  string   `json:"sha256"`
	Members []Member `json:"members"`
}

// Member is one extracted archive member: its name in the archive, its name
// in the pack, its role, size and SHA-256.
type Member struct {
	Member string `json:"member"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// recipeFile is recipes.json.
type recipeFile struct {
	Version int      `json:"version"`
	Recipes []Recipe `json:"recipes"`
}

// sourcePatterns are the only places a recipe may download from
// (fetch.json, recipe.urlPatterns): a Hugging Face commit or the jpreprocess
// v0.17.0 release.
var sourcePatterns = []*regexp.Regexp{
	regexp.MustCompile(`^https://huggingface\.co/rhasspy/piper-voices/resolve/[0-9a-f]{40}/`),
	regexp.MustCompile(`^https://huggingface\.co/onnx-community/Kokoro-82M-v1\.0-ONNX/resolve/[0-9a-f]{40}/`),
	regexp.MustCompile(`^https://huggingface\.co/onnx-community/Kokoro-82M-v1\.1-zh-ONNX/resolve/[0-9a-f]{40}/`),
	regexp.MustCompile(`^https://github\.com/jpreprocess/jpreprocess/releases/download/v0\.17\.0/`),
}

// forbiddenInURLs never appear in a recipe's URL (fetch.json,
// recipe.forbiddenInUrls): sherpa's repack is of unknown origin, and
// espeak-ng's data comes with the system's espeak-ng package (the speech
// engine reads it there), never in a pack.
var forbiddenInURLs = []string{"sherpa", "espeak"}

// licenceNames maps each embedded licence text to its name in the pack. The
// pack names start with LICENSE, NOTICE or ATTRIBUTION, so the server keeps
// them as the pack's licence texts (packs.StoreTexts).
var licenceNames = map[string]string{
	"APACHE-2.0.txt":          "LICENSE",
	"JPREPROCESS-LICENSE.txt": "LICENSE-jpreprocess.txt",
	"NAIST-JDIC-NOTICE.txt":   "NOTICE-naist-jdic.txt",
	"KOKORO-ATTRIBUTION.md":   "ATTRIBUTION.md",
	"CC0-1.0.txt":             "LICENSE-CC0-1.0.txt",
	"CC-BY-4.0.txt":           "LICENSE-CC-BY-4.0.txt",
	// One attribution per Piper voice, so a voice is dropped with its own
	// recipe and text alone.
	"PIPER-THORSTEN-ATTRIBUTION.md": "ATTRIBUTION.md",
	"PIPER-KERSTIN-ATTRIBUTION.md":  "ATTRIBUTION.md",
	"PIPER-CORI-ATTRIBUTION.md":     "ATTRIBUTION.md",
	"PIPER-DAVEFX-ATTRIBUTION.md":   "ATTRIBUTION.md",
	"PIPER-TUGAO-ATTRIBUTION.md":    "ATTRIBUTION.md",
	"PIPER-DENIS-ATTRIBUTION.md":    "ATTRIBUTION.md",
	"PIPER-NATASHA-ATTRIBUTION.md":  "ATTRIBUTION.md",
}

// LicencePackName is the name the embedded licence text name has in a pack
// ("" for a name that is not one of the embedded texts).
func LicencePackName(name string) string { return licenceNames[name] }

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// recipeID is an id or version that may name a directory.
var recipeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

var loadRecipes = sync.OnceValues(func() ([]Recipe, error) { return parseRecipes(recipesJSON) })

// parseRecipes decodes recipes.json strictly and checks every recipe's
// shape (not whether it is fully pinned: Validate does that per fetch).
func parseRecipes(raw []byte) ([]Recipe, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f recipeFile
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%w: recipes.json: %v", ErrRecipe, err)
	}
	if f.Version != 1 {
		return nil, fmt.Errorf("%w: recipes.json version %d, want 1", ErrRecipe, f.Version)
	}
	seen := map[string]bool{}
	for _, r := range f.Recipes {
		if seen[r.ID] {
			return nil, fmt.Errorf("%w: recipe %q twice", ErrRecipe, r.ID)
		}
		seen[r.ID] = true
		if err := r.checkShape(); err != nil {
			return nil, err
		}
	}
	return f.Recipes, nil
}

// Recipes returns the embedded recipes, in recipes.json's order.
func Recipes() ([]Recipe, error) {
	rs, err := loadRecipes()
	return slices.Clone(rs), err
}

// Find returns the recipe of id.
func Find(id string) (Recipe, bool) {
	rs, err := loadRecipes()
	if err != nil {
		return Recipe{}, false
	}
	for _, r := range rs {
		if r.ID == id {
			return r, true
		}
	}
	return Recipe{}, false
}

// Bytes is the download size: the files plus the archives.
func (r Recipe) Bytes() int64 {
	var n int64
	for _, f := range r.Files {
		n += f.Bytes
	}
	for _, a := range r.Archives {
		n += a.Bytes
	}
	return n
}

// Validate reports whether r may be fetched: its shape follows the contract
// and every value is pinned, including the committed licence texts
// (ErrUnpinned otherwise).
func (r Recipe) Validate() error {
	if err := r.checkShape(); err != nil {
		return err
	}
	if missing := r.MissingLicences(); len(missing) > 0 {
		return fmt.Errorf("%w: %w: %s: licence text not committed: %s", ErrRecipe, ErrUnpinned, r.ID, strings.Join(missing, ", "))
	}
	_, err := r.Manifest()
	return err
}

// MissingLicences lists the licence files of r whose text is not embedded.
func (r Recipe) MissingLicences() []string {
	var out []string
	for _, name := range r.LicenceFiles {
		if _, err := licenceText(name); err != nil {
			out = append(out, name)
		}
	}
	return out
}

// checkShape checks everything but the presence of the licence texts.
func (r Recipe) checkShape() error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrRecipe, r.ID, fmt.Sprintf(format, a...))
	}
	unpinned := func(format string, a ...any) error {
		return fmt.Errorf("%w: %w: %s: %s", ErrRecipe, ErrUnpinned, r.ID, fmt.Sprintf(format, a...))
	}
	switch {
	case !recipeID.MatchString(r.ID):
		return bad("the id is not a plain name")
	case !recipeID.MatchString(r.Version):
		return bad("the version %q is not a plain name", r.Version)
	case r.Type != pack.TypeSpeech:
		return bad("type %q, want %s", r.Type, pack.TypeSpeech)
	case strings.TrimSpace(r.Name) == "", strings.TrimSpace(r.License) == "", strings.TrimSpace(r.Attribution) == "":
		return bad("name, license and attribution are required")
	case len(r.LicenceFiles) == 0:
		return bad("no licence files")
	}
	pinned := func(what, url string, n int64, sum string) error {
		if err := checkSource(url); err != nil {
			return bad("%s: %v", what, err)
		}
		if sum == "" || n == 0 {
			return unpinned("%s: the size or SHA-256 is empty", what)
		}
		if n < 0 {
			return bad("%s: the size must be above 0", what)
		}
		if !sha256Hex.MatchString(sum) {
			return bad("%s: the SHA-256 must be 64 lowercase hex digits", what)
		}
		return nil
	}
	for _, f := range r.Files {
		if err := pinned(f.Name, f.URL, f.Bytes, f.SHA256); err != nil {
			return err
		}
	}
	for i, a := range r.Archives {
		if err := pinned(fmt.Sprintf("archives[%d]", i), a.URL, a.Bytes, a.SHA256); err != nil {
			return err
		}
		if len(a.Members) == 0 {
			return bad("archives[%d] has no members", i)
		}
		seen := map[string]bool{}
		for _, m := range a.Members {
			if err := checkMemberName(m.Member); err != nil {
				return bad("archives[%d]: %v", i, err)
			}
			if seen[m.Member] {
				return bad("archives[%d]: member %q twice", i, m.Member)
			}
			seen[m.Member] = true
			if m.SHA256 == "" || m.Bytes == 0 {
				return unpinned("member %q: the size or SHA-256 is empty", m.Member)
			}
		}
	}
	seen := map[string]bool{}
	for _, name := range r.LicenceFiles {
		if licenceNames[name] == "" {
			return bad("%q is not one of the embedded licence texts", name)
		}
		if seen[name] {
			return bad("licence file %q twice", name)
		}
		seen[name] = true
	}
	// The pack manifest checks names, roles, voices and the dictionary's
	// files; the licence files stand in with their own name and a dummy
	// hash here, as their texts may not be committed yet.
	m := r.baseManifest()
	for _, name := range r.LicenceFiles {
		m.Files = append(m.Files, pack.File{Name: licenceNames[name], Role: pack.RoleLicence, Bytes: 1, SHA256: strings.Repeat("0", 64)})
	}
	if err := m.Validate(); err != nil {
		if r.unpinned() {
			return unpinned("%v", err)
		}
		return bad("%v", err)
	}
	return nil
}

// unpinned reports whether any size or hash of r is empty.
func (r Recipe) unpinned() bool {
	for _, f := range r.Files {
		if f.SHA256 == "" || f.Bytes == 0 {
			return true
		}
	}
	for _, a := range r.Archives {
		for _, m := range a.Members {
			if m.SHA256 == "" || m.Bytes == 0 {
				return true
			}
		}
	}
	return false
}

// checkSource accepts only an allowed HTTPS source without sherpa or espeak.
func checkSource(url string) error {
	lower := strings.ToLower(url)
	for _, w := range forbiddenInURLs {
		if strings.Contains(lower, w) {
			return fmt.Errorf("the URL names %s", w)
		}
	}
	for _, p := range sourcePatterns {
		if p.MatchString(url) {
			return nil
		}
	}
	return errors.New("the URL is not an allowed HTTPS source pinned at a commit or release tag")
}

// checkMemberName accepts a relative archive member name of plain segments.
func checkMemberName(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, `\`) {
		return fmt.Errorf("member %q is not a relative name", name)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("member %q is not a plain relative name", name)
		}
	}
	return nil
}

// format is r's pack format (Kokoro when the recipe names none).
func (r Recipe) format() string {
	if r.Format == "" {
		return pack.FormatKokoroONNX
	}
	return r.Format
}

// baseManifest is r's pack manifest without the licence files.
func (r Recipe) baseManifest() pack.Manifest {
	m := pack.Manifest{ID: r.ID, Name: r.Name, Version: r.Version, Type: r.Type, Language: r.Language,
		License: r.License, Attribution: r.Attribution, Notice: r.Notice, Format: r.format()}
	for _, f := range r.Files {
		m.Files = append(m.Files, pack.File{Name: f.Name, Role: f.Role, Voice: f.Voice, Bytes: f.Bytes, SHA256: f.SHA256})
	}
	for _, a := range r.Archives {
		for _, mb := range a.Members {
			m.Files = append(m.Files, pack.File{Name: mb.Name, Role: mb.Role, Bytes: mb.Bytes, SHA256: mb.SHA256})
		}
	}
	return m
}

// Manifest is the manifest.json of r's pack: its files, the dictionary
// members, and the licence files under their pack names with the embedded
// texts' sizes and hashes. It is validated.
func (r Recipe) Manifest() (pack.Manifest, error) {
	m := r.baseManifest()
	for _, name := range r.LicenceFiles {
		text, err := licenceText(name)
		if err != nil {
			return pack.Manifest{}, fmt.Errorf("%w: %w: %s: %v", ErrRecipe, ErrUnpinned, r.ID, err)
		}
		sum := sha256.Sum256(text)
		m.Files = append(m.Files, pack.File{Name: licenceNames[name], Role: pack.RoleLicence, Bytes: int64(len(text)), SHA256: hex.EncodeToString(sum[:])})
	}
	if err := m.Validate(); err != nil {
		return pack.Manifest{}, fmt.Errorf("%w: %s: %v", ErrRecipe, r.ID, err)
	}
	return m, nil
}

// licenceText is the embedded text of the licence file name.
func licenceText(name string) ([]byte, error) {
	if licenceNames[name] == "" {
		return nil, fmt.Errorf("%q is not one of the embedded licence texts", name)
	}
	b, err := fs.ReadFile(licenceFS, path.Join(licenceDir, name))
	if err != nil {
		return nil, fmt.Errorf("licence text %s is not embedded", name)
	}
	if len(b) == 0 {
		return nil, fmt.Errorf("licence text %s is empty", name)
	}
	return b, nil
}
