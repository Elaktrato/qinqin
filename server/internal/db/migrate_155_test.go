package db_test

import (
	"testing"

	"qinqin/internal/db"
	"qinqin/internal/lang"
)

// Migration 155: the search keys already stored write œ and æ as oe and ae, as
// lang.FormFold now does (cœur is coeur, encyclopædia encyclopaedia); keys
// without a ligature stay as they were.
func TestMigration155LigatureFolds(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "154_collocation_packs"); err != nil {
		t.Fatal(err)
	}
	words := []struct {
		language, text, fold string
	}{
		{"fr", "cœur", "cœur"}, {"fr", "Œuvre", "œuvre"}, {"en", "encyclopædia", "encyclopædia"}, {"pt", "café", "cafe"},
		{"de", "Straße", ""},
	}
	for i, w := range words {
		if _, err := sqlDB.Exec(`INSERT INTO entries (id, language, kind, ext_key, updated_at) VALUES (?, ?, 'word', ?, 't')`,
			i+1, w.language, w.text); err != nil {
			t.Fatal(err)
		}
		if _, err := sqlDB.Exec(`INSERT INTO forms (entry_id, text, ord, flags, pri, updated_at, fold) VALUES (?, ?, 0, '[]', 0, 't', ?)`,
			i+1, w.text, w.fold); err != nil {
			t.Fatal(err)
		}
		if _, err := sqlDB.Exec(`INSERT INTO lemma_forms (key, lemma_id, tags_id, form, stressed, ord, fold) VALUES (?, 1, 1, '', '', ?, ?)`,
			w.text, i, w.fold); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.MigrateThrough(sqlDB, "155_ligature_folds"); err != nil {
		t.Fatalf("migration 155: %v", err)
	}
	for i, w := range words {
		var fold, lemmaFold string
		if err := sqlDB.QueryRow(`SELECT fold FROM forms WHERE entry_id = ?`, i+1).Scan(&fold); err != nil {
			t.Fatal(err)
		}
		if err := sqlDB.QueryRow(`SELECT fold FROM lemma_forms WHERE key = ?`, w.text).Scan(&lemmaFold); err != nil {
			t.Fatal(err)
		}
		want := w.fold
		if want != "" {
			want = lang.FormFold(w.language, w.text)
		}
		if fold != want || lemmaFold != want {
			t.Errorf("%s %q: fold %q, lemma form fold %q, want %q", w.language, w.text, fold, lemmaFold, want)
		}
	}
}
