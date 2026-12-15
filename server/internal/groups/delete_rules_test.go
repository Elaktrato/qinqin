package groups_test

import (
	"database/sql"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
)

// groupColumns lists every (table, column) of the migrated schema that
// refers to a group: a group_id, owner_group_id or scope_group column, or a
// foreign key to user_groups.
func groupColumns(t *testing.T, db *sql.DB) [][2]string {
	t.Helper()
	rows, err := db.Query(`
		SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p
		WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' AND p.name IN ('group_id', 'owner_group_id', 'scope_group')
		UNION
		SELECT m.name, f."from" FROM sqlite_master m, pragma_foreign_key_list(m.name) f
		WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' AND f."table" = 'user_groups'
		ORDER BY 1, 2`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var c [2]string
		if err := rows.Scan(&c[0], &c[1]); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestEveryGroupTableHasADeleteRule is the schema guard of the group
// delete: a new table that refers to groups fails here until Delete has a
// rule for it (its rows go, or stay without the group for a stated reason).
func TestEveryGroupTableHasADeleteRule(t *testing.T) {
	db := dbtest.Open(t)
	cols := groupColumns(t, db)
	if len(cols) < 15 {
		t.Fatalf("found only %v: the schema query is broken", cols)
	}
	ruled := map[string]bool{}
	for _, r := range groups.Rules() {
		for _, table := range append([]string{r.Table}, r.Also...) {
			if ruled[table] {
				t.Errorf("%s has two rules", table)
			}
			ruled[table] = true
		}
	}
	var tables []string
	for _, c := range cols {
		tables = append(tables, c[0])
		if !ruled[c[0]] {
			t.Errorf("table %s refers to groups (%s) but the group delete (internal/groups/delete.go) has no rule for it: delete its rows, or keep them without the group with a reason", c[0], c[1])
		}
	}
	for table := range ruled {
		if !slices.Contains(tables, table) {
			t.Errorf("the group delete has a rule for %s, which does not refer to groups (stale rule)", table)
		}
	}
}

// noGroupRefs fails the test if any table still refers to group gid.
func noGroupRefs(t *testing.T, db *sql.DB, gid int64) {
	t.Helper()
	for _, c := range groupColumns(t, db) {
		if c == [2]string{"hidden_content", "scope_group"} { // kept (see its rule)
			continue
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM "`+c[0]+`" WHERE "`+c[1]+`" = ?`, gid).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s.%s: %d rows still refer to the deleted group", c[0], c[1], n)
		}
	}
}
