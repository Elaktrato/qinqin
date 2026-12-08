package offlinedict

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
)

const fixtures = "../../../docs/contracts/offline/"

func readFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(fixtures + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

// world is a test database with a store over a temporary directory and a clock.
type world struct {
	t     *testing.T
	db    *sql.DB
	store Store
	now   time.Time
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, db: dbtest.Open(t), now: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)}
	w.store = Store{DB: w.db, Dir: filepath.Join(t.TempDir(), "offline"), Now: func() time.Time { return w.now }}
	return w
}

func (w *world) exec(q string, args ...any) {
	w.t.Helper()
	if _, err := w.db.Exec(q, args...); err != nil {
		w.t.Fatalf("%s: %v", q, err)
	}
}

func (w *world) user(name string) int64 {
	w.t.Helper()
	u, err := auth.CreateUser(context.Background(), w.db, name, "Secret-pass-1-"+name, false)
	if err != nil {
		w.t.Fatal(err)
	}
	return u.ID
}

// dictionary adds a dictionary row; scope is server, personal (owner a user id) or group (owner a group id).
func (w *world) dictionary(id int64, packID, lang, scope string, owner int64) {
	w.t.Helper()
	var user, group any
	local := 0
	switch scope {
	case pack.ScopePersonal:
		user, local = owner, 1
	case pack.ScopeGroup:
		group, local = owner, 1
	}
	w.exec(`INSERT INTO dictionaries (id, pack_id, name, version, license, attribution, notice, language, updated_at, scope, owner_user_id, owner_group_id, local)
		VALUES (?, ?, ?, '1', 'CC0-1.0', 'tests', '', ?, 't', ?, ?, ?, ?)`, id, packID, "Dict "+packID, lang, scope, user, group, local)
}

// entry adds an entry with one form, one reading and the given glosses as one sense of dict each.
func (w *world) entry(id int64, lang, key, form, reading string, dict int64, glosses ...string) {
	w.t.Helper()
	w.exec(`INSERT OR IGNORE INTO entries (id, language, kind, ext_key, updated_at) VALUES (?, ?, 'word', ?, '2026-12-01T00:00:00Z')`, id, lang, key)
	w.exec(`INSERT INTO forms (entry_id, text, ord, updated_at) SELECT ?, ?, 0, 't' WHERE NOT EXISTS (SELECT 1 FROM forms WHERE entry_id = ?)`, id, form, id)
	w.exec(`INSERT INTO readings (entry_id, type, value, plain, ord, updated_at) SELECT ?, 'pinyin', ?, ?, 0, 't' WHERE NOT EXISTS (SELECT 1 FROM readings WHERE entry_id = ?)`,
		id, reading, reading, id)
	for i, g := range glosses {
		gl, _ := json.Marshal([]string{g})
		w.exec(`INSERT INTO senses (entry_id, dictionary_id, ord, glosses, updated_at) VALUES (?, ?, ?, ?, 't')`, id, dict, i, string(gl))
	}
}

func (w *world) build(sub subject) {
	w.t.Helper()
	if err := w.store.build(context.Background(), sub); err != nil {
		w.t.Fatal(err)
	}
}

// lines reads every line of a revision's chunks, in order, and checks each chunk's SHA-256 and size.
func (w *world) lines(sub subject, rev int) []string {
	w.t.Helper()
	f, err := scanFile(w.db.QueryRow(`SELECT `+fileColumns+` FROM offline_dictionary_files WHERE subject = ? AND revision = ?`, sub.String(), rev))
	if err != nil {
		w.t.Fatal(err)
	}
	var out []string
	for i, c := range f.chunks {
		raw, err := os.ReadFile(filepath.Join(w.store.revisionDir(sub, rev), chunkName(i)))
		if err != nil {
			w.t.Fatal(err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != c.SHA256 || int64(len(raw)) != c.Bytes {
			w.t.Fatalf("chunk %d of %s r%d does not match its catalogue sha256 and size", i, sub, rev)
		}
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			w.t.Fatal(err)
		}
		text, err := io.ReadAll(gz)
		if err != nil {
			w.t.Fatal(err)
		}
		if len(text) == 0 || text[len(text)-1] != '\n' {
			w.t.Fatalf("chunk %d does not end with a whole line", i)
		}
		sc := bufio.NewScanner(bytes.NewReader(text))
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			out = append(out, sc.Text())
		}
	}
	return out
}

func viewer(user int64, groups ...int64) context.Context {
	return pack.WithViewer(context.Background(), func() *pack.Viewer { return &pack.Viewer{UserID: user, Groups: groups} })
}

func TestChunksFixtureLinesAndHash(t *testing.T) {
	var fx struct {
		Valid []struct {
			Name string `json:"name"`
			Line string `json:"line"`
		} `json:"valid"`
		Hash struct {
			Type        string   `json:"type"`
			Lines       []string `json:"lines"`
			ContentHash string   `json:"contentHash"`
		} `json:"hash"`
	}
	readFixture(t, "chunks.json", &fx)
	dir := t.TempDir()
	cw := newChunkWriter(dir, dictionarySubject(1), 64)
	for _, l := range fx.Hash.Lines {
		var v []any
		dec := json.NewDecoder(strings.NewReader(l))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
		if err := cw.line(v...); err != nil {
			t.Fatal(err)
		}
	}
	sum, chunks, _, err := cw.finish()
	if err != nil {
		t.Fatal(err)
	}
	if sum != fx.Hash.ContentHash {
		t.Errorf("content hash %s, fixture %s", sum, fx.Hash.ContentHash)
	}
	if len(chunks) < 2 {
		t.Errorf("a 64-byte target made %d chunks, want several", len(chunks))
	}
	var got []string
	for i := range chunks {
		raw, _ := os.ReadFile(filepath.Join(dir, chunkName(i)))
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		text, _ := io.ReadAll(gz)
		got = append(got, strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")...)
	}
	if !slices.Equal(got, fx.Hash.Lines) {
		t.Errorf("lines\n%q\nwant\n%q", got, fx.Hash.Lines)
	}
	// Every valid line of the fixture is what the writer makes of its decoded JSON.
	for _, c := range fx.Valid {
		var v []any
		dec := json.NewDecoder(strings.NewReader(c.Line))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		cw := newChunkWriter(t.TempDir(), dictionarySubject(1), ChunkTarget)
		if err := cw.line(v...); err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSuffix(cw.buf.String(), "\n"); got != c.Line {
			t.Errorf("%s: the writer gives %s, fixture %s", c.Name, got, c.Line)
		}
	}
}

func TestDictionaryFileLinesAndRevisions(t *testing.T) {
	w := newWorld(t)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.dictionary(2, "zh-b", "zh", pack.ScopeServer, 0)
	w.entry(10, "zh", "a", "好", "hao3", 1, "good", "well")
	w.entry(11, "zh", "b", "猫", "mao1", 1, "cat")
	w.entry(12, "zh", "c", "狗", "gou3", 2, "dog") // another dictionary's only
	w.entry(11, "zh", "b", "猫", "mao1", 2, "Katze")
	w.exec(`INSERT INTO entry_links (from_id, to_id, type, updated_at) VALUES (10, 11, 'variant', 't'), (10, 12, 'variant', 't')`)
	sub := dictionarySubject(1)
	w.build(sub)
	got := w.lines(sub, 1)
	want := []string{
		`["e",10,"word",0,false,{},[["好",[],0]],[["pinyin","hao3","hao3",[],0]]]`,
		`["s",10,0,[],[],["good"],[],""]`,
		`["s",10,1,[],[],["well"],[],""]`,
		`["l",10,11,"variant"]`,
		`["l",10,12,"variant"]`,
		`["e",11,"word",0,false,{},[["猫",[],0]],[["pinyin","mao1","mao1",[],0]]]`,
		`["s",11,0,[],[],["cat"],[],""]`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	cat, err := w.store.Catalogue(viewer(0))
	if err != nil {
		t.Fatal(err)
	}
	d := cat.Dictionaries[0]
	if d.ID != 1 || d.State != StateReady || d.Revision != 1 || d.Entries != 2 || len(d.Chunks) != 1 || d.Bytes != d.Chunks[0].Bytes || !strings.HasPrefix(d.ContentHash, "sha256:") {
		t.Fatalf("catalogue row %+v", d)
	}
	first := d.ContentHash

	// An equal rebuild changes nothing; a changed gloss makes revision 2 and retires 1 (still served for 7 days).
	w.build(sub)
	if n := w.count(sub); n != 1 {
		t.Errorf("an equal rebuild left %d rows, want 1", n)
	}
	w.exec(`UPDATE senses SET glosses = '["fine"]' WHERE entry_id = 10 AND ord = 1 AND dictionary_id = 1`)
	w.build(sub)
	cat, _ = w.store.Catalogue(viewer(0))
	if d := cat.Dictionaries[0]; d.Revision != 2 || d.ContentHash == first {
		t.Fatalf("after a change: %+v", d)
	}
	f, _, err := w.store.OpenDictionaryChunk(context.Background(), 1, 1, 0)
	if err != nil {
		t.Fatalf("the replaced revision within its retention: %v", err)
	}
	f.Close()
	if _, _, err := w.store.OpenDictionaryChunk(context.Background(), 1, 2, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("a chunk past the last: %v, want ErrNotFound", err)
	}
	if _, _, err := w.store.OpenDictionaryChunk(context.Background(), 1, 3, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("a revision never built: %v, want ErrNotFound", err)
	}

	// Past the retention a reconcile purges revision 1: its chunks answer gone, revision 2 stays.
	w.now = w.now.Add(datapkg.Retention + time.Hour)
	if err := w.store.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.store.OpenDictionaryChunk(context.Background(), 1, 1, 0); !errors.Is(err, ErrGone) {
		t.Errorf("a purged revision: %v, want ErrGone", err)
	}
	if _, err := os.Stat(w.store.revisionDir(sub, 1)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("revision 1's files are still there: %v", err)
	}
	if f, _, err := w.store.OpenDictionaryChunk(context.Background(), 1, 2, 0); err != nil {
		t.Errorf("the current revision: %v", err)
	} else {
		f.Close()
	}

	// Removing the dictionary and reinstalling content continues the revisions (never reused).
	w.exec(`UPDATE dictionaries SET deleted_at = 't' WHERE id = 1`)
	w.build(sub)
	cat, _ = w.store.Catalogue(viewer(0))
	for _, d := range cat.Dictionaries {
		if d.ID == 1 {
			t.Errorf("an uninstalled dictionary is still listed")
		}
	}
	w.exec(`UPDATE dictionaries SET deleted_at = NULL WHERE id = 1`)
	w.exec(`UPDATE senses SET glosses = '["fine again"]' WHERE entry_id = 10 AND ord = 1 AND dictionary_id = 1`)
	w.build(sub)
	cat, _ = w.store.Catalogue(viewer(0))
	if d := cat.Dictionaries[0]; d.ID != 1 || d.Revision != 3 {
		t.Errorf("after a reinstall: %+v, want revision 3", d)
	}
}

func (w *world) count(sub subject) int {
	w.t.Helper()
	var n int
	if err := w.db.QueryRow(`SELECT COUNT(*) FROM offline_dictionary_files WHERE subject = ?`, sub.String()).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func TestSeveralChunksNeverSplitAnEntry(t *testing.T) {
	old := chunkTarget
	chunkTarget = 256
	t.Cleanup(func() { chunkTarget = old })
	w := newWorld(t)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	for i := int64(1); i <= 60; i++ {
		w.entry(i, "zh", "k"+string(rune('a'+i%26))+strings.Repeat("x", int(i)), "字", "zi4", 1, strings.Repeat("gloss ", int(i%7)+1))
	}
	sub := dictionarySubject(1)
	w.build(sub)
	cat, _ := w.store.Catalogue(viewer(0))
	d := cat.Dictionaries[0]
	if len(d.Chunks) < 3 {
		t.Fatalf("%d chunks, want several", len(d.Chunks))
	}
	var sum int64
	for _, c := range d.Chunks {
		sum += c.Bytes
	}
	if sum != d.Bytes || d.Entries != 60 {
		t.Errorf("bytes %d (chunks %d), entries %d", d.Bytes, sum, d.Entries)
	}
	if got := len(w.lines(sub, 1)); got != 120 {
		t.Errorf("%d lines, want 120", got)
	}
}

func TestVisibilityFixture(t *testing.T) {
	var fx struct {
		Visibility []struct {
			Name   string   `json:"name"`
			Viewer string   `json:"viewer"`
			Sees   []string `json:"sees"`
			Probe  []string `json:"probe"`
		} `json:"visibility"`
	}
	readFixture(t, "catalogue.json", &fx)
	w := newWorld(t)
	alice, bob := w.user("alice"), w.user("bob")
	w.exec(`INSERT INTO user_groups (id, name, name_norm, created_at, updated_at) VALUES (7, 'A', 'a', 't', 't'), (8, 'I', 'i', 't', 't')`)
	ids := map[string]int64{"server": 1, "alicePersonal": 2, "groupA": 3, "groupInvited": 4}
	w.dictionary(1, "srv", "zh", pack.ScopeServer, 0)
	w.dictionary(2, "~u1.mine", "zh", pack.ScopePersonal, alice)
	w.dictionary(3, "~g7.a", "zh", pack.ScopeGroup, 7)
	w.dictionary(4, "~g8.i", "zh", pack.ScopeGroup, 8)
	viewers := map[string]context.Context{"alice": viewer(alice, 7), "bob": viewer(bob)}
	for _, c := range fx.Visibility {
		t.Run(c.Name, func(t *testing.T) {
			ctx := viewers[c.Viewer]
			cat, err := w.store.Catalogue(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var got, want []int64
			for _, d := range cat.Dictionaries {
				got = append(got, d.ID)
				if d.Scope == pack.ScopeGroup && (d.GroupID == nil || d.GroupName == nil) {
					t.Errorf("group dictionary %d without its group", d.ID)
				}
			}
			for _, n := range c.Sees {
				want = append(want, ids[n])
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("sees %v, want %v", got, want)
			}
			for _, n := range c.Probe {
				if ok, err := w.store.Visible(ctx, ids[n]); err != nil || ok {
					t.Errorf("%s is visible to %s (%v)", n, c.Viewer, err)
				}
			}
		})
	}
}

func TestScopedBuiltOnRequestAndPurgedWithTheDictionary(t *testing.T) {
	w := newWorld(t)
	alice := w.user("alice")
	w.dictionary(2, "~u1.mine", "zh", pack.ScopePersonal, alice)
	w.exec(`INSERT INTO entries (id, language, kind, ext_key, updated_at) VALUES (20, 'zh', 'word', 'y:~u1.mine:x', 't')`)
	w.entry(20, "zh", "y:~u1.mine:x", "词", "ci2", 2, "word")
	var kicked []string
	w.store.Kick = func(keys ...string) { kicked = append(kicked, keys...) }
	cat, err := w.store.Catalogue(viewer(alice))
	if err != nil {
		t.Fatal(err)
	}
	if d := cat.Dictionaries[0]; d.State != StateBuilding || d.Revision != 0 || len(d.Chunks) != 0 || d.BuiltAt != nil {
		t.Errorf("first request: %+v, want building", d)
	}
	if !slices.Contains(kicked, DictionaryKey(2)) {
		t.Errorf("kicked %v, want %s", kicked, DictionaryKey(2))
	}
	if err := w.store.Build(context.Background(), DictionaryKey(2)); err != nil {
		t.Fatal(err)
	}
	cat, _ = w.store.Catalogue(viewer(alice))
	if d := cat.Dictionaries[0]; d.State != StateReady || d.Revision != 1 {
		t.Fatalf("after the build: %+v", d)
	}
	// The account's purge removes the rows at once and the files at the next reconcile.
	tx, _ := w.db.Begin()
	for _, q := range pack.PurgeScopedSQL(pack.PurgeUser) {
		if _, err := tx.Exec(q, alice); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := w.count(dictionarySubject(2)); n != 0 {
		t.Errorf("%d rows left after the purge", n)
	}
	if _, _, err := w.store.OpenDictionaryChunk(context.Background(), 2, 1, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("a purged dictionary's chunk: %v", err)
	}
	if err := w.store.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(w.store.Dir, "d2")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the purged dictionary's files are still there: %v", err)
	}
}

// TestEmptyDictionaryHasOneChunk: a dictionary without entries is a ready file of one empty gzip chunk, so a
// client never meets a ready row without chunks.
func TestEmptyDictionaryHasOneChunk(t *testing.T) {
	w := newWorld(t)
	alice := w.user("alice")
	w.dictionary(2, "~u1.empty", "zh", pack.ScopePersonal, alice)
	if err := w.store.Build(context.Background(), DictionaryKey(2)); err != nil {
		t.Fatal(err)
	}
	cat, err := w.store.Catalogue(viewer(alice))
	if err != nil {
		t.Fatal(err)
	}
	d := cat.Dictionaries[0]
	if d.State != StateReady || d.Revision != 1 || len(d.Chunks) != 1 || d.Entries != 0 || d.Bytes != d.Chunks[0].Bytes {
		t.Fatalf("empty dictionary: %+v, want ready with one chunk", d)
	}
	f, _, err := w.store.OpenDictionaryChunk(context.Background(), 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(gz); err != nil || len(b) != 0 {
		t.Errorf("empty chunk = %q, %v", b, err)
	}
}

func TestFailedBuildIsRecordedAndRetried(t *testing.T) {
	w := newWorld(t)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.entry(10, "zh", "a", "好", "hao3", 1, "good")
	buildHook = func(string) error { return errors.New("disk full") }
	t.Cleanup(func() { buildHook = nil })
	if err := w.store.build(context.Background(), dictionarySubject(1)); err == nil {
		t.Fatal("a failing build reported no error")
	}
	cat, _ := w.store.Catalogue(viewer(0))
	if d := cat.Dictionaries[0]; d.State != StateFailed {
		t.Errorf("after a failed first build: %s, want failed", d.State)
	}
	buildHook = nil
	if err := w.store.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	cat, _ = w.store.Catalogue(viewer(0))
	if d := cat.Dictionaries[0]; d.State != StateReady || d.Revision != 1 {
		t.Errorf("after the reconcile: %+v", d)
	}
	// A failure with a ready revision keeps it ready.
	w.exec(`UPDATE senses SET glosses = '["changed"]'`)
	buildHook = func(string) error { return errors.New("disk full") }
	w.store.build(context.Background(), dictionarySubject(1))
	cat, _ = w.store.Catalogue(viewer(0))
	if d := cat.Dictionaries[0]; d.State != StateReady || d.Revision != 1 {
		t.Errorf("a failed rebuild: %+v, want r1 ready", d)
	}
}

func TestStrokeFile(t *testing.T) {
	w := newWorld(t)
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.entry(10, "zh", "a", "好人", "hao3ren2", 1, "good person")
	w.exec(`INSERT INTO stroke_packs (pack_id, name, version, languages, license, attribution, ord, updated_at) VALUES
		('both', 'Both', '1', '["ja","zh"]', 'L', 'A', 1, 't'), ('zh-only', 'Zh', '1', '["zh"]', 'L', 'A', 2, 't'), ('ja-only', 'Ja', '1', '["ja"]', 'L', 'A', 0, 't')`)
	w.exec(`INSERT INTO strokes (pack_id, char, data) VALUES ('both', '好', '{"p":"both"}'), ('zh-only', '好', '{"p":"zh"}'),
		('ja-only', '人', '{"p":"ja"}'), ('both', '狗', '{"p":"both"}')`)
	sub := strokesSubject("zh")
	cat, _ := w.store.Catalogue(viewer(0))
	if len(cat.Strokes) != 1 || cat.Strokes[0].State != StateBuilding {
		t.Fatalf("strokes before a build: %+v", cat.Strokes)
	}
	w.build(sub)
	got := w.lines(sub, 1)
	want := []string{`["k","人",{"p":"ja"}]`, `["k","好",{"p":"zh"}]`} // 狗 is in no form; 好 from the zh-only pack
	if !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
	cat, _ = w.store.Catalogue(viewer(0))
	s := cat.Strokes[0]
	if s.Characters != 2 || len(s.Sources) != 2 || s.Sources[0].PackID != "zh-only" || s.Sources[1].PackID != "ja-only" {
		t.Errorf("strokes row %+v", s)
	}
}

func TestPackChangedKeys(t *testing.T) {
	w := newWorld(t)
	alice := w.user("alice")
	w.dictionary(1, "zh-a", "zh", pack.ScopeServer, 0)
	w.dictionary(2, "~u1.mine", "zh", pack.ScopePersonal, alice)
	w.dictionary(3, "~u1.other", "zh", pack.ScopePersonal, alice)
	w.dictionary(4, "ja-a", "ja", pack.ScopeServer, 0)
	w.store.setPending(context.Background(), dictionarySubject(3), "zh", StateBuilding, "")
	got := w.store.PackChanged(context.Background(), pack.TypeDictionary, "zh-a", "zh")
	want := []string{DictionaryKey(1), DictionaryKey(3), StrokesKey("zh")}
	if !slices.Equal(got, want) {
		t.Errorf("keys %v, want %v (a personal dictionary nobody asked for is not built)", got, want)
	}
	for _, k := range want {
		if !w.store.Accepts(k) {
			t.Errorf("Accepts(%s) is false", k)
		}
	}
	for _, k := range []string{"lexicon.zh", "offline:dictionary:0", "offline:dictionary:01", "offline:strokes:ZH", "offline:x:1"} {
		if w.store.Accepts(k) {
			t.Errorf("Accepts(%s) is true", k)
		}
	}
}
