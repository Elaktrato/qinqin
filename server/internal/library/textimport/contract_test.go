package textimport

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"

	"qinqin/internal/library"
)

const fixturePath = "../../../../docs/contracts/library/import.json"

type fxChapter struct {
	Title      string     `json:"title"`
	Paragraphs []string   `json:"paragraphs"`
	Cues       [][2]int64 `json:"cues,omitempty"`
}

type fixture struct {
	MaxBytes        int               `json:"maxBytes"`
	PreviewChapters int               `json:"previewChapters"`
	ChapterMaxChars int               `json:"chapterMaxChars"`
	HeadingMaxChars int               `json:"headingMaxChars"`
	TitleMaxChars   int               `json:"titleMaxChars"`
	CueMaxMs        int64             `json:"cueMaxMs"`
	Kinds           []string          `json:"kinds"`
	Extensions      map[string]string `json:"extensions"`
	Sources         map[string]string `json:"sources"`
	Chapters        []struct {
		Name   string      `json:"name"`
		Input  string      `json:"input"`
		Want   []fxChapter `json:"want"`
		Repeat *struct {
			Line  string `json:"line"`
			Times int    `json:"times"`
		} `json:"repeat"`
		WantTitles     []string `json:"wantTitles"`
		WantParagraphs []int    `json:"wantParagraphs"`
	} `json:"chapters"`
	Subtitles []struct {
		Name   string      `json:"name"`
		Format string      `json:"format"`
		Input  string      `json:"input"`
		Want   []fxChapter `json:"want"`
	} `json:"subtitles"`
	SubtitleLines struct {
		Cases []struct {
			Name     string          `json:"name"`
			Filename string          `json:"filename"`
			Input    string          `json:"input"`
			Want     json.RawMessage `json:"want"`
		} `json:"cases"`
		Refused []struct {
			Name     string `json:"name"`
			Filename string `json:"filename"`
			Input    string `json:"input"`
			Error    string `json:"error"`
		} `json:"refused"`
	} `json:"subtitleLines"`
	Language struct {
		KanaShare         float64 `json:"kanaShare"`
		MarkerShare       float64 `json:"markerShare"`
		SimplifiedMarkers string  `json:"simplifiedMarkers"`
		Cases             []struct {
			Text      string `json:"text"`
			Workspace string `json:"workspace"`
			Detected  string `json:"detected"`
			Empty     bool   `json:"empty"`
		} `json:"cases"`
	} `json:"language"`
	Encodings struct {
		Threshold float64 `json:"threshold"`
		Cases     []struct {
			Name     string `json:"name"`
			Encoding string `json:"encoding"`
			BOM      bool   `json:"bom"`
			Language string `json:"language"`
			Text     string `json:"text"`
		} `json:"cases"`
		Refused []struct {
			Name string `json:"name"`
			Hex  string `json:"hex"`
		} `json:"refused"`
	} `json:"encodings"`
	Titles []struct {
		Kind     string `json:"kind"`
		Filename string `json:"filename"`
		Text     string `json:"text"`
		Title    string `json:"title"`
		Want     string `json:"want"`
	} `json:"titles"`
	Errors []string `json:"errors"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func plain(chs []library.Chapter) []fxChapter {
	out := []fxChapter{}
	for _, c := range chs {
		fc := fxChapter{Title: c.Title, Paragraphs: []string{}}
		for _, p := range c.Paragraphs {
			var b strings.Builder
			for _, r := range p {
				b.WriteString(r.Text)
			}
			fc.Paragraphs = append(fc.Paragraphs, b.String())
		}
		for _, q := range c.Cues {
			fc.Cues = append(fc.Cues, [2]int64{q.Start, q.End})
		}
		out = append(out, fc)
	}
	return out
}

func sameChapters(t *testing.T, name string, got []library.Chapter, want []fxChapter) {
	t.Helper()
	g, _ := json.Marshal(plain(got))
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("%s:\n got %s\nwant %s", name, g, w)
	}
}

func TestContractConstants(t *testing.T) {
	fx := loadFixture(t)
	if fx.MaxBytes != MaxBytes || fx.PreviewChapters != PreviewChapters || fx.ChapterMaxChars != chapterMaxChars ||
		fx.HeadingMaxChars != headingMaxChars || fx.TitleMaxChars != titleMaxChars || fx.CueMaxMs != cueMaxMs {
		t.Errorf("constants differ from the fixture: %+v", fx)
	}
	if fx.Language.KanaShare != kanaShare || fx.Language.MarkerShare != markerShare || fx.Language.SimplifiedMarkers != simplifiedMarkers {
		t.Error("language rule differs from the fixture")
	}
	if fx.Encodings.Threshold != encodingThreshold {
		t.Error("encoding threshold differs from the fixture")
	}
	if len(fx.Kinds) != 4 || fx.Kinds[0] != KindPaste || fx.Kinds[1] != KindFile || fx.Kinds[2] != KindURL || fx.Kinds[3] != KindPDF {
		t.Errorf("kinds %v", fx.Kinds)
	}
	if len(fx.Extensions) != len(extensions) {
		t.Errorf("extensions %v, code %v", fx.Extensions, extensions)
	}
	for ext, f := range fx.Extensions {
		if string(extensions[ext]) != f {
			t.Errorf("extension %s: %s, code %s", ext, f, extensions[ext])
		}
	}
	for key, want := range fx.Sources {
		kind, format, _ := strings.Cut(key, ":")
		if got := sourceFor(kind, Format(format)); got != want {
			t.Errorf("source of %s: %s, want %s", key, got, want)
		}
	}
}

func TestContractChapters(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Chapters {
		in := c.Input
		if c.Repeat != nil {
			in += strings.Repeat("\n"+c.Repeat.Line, c.Repeat.Times)
		}
		got, err := textChapters(in)
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if c.Repeat != nil {
			var titles []string
			var counts []int
			for _, ch := range got {
				titles = append(titles, ch.Title)
				counts = append(counts, len(ch.Paragraphs))
			}
			if strings.Join(titles, "|") != strings.Join(c.WantTitles, "|") || len(counts) != len(c.WantParagraphs) {
				t.Errorf("%s: titles %q counts %v", c.Name, titles, counts)
				continue
			}
			for i := range counts {
				if counts[i] != c.WantParagraphs[i] {
					t.Errorf("%s: counts %v", c.Name, counts)
				}
			}
			continue
		}
		sameChapters(t, c.Name, got, c.Want)
	}
}

func TestContractSubtitles(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Subtitles {
		got, err := subtitleChapters(c.Input, Format(c.Format))
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		sameChapters(t, c.Name, got, c.Want)
	}
}

// A second subtitle (#554): the same reader, its lines as the answer of lines=1, no language required.
func TestContractSubtitleLines(t *testing.T) {
	fx := loadFixture(t)
	if len(fx.SubtitleLines.Cases) == 0 || len(fx.SubtitleLines.Refused) == 0 {
		t.Fatal("no subtitleLines cases")
	}
	for _, c := range fx.SubtitleLines.Cases {
		got, err := ReadSubtitleLines(c.Filename, []byte(c.Input), "zh")
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		g, _ := json.Marshal(got)
		var want, have any
		json.Unmarshal(c.Want, &want)
		json.Unmarshal(g, &have)
		w, _ := json.Marshal(want)
		h, _ := json.Marshal(have)
		if string(w) != string(h) {
			t.Errorf("%s:\n got %s\nwant %s", c.Name, h, w)
		}
	}
	codes := map[error]string{ErrUnsupported: "import_unsupported", ErrEmpty: "import_empty"}
	for _, c := range fx.SubtitleLines.Refused {
		_, err := ReadSubtitleLines(c.Filename, []byte(c.Input), "zh")
		if codes[err] != c.Error {
			t.Errorf("%s: %v, want %s", c.Name, err, c.Error)
		}
	}
}

func TestContractLanguage(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Language.Cases {
		got, err := detectLanguage(c.Text, c.Workspace)
		if c.Empty {
			if !errors.Is(err, ErrEmpty) {
				t.Errorf("%q: %q, %v; want ErrEmpty", c.Text, got, err)
			}
			continue
		}
		if err != nil || got != c.Detected {
			t.Errorf("%q: %q, %v; want %q", c.Text, got, err, c.Detected)
		}
	}
}

func encoderFor(t *testing.T, name string, bom bool) encoding.Encoding {
	t.Helper()
	switch name {
	case "Shift_JIS":
		return japanese.ShiftJIS
	case "EUC-JP":
		return japanese.EUCJP
	case "GB18030":
		return simplifiedchinese.GB18030
	case "Big5":
		return traditionalchinese.Big5
	case "UTF-16LE":
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
	case "UTF-16BE":
		return unicode.UTF16(unicode.BigEndian, unicode.UseBOM)
	case "UTF-8":
		if bom {
			return unicode.UTF8BOM
		}
		return unicode.UTF8
	}
	t.Fatalf("unknown encoding %s", name)
	return nil
}

func TestContractEncodings(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Encodings.Cases {
		data, err := encoderFor(t, c.Encoding, c.BOM).NewEncoder().Bytes([]byte(c.Text))
		if err != nil {
			t.Fatalf("%s: encode: %v", c.Name, err)
		}
		text, enc, err := decode(data, c.Language)
		if err != nil || enc != c.Encoding || text != c.Text {
			t.Errorf("%s: %q as %s, %v", c.Name, text, enc, err)
		}
	}
	for _, c := range fx.Encodings.Refused {
		data, _ := hex.DecodeString(c.Hex)
		if _, enc, err := decode(data, "ja"); !errors.Is(err, ErrEncoding) {
			t.Errorf("%s: read as %s, %v", c.Name, enc, err)
		}
	}
}

func TestContractTitles(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Titles {
		chs, err := textChapters(c.Text)
		if err != nil {
			t.Fatal(err)
		}
		got := chooseTitle(c.Title, c.Kind, c.Filename, "", chs, false)
		if got != c.Want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}
