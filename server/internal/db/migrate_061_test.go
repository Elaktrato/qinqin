package db_test

import (
	"strings"
	"testing"

	"qinqin/internal/db"
)

// Migration 061 (#184): study_cards loses the list of card kinds in its CHECK
// (rows.CardKinds, checked on every push, is the only one), so a Read the
// sentence card (kind read) can be stored; the rows of a populated database
// survive with their rowids, the indexes come back and the other CHECKs stay.
func TestMigration061StudyCardsKinds(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "060_sentence_translations"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, entry_kind, sentence_id,
		skip_kinds, deck_ids, created_at, extra, version, updated_at, modified_at, deleted_at) VALUES
		(1, 7, 'c1', 'vocab', 5, 'w', NULL, NULL, '["tone"]', '["general"]', 't1', '{}', 1, 'u1', 'm1', NULL),
		(1, 7, 'c2', 'cloze', 5, NULL, 'character', 9, '[]', '[]', 't2', '{"a":1}', 2, 'u2', 'm2', 'd2'),
		(2, 8, 'c3', 'sentence', 6, NULL, NULL, 4, '[]', '["d1"]', 't3', '{}', 1, 'u3', 'm3', NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`DELETE FROM study_cards WHERE id = 'c2'`); err != nil {
		t.Fatal(err) // a gap in the rowids, as on a real database
	}
	dump := func() string {
		t.Helper()
		rows, err := sqlDB.Query(`SELECT rowid || '|' || user_id || '|' || workspace_id || '|' || id || '|' || kind || '|' || entry_id || '|' ||
			IFNULL(written, '-') || '|' || IFNULL(entry_kind, '-') || '|' || IFNULL(sentence_id, '-') || '|' || skip_kinds || '|' || deck_ids || '|' ||
			created_at || '|' || extra || '|' || version || '|' || updated_at || '|' || modified_at || '|' || IFNULL(deleted_at, '-')
			FROM study_cards ORDER BY rowid`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var s string
			rows.Scan(&s)
			got = append(got, s)
		}
		return strings.Join(got, ",")
	}
	before := dump()
	insertRead := `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, sentence_id, created_at, version, updated_at, modified_at)
		VALUES (1, 7, 'c-read-5', 'read', 5, 9, 't', 1, 'u', 'm')`
	if _, err := sqlDB.Exec(insertRead); err == nil {
		t.Fatal("before 061 a read card is already accepted; the test does not test the migration")
	}
	if err := db.MigrateThrough(sqlDB, "061_study_cards_kinds"); err != nil {
		t.Fatalf("migration 061 on a populated database: %v", err)
	}
	if after := dump(); after != before {
		t.Errorf("rows after 061:\n%s\nwant\n%s", after, before)
	}
	if _, err := sqlDB.Exec(insertRead); err != nil {
		t.Errorf("a read card refused: %v", err)
	}
	for name, bad := range map[string]string{
		"a duplicate key": `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, created_at, version, updated_at, modified_at) VALUES (1, 7, 'c1', 'vocab', 5, 't', 1, 'u', 'm')`,
		"bad entry_kind":  `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, entry_kind, created_at, version, updated_at, modified_at) VALUES (1, 7, 'x1', 'vocab', 5, 'word', 't', 1, 'u', 'm')`,
		"bad skip_kinds":  `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, skip_kinds, created_at, version, updated_at, modified_at) VALUES (1, 7, 'x2', 'vocab', 5, '{}', 't', 1, 'u', 'm')`,
		"bad extra":       `INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, extra, created_at, version, updated_at, modified_at) VALUES (1, 7, 'x3', 'vocab', 5, '[]', 't', 1, 'u', 'm')`,
	} {
		if _, err := sqlDB.Exec(bad); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	for _, idx := range []string{"idx_study_cards_updated", "idx_study_cards_entry"} {
		var n int
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ? AND tbl_name = 'study_cards'`, idx).Scan(&n); err != nil || n != 1 {
			t.Errorf("index %s: %d (%v)", idx, n, err)
		}
	}
	var sqlText string
	if err := sqlDB.QueryRow(`SELECT sql FROM sqlite_master WHERE name = 'study_cards'`).Scan(&sqlText); err != nil || strings.Contains(sqlText, "'cloze'") {
		t.Errorf("study_cards still lists card kinds: %s (%v)", sqlText, err)
	}
}
