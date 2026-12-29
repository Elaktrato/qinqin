package collocations

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
)

// A word's lookup searches the word index, never the primary key over the whole pack (learner test 2026-12-29: on
// the German pack each word took about 50 ms and the drill's Practice list never finished loading).
func TestRowsWhereUsesTheWordIndexes(t *testing.T) {
	db := dbtest.Open(t)
	for col, index := range map[string]string{"word": "idx_collocations_word", "word_key": "idx_collocations_word_key"} {
		rows, err := db.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+rowsWhereSQL(col), "p", "w", MaxWordRows)
		if err != nil {
			t.Fatal(err)
		}
		var plan []string
		for rows.Next() {
			var id, parent, unused int
			var detail string
			if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
				t.Fatal(err)
			}
			plan = append(plan, detail)
		}
		_ = rows.Close()
		if text := strings.Join(plan, "; "); !strings.Contains(text, index+" ") {
			t.Errorf("%s: plan %q does not search %s", col, text, index)
		}
	}
}
