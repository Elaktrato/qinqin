package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

const (
	clipKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	audioSH = "ab00000000000000000000000000000000000000000000000000000000000000"
	fontSH  = "cd00000000000000000000000000000000000000000000000000000000000000"
)

// fixture is a data directory with files of known sizes and a database with
// two users, packs of three types and an orphaned folder of a deleted user.
type fixture struct {
	db           *sql.DB
	dir          string
	alice, bob   int64
	ghost        int64
	dictA, dictY int64
}

func write(t *testing.T, dir, rel string, size int) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Repeat("x", size)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exec(t *testing.T, db *sql.DB, q string, args ...any) int64 {
	t.Helper()
	res, err := db.Exec(q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	id, _ := res.LastInsertId()
	return id
}

const ts = "2026-01-01T00:00:00Z"

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := dbtest.Open(t)
	dir := t.TempDir()
	f := fixture{db: db, dir: dir}
	f.alice = dbtest.User(t, db, "alice")
	f.bob = dbtest.User(t, db, "bobby")
	f.ghost = 999
	a, b, g := strconv.FormatInt(f.alice, 10), strconv.FormatInt(f.bob, 10), strconv.FormatInt(f.ghost, 10)

	dbtest.Workspace(t, db, f.alice, "zh")
	dbtest.Workspace(t, db, f.alice, "ja")
	dbtest.Workspace(t, db, f.bob, "zh")
	exec(t, db, `INSERT INTO ai_speech_clips (user_id, key, provider, model, voice, lang, media_type, ext, bytes, created_at, used_at)
		VALUES (?, ?, 'openai', 'm', 'v', 'zh', 'audio/mpeg', 'mp3', 200, ?, ?)`, f.alice, clipKey, ts, ts)

	f.dictA = exec(t, db, `INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, language, local)
		VALUES ('dict-a', 'Dict A', '1', 'CC0', 'x', ?, 'zh', 0)`, ts)
	f.dictY = exec(t, db, `INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, language, local)
		VALUES ('yomi', 'My Yomitan', '2', 'own', 'x', ?, 'ja', 1)`, ts)
	entry := exec(t, db, `INSERT INTO entries (language, kind, ext_key, updated_at) VALUES ('zh', 'word', 'k1', ?)`, ts)
	for i := 0; i < 3; i++ {
		exec(t, db, `INSERT INTO senses (entry_id, dictionary_id, ord, glosses, updated_at) VALUES (?, ?, ?, '["a gloss"]', ?)`, entry, f.dictA, i, ts)
	}
	exec(t, db, `INSERT INTO senses (entry_id, dictionary_id, ord, glosses, updated_at) VALUES (?, ?, 9, '["y"]', ?)`, entry, f.dictY, ts)
	ap := exec(t, db, `INSERT INTO audio_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('voices', 'zh', 'Voices', '1', 'CC0', 'x', ?, ?)`, ts, ts)
	for _, form := range []string{"你", "好"} {
		// two clips share one blob: counted once
		exec(t, db, `INSERT INTO audio_clips (pack_id, kind, form, reading_key, sha256, ext, bytes, license, attribution)
			VALUES (?, 'term', ?, 'r', ?, 'mp3', 120, 'CC0', 'x')`, ap, form, audioSH)
	}
	exec(t, db, `INSERT INTO font_packs (pack_id, name, version, license, attribution, updated_at) VALUES ('kai', 'Kai', '1', 'OFL', 'x', ?)`, ts)
	exec(t, db, `INSERT INTO font_slices (pack_id, face, script, weight, style, original, sha, unicode_range, ord)
		VALUES ('kai', 'Kai', 'hans', '400', 'normal', 'kai.woff2', ?, 'U+4E00', 0)`, fontSH)

	files := map[string]int{
		"qinqin.db":     1000,
		"qinqin.db-wal": 300,
		"qinqin.db-shm": 32,
		// alice's books: book 1 with a derived file, book 2; a restore in flight
		"books/" + a + "/1.json":                                300,
		"books/" + a + "/1.segments.json":                       100,
		"books/" + a + "/2.json":                                50,
		"books/" + a + "/.restore-x/9.json":                     70,
		"journal/" + a + "/01PHOTOID.jpg":                       500,
		"ai-speech/" + a + "/" + clipKey + ".mp3":               200,
		"avatars/" + b + "/h-256.jpg":                           40,
		"avatars/" + b + "/h-64.jpg":                            10,
		"avatars/" + b + "/.tmp-h-256.jpg":                      5,
		"backups/pre-restore/" + b + "/20260101-000000.000.zip": 800,
		"backups/pre-restore/" + b + "/20260102-000000.000.zip": 900,
		"journal/" + g + "/01ORPHAN.jpg":                        60,
		"packs/dictionary/dict-a/1/data.json":                   400,
		"packs/dictionary/yomi/2/index.json":                    250,
		"packs/levels/gone/1/levels.json":                       30,
		"packs/.stage-tok/manifest.json":                        20,
		"audio/ab/" + audioSH + ".mp3":                          120,
		"fonts/cd/" + fontSH + ".woff2":                         90,
		"packages/lexicon.zh-1.zip":                             700,
		"cache/sources/x":                                       15,
		"tmp/card-export/y":                                     25,
		"stray.txt":                                             5,
	}
	for rel, size := range files {
		write(t, dir, rel, size)
	}
	// A symlink is never followed or counted; a hard link counts once.
	if err := os.Symlink(filepath.Join(dir, "books", a, "1.json"), filepath.Join(dir, "link.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "tmp", "backup-r", "avatars", b), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(dir, "avatars", b, "h-256.jpg"), filepath.Join(dir, "tmp", "backup-r", "avatars", b, "h-256.jpg")); err != nil {
		t.Fatal(err)
	}
	return f
}

func scan(t *testing.T, f fixture) *Report {
	t.Helper()
	var p Progress
	r, err := Scan(context.Background(), Deps{DB: f.db, DataDir: f.dir, Now: func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }}, &p)
	if err != nil {
		t.Fatal(err)
	}
	if s := p.Snapshot(); s.Files == 0 || s.Bytes == 0 || s.Phase != PhaseDone {
		t.Errorf("progress = %+v", s)
	}
	return r
}

func category(r *Report, id string) Usage {
	for _, c := range r.Categories {
		if c.ID == id {
			return c.Usage
		}
	}
	return Usage{Bytes: -1}
}

func TestCategoriesOfAFixtureDataDirectory(t *testing.T) {
	r := scan(t, newFixture(t))
	want := map[string]Usage{
		CatDatabase:             {1332, 3},
		CatPacks:                {400 + 30 + 120 + 90, 4},
		CatImportedDictionaries: {250, 1},
		CatDataPackages:         {700, 1},
		CatBooks:                {450, 3},
		CatJournalPhotos:        {560, 2},
		CatAvatars:              {50, 2},
		CatAIAudio:              {200, 1},
		CatBackups:              {1700, 2},
		CatCache:                {15, 1},
		CatTemporary:            {70 + 5 + 20 + 25, 4},
		CatOther:                {5, 1},
	}
	if len(r.Categories) != len(Categories) {
		t.Fatalf("%d categories, want %d", len(r.Categories), len(Categories))
	}
	var total, files int64
	for i, id := range Categories {
		if r.Categories[i].ID != id {
			t.Errorf("category %d = %s, want %s", i, r.Categories[i].ID, id)
		}
		if got := category(r, id); got != want[id] {
			t.Errorf("%s = %+v, want %+v", id, got, want[id])
		}
		total += want[id].Bytes
		files += want[id].Files
	}
	if r.TotalBytes != total || r.Files != files {
		t.Errorf("total = %d bytes in %d files, want %d in %d", r.TotalBytes, r.Files, total, files)
	}
	if r.Database.FileBytes != 1000 || r.Database.WALBytes != 300 || r.Database.SHMBytes != 32 {
		t.Errorf("database files = %+v", r.Database)
	}
	if r.ComputedAt != "2026-12-01T00:00:00Z" {
		t.Errorf("computedAt = %q", r.ComputedAt)
	}
}

func TestUsersAndOrphans(t *testing.T) {
	f := newFixture(t)
	r := scan(t, f)
	byID := map[int64]User{}
	for _, u := range r.Users {
		byID[u.ID] = u
	}
	if len(r.Users) != 2 {
		t.Fatalf("users = %+v, want alice and bobby only", r.Users)
	}
	al, bo := byID[f.alice], byID[f.bob]
	if al.Books != (Usage{450, 3}) || al.JournalPhotos != (Usage{500, 1}) || al.AIAudio != (Usage{200, 1}) || al.Avatars != (Usage{}) {
		t.Errorf("alice files = %+v", al)
	}
	if bo.Avatars != (Usage{50, 2}) || bo.Backups != (Usage{1700, 2}) || bo.Books != (Usage{}) {
		t.Errorf("bobby files = %+v", bo)
	}
	// alice: her user row, two workspaces, one clip row; bobby: his row and one workspace
	if al.Database.Rows != 4 || bo.Database.Rows != 2 {
		t.Errorf("database rows alice %d, bobby %d; want 4 and 2", al.Database.Rows, bo.Database.Rows)
	}
	if al.Database.Bytes <= 0 || bo.Database.Bytes <= 0 {
		t.Errorf("database estimates alice %d, bobby %d", al.Database.Bytes, bo.Database.Bytes)
	}
	if al.Total != 450+500+200+al.Database.Bytes+al.SearchIndex.Bytes {
		t.Errorf("alice total = %d", al.Total)
	}
	if r.Users[0].Total < r.Users[1].Total {
		t.Errorf("users not largest first: %+v", r.Users)
	}
	if len(r.Orphans) != 1 || r.Orphans[0].ID != CatJournalPhotos || r.Orphans[0].Usage != (Usage{60, 1}) {
		t.Errorf("orphans = %+v", r.Orphans)
	}
}

func TestPacks(t *testing.T) {
	f := newFixture(t)
	r := scan(t, f)
	byKey := map[string]Pack{}
	for _, p := range r.Packs {
		byKey[p.Type+"/"+p.PackID] = p
	}
	d := byKey["dictionary/dict-a"]
	if !d.Installed || d.Local || d.Name != "Dict A" || d.Version != "1" || d.Files != (Usage{400, 1}) {
		t.Errorf("dict-a = %+v", d)
	}
	// three senses and the registry row
	if d.Database.Rows != 4 || d.Database.Bytes <= 0 {
		t.Errorf("dict-a database = %+v", d.Database)
	}
	if d.Total != d.Files.Bytes+d.Database.Bytes {
		t.Errorf("dict-a total = %d", d.Total)
	}
	y := byKey["dictionary/yomi"]
	if !y.Installed || !y.Local || y.Files != (Usage{250, 1}) || y.Database.Rows != 2 {
		t.Errorf("yomi = %+v", y)
	}
	g := byKey["levels/gone"]
	if g.Installed || g.Name != "" || g.Files != (Usage{30, 1}) {
		t.Errorf("uninstalled pack folder = %+v", g)
	}
	if a := byKey["audio/voices"]; !a.Installed || a.Audio != (Usage{120, 1}) || a.Database.Rows != 3 {
		t.Errorf("audio pack = %+v", a)
	}
	if k := byKey["font/kai"]; !k.Installed || k.Fonts != (Usage{90, 1}) {
		t.Errorf("font pack = %+v", k)
	}
	for i := 1; i < len(r.Packs); i++ {
		if r.Packs[i-1].Total < r.Packs[i].Total {
			t.Errorf("packs not largest first at %d", i)
		}
	}
}

func TestLargestItemsCarryNoNames(t *testing.T) {
	f := newFixture(t)
	r := scan(t, f)
	want := []Item{
		{CatBackups, f.bob, 900}, {CatBackups, f.bob, 800}, {CatJournalPhotos, f.alice, 500},
		{CatBooks, f.alice, 400}, {CatAIAudio, f.alice, 200}, {CatBooks, f.alice, 50}, {CatAvatars, f.bob, 50},
	}
	if len(r.Largest) != len(want) {
		t.Fatalf("largest = %+v", r.Largest)
	}
	for i := range want {
		if r.Largest[i] != want[i] {
			t.Errorf("largest[%d] = %+v, want %+v", i, r.Largest[i], want[i])
		}
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"01PHOTOID", "01ORPHAN", "20260101", clipKey, "segments", "a gloss", "h-256", ".json", ".jpg", ".zip", ".mp3", "stray"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("the report names %q", secret)
		}
	}
}

func TestDatabaseGroups(t *testing.T) {
	f := newFixture(t)
	// Long glosses keep senses among the LargestTables however many small
	// tables later migrations add (the row count stays 4).
	exec(t, f.db, `UPDATE senses SET glosses = '["' || hex(randomblob(4000)) || '"]'`)
	r := scan(t, f)
	groups := map[string]int64{}
	var sum int64
	for _, g := range r.Database.Groups {
		groups[g.ID] = g.Bytes
		sum += g.Bytes
	}
	for _, id := range []string{GroupUserData, GroupPackContent, GroupServer} {
		if groups[id] <= 0 {
			t.Errorf("group %s = %d", id, groups[id])
		}
	}
	if groups[GroupOther] != 0 {
		t.Errorf("unclassified tables hold %d bytes", groups[GroupOther])
	}
	if sum != r.Database.PageBytes {
		t.Errorf("groups sum to %d, the database has %d bytes of pages", sum, r.Database.PageBytes)
	}
	found := false
	for _, tb := range r.Database.Tables {
		if tb.Name == "senses" {
			found = tb.Group == GroupPackContent && tb.Rows == 4 && tb.Bytes > 0
		}
	}
	if !found {
		t.Errorf("senses missing or wrong in %+v", r.Database.Tables)
	}
}

func TestSearchTablesAreTheSearchIndex(t *testing.T) {
	f := newFixture(t)
	// The search index of #308 (migration 065): its docs name a user; the FTS
	// table and its shadow tables are filled by the triggers.
	for i := 0; i < 30; i++ {
		exec(t, f.db, `INSERT INTO search_docs (user_id, language, source, ref, title, body, updated_at)
			VALUES (?, 'zh', 'note', ?, '', ?, ?)`, f.alice, strconv.Itoa(i), strings.Repeat("字", 400), ts)
	}
	exec(t, f.db, `INSERT INTO search_docs (user_id, language, source, ref, title, body, updated_at)
		VALUES (?, 'zh', 'note', 'b', '', 'b', ?)`, f.bob, ts)
	r := scan(t, f)
	var search int64
	for _, g := range r.Database.Groups {
		if g.ID == GroupSearchIndex {
			search = g.Bytes
		}
	}
	if search <= 0 {
		t.Fatalf("search index = %d", search)
	}
	for _, u := range r.Users {
		switch u.ID {
		case f.alice:
			if u.SearchIndex.Rows != 30 || u.SearchIndex.Bytes <= 0 {
				t.Errorf("alice search = %+v", u.SearchIndex)
			}
			// the search rows are not counted twice as user data
			if u.Database.Rows != 4 {
				t.Errorf("alice database rows = %d", u.Database.Rows)
			}
		case f.bob:
			if u.SearchIndex.Rows != 1 {
				t.Errorf("bobby search = %+v", u.SearchIndex)
			}
		}
	}
}

// Every table of a migrated database has a group: a new table must be
// named in tables.go (or be a user table of auth.UserTables, or start with
// search_).
func TestEveryTableIsClassified(t *testing.T) {
	db := dbtest.Open(t)
	rows, err := db.Query(`SELECT name FROM sqlite_schema WHERE type = 'table'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cl := newClassifier()
	for rows.Next() {
		var name string
		rows.Scan(&name)
		if g := cl.group(name); g == GroupOther {
			t.Errorf("table %s has no storage group: add it to tables.go", name)
		}
	}
}

func TestPackTablesExist(t *testing.T) {
	db := dbtest.Open(t)
	for _, pt := range packTables {
		if _, err := db.Exec(`SELECT 1 FROM "` + pt.Table + `" LIMIT 0`); err != nil {
			t.Errorf("pack table %s: %v", pt.Table, err)
		}
		rows, err := db.Query(pt.Query)
		if err != nil {
			t.Errorf("pack table %s query: %v", pt.Table, err)
			continue
		}
		rows.Close()
	}
}

func TestScanStopsWhenCancelled(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, Deps{DB: f.db, DataDir: f.dir}, &Progress{}); err == nil {
		t.Fatal("a cancelled scan answered a report")
	}
}

func TestMissingDataDirectoryIsEmpty(t *testing.T) {
	db := dbtest.Open(t)
	r, err := Scan(context.Background(), Deps{DB: db, DataDir: filepath.Join(t.TempDir(), "none")}, &Progress{})
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalBytes != 0 || len(r.Categories) != len(Categories) {
		t.Errorf("report = %+v", r)
	}
}

func TestDisk(t *testing.T) {
	d := DiskOf(t.TempDir())
	if d == nil || d.TotalBytes <= 0 || d.FreeBytes < 0 || d.FreeBytes > d.TotalBytes {
		t.Errorf("disk = %+v", d)
	}
	if DiskOf(filepath.Join(t.TempDir(), "missing")) != nil {
		t.Error("a missing directory has a disk")
	}
}
