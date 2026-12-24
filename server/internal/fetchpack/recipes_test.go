package fetchpack

import (
	"qinqin/internal/pack"

	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// pendingLicences are the licence texts a recipe lists that are not
// committed yet: without them that recipe refuses to install (ErrUnpinned).
// Empty since the jpreprocess v0.17.0 LICENSE was committed verbatim
// (2026-12-09); a recipe gaining a text adds it here until it is committed.
var pendingLicences = map[string][]string{}

// fetchContract is the recipe part of docs/contracts/speech/fetch.json.
type fetchContract struct {
	Recipe struct {
		Keys            []string          `json:"keys"`
		FileKeys        []string          `json:"fileKeys"`
		MemberKeys      []string          `json:"memberKeys"`
		URLPatterns     []string          `json:"urlPatterns"`
		ForbiddenInURLs []string          `json:"forbiddenInUrls"`
		Valid           []json.RawMessage `json:"valid"`
		Invalid         []struct {
			Name   string         `json:"name"`
			Base   string         `json:"base"`
			Change map[string]any `json:"change"`
			Reason string         `json:"reason"`
		} `json:"invalid"`
	} `json:"recipe"`
	Available struct {
		Answers []struct {
			Name   string `json:"name"`
			Answer struct {
				Packs []struct {
					ID      string `json:"id"`
					Bytes   int64  `json:"bytes"`
					License string `json:"license"`
				} `json:"packs"`
			} `json:"answer"`
		} `json:"answers"`
	} `json:"available"`
}

func readContract(t *testing.T) fetchContract {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "speech", "fetch.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c fetchContract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func embedded(t *testing.T) []Recipe {
	t.Helper()
	rs, err := Recipes()
	if err != nil {
		t.Fatalf("Recipes: %v", err)
	}
	return rs
}

// The embedded recipes are the plan's pinned inputs, which the contract's
// valid recipes are too: the same values, key for key.
func TestRecipesAreTheContractsRecipes(t *testing.T) {
	c := readContract(t)
	want := map[string]Recipe{}
	for _, raw := range c.Recipe.Valid {
		var r Recipe
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&r); err != nil {
			t.Fatal(err)
		}
		want[r.ID] = r
	}
	rs := embedded(t)
	if len(rs) != len(want) {
		t.Fatalf("%d recipes, the contract has %d", len(rs), len(want))
	}
	for _, r := range rs {
		if !reflect.DeepEqual(r, want[r.ID]) {
			t.Errorf("recipe %s differs from the contract's", r.ID)
		}
	}
	// The available answer's download sizes and licences.
	for _, p := range c.Available.Answers[0].Answer.Packs {
		r, ok := Find(p.ID)
		if !ok {
			t.Fatalf("no recipe %s", p.ID)
		}
		if r.Bytes() != p.Bytes || r.License != p.License {
			t.Errorf("%s: bytes %d license %q, the contract says %d %q", p.ID, r.Bytes(), r.License, p.Bytes, p.License)
		}
	}
}

// Every key of the contract is in recipes.json, and no other.
func TestRecipesJSONKeys(t *testing.T) {
	c := readContract(t)
	var raw struct {
		Recipes []map[string]json.RawMessage `json:"recipes"`
	}
	if err := json.Unmarshal(recipesJSON, &raw); err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string]json.RawMessage) []string {
		var out []string
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}
	sorted := func(s []string) []string { s = slices.Clone(s); slices.Sort(s); return s }
	for _, r := range raw.Recipes {
		if got := keys(r); !slices.Equal(got, sorted(c.Recipe.Keys)) {
			t.Errorf("recipe keys %v, want %v", got, sorted(c.Recipe.Keys))
		}
		var files []map[string]json.RawMessage
		json.Unmarshal(r["files"], &files)
		for _, f := range files {
			got := keys(f)
			got = slices.DeleteFunc(got, func(k string) bool { return k == "voice" }) // a voice file's own key
			if !slices.Equal(got, sorted(c.Recipe.FileKeys)) {
				t.Errorf("file keys %v, want %v", got, sorted(c.Recipe.FileKeys))
			}
		}
		var archives []struct {
			Members []map[string]json.RawMessage `json:"members"`
		}
		json.Unmarshal(r["archives"], &archives)
		for _, a := range archives {
			for _, m := range a.Members {
				if got := keys(m); !slices.Equal(got, sorted(c.Recipe.MemberKeys)) {
					t.Errorf("member keys %v, want %v", got, sorted(c.Recipe.MemberKeys))
				}
			}
		}
	}
}

// The recipe test of the plan: pinned sources only, 64-hex hashes, sizes
// above zero, licence files present, no sherpa or espeak.
func TestRecipesArePinned(t *testing.T) {
	c := readContract(t)
	var patterns []*regexp.Regexp
	for _, p := range c.Recipe.URLPatterns {
		patterns = append(patterns, regexp.MustCompile(p))
	}
	hex64 := regexp.MustCompile(`^[0-9a-f]{64}$`)
	url := func(id, u string) {
		t.Helper()
		ok := false
		for _, p := range patterns {
			ok = ok || p.MatchString(u)
		}
		if !ok {
			t.Errorf("%s: %s is not a pinned source", id, u)
		}
		for _, w := range c.Recipe.ForbiddenInURLs {
			if strings.Contains(strings.ToLower(u), w) {
				t.Errorf("%s: %s names %s", id, u, w)
			}
		}
	}
	pinned := func(id, what string, n int64, s string) {
		t.Helper()
		if n <= 0 || !hex64.MatchString(s) {
			t.Errorf("%s: %s: bytes %d sha256 %q", id, what, n, s)
		}
	}
	rs := embedded(t)
	if ids := []string{rs[0].ID, rs[1].ID}; !slices.Equal(ids, []string{"kokoro-ja", "kokoro-zh"}) {
		t.Errorf("recipes %v", ids)
	}
	for _, r := range rs {
		for _, f := range r.Files {
			url(r.ID, f.URL)
			pinned(r.ID, f.Name, f.Bytes, f.SHA256)
		}
		for _, a := range r.Archives {
			url(r.ID, a.URL)
			pinned(r.ID, a.URL, a.Bytes, a.SHA256)
			for _, m := range a.Members {
				pinned(r.ID, m.Member, m.Bytes, m.SHA256)
			}
		}
		if err := r.checkShape(); err != nil {
			t.Errorf("%s: %v", r.ID, err)
		}
		// Licence files: each one embedded, except the pending ones, which
		// keep the recipe from installing.
		if got, want := r.MissingLicences(), pendingLicences[r.ID]; !slices.Equal(got, want) {
			t.Errorf("%s: missing licence texts %v, pending %v", r.ID, got, want)
		}
		err := r.Validate()
		if len(pendingLicences[r.ID]) == 0 {
			if err != nil {
				t.Errorf("%s: %v", r.ID, err)
			}
			if _, err := r.Manifest(); err != nil {
				t.Errorf("%s: %v", r.ID, err)
			}
		} else if !errors.Is(err, ErrUnpinned) {
			t.Errorf("%s with a pending licence text: Validate = %v, want ErrUnpinned", r.ID, err)
		}
	}
	// The plan's dictionary: the nine files, 44,450,262 bytes.
	ja, _ := Find("kokoro-ja")
	var dict int64
	for _, m := range ja.Archives[0].Members {
		dict += m.Bytes
	}
	if len(ja.Archives[0].Members) != 9 || dict != 44450262 {
		t.Errorf("dictionary: %d members, %d bytes", len(ja.Archives[0].Members), dict)
	}
}

// set applies one fetch.json change ("files.0.url": value; null deletes) to
// the recipe's JSON.
func set(t *testing.T, doc map[string]any, path string, v any) {
	t.Helper()
	parts := strings.Split(path, ".")
	var cur any = doc
	for i, p := range parts {
		last := i == len(parts)-1
		switch node := cur.(type) {
		case map[string]any:
			if last {
				if v == nil {
					delete(node, p)
				} else {
					node[p] = v
				}
				return
			}
			cur = node[p]
		case []any:
			n, err := strconv.Atoi(p)
			if err != nil || n >= len(node) {
				t.Fatalf("bad path %s", path)
			}
			if last {
				node[n] = v
				return
			}
			cur = node[n]
		default:
			t.Fatalf("bad path %s", path)
		}
	}
}

func TestContractInvalidRecipes(t *testing.T) {
	c := readContract(t)
	if len(c.Recipe.Invalid) == 0 {
		t.Fatal("no invalid cases")
	}
	for _, inv := range c.Recipe.Invalid {
		t.Run(inv.Name, func(t *testing.T) {
			// The base is the valid recipe named (the first when none is).
			var doc map[string]any
			for _, raw := range c.Recipe.Valid {
				var d map[string]any
				if err := json.Unmarshal(raw, &d); err != nil {
					t.Fatal(err)
				}
				if doc == nil || d["id"] == inv.Base {
					doc = d
				}
			}
			if inv.Base != "" && doc["id"] != inv.Base {
				t.Fatalf("no valid recipe %s", inv.Base)
			}
			for k, v := range inv.Change {
				set(t, doc, k, v)
			}
			raw, _ := json.Marshal(doc)
			var r Recipe
			if err := json.Unmarshal(raw, &r); err != nil {
				t.Fatal(err)
			}
			if err := r.Validate(); !errors.Is(err, ErrRecipe) {
				t.Errorf("Validate = %v, want ErrRecipe (%s)", err, inv.Reason)
			}
			if err := r.checkShape(); err == nil {
				t.Errorf("the shape check accepts it (%s)", inv.Reason)
			}
		})
	}
}

func TestParseRecipesIsStrict(t *testing.T) {
	for name, raw := range map[string]string{
		"unknown key":    `{"version":1,"recipes":[{"id":"x","bogus":1}]}`,
		"version":        `{"version":2,"recipes":[]}`,
		"not json":       `{`,
		"a recipe twice": strings.Replace(string(recipesJSON), `"id": "kokoro-zh"`, `"id": "kokoro-ja"`, 1),
	} {
		if _, err := parseRecipes([]byte(raw)); !errors.Is(err, ErrRecipe) {
			t.Errorf("%s: parseRecipes = %v", name, err)
		}
	}
}

// Every embedded licence text has a pack name the server keeps as a licence
// text (LICENSE*, NOTICE*, ATTRIBUTION*), and every file under licences/ is
// one of them.
func TestLicenceFiles(t *testing.T) {
	entries, err := licenceFS.ReadDir(licenceDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if licenceNames[e.Name()] == "" {
			t.Errorf("licences/%s is no recipe's licence text", e.Name())
		}
	}
	for src, name := range licenceNames {
		lower := strings.ToLower(name)
		if !strings.HasPrefix(lower, "license") && !strings.HasPrefix(lower, "notice") && !strings.HasPrefix(lower, "attribution") {
			t.Errorf("%s is copied as %s, which the server does not keep as a licence text", src, name)
		}
	}
	for _, r := range embedded(t) {
		want := []string{"APACHE-2.0.txt", "KOKORO-ATTRIBUTION.md"}
		if r.Format == pack.FormatPiperONNX {
			// A Piper voice: its own attribution, the licence texts of its
			// chain and its model card (a downloaded licence file).
			want = []string{"PIPER-" + strings.ToUpper(r.ID[strings.LastIndex(r.ID, "-")+1:]) + "-ATTRIBUTION.md"}
			if !slices.ContainsFunc(r.Files, func(f RemoteFile) bool {
				return f.Role == pack.RoleLicence && f.Name == "ATTRIBUTION-MODEL_CARD.md" && strings.HasSuffix(f.URL, "/MODEL_CARD")
			}) {
				t.Errorf("%s does not carry its model card", r.ID)
			}
			for _, l := range strings.Split(r.License, " AND ") {
				want = append(want, l+".txt")
			}
		}
		for _, name := range want {
			if !slices.Contains(r.LicenceFiles, name) {
				t.Errorf("%s does not carry %s", r.ID, name)
			}
		}
	}
	ja, _ := Find("kokoro-ja")
	for _, name := range []string{"NAIST-JDIC-NOTICE.txt", "JPREPROCESS-LICENSE.txt"} {
		if !slices.Contains(ja.LicenceFiles, name) {
			t.Errorf("kokoro-ja does not carry %s", name)
		}
	}
}

// The committed licence texts are their sources byte for byte: the
// Apache-2.0 text is the one the repository already ships for Tesseract
// (the canonical apache.org file), and the naist-jdic notice is
// jpreprocess-naist-jdic 0.17.0's NOTICE.txt from the cargo registry, when
// QQ_CARGO_REGISTRY names a registry source directory (the maintainer's
// machine). Nothing is written.
func TestLicenceTextsAreVerbatim(t *testing.T) {
	apache, _ := licenceText("APACHE-2.0.txt")
	repo, err := os.ReadFile(filepath.Join("..", "..", "..", "apps", "web", "static", "TESSERACT-APACHE-2.0.TXT"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(apache, repo) {
		t.Error("licences/APACHE-2.0.txt is not the repository's Apache-2.0 text")
	}
	if got := sum(apache); got != "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30" {
		t.Errorf("Apache-2.0 text SHA-256 %s is not apache.org's LICENSE-2.0.txt", got)
	}
	// jpreprocess v0.17.0's LICENSE (BSD-3-Clause), from
	// https://raw.githubusercontent.com/jpreprocess/jpreprocess/v0.17.0/LICENSE
	jp, _ := licenceText("JPREPROCESS-LICENSE.txt")
	if got := sum(jp); got != "f8767dd00ac8757073b3ebd9dc8bce90cad4b6a507b7ada33b7aa3448f1bf555" {
		t.Errorf("jpreprocess LICENSE SHA-256 %s is not jpreprocess v0.17.0's LICENSE", got)
	}
	notice, _ := licenceText("NAIST-JDIC-NOTICE.txt")
	if got := sum(notice); got != "f432d87128cdf954ebdb1419864af37436b0af6fe3d39d653c47f063a4f8fde1" {
		t.Errorf("naist-jdic notice SHA-256 %s", got)
	}
	reg := os.Getenv("QQ_CARGO_REGISTRY")
	if reg == "" {
		t.Skip("QQ_CARGO_REGISTRY unset: the byte compare against the cargo registry runs on the maintainer's machine")
	}
	src, err := os.ReadFile(filepath.Join(reg, "jpreprocess-naist-jdic-0.17.0", "NOTICE.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(notice, src) {
		t.Error("licences/NAIST-JDIC-NOTICE.txt is not the crate's NOTICE.txt")
	}
}

// The real dictionary archive, when QQ_NAIST_JDIC_TARBALL names a local
// copy (the maintainer's machine): its size and hash match the recipe and
// the extractor takes exactly its nine members.
func TestTheRealDictionaryArchive(t *testing.T) {
	src := os.Getenv("QQ_NAIST_JDIC_TARBALL")
	if src == "" {
		t.Skip("QQ_NAIST_JDIC_TARBALL unset: runs on the maintainer's machine")
	}
	ja, _ := Find("kokoro-ja")
	a := ja.Archives[0]
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(b)) != a.Bytes || sum(b) != a.SHA256 {
		t.Fatalf("the archive is %d bytes, %s", len(b), sum(b))
	}
	if err := extract(src, a, t.TempDir(), nil); err != nil {
		t.Fatalf("extract: %v", err)
	}
}
