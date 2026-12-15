package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"qinqin/internal/lang"
)

// Group and personal dictionaries (#318).

type scopeEnv struct {
	*packEnv
	ann, ben, cat       string // ann: group admin, ben: member, cat: outside the group
	annID, benID, catID int64
	group               string
}

func newScopeEnv(t *testing.T) *scopeEnv {
	t.Helper()
	lang.Register(lang.Ja{})
	e := &scopeEnv{packEnv: newPackEnv(t)}
	u := e.ts.URL
	e.ann, e.ben, e.cat = registerUser(t, u, "ann", e.admin), registerUser(t, u, "ben", e.admin), registerUser(t, u, "cat", e.admin)
	e.annID, e.benID, e.catID = userID(t, e.db, "ann"), userID(t, e.db, "ben"), userID(t, e.db, "cat")
	var out struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	r := doJSON(t, "POST", u, "/api/admin/groups", e.admin, map[string]any{"name": "Class"})
	decodeJSON(t, r, &out)
	e.group = itoa(out.Group.ID)
	e.want(t, "PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.annID), e.admin, map[string]any{"role": "groupAdmin", "currentPassword": "Secret-pass-1-admin"}, 201)
	e.want(t, "PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.benID), e.admin, map[string]any{"role": "member"}, 201)
	return e
}

func (e *scopeEnv) want(t *testing.T, method, path, token string, body any, status int) string {
	t.Helper()
	r := doJSON(t, method, e.ts.URL, path, token, body)
	b := readAll(t, r)
	if r.StatusCode != status {
		t.Errorf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

// upload posts the fixture Yomitan zip as the multipart "pack" (language first).
func (e *scopeEnv) upload(t *testing.T, path, token string) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("language", "ja")
	part, _ := mw.CreateFormFile("pack", "dict.zip")
	part.Write(yomitanZip(t, nil))
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func (e *scopeEnv) get(t *testing.T, path, token string) (int, string) {
	t.Helper()
	r := doJSON(t, "GET", e.ts.URL, path, token, nil)
	b := readAll(t, r)
	return r.StatusCode, b
}

// sees reports what token gets of the fixture's 猫又 (gloss "a yōkai") in
// the lookup, the search and on its headword's entry page.
func (e *scopeEnv) sees(t *testing.T, token string, entryID int64) (lookup, search, entry bool) {
	t.Helper()
	_, b := e.get(t, "/api/lookup?lang=ja&offset=0&text="+url.QueryEscape("猫又"), token)
	lookup = strings.Contains(b, "yōkai")
	_, b = e.get(t, "/api/search?lang=ja&q="+url.QueryEscape("yōkai"), token)
	search = strings.Contains(b, "猫又")
	code, b := e.get(t, "/api/entries/"+itoa(entryID), token)
	entry = code == 200 && strings.Contains(b, "yōkai")
	return
}

func (e *scopeEnv) headword(t *testing.T, packID string) (entryID, dictID int64) {
	t.Helper()
	if err := e.db.QueryRow(`SELECT e.id, s.dictionary_id FROM entries e JOIN senses s ON s.entry_id = e.id
		JOIN dictionaries d ON d.id = s.dictionary_id WHERE e.ext_key LIKE 'y:%猫又%' AND d.pack_id = ? AND e.deleted_at IS NULL`, packID).Scan(&entryID, &dictID); err != nil {
		t.Fatal(err)
	}
	return
}

func TestPersonalDictionaryIsOnlyItsOwners(t *testing.T) {
	e := newScopeEnv(t)
	if code, b := e.upload(t, "/api/account/dictionaries", ""); code != 401 {
		t.Errorf("anonymous import = %d %s", code, b)
	}
	code, b := e.upload(t, "/api/account/dictionaries", e.cat)
	if code != 201 || !strings.Contains(b, `"bytes":`) {
		t.Fatalf("import = %d %s", code, b)
	}
	packID := "~u" + itoa(e.catID) + ".yomitan-qinqin-fixture-yomitan-dictionary"
	entryID, dictID := e.headword(t, packID)

	// Lookups, search and the entry page: the owner only.
	if l, s, en := e.sees(t, e.cat, entryID); !l || !s || !en {
		t.Errorf("cat sees their own: lookup %v search %v entry %v", l, s, en)
	}
	// The popup labels its senses as personal (#381).
	if _, b := e.get(t, "/api/lookup?lang=ja&offset=0&text="+url.QueryEscape("猫又"), e.cat); !strings.Contains(b, `"scope":"personal"`) || strings.Contains(b, `"scope":"server"`) {
		t.Errorf("lookup labels %s", b)
	}
	for name, tok := range map[string]string{"ann": e.ann, "admin": e.admin, "anonymous": ""} {
		if l, s, en := e.sees(t, tok, entryID); l || s || en {
			t.Errorf("%s sees cat's dictionary: lookup %v search %v entry %v", name, l, s, en)
		}
	}
	if code, _ := e.get(t, "/api/entries/"+itoa(entryID), e.ann); code != 404 {
		t.Errorf("ann's entry page = %d, want 404", code)
	}
	media := "/api/dictionaries/" + itoa(dictID) + "/media?path=img%2Fnekomata.png"
	if code, _ := e.get(t, media, e.cat); code != 200 {
		t.Errorf("cat's picture = %d", code)
	}
	if code, _ := e.get(t, media, e.ann); code != 404 {
		t.Errorf("ann gets cat's picture: %d", code)
	}

	// The dictionary list labels it for cat and leaves it out for others.
	if _, b := e.get(t, "/api/frequency-packs", e.cat); !strings.Contains(b, "fixture") {
		t.Errorf("cat's frequency packs %s", b)
	}
	if _, b := e.get(t, "/api/dictionaries", e.cat); !strings.Contains(b, `"scope":"personal"`) {
		t.Errorf("cat's list %s", b)
	}
	for _, tok := range []string{e.ann, e.admin, ""} {
		if _, b := e.get(t, "/api/dictionaries", tok); strings.Contains(b, "personal") || strings.Contains(b, "fixture") {
			t.Errorf("another caller's list %s", b)
		}
		if _, b := e.get(t, "/api/frequency-packs", tok); strings.Contains(b, "fixture") {
			t.Errorf("another caller's frequency packs %s", b)
		}
	}
	if _, b := e.get(t, "/api/account/dictionaries", e.cat); !strings.Contains(b, "Yomitan") {
		t.Errorf("cat's own list %s", b)
	}
	if _, b := e.get(t, "/api/account/dictionaries", e.ann); strings.TrimSpace(b) != `{"dictionaries":[]}` {
		t.Errorf("ann's own list %s", b)
	}

	// The admin: metadata only, never the content, never the pack routes.
	_, b = e.get(t, "/api/admin/dictionaries/scoped", e.admin)
	var meta struct {
		Dictionaries []map[string]any `json:"dictionaries"`
	}
	json.Unmarshal([]byte(b), &meta)
	if len(meta.Dictionaries) != 1 || meta.Dictionaries[0]["username"] != "cat" || meta.Dictionaries[0]["scope"] != "personal" ||
		meta.Dictionaries[0]["bytes"].(float64) <= 0 {
		t.Errorf("admin metadata %s", b)
	}
	for k := range meta.Dictionaries[0] {
		if k == "license" || k == "attribution" || k == "packId" || k == "notice" {
			t.Errorf("the admin view carries %s", k)
		}
	}
	if code, _ := e.get(t, "/api/admin/dictionaries/scoped", e.cat); code != 403 {
		t.Errorf("a user reads the admin view: %d", code)
	}
	if _, b := e.get(t, "/api/admin/packs", e.admin); strings.Contains(b, "fixture") {
		t.Errorf("the admin pack list shows it: %s", b)
	}
	e.want(t, "DELETE", "/api/admin/dictionaries/"+itoa(dictID), e.admin, proofOf("admin"), 404)
	e.want(t, "DELETE", "/api/admin/packs/dictionary/"+url.PathEscape(packID), e.admin, proofOf("admin"), 404)

	// Two-user isolation: ann cannot delete it, cat can; it then goes for good.
	e.want(t, "DELETE", "/api/account/dictionaries/"+itoa(dictID), e.ann, nil, 404)
	e.want(t, "DELETE", "/api/account/dictionaries/"+itoa(dictID), e.cat, nil, 204)
	var n int
	e.db.QueryRow(`SELECT (SELECT COUNT(*) FROM dictionaries WHERE pack_id = ?1) + (SELECT COUNT(*) FROM senses WHERE dictionary_id = ?2)
		+ (SELECT COUNT(*) FROM dictionary_media WHERE dictionary_id = ?2) + (SELECT COUNT(*) FROM frequency_packs WHERE pack_id = ?1)
		+ (SELECT COUNT(*) FROM entries WHERE ext_key LIKE 'y:~u%' AND deleted_at IS NULL)
		+ (SELECT COUNT(*) FROM forms WHERE entry_id = ?3)`, packID, dictID, entryID).Scan(&n)
	if n != 0 {
		t.Errorf("%d rows of the dictionary remain", n)
	}
}

func TestTwoUsersImportTheSameFile(t *testing.T) {
	e := newScopeEnv(t)
	for _, tok := range []string{e.cat, e.ben} {
		if code, b := e.upload(t, "/api/account/dictionaries", tok); code != 201 {
			t.Fatalf("import = %d %s", code, b)
		}
	}
	catEntry, _ := e.headword(t, "~u"+itoa(e.catID)+".yomitan-qinqin-fixture-yomitan-dictionary")
	benEntry, _ := e.headword(t, "~u"+itoa(e.benID)+".yomitan-qinqin-fixture-yomitan-dictionary")
	if catEntry == benEntry {
		t.Fatal("two personal dictionaries share a headword")
	}
	if _, _, en := e.sees(t, e.ben, catEntry); en {
		t.Error("ben sees cat's headword")
	}
	if l, _, en := e.sees(t, e.ben, benEntry); !l || !en {
		t.Error("ben does not see his own")
	}
	// A server-wide install of the same file never takes a scoped headword.
	installYomitan(t, e.packEnv)
	var shared int
	e.db.QueryRow(`SELECT COUNT(*) FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id
		WHERE d.scope = 'server' AND s.entry_id IN (?, ?)`, catEntry, benEntry).Scan(&shared)
	if shared != 0 {
		t.Errorf("the server dictionary attached to %d scoped headwords", shared)
	}
}

func TestGroupDictionaryIsForTheGroup(t *testing.T) {
	e := newScopeEnv(t)
	g := "/api/groups/" + e.group + "/dictionaries"
	if code, _ := e.upload(t, g, e.ben); code != 403 {
		t.Errorf("a plain member imports for the group: %d", code)
	}
	if code, _ := e.upload(t, g, e.cat); code != 404 {
		t.Errorf("an outsider imports for the group: %d", code)
	}
	if code, b := e.upload(t, g, e.ann); code != 201 {
		t.Fatalf("group admin import = %d %s", code, b)
	}
	packID := "~g" + e.group + ".yomitan-qinqin-fixture-yomitan-dictionary"
	entryID, dictID := e.headword(t, packID)
	for name, tok := range map[string]string{"ann": e.ann, "ben": e.ben} {
		if l, s, en := e.sees(t, tok, entryID); !l || !s || !en {
			t.Errorf("%s (in the group): lookup %v search %v entry %v", name, l, s, en)
		}
	}
	for name, tok := range map[string]string{"cat": e.cat, "admin": e.admin} {
		if l, s, en := e.sees(t, tok, entryID); l || s || en {
			t.Errorf("%s (outside the group): lookup %v search %v entry %v", name, l, s, en)
		}
	}
	if _, b := e.get(t, "/api/dictionaries", e.ben); !strings.Contains(b, `"scope":"group"`) || !strings.Contains(b, `"groupName":"Class"`) {
		t.Errorf("ben's list %s", b)
	}
	if _, b := e.get(t, g, e.ann); !strings.Contains(b, "Yomitan") {
		t.Errorf("the group's list %s", b)
	}
	e.want(t, "DELETE", g+"/"+itoa(dictID), e.ben, nil, 403)
	// It counts towards ann's quota, who installed it.
	if _, b := e.get(t, "/api/account/storage", e.ann); !strings.Contains(b, `"id":"dictionaries"`) || strings.Contains(b, `"totalBytes":0`) {
		t.Errorf("ann's storage %s", b)
	}
	// Deleting the group takes its dictionaries.
	e.want(t, "DELETE", "/api/admin/groups/"+e.group, e.admin, map[string]any{"confirm": "Class", "currentPassword": "Secret-pass-1-admin"}, 204)
	var n int
	e.db.QueryRow(`SELECT (SELECT COUNT(*) FROM dictionaries WHERE pack_id = ?1) + (SELECT COUNT(*) FROM senses WHERE dictionary_id = ?2)`, packID, dictID).Scan(&n)
	if n != 0 {
		t.Errorf("%d rows of the group's dictionary remain", n)
	}
}

// A group admin's dictionary reaches every member: adding and removing one
// is audited with the group and the pack id (#583). A personal one is not.
func TestGroupDictionaryChangesAreAudited(t *testing.T) {
	e := newScopeEnv(t)
	g := "/api/groups/" + e.group + "/dictionaries"
	if code, b := e.upload(t, g, e.ann); code != 201 {
		t.Fatalf("group admin import = %d %s", code, b)
	}
	packID := "~g" + e.group + ".yomitan-qinqin-fixture-yomitan-dictionary"
	_, dictID := e.headword(t, packID)
	detail := `{"groupId":` + e.group + `,"packId":"` + packID + `"}`
	wantAudit(t, e.db, "group_dictionary_added", auditRow{Actor: "ann", Detail: detail})
	e.want(t, "DELETE", g+"/"+itoa(dictID), e.ann, nil, 204)
	wantAudit(t, e.db, "group_dictionary_removed", auditRow{Actor: "ann", Detail: detail})
	if code, b := e.upload(t, "/api/account/dictionaries", e.ben); code != 201 {
		t.Fatalf("personal import = %d %s", code, b)
	}
	if n := len(auditRowsOf(t, e.db, "group_dictionary_added")); n != 1 {
		t.Errorf("a personal import wrote a group audit row (%d rows)", n)
	}
}

func TestPersonalDictionaryQuotaAndPermission(t *testing.T) {
	e := newScopeEnv(t)
	e.want(t, "PUT", "/api/admin/storage/quotas/users/"+itoa(e.catID), e.admin, map[string]any{"limits": map[string]any{"total": 1000}}, 200)
	code, b := e.upload(t, "/api/account/dictionaries", e.cat)
	if code != 413 || !strings.Contains(b, `"quota_exceeded"`) || !strings.Contains(b, `"category":"total"`) {
		t.Errorf("over quota = %d %s", code, b)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM dictionaries`).Scan(&n)
	if n != 0 {
		t.Errorf("a refused import left %d dictionaries", n)
	}
	// Once imported, the dictionary counts: a second upload no longer fits.
	e.want(t, "PUT", "/api/admin/storage/quotas/users/"+itoa(e.catID), e.admin, map[string]any{"limits": map[string]any{"total": 1 << 20}}, 200)
	if code, b := e.upload(t, "/api/account/dictionaries", e.cat); code != 201 {
		t.Fatalf("import = %d %s", code, b)
	}
	var size int64
	e.db.QueryRow(`SELECT bytes FROM dictionaries`).Scan(&size)
	e.want(t, "PUT", "/api/admin/storage/quotas/users/"+itoa(e.catID), e.admin, map[string]any{"limits": map[string]any{"total": size + 10}}, 200)
	if code, _ := e.upload(t, "/api/account/dictionaries", e.cat); code != 413 {
		t.Errorf("the dictionary does not count: %d", code)
	}
	// The permission (#319): denied, the route answers 403 before the body.
	e.want(t, "PUT", "/api/admin/permissions", e.admin, map[string]any{"defaults": map[string]bool{"importDictionaries": false}}, 200)
	if code, b := e.upload(t, "/api/account/dictionaries", e.ben); code != 403 || !strings.Contains(b, `"permission":"importDictionaries"`) {
		t.Errorf("denied import = %d %s", code, b)
	}
	if code, b := e.upload(t, "/api/account/dictionaries", e.admin); code != 201 {
		t.Errorf("a server admin is always granted: %d %s", code, b)
	}
}

func TestScopedDictionaryStaysOutOfDataPackages(t *testing.T) {
	e := newScopeEnv(t)
	if code, b := e.upload(t, "/api/account/dictionaries", e.cat); code != 201 {
		t.Fatalf("import = %d %s", code, b)
	}
	// The lexicon and frequency packages leave out every local dictionary,
	// its senses and its y: headwords (datapkg lexicon.go, frequency.go).
	var local, freqLocal int
	var freqScope string
	e.db.QueryRow(`SELECT local FROM dictionaries`).Scan(&local)
	e.db.QueryRow(`SELECT local, scope FROM frequency_packs`).Scan(&freqLocal, &freqScope)
	if local != 1 || freqLocal != 1 || freqScope != "personal" {
		t.Errorf("local %d, frequency local %d scope %q", local, freqLocal, freqScope)
	}
	var keys int
	e.db.QueryRow(`SELECT COUNT(*) FROM entries WHERE ext_key LIKE 'y:%' AND ext_key NOT LIKE 'y:~u` + itoa(e.catID) + `.%'`).Scan(&keys)
	if keys != 0 {
		t.Errorf("%d headwords not keyed to the personal pack", keys)
	}
}

func TestAccountDeletionTakesPersonalDictionaries(t *testing.T) {
	e := newScopeEnv(t)
	if code, b := e.upload(t, "/api/account/dictionaries", e.cat); code != 201 {
		t.Fatalf("import = %d %s", code, b)
	}
	if code, b := e.upload(t, "/api/groups/"+e.group+"/dictionaries", e.ann); code != 201 {
		t.Fatalf("group import = %d %s", code, b)
	}
	if _, b := e.get(t, "/api/admin/users/"+itoa(e.catID)+"/deletion-preview", e.admin); !strings.Contains(b, `"dictionaries":1`) {
		t.Errorf("preview %s", b)
	}
	for _, id := range []int64{e.catID, e.annID} {
		e.want(t, "DELETE", "/api/admin/users/"+itoa(id), e.admin, map[string]any{"confirm": map[int64]string{e.catID: "cat", e.annID: "ann"}[id], "currentPassword": "Secret-pass-1-admin"}, 204)
	}
	var personal, group int
	var installer *int64
	e.db.QueryRow(`SELECT COUNT(*) FROM dictionaries WHERE scope = 'personal'`).Scan(&personal)
	e.db.QueryRow(`SELECT COUNT(*), MAX(installed_by) FROM dictionaries WHERE scope = 'group'`).Scan(&group, &installer)
	if personal != 0 || group != 1 || installer != nil {
		t.Errorf("personal %d, group %d installed by %v", personal, group, installer)
	}
}
