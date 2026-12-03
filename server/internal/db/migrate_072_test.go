package db_test

import (
	"testing"

	"qinqin/internal/db"
)

// Migration 072 (#153, #155): the update attempt log, and the release check
// stays on only where an administrator switched it on themselves.
func TestMigration072ReleaseCheckOffUnlessAnAdminTurnedItOn(t *testing.T) {
	for _, c := range []struct {
		name   string
		audit  string // detail of a settings_changed record, "" for none
		before int
		want   int
	}{
		{"never touched", "", 1, 0},
		{"turned on by an admin", `{"field":"update_check","to":true}`, 1, 1},
		{"turned off by an admin", `{"field":"update_check","to":false}`, 0, 0},
		{"another field", `{"field":"update_prereleases","to":true}`, 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			sqlDB := open030(t)
			if err := db.MigrateThrough(sqlDB, "067_translation_exercises"); err != nil {
				t.Fatal(err)
			}
			if _, err := sqlDB.Exec(`UPDATE update_settings SET enabled = ?`, c.before); err != nil {
				t.Fatal(err)
			}
			if c.audit != "" {
				if _, err := sqlDB.Exec(`INSERT INTO auth_audit (at, action, detail) VALUES ('t', 'settings_changed', ?)`, c.audit); err != nil {
					t.Fatal(err)
				}
			}
			if err := db.MigrateThrough(sqlDB, "072_update_attempts"); err != nil {
				t.Fatalf("migration 072: %v", err)
			}
			var got int
			sqlDB.QueryRow(`SELECT enabled FROM update_settings`).Scan(&got)
			if got != c.want {
				t.Errorf("enabled = %d, want %d", got, c.want)
			}
			if _, err := sqlDB.Exec(`INSERT INTO update_attempts (requested_at, provider, from_version, target_version, state) VALUES ('t', 'agent', '0.9.0', '0.10.0', 'sent')`); err != nil {
				t.Errorf("insert attempt: %v", err)
			}
			if _, err := sqlDB.Exec(`INSERT INTO update_attempts (requested_at, provider, from_version, target_version, state) VALUES ('t', 'docker', '0.9.0', '0.10.0', 'sent')`); err == nil {
				t.Errorf("an unknown provider was accepted")
			}
		})
	}
}
