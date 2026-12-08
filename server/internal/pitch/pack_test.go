package pitch_test

import (
	"strings"
	"testing"

	"qinqin/internal/pitch"
)

func TestParseFollowsTheContract(t *testing.T) {
	var f struct {
		Files []struct {
			Name, Input string
			Rows        []pitch.Row  `json:"rows"`
			Skipped     []pitch.Skip `json:"skipped"`
		} `json:"files"`
		Invalid []struct{ Name, Input, Error string } `json:"invalid"`
	}
	load(t, "pack.json", &f)
	if len(f.Files) == 0 || len(f.Invalid) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Files {
		rows, skipped, err := pitch.Parse(strings.NewReader(c.Input))
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if len(rows) != len(c.Rows) {
			t.Errorf("%s: rows %+v, want %+v", c.Name, rows, c.Rows)
		} else {
			for i := range rows {
				if rows[i] != c.Rows[i] {
					t.Errorf("%s: row %d %+v, want %+v", c.Name, i, rows[i], c.Rows[i])
				}
			}
		}
		if len(skipped) != len(c.Skipped) {
			t.Errorf("%s: skipped %+v, want %+v", c.Name, skipped, c.Skipped)
		} else {
			for i := range skipped {
				if skipped[i] != c.Skipped[i] {
					t.Errorf("%s: skipped %d %+v, want %+v", c.Name, i, skipped[i], c.Skipped[i])
				}
			}
		}
	}
	for _, c := range f.Invalid {
		_, _, err := pitch.Parse(strings.NewReader(c.Input))
		if err == nil || err.Error() != c.Error {
			t.Errorf("%s: error %v, want %q", c.Name, err, c.Error)
		}
	}
}
