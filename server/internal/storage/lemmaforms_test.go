package storage

import (
	"context"
	"fmt"
	"maps"
	"testing"

	"qinqin/internal/dbtest"
)

// lemmaFormsJoin is the packTables query lemmaFormCounts answers without the join.
func lemmaFormsJoin(t *testing.T) string {
	t.Helper()
	for _, pt := range packTables {
		if pt.Table == "lemma_forms" {
			return pt.Query
		}
	}
	t.Fatal("no lemma_forms in packTables")
	return ""
}

// The forms per lemma pack equal the join's, for packs imported one after another, for lemma ids interleaved past
// maxLemmaRuns (the join answers), with a form whose lemma is gone, and limited to the packs asked for.
func TestLemmaFormCounts(t *testing.T) {
	ctx := context.Background()
	for _, interleaved := range []bool{false, true} {
		t.Run(fmt.Sprint("interleaved=", interleaved), func(t *testing.T) {
			sqlDB := dbtest.Open(t)
			packs := []string{"es-forms", "lt-forms", "pt-forms"}
			id := int64(0)
			add := func(p string, forms int) {
				id++
				if _, err := sqlDB.Exec(`INSERT INTO lemma_form_lemmas (id, pack_id, lemma, pos) VALUES (?, ?, ?, 'verb')`, id, p, fmt.Sprint("l", id)); err != nil {
					t.Fatal(err)
				}
				for i := range forms {
					if _, err := sqlDB.Exec(`INSERT INTO lemma_forms (key, lemma_id, tags_id, form, stressed, ord) VALUES (?, ?, 1, ?, '', ?)`,
						fmt.Sprint("k", id, "-", i), id, fmt.Sprint("f", i), i); err != nil {
						t.Fatal(err)
					}
				}
			}
			if interleaved {
				for i := range 3 * maxLemmaRuns {
					add(packs[i%3], 1+i%4)
				}
			} else {
				for i, p := range packs {
					for j := range 20 {
						add(p, 1+(i+j)%5)
					}
				}
			}
			// A form of a lemma that does not exist belongs to no pack.
			if _, err := sqlDB.Exec(`INSERT INTO lemma_forms (key, lemma_id, tags_id, form, stressed, ord) VALUES ('gone', 99999, 1, 'x', '', 0)`); err != nil {
				t.Fatal(err)
			}
			q := lemmaFormsJoin(t)
			want, err := counts[string](ctx, sqlDB, q)
			if err != nil {
				t.Fatal(err)
			}
			if len(want) != 3 {
				t.Fatalf("join = %v, want three packs", want)
			}
			got, err := lemmaFormCounts(ctx, sqlDB, q, nil)
			if err != nil || !maps.Equal(got, want) {
				t.Fatalf("lemmaFormCounts = %v, %v, want %v", got, err, want)
			}
			got, err = lemmaFormCounts(ctx, sqlDB, q, func(p string) bool { return p == "lt-forms" })
			if err != nil || got["lt-forms"] != want["lt-forms"] || (!interleaved && len(got) != 1) {
				t.Fatalf("lt-forms only = %v, %v, want %d", got, err, want["lt-forms"])
			}
			if got, err := lemmaFormCounts(ctx, sqlDB, q, func(string) bool { return false }); err != nil || (!interleaved && len(got) != 0) {
				t.Fatalf("no pack = %v, %v", got, err)
			}
		})
	}
}
