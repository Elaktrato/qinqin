package collocations_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/collocations"
	"qinqin/internal/pack"
)

func TestTypeAndFormatAreThePackSystems(t *testing.T) {
	if collocations.Type != pack.TypeCollocations || collocations.Format != pack.FormatCollocationsTSV {
		t.Fatalf("collocations %s/%s, pack %s/%s", collocations.Type, collocations.Format, pack.TypeCollocations, pack.FormatCollocationsTSV)
	}
}

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/collocations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func asRow(r collocations.Row) [5]string {
	return [5]string{r.Word, r.Phrase, r.Partner, r.Reading, r.Meaning}
}

// docs/contracts/collocations/pack.json
func TestParseRowsFollowsTheContract(t *testing.T) {
	var fx struct {
		Cases []struct {
			Name  string      `json:"name"`
			Lines []string    `json:"lines"`
			Rows  [][5]string `json:"rows"`
			Error string      `json:"error"`
		} `json:"cases"`
	}
	readFixture(t, "pack.json", &fx)
	if len(fx.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			rows, err := collocations.ParseRows(strings.NewReader(strings.Join(c.Lines, "\n")))
			if c.Error != "" {
				if err == nil || !strings.Contains(err.Error(), c.Error) {
					t.Fatalf("error %v, want one containing %q", err, c.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := make([][5]string, len(rows))
			for i, r := range rows {
				got[i] = asRow(r)
			}
			if !reflect.DeepEqual(got, c.Rows) {
				t.Fatalf("rows %v, want %v", got, c.Rows)
			}
		})
	}
}

func TestWriteRowsReadsBack(t *testing.T) {
	rows := []collocations.Row{
		{Word: "Hund", Phrase: "bissiger Hund", Partner: "bissiger"},
		{Word: "电话", Phrase: "打电话", Partner: "打", Reading: "dǎ diànhuà", Meaning: "to make a phone call"},
	}
	var buf bytes.Buffer
	if err := collocations.WriteRows(&buf, rows); err != nil {
		t.Fatal(err)
	}
	back, err := collocations.ParseRows(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, rows) {
		t.Fatalf("read back %v, want %v", back, rows)
	}
	if err := collocations.WriteRows(&buf, []collocations.Row{{Word: "Hund", Phrase: "Hund", Partner: "Hund"}}); err == nil {
		t.Fatal("wrote a phrase that is only its word")
	}
}

// docs/contracts/collocations/choices.json
func TestChoicesFollowTheContract(t *testing.T) {
	var fx struct {
		Pool  [][3]string `json:"pool"`
		Cases []struct {
			Name    string    `json:"name"`
			Row     [3]string `json:"row"`
			Except  []string  `json:"except"`
			N       int       `json:"n"`
			Before  bool      `json:"before"`
			Choices []string  `json:"choices"`
			Count   int       `json:"count"`
		} `json:"cases"`
	}
	readFixture(t, "choices.json", &fx)
	pool := make([]collocations.Row, len(fx.Pool))
	for i, p := range fx.Pool {
		pool[i] = collocations.Row{Word: p[0], Phrase: p[1], Partner: p[2]}
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			row := collocations.Row{Word: c.Row[0], Phrase: c.Row[1], Partner: c.Row[2]}
			if got := collocations.PartnerBefore(row.Phrase, row.Word, row.Partner); got != c.Before {
				t.Fatalf("before %v, want %v", got, c.Before)
			}
			got := collocations.Choices(row, c.Except, pool, c.N)
			if !slices.Contains(got, row.Partner) {
				t.Fatalf("choices %v lack the partner", got)
			}
			if again := collocations.Choices(row, c.Except, pool, c.N); !reflect.DeepEqual(again, got) {
				t.Fatalf("choices %v then %v: not fixed", got, again)
			}
			if c.Choices != nil {
				a, b := slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(c.Choices))
				if !reflect.DeepEqual(a, b) {
					t.Fatalf("choices %v, want %v (any order)", got, c.Choices)
				}
				return
			}
			if len(got) != c.Count {
				t.Fatalf("choices %v, want %d", got, c.Count)
			}
		})
	}
}

// A word with more than MaxWordRows phrases refuses the pack: a word's lookup
// and drill read its whole list.
func TestParseRowsRefusesTooManyPhrasesOfOneWord(t *testing.T) {
	var b strings.Builder
	for i := range collocations.MaxWordRows {
		fmt.Fprintf(&b, "Hund\tHund p%d\tp%d\t\t\n", i, i)
	}
	if _, err := collocations.ParseRows(strings.NewReader(b.String())); err != nil {
		t.Fatalf("at the limit: %v", err)
	}
	b.WriteString("Hund\tHund extra\textra\t\t\n")
	if _, err := collocations.ParseRows(strings.NewReader(b.String())); err == nil || !strings.Contains(err.Error(), "phrases of") {
		t.Fatalf("past the limit: %v", err)
	}
}
