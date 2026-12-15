package api_test

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/packs"
)

// refuseAudit makes every insert of action into auth_audit fail, as a full
// disk or a broken table would.
func refuseAudit(t *testing.T, db *sql.DB, action string) {
	t.Helper()
	if _, err := db.Exec(`CREATE TRIGGER refuse_audit BEFORE INSERT ON auth_audit WHEN NEW.action = '` + action + `'
		BEGIN SELECT RAISE(ABORT, 'audit refused'); END`); err != nil {
		t.Fatal(err)
	}
}

// A staged install whose audit row fails stays installed and says so in
// its warning (#583).
func TestStagedInstallWarnsWhenTheAuditRowFails(t *testing.T) {
	e := newPackEnv(t)
	refuseAudit(t, e.db, "pack_installed")
	s := stageZip(t, e, esPackZip(t, packTestDictManifest))
	if code, text := e.install(t, s.Token, "CC0-1.0"); code != http.StatusAccepted {
		t.Fatalf("install = %d %q", code, text)
	}
	e.waitDone(t, 1)
	if _, b := e.status(t, s.Token); b.Status != "done" || b.Pack == nil || !strings.Contains(b.Warning, "audit log could not be written") {
		t.Errorf("status = %+v, want done with the audit warning", b)
	}
	if list, _ := packs.List(context.Background(), e.db); len(list) != 1 {
		t.Errorf("installed packs = %+v, want the pack", list)
	}
}

// A dictionary upload whose audit row fails answers 500, as an uninstall
// does, with the dictionary installed and its files in place (#583).
func TestDictionaryUploadIs500WhenTheAuditRowFails(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB, _ := newServerWithDir(t)
	admin := registerUser(t, ts.URL, "admin", "")
	refuseAudit(t, sqlDB, "pack_installed")
	if resp := postPack(t, ts.URL, admin, "pack", zipDirToBytes(t, dictFixture)); resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("upload = %d, want 500", resp.StatusCode)
	}
	if list := listDictionaries(t, ts.URL); len(list) != 1 {
		t.Errorf("dictionaries = %+v, want the uploaded one", list)
	}
}
