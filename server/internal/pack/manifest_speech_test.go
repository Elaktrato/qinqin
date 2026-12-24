package pack_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/pack"
)

// speechFixture is docs/contracts/speech/manifest.json.
type speechFixture struct {
	DictFiles []string `json:"dictFiles"`
	Roles     []string `json:"roles"`
	Valid     []struct {
		Name     string          `json:"name"`
		Manifest json.RawMessage `json:"manifest"`
	} `json:"valid"`
	Invalid []struct {
		Name   string         `json:"name"`
		Base   string         `json:"base"`
		Change map[string]any `json:"change"`
		Reason string         `json:"reason"`
	} `json:"invalid"`
}

func readSpeechFixture(t *testing.T) speechFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "contracts", "speech", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx speechFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Valid) == 0 || len(fx.Invalid) == 0 {
		t.Fatal("the fixture has no cases")
	}
	return fx
}

// applyChange applies the fixture's dotted paths to a decoded manifest: the
// last segment is set to the value, or deleted when the value is null; an
// array index one past the end appends.
func applyChange(t *testing.T, doc map[string]any, change map[string]any) {
	t.Helper()
	for path, value := range change {
		segs := strings.Split(path, ".")
		var cur any = doc
		for _, seg := range segs[:len(segs)-1] {
			switch c := cur.(type) {
			case map[string]any:
				cur = c[seg]
			case []any:
				i, err := strconv.Atoi(seg)
				if err != nil || i < 0 || i >= len(c) {
					t.Fatalf("change %s: no element %s", path, seg)
				}
				cur = c[i]
			default:
				t.Fatalf("change %s: %s is not a container", path, seg)
			}
		}
		last := segs[len(segs)-1]
		switch c := cur.(type) {
		case map[string]any:
			if value == nil {
				delete(c, last)
			} else {
				c[last] = value
			}
		case []any:
			i, err := strconv.Atoi(last)
			if err != nil || i < 0 || i > len(c) {
				t.Fatalf("change %s: no element %s", path, last)
			}
			if i == len(c) {
				t.Fatalf("change %s: appending is not supported", path)
			}
			c[i] = value
		default:
			t.Fatalf("change %s: the parent is not a container", path)
		}
	}
}

func decodeManifest(t *testing.T, raw []byte) pack.Manifest {
	t.Helper()
	var m pack.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m.Normalize()
	return m
}

// The speech pack manifest follows docs/contracts/speech/manifest.json: the
// valid cases validate and every invalid case is refused for its own reason.
func TestSpeechManifestFollowsTheContract(t *testing.T) {
	fx := readSpeechFixture(t)
	if !slices.Equal(fx.DictFiles, pack.SpeechDictFiles) {
		t.Errorf("dictFiles %v, the server %v", fx.DictFiles, pack.SpeechDictFiles)
	}
	if !slices.Equal(fx.Roles, pack.SpeechRoles) {
		t.Errorf("roles %v, the server %v", fx.Roles, pack.SpeechRoles)
	}
	bases := map[string]json.RawMessage{}
	for _, c := range fx.Valid {
		bases[c.Name] = c.Manifest
		if err := decodeManifest(t, c.Manifest).Validate(); err != nil {
			t.Errorf("valid %q: %v", c.Name, err)
		}
	}
	// The words each refusal must name, so a case cannot pass by failing for
	// another reason. A new invalid case needs its entry here.
	want := map[string]string{
		"an unknown role":                       "role",
		"no model":                              "one model",
		"two models":                            "one model",
		"Spanish":                               "ja or zh",
		"g2p-dict on zh":                        "g2p-dict",
		"a voice without voice":                 "female or male",
		"two female voices":                     "one female and one male",
		"voice on a file that is not a voice":   "only a voice file",
		"ja without its dictionary":             "naist-jdic",
		"a dictionary file outside naist-jdic/": "naist-jdic/",
		"a .. segment":                          "file name",
		"a folder for a model":                  "folder",
		"another format":                        "kokoro-onnx-1",
		"a hash in upper case":                  "sha256",
		"no files":                              "one model",
		"a config in a Kokoro pack":             "config files are for piper-onnx-1",
		"a voice on a Kokoro model":             "states no voice",
		"Piper in Croatian":                     "de, en, es, pt, ru",
		"a Piper voice without its config":      "one config file",
		"a Piper model without a voice":         "states its voice",
		"a tokenizer in a Piper voice":          "model, config and licence",
		"a Piper file in a folder":              "root",
	}
	for _, c := range fx.Invalid {
		base, ok := bases[c.Base]
		if !ok {
			t.Errorf("invalid %q: no valid case %q", c.Name, c.Base)
			continue
		}
		doc := map[string]any{}
		if err := json.Unmarshal(base, &doc); err != nil {
			t.Fatal(err)
		}
		applyChange(t, doc, c.Change)
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		err = decodeManifest(t, raw).Validate()
		words, named := want[c.Name]
		switch {
		case !named:
			t.Errorf("invalid %q (%s): no expected words in the test", c.Name, c.Reason)
		case err == nil:
			t.Errorf("invalid %q (%s): accepted", c.Name, c.Reason)
		case !strings.Contains(err.Error(), words):
			t.Errorf("invalid %q (%s): %v, want it to name %q", c.Name, c.Reason, err, words)
		}
	}
}

// The rules the fixture does not spell out: safe names, sizes, duplicates,
// and files belong to speech packs only.
func TestSpeechManifestRules(t *testing.T) {
	fx := readSpeechFixture(t)
	valid := decodeManifest(t, fx.Valid[0].Manifest) // kokoro-zh
	for name, tc := range map[string]struct {
		mutate func(m *pack.Manifest)
		want   string
	}{
		"an absolute name":      {func(m *pack.Manifest) { m.Files[4].Name = "/LICENSE" }, "file name"},
		"a backslash":           {func(m *pack.Manifest) { m.Files[4].Name = `x\LICENSE` }, "file name"},
		"a dot segment":         {func(m *pack.Manifest) { m.Files[4].Name = "./LICENSE" }, "file name"},
		"an empty name":         {func(m *pack.Manifest) { m.Files[4].Name = "" }, "file name"},
		"a space":               {func(m *pack.Manifest) { m.Files[4].Name = "LICENSE " }, "file name"},
		"the manifest itself":   {func(m *pack.Manifest) { m.Files[4].Name = "manifest.json" }, "manifest.json"},
		"a name twice":          {func(m *pack.Manifest) { m.Files[5].Name = "LICENSE" }, "twice"},
		"no bytes":              {func(m *pack.Manifest) { m.Files[0].Bytes = 0 }, "bytes"},
		"a short hash":          {func(m *pack.Manifest) { m.Files[0].SHA256 = "abc" }, "sha256"},
		"no tokenizer":          {func(m *pack.Manifest) { m.Files[3].Role = "licence" }, "one tokenizer"},
		"one voice":             {func(m *pack.Manifest) { m.Files[2].Role, m.Files[2].Voice = "licence", "" }, "two voice"},
		"a voice of a new kind": {func(m *pack.Manifest) { m.Files[2].Voice = "child" }, "female or male"},
	} {
		m := valid
		m.Files = slices.Clone(valid.Files)
		tc.mutate(&m)
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Validate = %v, want an error naming %q", name, err, tc.want)
		}
	}
	// Files belong to speech packs; a dictionary that states them is refused.
	m := fixtureManifest
	m.Files = []pack.File{{Name: "a", Role: "model", Bytes: 1, SHA256: strings.Repeat("a", 64)}}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "speech") {
		t.Errorf("a dictionary with files: Validate = %v, want an error naming speech", err)
	}
	// kokoro-onnx-1 is the speech type's own format.
	m = fixtureManifest
	m.Format = pack.FormatKokoroONNX
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "speech") {
		t.Errorf("a dictionary with kokoro-onnx-1: Validate = %v, want an error naming speech", err)
	}
	// A speech pack states one language.
	m = valid
	m.Language, m.Languages = "", []string{"zh"}
	if err := m.Validate(); err == nil {
		t.Error("a speech pack with languages was accepted")
	}
}

// The voice files of a manifest by voice, and the files of a role.
func TestSpeechManifestLookups(t *testing.T) {
	fx := readSpeechFixture(t)
	m := decodeManifest(t, fx.Valid[1].Manifest) // kokoro-ja
	if f, ok := m.SpeechFile(pack.RoleModel, ""); !ok || f.Name != "model_quantized.onnx" {
		t.Errorf("model %+v %v", f, ok)
	}
	if f, ok := m.SpeechFile(pack.RoleVoice, pack.VoiceMale); !ok || f.Name != "jm_kumo.bin" {
		t.Errorf("male voice %+v %v", f, ok)
	}
	if _, ok := m.SpeechFile(pack.RoleTokenizer, pack.VoiceMale); ok {
		t.Error("a tokenizer found by voice")
	}
	if got := m.LicenceFiles(); !slices.Equal(got, []string{"LICENSE"}) {
		t.Errorf("licence files %v", got)
	}
}
