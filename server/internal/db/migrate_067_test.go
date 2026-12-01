package db_test

import (
	"strings"
	"testing"

	"qinqin/internal/db"
)

// Migration 067 (#307): the translation exercises and the AI prompt drafts,
// and journal_followups accepts the source 'exercise'; its rows survive with
// their rowids and the other checks stay.
func TestMigration067TranslationExercises(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "064_ai_speech_clips"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO journal_followups (user_id, workspace_id, source, source_id, review_at, threads, not_mistakes, updated_at) VALUES
		(1, 1, 'entry', 'e1', 't0', '[]', '["a1"]', 't1'), (1, 1, 'conversation', 'c1', '', '[{"annotationId":"m2a1","messages":[]}]', '[]', 't2'),
		(2, 3, 'entry', 'e9', 't9', '[]', '[]', 't3')`); err != nil {
		t.Fatal(err)
	}
	dump := func() string {
		t.Helper()
		rows, err := sqlDB.Query(`SELECT rowid || '|' || user_id || '|' || workspace_id || '|' || source || '|' || source_id || '|' || review_at || '|' || threads || '|' || not_mistakes || '|' || updated_at
			FROM journal_followups ORDER BY rowid`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			got = append(got, s)
		}
		return strings.Join(got, ",")
	}
	before := dump()
	if _, err := sqlDB.Exec(`INSERT INTO journal_followups VALUES (1, 1, 'exercise', 'x1', '', '[]', '[]', 't')`); err == nil {
		t.Fatal("before 067 'exercise' is already accepted; the test does not test the migration")
	}
	if err := db.MigrateThrough(sqlDB, "067_translation_exercises"); err != nil {
		t.Fatalf("migration 067 on a populated database: %v", err)
	}
	if after := dump(); after != before {
		t.Errorf("rows after 067:\n%s\nwant\n%s", after, before)
	}
	if _, err := sqlDB.Exec(`INSERT INTO journal_followups VALUES (1, 1, 'exercise', 'x1', '', '[]', '[]', 't')`); err != nil {
		t.Errorf("an exercise's follow-ups refused: %v", err)
	}
	for _, bad := range []string{
		`INSERT INTO journal_followups VALUES (1, 1, 'photo', 'p1', '', '[]', '[]', 't')`,
		`INSERT INTO journal_followups VALUES (1, 1, 'entry', 'e1', '', '[]', '[]', 't')`,
		`INSERT INTO journal_followups VALUES (1, 1, 'entry', 'e2', '', '{}', '[]', 't')`,
	} {
		if _, err := sqlDB.Exec(bad); err == nil {
			t.Errorf("accepted: %s", bad)
		}
	}
	if _, err := sqlDB.Exec(`INSERT INTO translation_exercises (user_id, workspace_id, id, prompt_key, prompt, answer, annotations, translations, created_at)
		VALUES (1, 1, '01J0000000000000000000000X', 'tatoeba:1', '{"source":"tatoeba"}', '我很好。', '[]', '["我很好。"]', 't')`); err != nil {
		t.Errorf("an exercise refused: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO translation_exercises (user_id, workspace_id, id, prompt_key, prompt, answer, annotations, translations, created_at)
		VALUES (1, 1, 'x2', 'tatoeba:1', '[]', 'a', '[]', '[]', 't')`); err == nil {
		t.Error("an exercise whose prompt is no object accepted")
	}
	if _, err := sqlDB.Exec(`INSERT INTO translation_prompt_drafts (user_id, workspace_id, id, seq, text, language, level, created_at)
		VALUES (1, 1, 'd1', 1, 'I am well.', 'en', 'beginner', 't')`); err != nil {
		t.Errorf("a draft refused: %v", err)
	}
}
