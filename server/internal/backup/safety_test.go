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

// account.json lists the user's blocks and warnings for information only
// (#329): the blocked person's username, never this server's id; a restore
// never re-creates them (another server's ids are other people). Reports
// are server data and never in a personal export.
func TestBlocksAndWarningsAreListedNotRestored(t *testing.T) {
	src := newWorld(t)
	exec(t, src.DB, `INSERT INTO users (id, username, hash, admin, updated_at, created_at, username_key) VALUES (90, 'mallory', 'x', 0, 't', 't', 'mallory')`)
	exec(t, src.DB, `INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, 90, '2026-12-01T10:00:00Z')`, src.AliceUID)
	exec(t, src.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, src.DB, `INSERT INTO safety_warnings (user_id, source, group_id, reason, message, created_by, created_at) VALUES (?, 'group', 7, 'spam', 'Please stop.', 90, '2026-12-02T09:00:00Z')`, src.AliceUID)
	exec(t, src.DB, `INSERT INTO reports (created_by, target_id, content_kind, content_id, reason, note, created_at) VALUES (90, ?, 'user', ?, 'spam', 'a secret note', 't')`, src.AliceUID, src.AliceUID)
	data, _ := exportBytes(t, src, src.AliceUID)
	files, _ := unzipAll(t, data)
	var acc struct {
		Blocks   []map[string]any `json:"blocks"`
		Warnings []map[string]any `json:"warnings"`
	}
	if err := json.Unmarshal(files[NameAccount], &acc); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(acc.Blocks); string(got) != `[{"blockedAt":"2026-12-01T10:00:00Z","username":"mallory"}]` {
		t.Errorf("blocks %s", got)
	}
	if got, _ := json.Marshal(acc.Warnings); string(got) != `[{"createdAt":"2026-12-02T09:00:00Z","group":"Class 3B","message":"Please stop.","reason":"spam","seenAt":null,"source":"group"}]` {
		t.Errorf("warnings %s", got)
	}
	for name, b := range files {
		if strings.Contains(string(b), "a secret note") {
			t.Errorf("the personal export's %s carries a report", name)
		}
	}

	tg := newTarget(t, nil)
	exec(t, tg.DB, `INSERT INTO users (id, username, hash, admin, updated_at, created_at, username_key) VALUES (90, 'someone-else', 'x', 0, 't', 't', 'someone-else')`)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, openExport(t, src, src.AliceUID), Options{DropUnresolved: true}); err != nil {
		t.Fatal(err)
	}
	var n int
	tg.DB.QueryRow(`SELECT (SELECT COUNT(*) FROM user_blocks) + (SELECT COUNT(*) FROM safety_warnings)`).Scan(&n)
	if n != 0 {
		t.Errorf("the restore made %d blocks or warnings", n)
	}
}

// The server backup is a snapshot of the whole database: reports, hidden
// content, blocks and warnings are in it (#329).
func TestServerBackupHoldsSafetyData(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, ?, 't')`, w.AliceUID, w.BobID)
	exec(t, w.DB, `INSERT INTO reports (id, created_by, target_id, content_kind, content_id, reason, created_at) VALUES (5, ?, ?, 'deck', 3, 'spam', 't')`, w.AliceUID, w.BobID)
	exec(t, w.DB, `INSERT INTO hidden_content (content_kind, content_id, report_id, created_by, created_at) VALUES ('deck', 3, 5, ?, 't')`, w.AliceUID)
	exec(t, w.DB, `INSERT INTO safety_warnings (user_id, source, reason, created_at) VALUES (?, 'server', 'spam', 't')`, w.BobID)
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
	var n int
	c.QueryRow(`SELECT (SELECT COUNT(*) FROM user_blocks) + (SELECT COUNT(*) FROM reports) + (SELECT COUNT(*) FROM hidden_content) + (SELECT COUNT(*) FROM safety_warnings)`).Scan(&n)
	if n != 4 {
		t.Errorf("server backup holds %d safety rows, want 4", n)
	}
}
