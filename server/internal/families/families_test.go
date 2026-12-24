package families_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/families"
	"qinqin/internal/pack"
)

func TestTypeAndFormatAreThePackSystems(t *testing.T) {
	if families.Type != pack.TypeFamilies || families.Format != pack.FormatFamiliesTSV {
		t.Fatalf("families %s/%s, pack %s/%s", families.Type, families.Format, pack.TypeFamilies, pack.FormatFamiliesTSV)
	}
}

// packFixture is docs/contracts/families/pack.json.
type packFixture struct {
	Cases []struct {
		Name  string      `json:"name"`
		Lines []string    `json:"lines"`
		Links [][2]string `json:"links"`
		Error string      `json:"error"`
	} `json:"cases"`
}

func TestParseLinksFollowsTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/families/pack.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx packFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			links, err := families.ParseLinks(strings.NewReader(strings.Join(c.Lines, "\n")))
			if c.Error != "" {
				if err == nil || !strings.Contains(err.Error(), c.Error) {
					t.Fatalf("error %v, want one containing %q", err, c.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := make([][2]string, len(links))
			for i, l := range links {
				got[i] = [2]string{l.Word, l.From}
			}
			if !reflect.DeepEqual(got, c.Links) {
				t.Fatalf("links %v, want %v", got, c.Links)
			}
		})
	}
}

func TestWriteLinksReadsBack(t *testing.T) {
	in := []families.Link{{Word: "Fahrer", From: "fahren"}, {Word: "учительница", From: "учитель"}}
	var b bytes.Buffer
	if err := families.WriteLinks(&b, in); err != nil {
		t.Fatal(err)
	}
	out, err := families.ParseLinks(&b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(out, in) {
		t.Fatalf("read back %v, want %v", out, in)
	}
	if err := families.WriteLinks(&b, []families.Link{{Word: "a", From: "a"}}); err == nil {
		t.Fatal("a word made from itself was written")
	}
}

func TestKeyFoldsCaseAndYo(t *testing.T) {
	for in, want := range map[string]string{"Essen": "essen", "Ёлка": "елка", "ПРИЁМ": "прием"} {
		if got := families.Key(in); got != want {
			t.Errorf("Key(%q) = %q, want %q", in, got, want)
		}
	}
}
