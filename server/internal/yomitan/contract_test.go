package yomitan_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/yomitan"
)

func readContract(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "yomitan", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// canonical re-encodes v through JSON so fixture values and Go values compare as data.
func canonical(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestStructuredContentContract(t *testing.T) {
	var fx struct {
		Limits struct {
			MaxDepth      int `json:"maxDepth"`
			MaxNodes      int `json:"maxNodes"`
			MaxTextBytes  int `json:"maxTextBytes"`
			MaxPlainRunes int `json:"maxPlainRunes"`
		} `json:"limits"`
		Cases []struct {
			Name   string          `json:"name"`
			Images []string        `json:"images"`
			Input  json.RawMessage `json:"input"`
			Rich   json.RawMessage `json:"rich"`
			Text   string          `json:"text"`
		} `json:"cases"`
	}
	readContract(t, "structured-content.json", &fx)
	if fx.Limits.MaxDepth != yomitan.MaxDepth || fx.Limits.MaxNodes != yomitan.MaxNodes ||
		fx.Limits.MaxTextBytes != yomitan.MaxTextBytes || fx.Limits.MaxPlainRunes != yomitan.MaxPlainRunes {
		t.Errorf("limits %+v differ from the package's", fx.Limits)
	}
	if len(fx.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			isImage := func(p string) bool { return slices.Contains(c.Images, p) }
			nodes := yomitan.Sanitize(c.Input, isImage)
			var want any
			if err := json.Unmarshal(c.Rich, &want); err != nil {
				t.Fatal(err)
			}
			if got := canonical(t, nodes); !reflect.DeepEqual(got, want) {
				gotJSON, _ := json.Marshal(nodes)
				t.Errorf("rich = %s, want %s", gotJSON, c.Rich)
			}
			if got := yomitan.PlainText(nodes); got != c.Text {
				t.Errorf("text = %q, want %q", got, c.Text)
			}
		})
	}
}

func TestMappingContractIndex(t *testing.T) {
	var fx struct {
		License string `json:"license"`
		Index   []struct {
			Name     string          `json:"name"`
			Index    json.RawMessage `json:"index"`
			Language string          `json:"language"`
			Manifest map[string]any  `json:"manifest"`
			Refused  string          `json:"refused"`
		} `json:"index"`
	}
	readContract(t, "mapping.json", &fx)
	if fx.License != yomitan.License {
		t.Errorf("licence %q, the package's %q", fx.License, yomitan.License)
	}
	for _, c := range fx.Index {
		t.Run(c.Name, func(t *testing.T) {
			ix, err := yomitan.ParseIndex(c.Index)
			if err == nil {
				var m any
				m, err = yomitan.ManifestFor(ix, c.Language)
				if c.Refused == "" && err == nil {
					if got := canonical(t, m); !reflect.DeepEqual(got, canonical(t, c.Manifest)) {
						t.Errorf("manifest = %v, want %v", got, c.Manifest)
					}
					return
				}
			}
			if c.Refused == "" {
				t.Fatalf("refused: %v", err)
			}
			if err == nil {
				t.Fatalf("accepted, want refused (%s)", c.Refused)
			}
			if !strings.Contains(err.Error(), c.Refused) && !(c.Refused == "language_required" && yomitan.IsLanguageRequired(err)) {
				t.Errorf("error %q does not name %q", err, c.Refused)
			}
		})
	}
}

func TestMappingContractRows(t *testing.T) {
	var fx struct {
		Tags map[string]struct {
			Category string `json:"category"`
			Notes    string `json:"notes"`
		} `json:"tags"`
		Terms []struct {
			Name    string          `json:"name"`
			Format  int             `json:"format"`
			Images  []string        `json:"images"`
			Row     json.RawMessage `json:"row"`
			Term    json.RawMessage `json:"term"`
			Refused string          `json:"refused"`
		} `json:"terms"`
		Kanji []struct {
			Name    string          `json:"name"`
			Format  int             `json:"format"`
			Row     json.RawMessage `json:"row"`
			Freq    string          `json:"freq"`
			Kanji   json.RawMessage `json:"kanji"`
			Refused string          `json:"refused"`
		} `json:"kanji"`
	}
	readContract(t, "mapping.json", &fx)
	tags := yomitan.Tags{}
	for name, tg := range fx.Tags {
		tags[name] = yomitan.Tag{Name: name, Category: tg.Category, Notes: tg.Notes}
	}
	for _, c := range fx.Terms {
		t.Run("term "+c.Name, func(t *testing.T) {
			isImage := func(p string) bool { return slices.Contains(c.Images, p) }
			term, ok, err := yomitan.ParseTerm(c.Row, c.Format, tags, isImage)
			if c.Refused != "" {
				if err == nil || !strings.Contains(err.Error(), c.Refused) {
					t.Fatalf("error %v, want one naming %q", err, c.Refused)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal(c.Term, &want); err != nil {
				t.Fatal(err)
			}
			if want == nil {
				if ok {
					t.Fatalf("a sense %+v, want none", term)
				}
				return
			}
			if !ok {
				t.Fatal("no sense")
			}
			if got := canonical(t, term); !reflect.DeepEqual(got, want) {
				gotJSON, _ := json.Marshal(term)
				t.Errorf("term = %s, want %s", gotJSON, c.Term)
			}
		})
	}
	for _, c := range fx.Kanji {
		t.Run("kanji "+c.Name, func(t *testing.T) {
			k, err := yomitan.ParseKanji(c.Row, c.Format, tags, c.Freq)
			if c.Refused != "" {
				if err == nil || !strings.Contains(err.Error(), c.Refused) {
					t.Fatalf("error %v, want one naming %q", err, c.Refused)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal(c.Kanji, &want); err != nil {
				t.Fatal(err)
			}
			if got := canonical(t, k); !reflect.DeepEqual(got, want) {
				gotJSON, _ := json.Marshal(k)
				t.Errorf("kanji = %s, want %s", gotJSON, c.Kanji)
			}
		})
	}
}
