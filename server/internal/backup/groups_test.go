package backup

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// account.json lists the user's group memberships for information only
// (#313): name, role, status and join time; a restore never changes them,
// even when the archive names a group of the target server.
func TestGroupMembershipsAreListedNotRestored(t *testing.T) {
	src := newWorld(t)
	exec(t, src.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't'), (8, 'Book club', 'book club', 't', 't')`)
	exec(t, src.DB, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (7, ?, 'group_admin', 'active', 1, '2026-11-30T10:00:00Z', 't')`, src.AliceUID)
	exec(t, src.DB, `INSERT INTO group_members (group_id, user_id, role, status, created_at) VALUES (8, ?, 'member', 'pending', 't')`, src.AliceUID)
	data, _ := exportBytes(t, src, src.AliceUID)
	files, _ := unzipAll(t, data)
	var acc struct {
		Groups []map[string]any `json:"groups"`
	}
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(acc.Groups)
	want := `[{"joinedAt":null,"name":"Book club","role":"member","status":"pending"},{"joinedAt":"2026-11-30T10:00:00Z","name":"Class 3B","role":"groupAdmin","status":"active"}]`
	if string(got) != want {
		t.Errorf("groups %s, want %s", got, want)
	}
	if strings.Contains(string(files[NameAccount]), `"id":7`) {
		t.Errorf("account.json carries a group id of this server: %s", files[NameAccount])
	}

	tg := newTarget(t, nil)
	exec(t, tg.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	var n int
	tg.DB.QueryRow(`SELECT COUNT(*) FROM group_members`).Scan(&n)
	if n != 0 {
		t.Errorf("the restore made %d memberships", n)
	}
}

// The server backup is a snapshot of the whole database: the groups, their
// memberships and their invites are in it (#313).
func TestServerBackupHoldsGroups(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, w.DB, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES (7, ?, 'group_admin', 'active', 1, 't', 't')`, w.AliceUID)
	exec(t, w.DB, `INSERT INTO invites (token_hash, max_uses, created_by, created_at, group_id) VALUES ('h', 1, ?, 't', 7)`, w.AliceUID)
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
	var groups, members, invites int
	c.QueryRow(`SELECT COUNT(*) FROM user_groups`).Scan(&groups)
	c.QueryRow(`SELECT COUNT(*) FROM group_members`).Scan(&members)
	c.QueryRow(`SELECT COUNT(*) FROM invites WHERE group_id = 7`).Scan(&invites)
	if groups != 1 || members != 1 || invites != 1 {
		t.Errorf("server backup: groups %d, members %d, group invites %d", groups, members, invites)
	}
}

// TestServerBackupHoldsGroupPermissions (#319): the server defaults and
// what each group gives are server data, copied with the database; a
// personal backup carries neither (they name no user).
func TestServerBackupHoldsGroupPermissions(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, w.DB, `INSERT INTO group_permissions (group_id, perm_key, value, narrowed, updated_at) VALUES (7, 'aiOwnKey', 'deny', 1, 't')`)
	exec(t, w.DB, `INSERT INTO permission_defaults (perm_key, allowed, updated_at) VALUES ('uploadTexts', 0, 't')`)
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
	var perms, defs int
	c.QueryRow(`SELECT COUNT(*) FROM group_permissions WHERE group_id = 7 AND narrowed = 1`).Scan(&perms)
	c.QueryRow(`SELECT COUNT(*) FROM permission_defaults WHERE allowed = 0`).Scan(&defs)
	if perms != 1 || defs != 1 {
		t.Errorf("server backup: group permissions %d, defaults %d", perms, defs)
	}
}

// TestServerBackupHoldsDefaultProfiles (#314): the server's and the
// groups' default profiles are server data, copied with the database.
func TestServerBackupHoldsDefaultProfiles(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, w.DB, `INSERT INTO group_default_profiles (group_id, data, updated_at) VALUES (7, '{"version":1,"interfaceLanguage":"de"}', 't')`)
	exec(t, w.DB, `INSERT INTO server_default_profile (id, data, updated_at) VALUES (1, '{"version":1,"interfaceLanguage":"fr"}', 't')`)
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
	var group, server int
	c.QueryRow(`SELECT COUNT(*) FROM group_default_profiles WHERE group_id = 7`).Scan(&group)
	c.QueryRow(`SELECT COUNT(*) FROM server_default_profile`).Scan(&server)
	if group != 1 || server != 1 {
		t.Errorf("server backup: group profiles %d, server profile %d", group, server)
	}
}
