package readnext_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/readnext"
	"qinqin/internal/segment"
)

const contractDir = "../../../docs/contracts"

func decodeFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractDir, name))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func knownSet(ids []int64) readnext.Known {
	k := readnext.Known{}
	for _, id := range ids {
		k[id] = true
	}
	return k
}

// TestTallyContract: readnext/figures.json "tally": paragraphs, matches and names -> tokens per entry.
func TestTallyContract(t *testing.T) {
	var fx struct {
		Version int    `json:"version"`
		Rule    string `json:"rule"`
		Doc     string `json:"_doc"`
		Tally   []struct {
			Name       string            `json:"name"`
			Lang       string            `json:"lang"`
			Paragraphs []string          `json:"paragraphs"`
			Names      []string          `json:"names"`
			Matches    [][]segment.Match `json:"matches"`
			Expect     readnext.Tally    `json:"expect"`
		} `json:"tally"`
		Figures json.RawMessage `json:"figures"`
	}
	decodeFixture(t, "readnext/figures.json", &fx)
	if fx.Rule != "readnext/figures" || len(fx.Tally) == 0 {
		t.Fatalf("rule %q, %d tally cases", fx.Rule, len(fx.Tally))
	}
	for _, c := range fx.Tally {
		t.Run(c.Name, func(t *testing.T) {
			got := readnext.Count(c.Lang, c.Paragraphs, c.Matches, c.Names)
			if !equalTally(got, c.Expect) {
				t.Fatalf("Count = %+v, want %+v", got, c.Expect)
			}
		})
	}
}

// TestFiguresContract: readnext/figures.json "figures": a tally and the known ids -> the figures.
func TestFiguresContract(t *testing.T) {
	var fx struct {
		Version int             `json:"version"`
		Rule    string          `json:"rule"`
		Doc     string          `json:"_doc"`
		Tally   json.RawMessage `json:"tally"`
		Figures []struct {
			Name   string           `json:"name"`
			Tally  readnext.Tally   `json:"tally"`
			Known  []int64          `json:"known"`
			Expect readnext.Figures `json:"expect"`
		} `json:"figures"`
	}
	decodeFixture(t, "readnext/figures.json", &fx)
	if len(fx.Figures) == 0 {
		t.Fatal("no figures cases")
	}
	for _, c := range fx.Figures {
		t.Run(c.Name, func(t *testing.T) {
			got := readnext.FiguresOf(c.Tally, knownSet(c.Known))
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(c.Expect)
			if !bytes.Equal(gotJSON, wantJSON) {
				t.Fatalf("FiguresOf = %s, want %s", gotJSON, wantJSON)
			}
		})
	}
}

// TestReaderCoverageContract: the server's count follows the reader's coverage rule (reader/coverage.json): tokens,
// known tokens, the percent and the unknown types, for chapters and books.
func TestReaderCoverageContract(t *testing.T) {
	type match struct {
		Start    int     `json:"start"`
		End      int     `json:"end"`
		Surface  string  `json:"surface"`
		Lemma    string  `json:"lemma"`
		Reading  any     `json:"reading"`
		Entries  []int64 `json:"entries"`
		Function bool    `json:"function"`
	}
	type chapter struct {
		Paragraphs []string  `json:"paragraphs"`
		Matches    [][]match `json:"matches"`
	}
	var fx struct {
		Version int    `json:"version"`
		Rule    string `json:"rule"`
		Doc     string `json:"_doc"`
		Cases   []struct {
			Name       string            `json:"name"`
			Lang       string            `json:"lang"`
			Paragraphs []string          `json:"paragraphs"`
			Matches    [][]match         `json:"matches"`
			Chapters   []chapter         `json:"chapters"`
			States     map[string]string `json:"states"`
			Expect     struct {
				Tokens  int  `json:"tokens"`
				Known   int  `json:"known"`
				Percent *int `json:"percent"`
				Types   struct {
					New      int `json:"new"`
					Learning int `json:"learning"`
				} `json:"types"`
			} `json:"expect"`
		} `json:"cases"`
	}
	// The reader's fixture carries more than the server reads (learning, new, unmatched, the unknown list).
	raw, err := os.ReadFile(filepath.Join(contractDir, "reader/coverage.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Rule != "reader/coverage" || len(fx.Cases) == 0 {
		t.Fatalf("rule %q, %d cases", fx.Rule, len(fx.Cases))
	}
	toSegment := func(ms []match) []segment.Match {
		out := make([]segment.Match, len(ms))
		for i, m := range ms {
			out[i] = segment.Match{Start: m.Start, End: m.End, Surface: m.Surface, Lemma: m.Lemma, Function: m.Function}
			for _, id := range m.Entries {
				out[i].Entries = append(out[i].Entries, segment.Candidate{ID: id, Kind: "word"})
			}
		}
		return out
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			chapters := c.Chapters
			if chapters == nil {
				chapters = []chapter{{Paragraphs: c.Paragraphs, Matches: c.Matches}}
			}
			var all readnext.Tally
			for _, ch := range chapters {
				ms := make([][]segment.Match, len(ch.Matches))
				for i, m := range ch.Matches {
					ms[i] = toSegment(m)
				}
				all = readnext.Merge(all, readnext.Count(c.Lang, ch.Paragraphs, ms, nil))
			}
			known := readnext.Known{}
			for id, state := range c.States {
				var n int64
				if err := json.Unmarshal([]byte(id), &n); err != nil {
					t.Fatal(err)
				}
				if state == "known" {
					known[n] = true
				}
			}
			f := readnext.FiguresOf(all, known)
			if f.Tokens != c.Expect.Tokens || f.Known != c.Expect.Known || !samePercent(f.Percent, c.Expect.Percent) {
				t.Fatalf("figures %+v, want tokens %d known %d percent %v", f, c.Expect.Tokens, c.Expect.Known, c.Expect.Percent)
			}
			if f.NewWords != c.Expect.Types.New+c.Expect.Types.Learning {
				t.Fatalf("newWords %d, want %d new + %d learning types", f.NewWords, c.Expect.Types.New, c.Expect.Types.Learning)
			}
		})
	}
}

// TestAnswerContract: readnext/suggest.json "answer" is what the server's Answer type writes, member for member.
func TestAnswerContract(t *testing.T) {
	var fx struct {
		Answer json.RawMessage `json:"answer"`
	}
	raw, err := os.ReadFile(filepath.Join(contractDir, "readnext/suggest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	var a readnext.Answer
	dec := json.NewDecoder(bytes.NewReader(fx.Answer))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&a); err != nil {
		t.Fatal(err)
	}
	if len(a.Candidates) == 0 {
		t.Fatal("no candidates")
	}
	again, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	json.Unmarshal(fx.Answer, &want)
	json.Unmarshal(again, &got)
	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if !bytes.Equal(wantJSON, gotJSON) {
		t.Fatalf("Answer writes\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

func samePercent(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func equalTally(a, b readnext.Tally) bool {
	if a.Tokens != b.Tokens || len(a.Types) != len(b.Types) {
		return false
	}
	for i := range a.Types {
		if a.Types[i] != b.Types[i] {
			return false
		}
	}
	return true
}
