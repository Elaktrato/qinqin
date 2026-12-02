package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func i64(v int64) *int64 { return &v }

var qnow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func group(t *testing.T, f fixture, name string, members ...int64) int64 {
	t.Helper()
	id := exec(t, f.db, `INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES (?, ?, ?, ?)`, name, name, ts, ts)
	for i, m := range members {
		exec(t, f.db, `INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at)
			VALUES (?, ?, 'member', 'active', ?, ?, ?)`, id, m, int(id)*100+i, ts, ts)
	}
	return id
}

func limits(t *testing.T, f fixture, uid int64) map[string]int64 {
	t.Helper()
	l, err := EffectiveLimits(context.Background(), f.db, uid)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestQuotasAreOffByDefault(t *testing.T) {
	f := newFixture(t)
	for k, v := range limits(t, f, f.alice) {
		if v != 0 {
			t.Errorf("%s = %d, want no limit", k, v)
		}
	}
	if err := CheckQuota(context.Background(), f.db, f.dir, f.alice, CatBooks, 1<<40, false); err != nil {
		t.Fatalf("no quota set, still refused: %v", err)
	}
}

func TestQuotaResolution(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := SetServerQuota(ctx, f.db, Limits{Total: i64(1000), Books: i64(500)}, qnow); err != nil {
		t.Fatal(err)
	}
	strict := group(t, f, "strict", f.alice)
	generous := group(t, f, "generous", f.alice)
	if err := SetGroupQuota(ctx, f.db, strict, Limits{Books: i64(100), Avatars: i64(10)}, qnow); err != nil {
		t.Fatal(err)
	}
	if err := SetGroupQuota(ctx, f.db, generous, Limits{Books: i64(800), Avatars: i64(0)}, qnow); err != nil {
		t.Fatal(err)
	}
	a := limits(t, f, f.alice)
	// books: the most generous group; avatars: 0 (no limit) beats 10; total: the server default.
	if a[CatBooks] != 800 || a[CatAvatars] != 0 || a[QuotaTotal] != 1000 || a[CatJournalPhotos] != 0 {
		t.Fatalf("alice = %v", a)
	}
	b := limits(t, f, f.bob) // in no group: the server default only
	if b[CatBooks] != 500 || b[QuotaTotal] != 1000 || b[CatAvatars] != 0 {
		t.Fatalf("bob = %v", b)
	}
	if err := SetUserQuota(ctx, f.db, f.alice, Limits{Books: i64(50), Total: i64(0)}, qnow); err != nil {
		t.Fatal(err)
	}
	a = limits(t, f, f.alice)
	if a[CatBooks] != 50 || a[QuotaTotal] != 0 || a[CatAvatars] != 0 {
		t.Fatalf("alice with an override = %v", a)
	}
	if b := limits(t, f, f.bob); b[CatBooks] != 500 {
		t.Fatalf("alice's override reached bob: %v", b)
	}
	// Empty limits remove a row.
	if err := SetUserQuota(ctx, f.db, f.alice, Limits{}, qnow); err != nil {
		t.Fatal(err)
	}
	if u, _ := UserQuotas(ctx, f.db); len(u) != 0 {
		t.Fatalf("user quotas after clearing = %v", u)
	}
	if err := SetGroupQuota(ctx, f.db, 4242, Limits{Books: i64(1)}, qnow); !errors.Is(err, ErrNoSuchGroup) {
		t.Fatalf("unknown group: %v", err)
	}
	if err := SetUserQuota(ctx, f.db, 4242, Limits{Books: i64(1)}, qnow); !errors.Is(err, ErrNoSuchUser) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestPendingMembershipGivesNoGroupQuota(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	g := exec(t, f.db, `INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('g', 'g', ?, ?)`, ts, ts)
	exec(t, f.db, `INSERT INTO group_members (group_id, user_id, role, status, created_at) VALUES (?, ?, 'member', 'pending', ?)`, g, f.alice, ts)
	if err := SetGroupQuota(ctx, f.db, g, Limits{Total: i64(5)}, qnow); err != nil {
		t.Fatal(err)
	}
	if a := limits(t, f, f.alice); a[QuotaTotal] != 0 {
		t.Fatalf("a pending membership applied its quota: %v", a)
	}
}

func TestCheckQuotaPerCategoryAndTotal(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	used := QuotaUsed(UserFiles(f.dir, f.alice))
	if used[CatBooks] == 0 || used[CatJournalPhotos] == 0 {
		t.Fatalf("fixture has no books or avatars for alice: %v", used)
	}
	if err := SetUserQuota(ctx, f.db, f.alice, Limits{Books: i64(used[CatBooks] + 10)}, qnow); err != nil {
		t.Fatal(err)
	}
	if err := CheckQuota(ctx, f.db, f.dir, f.alice, CatBooks, 10, false); err != nil {
		t.Fatalf("exactly at the limit refused: %v", err)
	}
	var ex *QuotaExceeded
	err := CheckQuota(ctx, f.db, f.dir, f.alice, CatBooks, 11, false)
	if !errors.As(err, &ex) || ex.Category != CatBooks || ex.Used != used[CatBooks] || ex.Limit != used[CatBooks]+10 {
		t.Fatalf("over the books limit: %v", err)
	}
	// Another category is not limited by the books quota.
	if err := CheckQuota(ctx, f.db, f.dir, f.alice, CatJournalPhotos, 1<<30, false); err != nil {
		t.Fatalf("photos refused by a books quota: %v", err)
	}
	// Two users: bob's quota and usage are his own.
	if err := CheckQuota(ctx, f.db, f.dir, f.bob, CatBooks, 1<<30, false); err != nil {
		t.Fatalf("alice's quota refused bob: %v", err)
	}
	// The total.
	if err := SetUserQuota(ctx, f.db, f.alice, Limits{Total: i64(used[QuotaTotal])}, qnow); err != nil {
		t.Fatal(err)
	}
	if err := CheckQuota(ctx, f.db, f.dir, f.alice, CatJournalPhotos, 1, false); !errors.As(err, &ex) || ex.Category != QuotaTotal {
		t.Fatalf("over the total: %v", err)
	}
	// A replacing upload (a profile picture) does not count what it replaces.
	bobUsed := QuotaUsed(UserFiles(f.dir, f.bob))
	if err := SetUserQuota(ctx, f.db, f.bob, Limits{Avatars: i64(bobUsed[CatAvatars])}, qnow); err != nil {
		t.Fatal(err)
	}
	if err := CheckQuota(ctx, f.db, f.dir, f.bob, CatAvatars, bobUsed[CatAvatars], true); err != nil {
		t.Fatalf("replacing the avatar with one of the same size refused: %v", err)
	}
	if err := CheckQuota(ctx, f.db, f.dir, f.bob, CatAvatars, 1, false); err == nil {
		t.Fatal("adding to a full avatars quota was not refused")
	}
}

func TestOrphanFiles(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a := strconv.FormatInt(f.alice, 10)
	now := time.Now() // the fixture's own files (no rows) are young: not strays
	old := now.Add(-2 * StrayAge)
	put := func(rel string, size int, at time.Time) string {
		write(t, f.dir, rel, size)
		p := filepath.Join(f.dir, filepath.FromSlash(rel))
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return p
	}
	book := exec(t, f.db, `INSERT INTO library_books (id, user_id, workspace_id, language, title, created_at) VALUES (500, ?, (SELECT id FROM workspaces WHERE user_id = ? LIMIT 1), 'zh', 't', ?)`, f.alice, f.alice, ts)
	kept := put("books/"+a+"/"+strconv.FormatInt(book, 10)+".json", 30, old)
	stray := put("books/"+a+"/777.json", 40, old)
	strayDerived := put("books/"+a+"/777.words.json", 5, old)
	young := put("books/"+a+"/778.json", 50, now)
	photo := put("journal/"+a+"/01STRAY.jpg", 60, old)

	got, err := FindOrphanFiles(ctx, f.db, f.dir, now)
	if err != nil {
		t.Fatal(err)
	}
	var books, photos, ghost OrphanFiles
	for _, o := range got {
		switch {
		case o.UserID == f.ghost:
			ghost.Files += o.Files
			ghost.Bytes += o.Bytes
		case o.Category == CatBooks:
			books = o
		case o.Category == CatJournalPhotos:
			photos = o
		}
	}
	if books.Files != 2 || books.Bytes != 45 || !books.UserExists || books.UserID != f.alice {
		t.Fatalf("stray books = %+v", books)
	}
	if photos.Files != 1 || photos.Bytes != 60 {
		t.Fatalf("stray photos = %+v", photos)
	}
	if ghost.Files == 0 {
		t.Fatalf("the deleted user's folders are not listed: %+v", got)
	}
	files, bytes, err := RemoveOrphanFiles(ctx, f.db, f.dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if files != books.Files+photos.Files+ghost.Files || bytes != books.Bytes+photos.Bytes+ghost.Bytes {
		t.Fatalf("removed %d files, %d bytes", files, bytes)
	}
	for _, p := range []string{stray, strayDerived, photo} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s still there", p)
		}
	}
	for _, p := range []string{kept, young} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s removed: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(f.dir, "books", strconv.FormatInt(f.ghost, 10))); !os.IsNotExist(err) {
		t.Error("the deleted user's folder is still there")
	}
	if again, _ := FindOrphanFiles(ctx, f.db, f.dir, now); len(again) != 0 {
		t.Fatalf("orphans after removal: %+v", again)
	}
}

func TestFileItemsAreMetadataPerItem(t *testing.T) {
	f := newFixture(t)
	r := scan(t, f)
	type key struct {
		cat   string
		user  int64
		bytes int64
		files int64
	}
	got := map[key]int{}
	for _, it := range r.Items {
		if it.ModifiedAt == "" {
			t.Errorf("item without a date: %+v", it)
		}
		got[key{it.Category, it.UserID, it.Bytes, it.Files}]++
	}
	want := map[key]int{
		{CatBooks, f.alice, 400, 2}: 1, {CatBooks, f.alice, 50, 1}: 1, {CatJournalPhotos, f.alice, 500, 1}: 1,
		{CatAIAudio, f.alice, 200, 1}: 1, {CatAvatars, f.bob, 50, 2}: 1, {CatBackups, f.bob, 800, 1}: 1,
		{CatBackups, f.bob, 900, 1}: 1,
	}
	if len(got) != len(want) {
		t.Fatalf("items %+v", r.Items)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("item %+v: %d, want %d (all: %+v)", k, got[k], n, r.Items)
		}
	}
	if r.Items[0].Bytes < r.Items[len(r.Items)-1].Bytes {
		t.Error("items are not largest first")
	}
}
