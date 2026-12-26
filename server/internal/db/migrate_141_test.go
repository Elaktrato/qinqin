package db_test

import (
	"testing"

	"qinqin/internal/db"
	"qinqin/internal/lang"
)

// Migration 141 (#735): every written form gets a search key column; the
// Portuguese forms already stored get the key lang.FormFold gives (café is
// cafe), every other language's stay empty.
func TestMigration141FormFolds(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "140_group_board"); err != nil {
		t.Fatal(err)
	}
	words := []struct {
		language, text string
	}{
		{"pt", "Café"}, {"pt", "AÇÃO"}, {"pt", "órgão"}, {"pt", "pingüim"}, {"pt-br", "Ônibus"}, {"pt", "casa"},
		{"de", "Straße"}, {"es", "árbol"}, {"ptx", "café"},
	}
	for i, w := range words {
		if _, err := sqlDB.Exec(`INSERT INTO entries (id, language, kind, ext_key, updated_at) VALUES (?, ?, 'word', ?, 't')`,
			i+1, w.language, w.text); err != nil {
			t.Fatal(err)
		}
		if _, err := sqlDB.Exec(`INSERT INTO forms (entry_id, text, ord, flags, pri, updated_at) VALUES (?, ?, 0, '[]', 0, 't')`,
			i+1, w.text); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.MigrateThrough(sqlDB, "141_form_folds"); err != nil {
		t.Fatalf("migration 141: %v", err)
	}
	for i, w := range words {
		var fold string
		if err := sqlDB.QueryRow(`SELECT fold FROM forms WHERE entry_id = ?`, i+1).Scan(&fold); err != nil {
			t.Fatal(err)
		}
		want := lang.FormFold(w.language, w.text)
		if w.language == "es" {
			want = "" // Spanish forms get their key only from migration 147 (#207)
		}
		if fold != want {
			t.Errorf("%s %q: fold %q, want %q (lang.FormFold)", w.language, w.text, fold, want)
		}
	}
}
