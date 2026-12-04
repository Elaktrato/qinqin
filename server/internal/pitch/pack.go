package pitch

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of a pitch-tsv file (README "The pitch pack").
const (
	MaxRows      = 1_000_000
	MaxFileBytes = 64 << 20
	MaxTermBytes = 200
)

// Files are the data files a pitch pack may hold, the gzip one read first.
const (
	File   = "pitch.tsv"
	FileGz = "pitch.tsv.gz"
)

// Row is one stored row of a pack: the term, its reading (the term itself
// when the file left it empty), the reading's key and the canonical accents.
type Row struct {
	Term    string `json:"term"`
	Reading string `json:"reading"`
	Key     string `json:"key"`
	Accents string `json:"accents"`
}

// The reasons a row is skipped (pack.json).
const (
	SkipReading  = "reading"
	SkipDownstep = "downstep"
)

// Skip is a row left out of a pack: its line number and why.
type Skip struct {
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

// Parse reads a pitch-tsv file (pack.json): the rows it stores in file
// order (a repeated term and reading merged into its first row) and the
// rows it skips. A file that breaks the layout is an error naming the line.
func Parse(r io.Reader) ([]Row, []Skip, error) {
	var (
		rows    []Row
		accents [][]Accent
		skipped = []Skip{}
		at      = map[[2]string]int{}
		total   int
	)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		total += len(text) + 1
		if total > MaxFileBytes {
			return nil, nil, fmt.Errorf("more than %d bytes of text", MaxFileBytes)
		}
		if line == 1 {
			text = strings.TrimPrefix(text, "\uFEFF")
		}
		text = strings.TrimSuffix(text, "\r")
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		cols := strings.Split(text, "\t")
		if len(cols) != 3 {
			return nil, nil, fmt.Errorf("line %d: want 3 tab-separated columns, got %d", line, len(cols))
		}
		term, reading, acc := cols[0], cols[1], cols[2]
		if term == "" {
			return nil, nil, fmt.Errorf("line %d: empty term", line)
		}
		if len(term) > MaxTermBytes || !utf8.ValidString(term) || strings.IndexFunc(term, unicode.IsControl) >= 0 {
			return nil, nil, fmt.Errorf("line %d: bad term %q", line, term)
		}
		list, err := ParseAccents(acc)
		if err != nil {
			return nil, nil, fmt.Errorf("line %d: accents %q: %w", line, acc, err)
		}
		if reading == "" {
			reading = term
		}
		morae, ok := Morae(reading)
		if !ok {
			skipped = append(skipped, Skip{Line: line, Reason: SkipReading})
			continue
		}
		if !fits(list, len(morae)) {
			skipped = append(skipped, Skip{Line: line, Reason: SkipDownstep})
			continue
		}
		k := [2]string{term, reading}
		if i, seen := at[k]; seen {
			accents[i] = Merge(accents[i], list)
			continue
		}
		if len(rows) == MaxRows {
			return nil, nil, fmt.Errorf("line %d: more than %d rows", line, MaxRows)
		}
		at[k] = len(rows)
		rows = append(rows, Row{Term: term, Reading: reading, Key: Key(reading)})
		accents = append(accents, list)
	}
	if err := sc.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return nil, nil, fmt.Errorf("line %d: line too long", line+1)
		}
		return nil, nil, err
	}
	if len(rows) == 0 && len(skipped) == 0 {
		return nil, nil, errors.New("no rows")
	}
	for i := range rows {
		rows[i].Accents = FormatAccents(accents[i])
	}
	return rows, skipped, nil
}

func fits(list []Accent, morae int) bool {
	for _, a := range list {
		if a.Downstep > morae {
			return false
		}
	}
	return true
}
