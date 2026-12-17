package storage

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
)

// qinqin doctor (#309): rows of pack content whose pack is not installed.
func TestOrphanPackRows(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	got, err := OrphanPackRows(ctx, f.db)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("the fixture has no orphans: %+v", got)
	}
	// A dictionary uninstalled with its senses left live; a sense of a
	// dictionary row that is gone; a component and licence texts of no pack;
	// a tombstoned sentence of an uninstalled pack is not an orphan, nor are
	// the key words of an uninstalled grammar pack's tombstoned lesson.
	exec(t, f.db, `UPDATE dictionaries SET deleted_at = ? WHERE id = ?`, ts, f.dictA)
	entry := exec(t, f.db, `INSERT INTO entries (language, kind, ext_key, updated_at) VALUES ('zh', 'word', 'k2', ?)`, ts)
	exec(t, f.db, `INSERT INTO senses (entry_id, dictionary_id, ord, glosses, updated_at) VALUES (?, 4242, 0, '["x"]', ?)`, entry, ts)
	exec(t, f.db, `INSERT INTO components (pack_id, char, parts) VALUES ('gone', '好', '[]')`)
	exec(t, f.db, `INSERT INTO pack_texts (pack_type, pack_id, name, text) VALUES ('frequency', 'gone', 'LICENSE', 'x')`)
	// #230's origins table, keyed by pack id like the other content tables.
	exec(t, f.db, `INSERT INTO origins (pack_id, char, record) VALUES ('gone', '好', '{}')`)
	exec(t, f.db, `INSERT INTO sentence_packs (pack_id, language, name, version, license, attribution, updated_at, deleted_at)
		VALUES ('old', 'zh', 'Old', '1', 'CC0', 'x', ?, ?)`, ts, ts)
	exec(t, f.db, `INSERT INTO sentences (entry_id, source_pack, hanzi, pinyin, translation, updated_at, deleted_at)
		VALUES (?, 'old', '你好', 'ni hao', 'hello', ?, ?)`, entry, ts, ts)
	gp := exec(t, f.db, `INSERT INTO grammar_packs (pack_id, name, version, language, license, attribution, levels_json, updated_at, deleted_at)
		VALUES ('old-grammar', 'G', '1', 'zh', 'CC0', 'x', '[]', ?, ?)`, ts, ts)
	lesson := exec(t, f.db, `INSERT INTO grammar_lessons (pack_id, lesson_id, level_id, ord, title, summary, content_json, updated_at, deleted_at)
		VALUES (?, 'shi', 'l1', 0, 'T', 'S', '{}', ?, ?)`, gp, ts, ts)
	exec(t, f.db, `INSERT INTO grammar_lesson_words (lesson_id, word, ord) VALUES (?, '是', 0)`, lesson)
	got, err = OrphanPackRows(ctx, f.db)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"senses dictionary dict-a": 3, "senses dictionary #4242": 1, "components components gone": 1,
		"pack_texts frequency gone": 1, "origins origins gone": 1}
	if len(got) != len(want) {
		t.Fatalf("orphans %+v, want %v", got, want)
	}
	for _, o := range got {
		if want[o.Table+" "+o.Type+" "+o.Key] != o.Rows {
			t.Errorf("orphan %+v not wanted (%v)", o, want)
		}
	}
}

func TestTablesWithTombstonesCountLiveRows(t *testing.T) {
	db := dbtest.Open(t)
	for _, pt := range packTables {
		if hasColumn(context.Background(), db, pt.Table, "deleted_at") && liveQueries[pt.Table] == "" {
			t.Errorf("pack table %s has deleted_at: add its live-row query to liveQueries", pt.Table)
		}
	}
	for table, q := range liveQueries {
		rows, err := db.Query(q)
		if err != nil {
			t.Errorf("%s: %v", table, err)
			continue
		}
		rows.Close()
	}
}
