package textimport

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

const pdfFixturePath = "../../../../docs/contracts/library/pdf.json"

type pdfFixture struct {
	Limits struct {
		MaxBytes      int `json:"maxBytes"`
		MaxPages      int `json:"maxPages"`
		ParseSeconds  int `json:"parseSeconds"`
		LabelMaxChars int `json:"labelMaxChars"`
	} `json:"limits"`
	Kind        string `json:"kind"`
	Format      string `json:"format"`
	Source      string `json:"source"`
	TitlePrefix string `json:"titlePrefix"`
	Payload     struct {
		Keys     []string `json:"keys"`
		PageKeys []string `json:"pageKeys"`
	} `json:"payload"`
	Pages []struct {
		Name      string          `json:"name"`
		Language  string          `json:"language"`
		Input     json.RawMessage `json:"input"`
		WantTitle string          `json:"wantTitle"`
		Want      []struct {
			Title      string   `json:"title"`
			Page       int      `json:"page"`
			Vertical   bool     `json:"vertical"`
			Paragraphs []string `json:"paragraphs"`
		} `json:"want"`
	} `json:"pages"`
	Refused []struct {
		Name  string `json:"name"`
		Raw   string `json:"raw"`
		Error string `json:"error"`
	} `json:"refused"`
}

func loadPDFFixture(t *testing.T) pdfFixture {
	t.Helper()
	raw, err := os.ReadFile(pdfFixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var fx pdfFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func TestPDFContractConstants(t *testing.T) {
	fx := loadPDFFixture(t)
	if fx.Limits.MaxBytes != MaxBytes || fx.Limits.MaxPages != pdfMaxPages || fx.Limits.LabelMaxChars != pdfLabelMaxChars {
		t.Errorf("limits differ from the fixture: %+v", fx.Limits)
	}
	if fx.Kind != KindPDF || fx.Format != string(FormatPDF) || fx.Source != sourceFor(KindPDF, FormatPDF) || fx.TitlePrefix != pdfTitlePrefix {
		t.Errorf("kind, format, source or title prefix differ: %+v", fx)
	}
	// The payload's keys are the JSON names of pdfPayload and pdfPage.
	var p pdfPayload
	p.Pages = []pdfPage{{}}
	raw, _ := json.Marshal(p)
	var keys map[string]json.RawMessage
	_ = json.Unmarshal(raw, &keys)
	if len(keys) != len(fx.Payload.Keys) {
		t.Errorf("payload keys %s, fixture %v", raw, fx.Payload.Keys)
	}
	for _, k := range fx.Payload.Keys {
		if _, ok := keys[k]; !ok {
			t.Errorf("payload has no %q", k)
		}
	}
	page, _ := json.Marshal(pdfPage{})
	for _, k := range fx.Payload.PageKeys {
		if !strings.Contains(string(page), `"`+k+`"`) {
			t.Errorf("page has no %q: %s", k, page)
		}
	}
}

func TestPDFContractPages(t *testing.T) {
	fx := loadPDFFixture(t)
	for _, c := range fx.Pages {
		r, err := Importer{}.Import(context.Background(), Input{Kind: KindPDF, Data: c.Input, WorkspaceLanguage: c.Language})
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if r.Format != FormatPDF || r.Source != "pdf" || r.Title != c.WantTitle || r.Encoding != "UTF-8" {
			t.Errorf("%s: format %q source %q title %q encoding %q", c.Name, r.Format, r.Source, r.Title, r.Encoding)
		}
		if len(r.Chapters) != len(c.Want) {
			t.Errorf("%s: %d chapters, want %d", c.Name, len(r.Chapters), len(c.Want))
			continue
		}
		for i, w := range c.Want {
			got := r.Chapters[i]
			paras := plain(r.Chapters[i : i+1])[0].Paragraphs
			if got.Title != w.Title || got.Page != w.Page || got.Vertical != w.Vertical || strings.Join(paras, "|") != strings.Join(w.Paragraphs, "|") {
				t.Errorf("%s: chapter %d = %q page %d vertical %v %q, want %+v", c.Name, i, got.Title, got.Page, got.Vertical, paras, w)
			}
		}
	}
}

func TestPDFContractRefused(t *testing.T) {
	fx := loadPDFFixture(t)
	codes := map[string]error{"import_unsupported": ErrUnsupported, "import_empty": ErrEmpty, "too_large": ErrTooLarge}
	for _, c := range fx.Refused {
		_, err := Importer{}.Import(context.Background(), Input{Kind: KindPDF, Data: []byte(c.Raw), WorkspaceLanguage: "zh"})
		if want := codes[c.Error]; want == nil || !errors.Is(err, want) {
			t.Errorf("%s: %v, want %s", c.Name, err, c.Error)
		}
	}
}

// A long page is cut like a long chapter; every part keeps the page's number.
func TestPDFLongPageKeepsItsNumber(t *testing.T) {
	line := strings.Repeat("天", 99) + "。"
	text := strings.Repeat(line+"\n", 150)
	raw, _ := json.Marshal(pdfPayload{Pages: []pdfPage{{Page: 7, Label: "7", Text: text}}})
	r, err := Importer{}.Import(context.Background(), Input{Kind: KindPDF, Data: raw, WorkspaceLanguage: "zh"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Chapters) != 2 || r.Chapters[0].Page != 7 || r.Chapters[1].Page != 7 || r.Chapters[1].Title != "p. 7 (2)" {
		t.Fatalf("%+v", titles(r))
	}
}

// Too many pages is too large, before any text is read.
func TestPDFTooManyPages(t *testing.T) {
	p := pdfPayload{}
	for i := 1; i <= pdfMaxPages+1; i++ {
		p.Pages = append(p.Pages, pdfPage{Page: i, Text: "水"})
	}
	raw, _ := json.Marshal(p)
	if _, err := (Importer{}).Import(context.Background(), Input{Kind: KindPDF, Data: raw, WorkspaceLanguage: "zh"}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("%v", err)
	}
}
