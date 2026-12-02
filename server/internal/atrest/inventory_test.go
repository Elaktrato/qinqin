package atrest

import (
	"os"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
)

// Every column of the migrated schema whose name looks like it could hold a
// secret is classified, and every classified column exists. A new column
// named like a secret fails here until it is sealed, hashed or given a
// reason to stay readable.
func TestEverySecretLookingColumnIsClassified(t *testing.T) {
	db := dbtest.Open(t)
	rows, err := db.Query(`SELECT m.name, p.name FROM sqlite_schema m JOIN pragma_table_info(m.name) p
		WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%' ORDER BY 1, 2`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var table, col string
		if err := rows.Scan(&table, &col); err != nil {
			t.Fatal(err)
		}
		seen[table+"."+col] = true
		if !SecretLooking(table, col) {
			continue
		}
		e, ok := Lookup(table, col)
		if !ok {
			t.Errorf("%s.%s looks like a secret but is not in the inventory (internal/atrest/inventory.go): seal it, hash it or say why it stays readable", table, col)
			continue
		}
		if strings.TrimSpace(e.Why) == "" {
			t.Errorf("%s.%s: no reason given", table, col)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, e := range Inventory {
		if e.Table == "*" {
			continue
		}
		if !seen[e.Table+"."+e.Column] {
			t.Errorf("inventory lists %s.%s, which the schema does not have", e.Table, e.Column)
		}
	}
}

// The detector itself: a few names that must and must not look secret.
func TestSecretLooking(t *testing.T) {
	for _, c := range []string{"token_hash", "api_key", "secret_ct", "password", "pending_nonce", "ciphertext", "auth", "private_key", "refresh_token", "webhook_secret", "passphrase"} {
		if !SecretLooking("t", c) {
			t.Errorf("%s should look like a secret", c)
		}
	}
	for _, c := range []string{"name", "created_at", "user_id", "keyboard", "author", "hashtags"} {
		if SecretLooking("t", c) {
			t.Errorf("%s should not look like a secret", c)
		}
	}
}

// Every sealed column has a rotation entry with the same table, and every
// rotation entry is a sealed column of the inventory.
func TestSealedColumnsAreRotated(t *testing.T) {
	rot := map[string]bool{}
	for _, s := range sealedColumns() {
		rot[s.Column.Table+"."+s.Column.Ct] = true
		e, ok := Lookup(s.Column.Table, s.Column.Ct)
		if !ok || e.Class != Sealed {
			t.Errorf("rotation entry %s.%s is not a sealed column of the inventory", s.Column.Table, s.Column.Ct)
		}
		for _, meta := range []string{s.Column.Nonce, s.Column.FP} {
			if e, ok := Lookup(s.Column.Table, meta); !ok || e.Class != SealMeta {
				t.Errorf("%s.%s should be listed as seal metadata", s.Column.Table, meta)
			}
		}
	}
	for _, e := range Inventory {
		if e.Class == Sealed && !rot[e.Table+"."+e.Column] {
			t.Errorf("sealed column %s.%s has no rotation entry (sealedColumns)", e.Table, e.Column)
		}
	}
}

// The administrator's inventory in the wiki names every classified secret
// that is not merely "not a secret".
func TestWikiListsTheInventory(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/wiki/Admin-secrets.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	for _, e := range Inventory {
		if e.Class == NotSecret || e.Class == SealMeta {
			continue
		}
		if !strings.Contains(doc, "`"+e.Table+"."+e.Column+"`") {
			t.Errorf("docs/wiki/Admin-secrets.md does not list `%s.%s` (%s)", e.Table, e.Column, e.Class)
		}
	}
}
