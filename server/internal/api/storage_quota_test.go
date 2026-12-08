package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// postFile posts one multipart file field with form fields to path.
func postFile(t *testing.T, url, token, path, name string, data []byte, fields map[string]string) (int, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, url+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

// quotaFiles counts the regular files under the data directory's rel.
func quotaFiles(t *testing.T, dir, rel string) int {
	t.Helper()
	n := 0
	filepath.WalkDir(filepath.Join(dir, rel), func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			n++
		}
		return nil
	})
	return n
}

// Every upload kind a quota counts (#317) is refused over the quota with
// 413 quota_exceeded, before anything is stored; another user without the
// quota uploads the same; quotas are off by default.
func TestUploadsOverQuotaAreRefusedPerKind(t *testing.T) {
	e := newStorageEnv(t)
	newWorkspace(t, e.ts.URL, e.owner, "zh", "") // an administrator sets the language up
	wsA := newWorkspace(t, e.ts.URL, e.alice, "zh", "")
	wsB := newWorkspace(t, e.ts.URL, e.bob, "zh", "")
	a, b := itoa(e.aliceID), itoa(e.bobID)
	kinds := []struct {
		name, path, file, category, dir string
		data                            []byte
		fields                          func(ws int64) map[string]string
	}{
		{"epub", "/api/library/upload", "book.epub", "books", "books", tinyEpub(t, "zh"),
			func(ws int64) map[string]string { return map[string]string{"workspace": strconv.FormatInt(ws, 10)} }},
		{"text", "/api/library/import", "text.txt", "books", "books", []byte("你好。我是学生。"),
			func(ws int64) map[string]string {
				return map[string]string{"workspace": strconv.FormatInt(ws, 10), "kind": "file", "title": "t"}
			}},
		{"photo", "/api/journal/photos", "page.jpg", "journalPhotos", "journal", testJPEG(t, 40, 30),
			func(ws int64) map[string]string { return map[string]string{"workspace": strconv.FormatInt(ws, 10)} }},
		{"avatar", "/api/account/avatar", "me.jpg", "avatars", "avatars", testJPEG(t, 120, 120),
			func(int64) map[string]string { return nil }},
	}
	// Off by default: alice uploads one of each.
	for _, k := range kinds {
		if code, body := postFile(t, e.ts.URL, e.alice, k.path, k.file, k.data, k.fields(wsA)); code >= 300 {
			t.Fatalf("%s with no quota: %d %v", k.name, code, body)
		}
	}
	// Alice's quota is what she has now, per category: one more byte does not fit.
	for _, k := range kinds {
		used := dirBytes(t, filepath.Join(e.dir, k.dir, a))
		if _, err := e.db.Exec(`INSERT INTO user_storage_quotas (user_id, updated_at) VALUES (?, 't') ON CONFLICT DO NOTHING`, e.aliceID); err != nil {
			t.Fatal(err)
		}
		col := map[string]string{"books": "books_bytes", "journalPhotos": "journal_photos_bytes", "avatars": "avatars_bytes"}[k.category]
		if k.category == "avatars" {
			used = 1 // a picture replaces the current one: only a limit below the new one refuses it
		}
		if _, err := e.db.Exec(`UPDATE user_storage_quotas SET `+col+` = ? WHERE user_id = ?`, used, e.aliceID); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range kinds {
		before := quotaFiles(t, e.dir, k.dir+"/"+a)
		code, body := postFile(t, e.ts.URL, e.alice, k.path, k.file, k.data, k.fields(wsA))
		if code != http.StatusRequestEntityTooLarge || body["error"] != "quota_exceeded" || body["category"] != k.category ||
			body["usedBytes"] == nil || body["limitBytes"] == nil {
			t.Errorf("%s over the quota: %d %v", k.name, code, body)
		}
		if after := quotaFiles(t, e.dir, k.dir+"/"+a); after != before {
			t.Errorf("%s over the quota stored files: %d -> %d", k.name, before, after)
		}
		// Bob has no quota: the same upload goes through.
		if code, body := postFile(t, e.ts.URL, e.bob, k.path, k.file, k.data, k.fields(wsB)); code >= 300 {
			t.Errorf("%s by bob refused by alice's quota: %d %v", k.name, code, body)
		}
	}
	if quotaFiles(t, e.dir, "books/"+b) == 0 {
		t.Error("bob's books were not stored")
	}
	// A quota never deletes: alice's files are all still there.
	for _, k := range kinds {
		if quotaFiles(t, e.dir, k.dir+"/"+a) == 0 {
			t.Errorf("alice's %s are gone", k.dir)
		}
	}
}

func dirBytes(t *testing.T, dir string) int64 {
	t.Helper()
	var n int64
	filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

func adminJSON(t *testing.T, e storageEnv, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	resp := doJSON(t, method, e.ts.URL, path, token, body)
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// A group quota (#313) set by the admin applies to its active members only,
// is audited, and is shown to the member in their own storage view; the
// account route answers each user's own files only.
func TestGroupQuotaAndOwnStorage(t *testing.T) {
	e := newStorageEnv(t)
	newWorkspace(t, e.ts.URL, e.owner, "zh", "")
	wsA := newWorkspace(t, e.ts.URL, e.alice, "zh", "")
	wsB := newWorkspace(t, e.ts.URL, e.bob, "zh", "")
	a := itoa(e.aliceID)
	e.file(t, "books/"+a+"/1.json", 900)
	e.file(t, "books/"+itoa(e.bobID)+"/1.json", 50)

	// Off by default: the own view has no limits.
	code, mine := adminJSON(t, e, "GET", "/api/account/storage", e.alice, nil)
	if code != 200 || mine["totalBytes"].(float64) != 900 || mine["totalLimitBytes"].(float64) != 0 {
		t.Fatalf("own storage = %d %v", code, mine)
	}

	code, g := adminJSON(t, e, "POST", "/api/admin/groups", e.owner, map[string]string{"name": "Class"})
	if code != 201 {
		t.Fatalf("create group = %d %v", code, g)
	}
	gid := int64(g["group"].(map[string]any)["id"].(float64))
	if _, err := e.db.Exec(`INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at)
		VALUES (?, ?, 'member', 'active', 1, 't', 't')`, gid, e.aliceID); err != nil {
		t.Fatal(err)
	}
	if code, body := adminJSON(t, e, "PUT", "/api/admin/storage/quotas/groups/"+itoa(gid), e.owner,
		map[string]any{"limits": map[string]any{"total": 1000}}); code != 200 {
		t.Fatalf("set group quota = %d %v", code, body)
	}
	if code, _ := adminJSON(t, e, "PUT", "/api/admin/storage/quotas/groups/99999", e.owner,
		map[string]any{"limits": map[string]any{"total": 1}}); code != 404 {
		t.Errorf("unknown group = %d", code)
	}
	if code, _ := adminJSON(t, e, "PUT", "/api/admin/storage/quotas/server", e.owner,
		map[string]any{"limits": map[string]any{"total": -1}}); code != 400 {
		t.Errorf("negative limit = %d", code)
	}
	var detail string
	e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'storage_quota_changed'`).Scan(&detail)
	if detail == "" {
		t.Error("the quota change is not audited")
	}

	// Alice (900 of 1000, a member) is near; an epub does not fit. Bob is not a member.
	code, mine = adminJSON(t, e, "GET", "/api/account/storage", e.alice, nil)
	if code != 200 || mine["totalLimitBytes"].(float64) != 1000 || len(mine["near"].([]any)) != 1 {
		t.Fatalf("alice's own storage = %d %v", code, mine)
	}
	if code, body := postFile(t, e.ts.URL, e.alice, "/api/library/upload", "b.epub", tinyEpub(t, "zh"),
		map[string]string{"workspace": strconv.FormatInt(wsA, 10)}); code != 413 || body["error"] != "quota_exceeded" || body["category"] != "total" {
		t.Errorf("alice's epub over the group quota = %d %v", code, body)
	}
	if code, body := postFile(t, e.ts.URL, e.bob, "/api/library/upload", "b.epub", tinyEpub(t, "zh"),
		map[string]string{"workspace": strconv.FormatInt(wsB, 10)}); code != 201 {
		t.Errorf("bob's epub = %d %v", code, body)
	}
	_, theirs := adminJSON(t, e, "GET", "/api/account/storage", e.bob, nil)
	if theirs["totalLimitBytes"].(float64) != 0 || theirs["totalBytes"].(float64) == 900 {
		t.Errorf("bob sees alice's quota or files: %v", theirs)
	}
	if code, _ := adminJSON(t, e, "GET", "/api/account/storage", "", nil); code != 401 {
		t.Errorf("anonymous own storage = %d", code)
	}

	// The admin view lists the group quota by name; a user override beats it.
	_, q := adminJSON(t, e, "GET", "/api/admin/storage/quotas", e.owner, nil)
	if gs := q["groups"].([]any); len(gs) != 1 || gs[0].(map[string]any)["name"] != "Class" {
		t.Errorf("quotas = %v", q)
	}
	if code, _ := adminJSON(t, e, "PUT", "/api/admin/storage/quotas/users/"+a, e.owner,
		map[string]any{"limits": map[string]any{"total": 0}}); code != 200 {
		t.Fatal("set user override")
	}
	if code, body := postFile(t, e.ts.URL, e.alice, "/api/library/upload", "b.epub", tinyEpub(t, "zh"),
		map[string]string{"workspace": strconv.FormatInt(wsA, 10)}); code != 201 {
		t.Errorf("alice's epub with an unlimited override = %d %v", code, body)
	}
}

// The file browser lists metadata of the last scan (no name, no id); the
// orphan preview and removal take only files no row points to, and are audited.
func TestFilesAndOrphans(t *testing.T) {
	e := newStorageEnv(t)
	e.file(t, "journal/"+itoa(e.bobID)+"/01SECRETPHOTO.jpg", 700)
	e.file(t, "books/424242/1.json", 30) // a deleted user's folder
	e.get(t)
	e.waitScan(t)
	resp := doJSON(t, "GET", e.ts.URL, "/api/admin/storage/files?category=journalPhotos&sort=date", e.owner, nil)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || bytes.Contains(raw, []byte("SECRET")) || !bytes.Contains(raw, []byte(`"username":"bobby"`)) ||
		!bytes.Contains(raw, []byte(`"bytes":700`)) || !bytes.Contains(raw, []byte(`"modifiedAt"`)) {
		t.Fatalf("files = %d %s", resp.StatusCode, raw)
	}
	if code, _ := adminJSON(t, e, "GET", "/api/admin/storage/files?category=nope", e.owner, nil); code != 400 {
		t.Errorf("unknown category = %d", code)
	}
	code, o := adminJSON(t, e, "GET", "/api/admin/storage/orphans", e.owner, nil)
	if code != 200 || o["files"].(float64) != 1 || o["bytes"].(float64) != 30 {
		t.Fatalf("orphans = %d %v", code, o)
	}
	code, rm := adminJSON(t, e, "POST", "/api/admin/storage/orphans/remove", e.owner, ownerReauth)
	if code != 200 || rm["files"].(float64) != 1 {
		t.Fatalf("remove = %d %v", code, rm)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "books", "424242")); !os.IsNotExist(err) {
		t.Error("the orphaned folder is still there")
	}
	if _, err := os.Stat(filepath.Join(e.dir, "journal", itoa(e.bobID), "01SECRETPHOTO.jpg")); err != nil {
		t.Error("a live user's young photo was removed")
	}
	var detail string
	e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'storage_orphans_removed'`).Scan(&detail)
	if detail != `{"bytes":30,"count":1}` {
		t.Errorf("audit = %q", detail)
	}
}
