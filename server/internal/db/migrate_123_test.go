package db_test

import (
	"database/sql"
	"testing"

	"qinqin/internal/db"
)

// Migration 123 (#470): books gain the video they were made for (name and
// length, ” and 0 by default) and sentences their line's time (NULL by
// default); existing rows keep their data.
func TestMigration123VideoTexts(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "122_speech"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO users (id, username, hash, admin, updated_at) VALUES (1, 'alice', 'h', 1, 't')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO workspaces (id, user_id, language, name, settings, updated_at) VALUES (1, 1, 'zh', '', '{}', 't')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO library_books (id, user_id, workspace_id, language, title, author, source, source_id,
		source_url, attribution, license_note, chapter_count, position, created_at, updated_at)
		VALUES (1, 1, 1, 'zh', 'Old', '', 'paste', 'x', '', '', '', 1, '0:3', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	if err := db.MigrateThrough(sqlDB, "123_video_texts"); err != nil {
		t.Fatalf("migration 123: %v", err)
	}
	var (
		title, position, name string
		ms                    int64
	)
	if err := sqlDB.QueryRow(`SELECT title, position, video_name, video_ms FROM library_books WHERE id = 1`).
		Scan(&title, &position, &name, &ms); err != nil {
		t.Fatal(err)
	}
	if title != "Old" || position != "0:3" || name != "" || ms != 0 {
		t.Errorf("book after 123: %q %q %q %d", title, position, name, ms)
	}
	if _, err := sqlDB.Exec(`UPDATE library_books SET video_name = 'ep01.mkv', video_ms = 1440000 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at)
		VALUES (1, '', 1, '你好', '', '', 't')`); err != nil {
		t.Fatal(err)
	}
	var tm sql.NullInt64
	if err := sqlDB.QueryRow(`SELECT source_time_ms FROM sentences`).Scan(&tm); err != nil {
		t.Fatalf("sentences.source_time_ms: %v", err)
	}
	if tm.Valid {
		t.Errorf("source_time_ms defaults to %d, want NULL", tm.Int64)
	}
}
