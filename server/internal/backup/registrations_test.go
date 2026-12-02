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

// Waiting sign-ups (#321) are server data: the server backup (a snapshot of
// the database) holds them, and no personal export mentions them (they are
// nobody's account).
func TestServerBackupHoldsWaitingSignUps(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO registration_requests (username, username_key, hash, email, email_norm, created_at, expires_at)
		VALUES ('waiter', 'waiter', 'h', 'waiter@example.org', 'waiter@example.org', 't', '2999-01-01T00:00:00Z')`)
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
	c.QueryRow(`SELECT COUNT(*) FROM registration_requests`).Scan(&n)
	if n != 1 {
		t.Errorf("server backup: %d waiting sign-ups, want 1", n)
	}
	data, _ := exportBytes(t, w, w.AliceUID)
	all, _ := unzipAll(t, data)
	for name, b := range all {
		if strings.Contains(string(b), "waiter") {
			t.Errorf("the personal export's %s mentions a waiting sign-up", name)
		}
	}
}
