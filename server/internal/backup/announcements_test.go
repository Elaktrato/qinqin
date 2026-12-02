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

// Announcements (#320) are server data: the server backup (a copy of the
// database) holds them, their translations, audiences and dismissals; a
// personal export holds none of them, not even the user's dismissals.
func TestServerBackupHoldsAnnouncements(t *testing.T) {
	w := newWorld(t)
	exec(t, w.DB, `INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'Class 3B', 'class 3b', 't', 't')`)
	exec(t, w.DB, `INSERT INTO announcements (id, group_id, audience, severity, lang, title, body, starts_at, created_by, created_at, updated_at)
		VALUES (3, 7, 'groups', 'info', 'en', 'Exam on Friday', 'Room 12', '2026-12-02T09:00:00Z', ?, 't', 't')`, w.AliceUID)
	exec(t, w.DB, `INSERT INTO announcement_texts (announcement_id, lang, title, body) VALUES (3, 'de', 'Prüfung am Freitag', 'Raum 12')`)
	exec(t, w.DB, `INSERT INTO announcement_groups (announcement_id, group_id) VALUES (3, 7)`)
	exec(t, w.DB, `INSERT INTO announcement_dismissals (announcement_id, user_id, dismissed_at) VALUES (3, ?, 't')`, w.AliceUID)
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
	for _, tbl := range []string{"announcements", "announcement_texts", "announcement_groups", "announcement_dismissals"} {
		var n int
		if err := c.QueryRow(`SELECT COUNT(*) FROM ` + tbl).Scan(&n); err != nil || n != 1 {
			t.Errorf("server backup %s: %d %v", tbl, n, err)
		}
	}
	personal, _ := exportBytes(t, w, w.AliceUID)
	pf, _ := unzipAll(t, personal)
	for name, b := range pf {
		if strings.Contains(string(b), "Exam on Friday") || strings.Contains(string(b), "announcement") {
			t.Errorf("the personal export's %s carries announcement data", name)
		}
	}
}
