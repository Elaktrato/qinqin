package freq

import (
	"slices"
	"strings"
)

// BestHits returns at most one Hit per pack, in the order packs first
// appear in rows (the Rows order: pack priority): the best — lowest —
// rank among the rows of any of terms. As in Yomitan, a row that carries
// a reading applies only to headwords with that reading: with readings
// non-empty only rows whose reading is listed, or empty (an empty
// reading matches any), count, and a pack with no such row gives no
// hit. With no readings the best row overall counts. Reading comparison
// is exact. On equal ranks the earlier row wins.
func BestHits(rows []Row, terms, readings []string) []Hit {
	var b bestPerPack
	for i := range rows {
		if contains(terms, rows[i].Term) {
			b.add(&rows[i], readings)
		}
	}
	return b.hits()
}

// RowIndex is a Rows result indexed by term, for matching many term
// groups against the same rows without scanning all of them per group.
type RowIndex struct {
	rows   []Row
	byTerm map[string][]int // row positions of each term, ascending
}

// IndexRows indexes rows by term. rows is kept, not copied.
func IndexRows(rows []Row) RowIndex {
	// One position slice, grouped by term and ascending within a term;
	// each term maps to its run of positions.
	at := make([]int, len(rows))
	for i := range at {
		at[i] = i
	}
	slices.SortStableFunc(at, func(a, b int) int { return strings.Compare(rows[a].Term, rows[b].Term) })
	byTerm := make(map[string][]int)
	for lo := 0; lo < len(at); {
		hi := lo + 1
		for hi < len(at) && rows[at[hi]].Term == rows[at[lo]].Term {
			hi++
		}
		byTerm[rows[at[lo]].Term] = at[lo:hi:hi]
		lo = hi
	}
	return RowIndex{rows: rows, byTerm: byTerm}
}

// BestHits is BestHits(rows, terms, readings) over the indexed rows: the
// rows of terms are visited in the same (Rows) order, so packs, ranks and
// ties come out the same.
func (x RowIndex) BestHits(terms, readings []string) []Hit {
	var (
		at     []int
		merged bool
		buf    [32]int // the merged positions of a few terms stay on the stack
	)
	for i, t := range terms {
		if slices.Contains(terms[:i], t) {
			continue
		}
		if at == nil {
			at = x.byTerm[t]
			continue
		}
		if ps := x.byTerm[t]; len(ps) > 0 {
			if !merged {
				at = append(buf[:0], at...)
				merged = true
			}
			at = append(at, ps...)
		}
	}
	if merged {
		slices.Sort(at)
	}
	var b bestPerPack
	for _, i := range at {
		b.add(&x.rows[i], readings)
	}
	return b.hits()
}

// bestPerPack collects BestHits: the packs in the order their first row
// of the terms comes, each with its best counting row (nil while it has
// none). Rows come from a handful of packs, so a slice beats a map.
type bestPerPack []packBest

type packBest struct {
	id  int64
	row *Row
}

// add takes r, a row of one of the terms, in Rows order.
func (b *bestPerPack) add(r *Row, readings []string) {
	i := slices.IndexFunc(*b, func(p packBest) bool { return p.id == r.PackID })
	if i < 0 {
		i = len(*b)
		*b = append(*b, packBest{id: r.PackID})
	}
	if len(readings) > 0 && r.Reading != "" && !contains(readings, r.Reading) {
		return // the row names another reading
	}
	if cur := (*b)[i].row; cur == nil || r.Rank < cur.Rank {
		(*b)[i].row = r
	}
}

func (b bestPerPack) hits() []Hit {
	var out []Hit
	for _, p := range b {
		if r := p.row; r != nil {
			out = append(out, Hit{PackID: r.PackID, PackName: r.PackName, Rank: r.Rank, Display: r.Display})
		}
	}
	return out
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
