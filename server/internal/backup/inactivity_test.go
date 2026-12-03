package backup

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The inactive account policy (#341): the server backup (a copy of the
// database) holds the policy, its exempt groups, the accounts' last activity
// and the policy's state; a personal export holds none of them.
func TestServerBackupHoldsInactivityPolicy(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, w.DB, `UPDATE inactivity_policy SET enabled = 1, warn_months = 5, delete_months = 9, enabled_at = '2026-01-01T00:00:00Z'`)
	exec(t, w.DB, `INSERT INTO inactivity_exempt_groups (group_id, created_at) VALUES (7, 't')`)
	exec(t, w.DB, `INSERT INTO account_activity (user_id, last_active_at) VALUES (?1, '2025-03-04T05:06:07Z')
		ON CONFLICT (user_id) DO UPDATE SET last_active_at = excluded.last_active_at`, w.AliceUID)
	exec(t, w.DB, `INSERT INTO inactivity_marks (user_id, warned_at, delete_due_at) VALUES (?, '2026-02-03T04:05:06Z', '2026-03-03T04:05:06Z')`, w.AliceUID)
	var buf bytes.Buffer
	if err := WriteServer(context.Background(), w.DB, w.Data, Include{DB: true}, &buf, testMeta); err != nil {
		t.Fatal(err)
	}
	files, _ := untar(t, buf.Bytes())
	p := filepath.Join(t.TempDir(), "c.db")
	os.WriteFile(p, files["qinqin.db"], 0o600)
	c, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var warn, del int
	if err := c.QueryRow(`SELECT warn_months, delete_months FROM inactivity_policy WHERE enabled = 1`).Scan(&warn, &del); err != nil || warn != 5 || del != 9 {
		t.Errorf("server backup policy: %d %d %v", warn, del, err)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM inactivity_exempt_groups WHERE group_id = 7`,
		`SELECT COUNT(*) FROM account_activity WHERE last_active_at = '2025-03-04T05:06:07Z'`,
		`SELECT COUNT(*) FROM inactivity_marks WHERE warned_at = '2026-02-03T04:05:06Z'`,
	} {
		var n int
		if err := c.QueryRow(q).Scan(&n); err != nil || n != 1 {
			t.Errorf("server backup: %s: %d %v", q, n, err)
		}
	}
	personal, _ := exportBytes(t, w, w.AliceUID)
	pf, _ := unzipAll(t, personal)
	for name, b := range pf {
		if strings.Contains(string(b), "2025-03-04T05:06:07Z") || strings.Contains(string(b), "2026-02-03T04:05:06Z") || strings.Contains(string(b), "inactiv") {
			t.Errorf("the personal export's %s carries inactivity data", name)
		}
	}
}
