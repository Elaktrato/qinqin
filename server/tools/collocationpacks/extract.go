package main

import (
	"cmp"
	"slices"
	"strconv"

	"qinqin/internal/collocations"
)

// underPartner is the via of a row listed under its partner (the phrase found under another word).
const underPartner = "under the partner"

// extraction is what a build read and kept: the rows in the order found (a word and phrase once), why other
// candidates were left out, and counts for the report.
type extraction struct {
	lines, entries, seen int
	badLines             []string
	rows                 []collocations.Row
	under                []bool // per row: listed under its partner
	have                 map[[2]string]bool
	vias                 map[string]int
	drops                map[string]int
}

func newExtraction() *extraction {
	return &extraction{have: map[[2]string]bool{}, vias: map[string]int{}, drops: map[string]int{}}
}

// add keeps row once per word and phrase, counted under via; a row that breaks the file's layout is left out.
func (ex *extraction) add(row collocations.Row, via string) {
	if err := row.Check(); err != nil {
		ex.drop("not a word with a partner")
		return
	}
	k := [2]string{row.Word, row.Phrase}
	if ex.have[k] {
		return
	}
	ex.have[k] = true
	ex.rows = append(ex.rows, row)
	ex.under = append(ex.under, via == underPartner)
	ex.vias[via]++
}

func (ex *extraction) drop(why string) { ex.drops[why]++ }

// capPerWord keeps at most n phrases per word (n <= 0: all): the word's own phrases first, in the order found, then
// the phrases listed under it as a partner, the most frequent other word first (rank: its frequency rank, 0 for an
// unranked word, which goes last). The rest are counted as left out. The words keep the order of their first row.
func (ex *extraction) capPerWord(n int, rank func(string) int) {
	if n <= 0 {
		return
	}
	type item struct {
		row   collocations.Row
		under bool
		at    int
	}
	byWord := map[string][]item{}
	var order []string
	for i, r := range ex.rows {
		if _, ok := byWord[r.Word]; !ok {
			order = append(order, r.Word)
		}
		byWord[r.Word] = append(byWord[r.Word], item{r, ex.under[i], i})
	}
	otherRank := func(it item) int {
		if rk := rank(it.row.Partner); rk > 0 {
			return rk
		}
		return int(^uint(0) >> 1)
	}
	var rows []collocations.Row
	var under []bool
	for _, w := range order {
		items := byWord[w]
		slices.SortStableFunc(items, func(a, b item) int {
			switch {
			case a.under != b.under:
				if a.under {
					return 1
				}
				return -1
			case a.under:
				return cmp.Compare(otherRank(a), otherRank(b))
			}
			return cmp.Compare(a.at, b.at)
		})
		if len(items) > n {
			ex.drops["more than "+strconv.Itoa(n)+" phrases of the word"] += len(items) - n
			items = items[:n]
		}
		for _, it := range items {
			rows = append(rows, it.row)
			under = append(under, it.under)
		}
	}
	ex.rows, ex.under = rows, under
}
