package db_test

import (
	"testing"

	"qinqin/internal/db"
	"qinqin/internal/lang"
)

// Migration 147 (#207): the Spanish forms already stored get the search key
// lang.FormFold gives (árbol is arbol, niño nino); other languages' keys stay
// as migration 141 left them.
func TestMigration147SpanishFormFolds(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "146_problem_report_keys_end"); err != nil {
		t.Fatal(err)
	}
	words := []struct {
		language, text, want string
	}{
		{"es", "Árbol", "arbol"}, {"es", "niño", "nino"}, {"es-MX", "PINGÜINO", "pinguino"}, {"es", "casa", "casa"},
		{"pt", "café", ""}, {"de", "Straße", ""}, {"esx", "café", ""},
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
	if err := db.MigrateThrough(sqlDB, "147_spanish_form_folds"); err != nil {
		t.Fatalf("migration 147: %v", err)
	}
	for i, w := range words {
		var fold string
		if err := sqlDB.QueryRow(`SELECT fold FROM forms WHERE entry_id = ?`, i+1).Scan(&fold); err != nil {
			t.Fatal(err)
		}
		if fold != w.want {
			t.Errorf("%s %q: fold %q, want %q", w.language, w.text, fold, w.want)
		}
		if w.language == "es" || w.language == "es-MX" {
			if f := lang.FormFold(w.language, w.text); f != fold {
				t.Errorf("%s %q: fold %q, lang.FormFold %q", w.language, w.text, fold, f)
			}
		}
	}
}
