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

// A group dictionary whose audit row fails answers 500 with the change
// made (#583): the import stays, and so does a removal.
func TestGroupDictionaryIs500WhenTheAuditRowFails(t *testing.T) {
	e := newScopeEnv(t)
	g := "/api/groups/" + e.group + "/dictionaries"
	if _, err := e.db.Exec(`CREATE TRIGGER refuse_audit BEFORE INSERT ON auth_audit WHEN NEW.action LIKE 'group_dictionary_%'
		BEGIN SELECT RAISE(ABORT, 'audit refused'); END`); err != nil {
		t.Fatal(err)
	}
	if code, b := e.upload(t, g, e.ann); code != http.StatusInternalServerError {
		t.Fatalf("import = %d %s, want 500", code, b)
	}
	packID := "~g" + e.group + ".yomitan-qinqin-fixture-yomitan-dictionary"
	_, dictID := e.headword(t, packID) // installed although the answer was 500
	e.want(t, "DELETE", g+"/"+itoa(dictID), e.ann, nil, 500)
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM dictionaries WHERE pack_id = ?`, packID).Scan(&n); err != nil || n != 0 {
		t.Errorf("the dictionary is still installed after the removal (%d rows)", n)
	}
}
