package dict

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
)

// The reading order of a CC-CEDICT entry (docs/wiki/Dictionary-data-model.md, Chinese): the reading a learner meets
// first leads, and its lines with it, because a card, a search hit and the lookup show the first. CC-CEDICT's file
// order put 看 kān "to look after" before kàn "to see", 说 shuì "to persuade" before shuō, 听 yǐn "smile (archaic)"
// before tīng and 便宜 biàn yí "convenient" before pián yi "cheap". The everyday readings (those with an everyday
// line, cedictMinorLine) are ordered by how many glosses their everyday lines have, most first, ties in file order
// (the Reader's rule for the reading of a match, segment "The reading of a match"); the readings with only minor lines
// follow. A reading cedict-first.tsv names for the word goes first: where the count misleads (告诉 gàosu "to tell"
// has one gloss, gào sù "to press charges" one too; 雨 yù "to rain" has more than yǔ "rain").

//go:embed cedict-first.tsv
var cedictFirstTSV []byte

// cedictFirst maps a simplified written form to the CC-CEDICT pinyin (lower case, as the file writes it) that goes
// first.
var cedictFirst = mustCedictFirst(cedictFirstTSV)

// mustCedictFirst reads cedict-first.tsv: "written<TAB>pinyin" per line, # comments and empty lines skipped.
func mustCedictFirst(b []byte) map[string]string {
	m, err := readCedictFirst(b)
	if err != nil {
		panic(err)
	}
	return m
}

func readCedictFirst(b []byte) (map[string]string, error) {
	out := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		written, pinyin, ok := strings.Cut(line, "\t")
		pinyin, _, _ = strings.Cut(pinyin, "\t") // a third field is the reviewer's note
		if !ok || written == "" || pinyin == "" || pinyin != strings.ToLower(pinyin) {
			return nil, fmt.Errorf("cedict-first.tsv line %d: want written<TAB>lower-case pinyin, got %q", n, line)
		}
		if _, dup := out[written]; dup {
			return nil, fmt.Errorf("cedict-first.tsv line %d: %s is listed twice", n, written)
		}
		out[written] = pinyin
	}
	return out, sc.Err()
}

// cedictReading is what the order reads of one reading of an entry: its marked value, its pinyin as the file writes
// it (lower case) and the glosses of its everyday lines.
type cedictReading struct {
	marked, raw string
	everyday    int
}

// orderCedict orders an entry's readings (rs, marked, in file order) and its senses (each tagged with its reading,
// minor beside them) by the rule above: the first reading of the result is the listed one, else the everyday reading
// with the most everyday glosses.
func orderCedict(written string, rs []model.Reading, info map[string]*cedictReading, senses []lexicon.Sense, minor []bool) ([]model.Reading, []lexicon.Sense) {
	rank := func(r model.Reading) (listed bool, everyday int) {
		i := info[r.Value]
		if i == nil {
			return false, 0
		}
		return cedictFirst[written] == i.raw, i.everyday
	}
	rs = slices.Clone(rs)
	slices.SortStableFunc(rs, func(a, b model.Reading) int {
		la, ea := rank(a)
		lb, eb := rank(b)
		switch {
		case la != lb && la:
			return -1
		case la != lb:
			return 1
		case (ea > 0) != (eb > 0) && ea > 0:
			return -1
		case (ea > 0) != (eb > 0):
			return 1
		}
		return eb - ea
	})
	at := map[string]int{}
	for i, r := range rs {
		at[lexicon.TagReading+r.Value] = i
	}
	pos := func(s lexicon.Sense) int {
		for _, t := range s.Tags {
			if i, ok := at[t]; ok {
				return i
			}
		}
		return len(rs)
	}
	type sense struct {
		s     lexicon.Sense
		minor bool
	}
	ss := make([]sense, len(senses))
	for i := range senses {
		ss[i] = sense{senses[i], minor[i]}
	}
	// Everyday lines first, by their reading's place; minor lines after, in file order.
	slices.SortStableFunc(ss, func(a, b sense) int {
		switch {
		case a.minor != b.minor && b.minor:
			return -1
		case a.minor != b.minor:
			return 1
		case a.minor:
			return 0
		}
		return pos(a.s) - pos(b.s)
	})
	out := make([]lexicon.Sense, len(ss))
	for i := range ss {
		out[i] = ss[i].s
	}
	return rs, out
}
