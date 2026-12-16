package db_test

import (
	"bytes"
	"testing"

	"qinqin/internal/db"
)

// Migration 133 (#423): the passkeys table takes COSE keys up to 4,096 bytes,
// so an ML-DSA-87 key (2,602 bytes) fits, and a passkey made before keeps
// every column.
func TestMigration133PasskeysLargerKeys(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "132_ai_server_key"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO users (id, username, hash, admin, updated_at) VALUES (1, 'alice', 'h', 1, 't')`); err != nil {
		t.Fatal(err)
	}
	cred := bytes.Repeat([]byte{1}, 16)
	key := bytes.Repeat([]byte{2}, 77)
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (id, user_id, credential_id, public_key, attestation_format, aaguid,
		sign_count, transports, backup_eligible, backup_state, name, created_at, last_used_at)
		VALUES (7, 1, ?, ?, 'packed', x'00ff', 5, 'usb,nfc', 1, 1, 'Laptop', 'c', 'u')`, cred, key); err != nil {
		t.Fatal(err)
	}
	mldsa87 := bytes.Repeat([]byte{3}, 2602)
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at)
		VALUES (1, ?, ?, 'Big', 'c')`, bytes.Repeat([]byte{4}, 16), mldsa87); err == nil {
		t.Fatal("before 133 a 2,602-byte key was stored")
	}
	if err := db.MigrateThrough(sqlDB, "133_passkeys_larger_keys"); err != nil {
		t.Fatalf("migration 133: %v", err)
	}
	var (
		gotCred, gotKey, aaguid      []byte
		format, transports, name     string
		created, used                string
		count, be, bs, userID, keyID int64
	)
	if err := sqlDB.QueryRow(`SELECT id, user_id, credential_id, public_key, attestation_format, aaguid, sign_count,
		transports, backup_eligible, backup_state, name, created_at, last_used_at FROM passkeys`).
		Scan(&keyID, &userID, &gotCred, &gotKey, &format, &aaguid, &count, &transports, &be, &bs, &name, &created, &used); err != nil {
		t.Fatal(err)
	}
	if keyID != 7 || userID != 1 || !bytes.Equal(gotCred, cred) || !bytes.Equal(gotKey, key) || format != "packed" ||
		!bytes.Equal(aaguid, []byte{0, 0xff}) || count != 5 || transports != "usb,nfc" || be != 1 || bs != 1 ||
		name != "Laptop" || created != "c" || used != "u" {
		t.Errorf("passkey after 133: %d %d %x %x %q %x %d %q %d %d %q %q %q",
			keyID, userID, gotCred, gotKey, format, aaguid, count, transports, be, bs, name, created, used)
	}
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at)
		VALUES (1, ?, ?, 'Big', 'c')`, bytes.Repeat([]byte{4}, 16), mldsa87); err != nil {
		t.Fatalf("an ML-DSA-87-sized key after 133: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at)
		VALUES (1, ?, ?, 'Huge', 'c')`, bytes.Repeat([]byte{5}, 16), bytes.Repeat([]byte{6}, 4097)); err == nil {
		t.Error("a 4,097-byte key was stored after 133")
	}
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at)
		VALUES (1, ?, x'01', 'Dup', 'c')`, cred); err == nil {
		t.Error("a duplicate credential id was stored after 133")
	}
	var idx int
	if err := sqlDB.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'passkeys_user'`).Scan(&idx); err != nil || idx != 1 {
		t.Errorf("index passkeys_user after 133: %d %v", idx, err)
	}
}
