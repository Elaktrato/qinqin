package api_test

import (
	"database/sql"
	"testing"
)

// auditRow is one auth_audit row as the #583 tests check it.
type auditRow struct {
	Actor  string // actor_name
	Target string // target_name
	Detail string
}

// auditRowsOf reads every audit row of action, oldest first.
func auditRowsOf(t *testing.T, db *sql.DB, action string) []auditRow {
	t.Helper()
	rows, err := db.Query(`SELECT actor_name, target_name, detail FROM auth_audit WHERE action = ? ORDER BY id`, action)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []auditRow
	for rows.Next() {
		var r auditRow
		if err := rows.Scan(&r.Actor, &r.Target, &r.Detail); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// wantAudit checks that action was written exactly as want, once.
func wantAudit(t *testing.T, db *sql.DB, action string, want auditRow) {
	t.Helper()
	got := auditRowsOf(t, db, action)
	if len(got) != 1 || got[0] != want {
		t.Errorf("audit %s = %+v, want one row %+v", action, got, want)
	}
}
