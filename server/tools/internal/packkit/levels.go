package packkit

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The estimated word levels a placements file names, easiest first (LevelCodes), and the deck names a levels pack
// gives them (LevelDeckNames: ≈, as the levels are an estimate, not an official list).
var (
	LevelCodes     = []string{"A1", "A2", "B1", "B2"}
	LevelDeckNames = []string{"≈ A1", "≈ A2", "≈ B1", "≈ B2"}
)

// maxPlacementField bounds a field of a placements file.
const maxPlacementField = 200

// Placement is a line of a levels-placements.tsv: a word as the dictionary packs write it, its level (an index into
// LevelCodes) and its line.
type Placement struct {
	Word  string
	Level int
	Line  int
}

// ReadPlacements reads a levels-placements.tsv: tab-separated word and level (A1–B2); # starts a comment; each word
// once. name is the file's name in errors.
func ReadPlacements(r io.Reader, name string) ([]Placement, error) {
	var out []Placement
	seen := map[string]int{}
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 2 || strings.TrimSpace(cols[0]) == "" {
			return nil, fmt.Errorf("%s:%d: want the word and the level (A1–B2), tab-separated", name, n)
		}
		for _, f := range cols {
			if len(f) > maxPlacementField || !utf8.ValidString(f) {
				return nil, fmt.Errorf("%s:%d: a field over %d bytes or not UTF-8", name, n, maxPlacementField)
			}
		}
		word := strings.TrimSpace(cols[0])
		lv := slices.Index(LevelCodes, strings.TrimSpace(cols[1]))
		if lv < 0 {
			return nil, fmt.Errorf("%s:%d: level %q, want one of %s", name, n, cols[1], strings.Join(LevelCodes, ", "))
		}
		if prev, dup := seen[word]; dup {
			return nil, fmt.Errorf("%s:%d: %s is on line %d too", name, n, word, prev)
		}
		seen[word] = n
		out = append(out, Placement{Word: word, Level: lv, Line: n})
	}
	return out, sc.Err()
}

// ReadManifest reads dir/manifest.json.
func ReadManifest(dir string) (Manifest, error) {
	var m Manifest
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s: %w", dir, err)
	}
	return m, nil
}

// ReadFrequencyRanks checks that dir is the frequency pack id of language and reads each term's first rank from its
// freq.csv (term,reading,rank).
func ReadFrequencyRanks(dir, id, language string) (Manifest, map[string]int, error) {
	m, err := ReadManifest(dir)
	if err != nil {
		return m, nil, err
	}
	if m.ID != id || m.Type != "frequency" || m.Language != language {
		return m, nil, fmt.Errorf("%s: %s (%s, %s) is not the %s pack", dir, m.ID, m.Type, m.Language, id)
	}
	f, err := os.Open(filepath.Join(dir, "freq.csv"))
	if err != nil {
		return m, nil, err
	}
	defer f.Close()
	cr := csv.NewReader(bufio.NewReader(f))
	cr.FieldsPerRecord = 3
	head, err := cr.Read()
	if err != nil {
		return m, nil, fmt.Errorf("freq.csv header: %w", err)
	}
	if strings.Join(head, ",") != "term,reading,rank" {
		return m, nil, fmt.Errorf("freq.csv header is %q, want term,reading,rank", strings.Join(head, ","))
	}
	ranks := map[string]int{}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return m, nil, fmt.Errorf("freq.csv: %w", err)
		}
		rank, err := strconv.Atoi(rec[2])
		if err != nil || rank <= 0 {
			line, _ := cr.FieldPos(0)
			return m, nil, fmt.Errorf("freq.csv line %d: rank %q", line, rec[2])
		}
		if _, ok := ranks[rec[0]]; !ok {
			ranks[rec[0]] = rank
		}
	}
	return m, ranks, nil
}

// LevelsEntry is an entry of a word levels pack's levels.json: the written form, no reading.
type LevelsEntry struct {
	Form    string `json:"form"`
	Reading string `json:"reading"`
}

// WordLevelsJSON writes a levels.json with each level's words by frequency rank (unranked words last), then written
// form, one entry per line, and returns the words per level.
func WordLevelsJSON(ps []Placement, ranks map[string]int) ([]byte, [4]int, error) {
	var counts [4]int
	byLevel := make([][]string, len(LevelCodes))
	for _, p := range ps {
		byLevel[p.Level] = append(byLevel[p.Level], p.Word)
	}
	rank := func(w string) int {
		if r, ok := ranks[w]; ok {
			return r
		}
		return math.MaxInt32
	}
	var b bytes.Buffer
	b.WriteString("{\n\t\"unit\": \"word\",\n\t\"levels\": [\n")
	for i, name := range LevelDeckNames {
		ws := byLevel[i]
		slices.SortFunc(ws, func(a, c string) int { return cmp.Or(cmp.Compare(rank(a), rank(c)), cmp.Compare(a, c)) })
		counts[i] = len(ws)
		fmt.Fprintf(&b, "\t\t{\n\t\t\t\"name\": %q,\n\t\t\t\"entries\": [\n", name)
		for j, w := range ws {
			e, err := Marshal(LevelsEntry{Form: w}, "")
			if err != nil {
				return nil, counts, err
			}
			b.WriteString("\t\t\t\t")
			b.Write(bytes.TrimSuffix(e, []byte("\n")))
			if j < len(ws)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("\t\t\t]\n\t\t}")
		if i < len(LevelDeckNames)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("\t]\n}\n")
	return b.Bytes(), counts, nil
}
