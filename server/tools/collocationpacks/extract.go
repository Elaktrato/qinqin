package main

import (
	"qinqin/internal/collocations"
)

// extraction is what a build read and kept: the rows in the order found (a word and phrase once), why other
// candidates were left out, and counts for the report.
type extraction struct {
	lines, entries, seen int
	badLines             []string
	rows                 []collocations.Row
	have                 map[[2]string]bool
	vias                 map[string]int
	drops                map[string]int
}

func newExtraction() *extraction {
	return &extraction{have: map[[2]string]bool{}, vias: map[string]int{}, drops: map[string]int{}}
}

// add keeps row once per word and phrase, counted under via.
func (ex *extraction) add(row collocations.Row, via string) {
	k := [2]string{row.Word, row.Phrase}
	if ex.have[k] {
		return
	}
	ex.have[k] = true
	ex.rows = append(ex.rows, row)
	ex.vias[via]++
}

func (ex *extraction) drop(why string) { ex.drops[why]++ }
