package dict_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
)

func TestDefaultOrder(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	for _, row := range []string{
		`INSERT INTO dictionaries (id, pack_id, name, version, license, attribution, updated_at, language, gloss_language) VALUES (1, 'cedict', 'CC-CEDICT', '1', 'l', 'a', 't', 'zh', 'en')`,
		`INSERT INTO dictionaries (id, pack_id, name, version, license, attribution, updated_at, language, gloss_language) VALUES (2, 'handedict', 'HanDeDict', '1', 'l', 'a', 't', 'zh', 'de')`,
		`INSERT INTO dictionaries (id, pack_id, name, version, license, attribution, updated_at, language, gloss_language) VALUES (3, 'jmdict', 'JMdict', '1', 'l', 'a', 't', 'ja', 'en')`,
	} {
		if _, err := db.Exec(row); err != nil {
			t.Fatal(err)
		}
	}
	if order, err := dict.DefaultOrder(ctx, db); err != nil || len(order) != 0 {
		t.Fatalf("DefaultOrder at first = %v, %v; want none", order, err)
	}
	changed, err := dict.SetDefaultOrder(ctx, db, "zh", []int64{2, 1}, 0)
	if err != nil || !changed {
		t.Fatalf("SetDefaultOrder = %v, %v", changed, err)
	}
	if changed, err := dict.SetDefaultOrder(ctx, db, "zh", []int64{2, 1}, 0); err != nil || changed {
		t.Errorf("the same order again = %v, %v; want no change", changed, err)
	}
	order, err := dict.DefaultOrder(ctx, db)
	if err != nil || !reflect.DeepEqual(order, map[string][]string{"zh": {"handedict", "cedict"}}) {
		t.Fatalf("DefaultOrder = %v, %v", order, err)
	}
	list, err := dict.List(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if got := dict.DefaultRanks(order, list); !reflect.DeepEqual(got, map[int64]int{2: 1, 1: 2}) {
		t.Errorf("DefaultRanks = %v", got)
	}
	// Another language's dictionary, an unknown id or one twice is refused, and nothing changes.
	for _, ids := range [][]int64{{3}, {9}, {1, 1}} {
		if _, err := dict.SetDefaultOrder(ctx, db, "zh", ids, 0); !errors.Is(err, dict.ErrNotServerDictionary) {
			t.Errorf("SetDefaultOrder(zh, %v) = %v; want ErrNotServerDictionary", ids, err)
		}
	}
	// An empty order clears the language.
	if _, err := dict.SetDefaultOrder(ctx, db, "zh", []int64{}, 0); err != nil {
		t.Fatal(err)
	}
	if order, _ := dict.DefaultOrder(ctx, db); len(order) != 0 {
		t.Errorf("after clearing: %v", order)
	}
}
