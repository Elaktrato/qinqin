package db_test

import (
	"strings"
	"testing"

	"qinqin/internal/db"
)

// Migration 122 (the natural voice, docs/contracts/speech/): the registry of
// speech packs and the shared clip cache, which has no text and no user
// column (cache.json's row), and the existing data stays.
func TestMigration122SpeechPacksAndClips(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "121_offline_device_bytes"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO audio_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('a', 'ja', 'n', '1', 'l', 'a', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`SELECT 1 FROM speech_packs`); err == nil {
		t.Fatal("speech_packs exists before 122")
	}
	if err := db.MigrateThrough(sqlDB, "122_speech"); err != nil {
		t.Fatalf("migration 122: %v", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM audio_packs WHERE pack_id = 'a'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("audio pack after 122: %d, %v", n, err)
	}

	// A speech pack row with the defaults.
	if _, err := sqlDB.Exec(`INSERT INTO speech_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('kokoro-zh', 'zh', 'Kokoro Chinese voice', '1', 'Apache-2.0', 'x', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	var files, licences, state string
	if err := sqlDB.QueryRow(`SELECT files, license_files, state FROM speech_packs WHERE pack_id = 'kokoro-zh'`).Scan(&files, &licences, &state); err != nil {
		t.Fatal(err)
	}
	if files != "[]" || licences != "[]" || state != "ready" {
		t.Errorf("defaults %q %q %q", files, licences, state)
	}
	if _, err := sqlDB.Exec(`UPDATE speech_packs SET state = 'files-missing'`); err != nil {
		t.Errorf("files-missing refused: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE speech_packs SET state = 'broken'`); err == nil {
		t.Error("an unknown state was accepted")
	}
	if _, err := sqlDB.Exec(`INSERT INTO speech_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('kokoro-zh', 'zh', 'n', '2', 'l', 'a', 't', 't')`); err == nil {
		t.Error("a pack id twice was accepted")
	}

	// The clip cache: exactly cache.json's columns, never a text or a user.
	rows, err := sqlDB.Query(`SELECT name FROM pragma_table_info('speech_clips') ORDER BY cid`)
	if err != nil {
		t.Fatal(err)
	}
	var cols []string
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cols = append(cols, c)
	}
	rows.Close()
	if got, want := strings.Join(cols, ","), "key,bytes,seconds,model_sha,voice_sha,created_at,used_at"; got != want {
		t.Errorf("speech_clips columns %s, want %s", got, want)
	}
	key, sha := strings.Repeat("ab", 32), strings.Repeat("0f", 32)
	insert := `INSERT INTO speech_clips (key, bytes, seconds, model_sha, voice_sha, created_at, used_at) VALUES (?, ?, 0.5, ?, ?, 't', 't')`
	if _, err := sqlDB.Exec(insert, key, 100, sha, sha); err != nil {
		t.Fatalf("a clip: %v", err)
	}
	for name, args := range map[string][]any{
		"the same key":      {key, 100, sha, sha},
		"an uppercase key":  {strings.ToUpper(strings.Repeat("cd", 32)), 100, sha, sha},
		"a short key":       {"abc", 100, sha, sha},
		"no bytes":          {strings.Repeat("ef", 32), 0, sha, sha},
		"a short model sha": {strings.Repeat("12", 32), 100, "x", sha},
	} {
		if _, err := sqlDB.Exec(insert, args...); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	var idx int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sqlite_schema WHERE type = 'index' AND name = 'speech_clips_lru'`).Scan(&idx); err != nil || idx != 1 {
		t.Errorf("the used_at index: %d, %v", idx, err)
	}
}
