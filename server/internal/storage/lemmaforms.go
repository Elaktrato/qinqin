package storage

import (
	"context"
	"database/sql"
	"slices"
	"strings"
)

// maxLemmaRuns bounds the id runs lemmaFormCounts sums in one pass; a
// server whose lemma ids are more scattered counts with the join instead.
const maxLemmaRuns = 64

// lemmaRun is a run of consecutive lemma_form_lemmas ids of one pack.
type lemmaRun struct {
	pack   string
	lo, hi int64
}

// stringCounts runs a packTables query keyed by pack_id, the lemma forms
// through lemmaFormCounts. With want set, the counts of the packs it
// refuses may be left out (a lemma pack's forms are then not read at all).
func stringCounts(ctx context.Context, db *sql.DB, table, q string, want func(pack string) bool) (map[string]int64, error) {
	if table == "lemma_forms" {
		return lemmaFormCounts(ctx, db, q, want)
	}
	return counts[string](ctx, db, q)
}

// lemmaFormCounts answers what the lemma_forms query of packTables (join
// the lemma of every form, group by its pack) answers, in one pass over
// lemma_forms without the join: a lemma pack's lemmas are imported in one
// go, so their ids form a few runs, and the forms per run are a sum over
// a range of lemma_id. The join read millions of forms one lemma lookup
// at a time and sorted them (about 6 s for the es, lt, ms, pt and ru form
// packs); a form whose lemma does not exist is in no run, as the join
// drops it. With more than maxLemmaRuns runs it runs q, the join. Only
// the packs want accepts are counted (all with want nil): the orphan check
// wants only the packs that are not installed, usually none, and then
// reads no form.
func lemmaFormCounts(ctx context.Context, db *sql.DB, q string, want func(pack string) bool) (map[string]int64, error) {
	// One read transaction: the runs and the forms they count are of the
	// same moment (a reinstall in between can reuse freed lemma ids).
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id, pack_id FROM lemma_form_lemmas ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var runs []lemmaRun
	for rows.Next() {
		var id int64
		var pid string
		if err := rows.Scan(&id, &pid); err != nil {
			rows.Close()
			return nil, err
		}
		if n := len(runs); n > 0 && runs[n-1].pack == pid && runs[n-1].hi == id-1 {
			runs[n-1].hi = id
			continue
		}
		runs = append(runs, lemmaRun{pack: pid, lo: id, hi: id})
		if len(runs) > maxLemmaRuns {
			rows.Close()
			return counts[string](ctx, tx, q)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if want != nil {
		runs = slices.DeleteFunc(runs, func(r lemmaRun) bool { return !want(r.pack) })
	}
	out := map[string]int64{}
	if len(runs) == 0 {
		return out, nil
	}
	sums := make([]string, len(runs))
	args := make([]any, 0, 2*len(runs))
	for i, r := range runs {
		sums[i] = `COALESCE(SUM(lemma_id BETWEEN ? AND ?), 0)`
		args = append(args, r.lo, r.hi)
	}
	n := make([]int64, len(runs))
	dest := make([]any, len(runs))
	for i := range n {
		dest[i] = &n[i]
	}
	if err := tx.QueryRowContext(ctx, `SELECT `+strings.Join(sums, ", ")+` FROM lemma_forms`, args...).Scan(dest...); err != nil {
		return nil, err
	}
	for i, r := range runs {
		if n[i] > 0 {
			out[r.pack] += n[i]
		}
	}
	return out, nil
}
