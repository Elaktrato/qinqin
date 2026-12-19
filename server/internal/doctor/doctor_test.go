package doctor_test

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/datapkg"
	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/doctor"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/search"
	"qinqin/internal/secretbox"
	"qinqin/internal/storage"
)

var (
	secretA = base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	secretB = base64.StdEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))
)

const stamp = "2026-12-01T10:00:00Z"

// instance is a data directory with a migrated database.
type instance struct {
	t    *testing.T
	dir  string
	db   *sql.DB
	env  map[string]string
	root []string
	req  *doctor.RequestView
	mode doctor.Mode
	now  time.Time
	disk storage.Disk
	// dial and roots reach the public address (settings.postQuantum): by
	// default nothing is dialled; the post-quantum tests set dial to nil (the
	// server's guarded dialer) and roots to their test server's certificate.
	dial  func(ctx context.Context, network, addr string) (net.Conn, error)
	roots *x509.CertPool
}

// offline refuses every connection: the tests touch no network.
func offline(context.Context, string, string) (net.Conn, error) {
	return nil, errors.New("no network in tests")
}

func newInstance(t *testing.T) *instance {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "qinqin.db")
	dbtest.File(t, path)
	sqlDB, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return &instance{disk: storage.Disk{TotalBytes: 100 << 30, FreeBytes: 50 << 30}, t: t, dir: dir, db: sqlDB, env: map[string]string{"QINQIN_SECRET": secretA}, mode: doctor.Full,
		now: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), dial: offline}
}

func (in *instance) exec(q string, args ...any) {
	in.t.Helper()
	if _, err := in.db.Exec(q, args...); err != nil {
		in.t.Fatalf("%s: %v", q, err)
	}
}

func (in *instance) run() *doctor.Report {
	in.t.Helper()
	r := in.runRaw()
	checkAgainstContract(in.t, r)
	return r
}

func (in *instance) runRaw() *doctor.Report {
	in.t.Helper()
	return doctor.Run(context.Background(), doctor.Env{DB: in.db, DataDir: in.dir, Roots: in.root,
		Settings: doctor.Settings{Secret: in.env["QINQIN_SECRET"], SecretPrevious: in.env["QINQIN_SECRET_PREVIOUS"], PublicURL: in.env["QINQIN_PUBLIC_URL"], SMTPAllowPrivate: in.env["QINQIN_SMTP_ALLOW_PRIVATE"]}, Now: func() time.Time { return in.now }, Mode: in.mode, Request: in.req,
		DiskOf: func(string) *storage.Disk { d := in.disk; return &d }, Dial: in.dial, RootCAs: in.roots})
}

// findings returns the codes of a check's findings with their levels.
func findings(r *doctor.Report, check string) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Check == check {
			out = append(out, f.Code+":"+string(f.Level))
		}
	}
	return out
}

func expect(t *testing.T, r *doctor.Report, check string, want ...string) {
	t.Helper()
	if got := findings(r, check); !slices.Equal(got, want) {
		for _, f := range r.Findings {
			if f.Check == check {
				t.Logf("  %s %s: %s", f.Code, f.Level, f.Message)
			}
		}
		t.Errorf("%s: %v, want %v", check, got, want)
	}
}

func importPack(t *testing.T, sqlDB *sql.DB, dir string) {
	t.Helper()
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
}

func TestEveryCheckReportsInOrder(t *testing.T) {
	in := newInstance(t)
	r := in.run()
	var checks []string
	for _, f := range r.Findings {
		if len(checks) == 0 || checks[len(checks)-1] != f.Check {
			checks = append(checks, f.Check)
		}
	}
	if !slices.Equal(checks, doctor.Checks) {
		t.Fatalf("checks %v, want %v", checks, doctor.Checks)
	}
	if r.Summary.Problem != 0 {
		for _, f := range r.Findings {
			if f.Level == doctor.Problem {
				t.Errorf("a fresh instance: %s %s: %s", f.Check, f.Code, f.Message)
			}
		}
	}
	if !r.SchemaMatches {
		t.Error("a fresh database does not match the binary")
	}
	for _, f := range r.Findings {
		if f.Params == nil || f.Message == "" {
			t.Errorf("%s %s: params %v message %q", f.Check, f.Code, f.Params, f.Message)
		}
	}
}

func TestDatabaseIntegrity(t *testing.T) {
	in := newInstance(t)
	in.exec(`CREATE TABLE doctor_probe (id INTEGER PRIMARY KEY, v TEXT)`)
	in.exec(`CREATE INDEX doctor_probe_v ON doctor_probe (v)`)
	for i := 0; i < 2000; i++ {
		in.exec(`INSERT INTO doctor_probe (v) VALUES (?)`, strings.Repeat("x", 50)+string(rune('a'+i%26)))
	}
	in.exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	expect(t, in.run(), doctor.CheckDBIntegrity, "ok:ok")
	in.db.Close()

	// Corrupt the last pages of the file (the index the inserts wrote last).
	path := filepath.Join(in.dir, "qinqin.db")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := len(raw) - 3*4096; i < len(raw)-4096; i++ {
		raw[i] = 0x55
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	ro, err := db.OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	in.db = ro
	for _, mode := range []doctor.Mode{doctor.Full, doctor.Quick} {
		in.mode = mode
		r := in.run()
		got := findings(r, doctor.CheckDBIntegrity)
		if len(got) != 1 || !strings.HasSuffix(got[0], ":problem") {
			t.Errorf("%s: a corrupted database: %v", mode, got)
		}
	}
}

func TestForeignKeyViolations(t *testing.T) {
	in := newInstance(t)
	expect(t, in.run(), doctor.CheckDBForeignKeys, "ok:ok")
	in.exec(`INSERT INTO workspaces (user_id, language, name, settings, updated_at) VALUES (9999, 'zh', '', '{}', ?)`, stamp)
	r := in.run()
	expect(t, r, doctor.CheckDBForeignKeys, "violations:warning")
	for _, f := range r.Findings {
		if f.Check == doctor.CheckDBForeignKeys && (f.Params["table"] != "workspaces" || f.Params["parent"] != "users" || f.Params["count"] != 1) {
			t.Errorf("params %v", f.Params)
		}
	}
}

func TestMigrations(t *testing.T) {
	in := newInstance(t)
	last := db.Migrations()[len(db.Migrations())-1]
	in.exec(`DELETE FROM schema_migrations WHERE version = ?`, last)
	r := in.run()
	expect(t, r, doctor.CheckDBMigrations, "pending:warning")
	if r.SchemaMatches {
		t.Error("a database behind the binary matches")
	}
	in.exec(`INSERT INTO schema_migrations (version, updated_at) VALUES (?, ?), ('999_future', ?)`, last, stamp, stamp)
	expect(t, in.run(), doctor.CheckDBMigrations, "newer:problem")
}

func TestWALSizeAndCheckpoint(t *testing.T) {
	in := newInstance(t)
	restore := doctor.SetWALLimitForTest(1)
	defer restore()
	in.exec(`PRAGMA wal_autocheckpoint = 0`)
	in.exec(`INSERT INTO languages (code, name, updated_at) VALUES ('xx', 'x', 't')`)
	r := in.run()
	expect(t, r, doctor.CheckDBWAL, "large:warning")
	if got := r.Repairable(); !slices.Contains(got, doctor.RepairCheckpoint) {
		t.Fatalf("repairable %v", got)
	}
	rp := doctor.Repairer{DB: in.db, DataDir: in.dir, ActorName: "cli"}
	if _, err := rp.Run(context.Background(), doctor.RepairCheckpoint); err != nil {
		t.Fatal(err)
	}
	restore()
	expect(t, in.run(), doctor.CheckDBWAL, "ok:ok") // the audit row is the WAL's only page now
	var n int
	in.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'health_repair' AND actor_name = 'cli' AND detail LIKE '%"scope":"checkpoint"%'`).Scan(&n)
	if n != 1 {
		t.Errorf("audit rows %d, want 1", n)
	}
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestPackBlobs(t *testing.T) {
	in := newInstance(t)
	clip := []byte("ID3 a clip")
	ap := mustID(t, in.db, `INSERT INTO audio_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('voices', 'zh', 'Voices', '1', 'CC0', 'x', ?, ?)`, stamp, stamp)
	in.exec(`INSERT INTO audio_clips (pack_id, kind, form, reading_key, sha256, ext, bytes, license, attribution)
		VALUES (?, 'term', '你', 'r', ?, 'mp3', ?, 'CC0', 'x')`, ap, sha(clip), len(clip))
	path := filepath.Join(in.dir, "audio", sha(clip)[:2], sha(clip)+".mp3")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, clip, 0o644)
	expect(t, in.run(), doctor.CheckPacksFiles, "ok:ok")

	bad := append([]byte(nil), clip...)
	bad[0] = 'X'
	os.WriteFile(path, bad, 0o644)
	expect(t, in.run(), doctor.CheckPacksFiles, "damaged:problem")
	in.mode = doctor.Quick
	expect(t, in.run(), doctor.CheckPacksFiles, "ok:ok") // same size: only the full check hashes
	os.Remove(path)
	r := in.run()
	expect(t, r, doctor.CheckPacksFiles, "damaged:problem")
	if f := r.Findings[slices.IndexFunc(r.Findings, func(f doctor.Finding) bool { return f.Check == doctor.CheckPacksFiles })]; f.Params["missing"] != 1 || f.Fix.Command != "qinqin seed" {
		t.Errorf("finding %+v", f)
	}
}

func mustID(t *testing.T, sqlDB *sql.DB, q string, args ...any) int64 {
	t.Helper()
	res, err := sqlDB.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func TestPackOrphansLicenceAndManifests(t *testing.T) {
	in := newInstance(t)
	dict := dbtest.DictPack(t)
	importPack(t, in.db, dict)
	in.root = []string{dict}
	r := in.run()
	expect(t, r, doctor.CheckPacksOrphans, "ok:ok")
	expect(t, r, doctor.CheckPacksLicence, "ok:ok")
	expect(t, r, doctor.CheckPacksManifest, "ok:ok")
	expect(t, r, doctor.CheckSeedMissing, "ok:ok")

	in.exec(`INSERT INTO components (pack_id, char, parts) VALUES ('gone', '好', '[]')`)
	expect(t, in.run(), doctor.CheckPacksOrphans, "orphans:warning")

	in.exec(`DELETE FROM pack_texts`)
	expect(t, in.run(), doctor.CheckPacksLicence, "missing:warning")

	// The bundled manifest changed its attribution after the import.
	raw, _ := os.ReadFile(filepath.Join(dict, "manifest.json"))
	os.WriteFile(filepath.Join(dict, "manifest.json"), []byte(strings.Replace(string(raw), "qinqin tests", "qinqin tests, 2026", 1)), 0o644)
	expect(t, in.run(), doctor.CheckPacksManifest, "staleTerms:warning")

	broken := t.TempDir()
	os.WriteFile(filepath.Join(broken, "manifest.json"), []byte(`{"id": "x"}`), 0o644)
	in.root = append(in.root, broken)
	expect(t, in.run(), doctor.CheckPacksManifest, "invalid:problem", "staleTerms:warning")
}

func TestPackagesStaleDamagedAndRebuilt(t *testing.T) {
	in := newInstance(t)
	importPack(t, in.db, dbtest.DictPack(t))
	r := in.run()
	expect(t, r, doctor.CheckPackagesState, "stale:warning")
	rp := doctor.Repairer{DB: in.db, DataDir: in.dir, Deep: true, ActorName: "cli"}
	if _, err := rp.Run(context.Background(), doctor.RepairRebuildPackages); err != nil {
		t.Fatal(err)
	}
	r = in.run()
	expect(t, r, doctor.CheckPackagesState, "ok:ok")
	expect(t, r, doctor.CheckPackagesFiles, "ok:ok")

	path := filepath.Join(in.dir, "packages", "lexicon.zh", "r1.qqpkg")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)/2] ^= 0xff
	os.WriteFile(path, raw, 0o644)
	expect(t, in.run(), doctor.CheckPackagesFiles, "damaged:problem")
	if _, err := rp.Run(context.Background(), doctor.RepairRebuildPackages); err != nil {
		t.Fatal(err)
	}
	expect(t, in.run(), doctor.CheckPackagesFiles, "ok:ok")
	if err := (datapkg.Registry{DB: in.db, Dir: filepath.Join(in.dir, "packages")}).Verify(context.Background(), "lexicon.zh"); err != nil {
		t.Errorf("after the repair: %v", err)
	}

	in.exec(`UPDATE packages SET error = 'boom' WHERE id = 'lexicon.zh'`)
	expect(t, in.run(), doctor.CheckPackagesState, "failed:problem")
}

func TestSearchIndexLostPieceAndReindex(t *testing.T) {
	in := newInstance(t)
	user := dbtest.User(t, in.db, "alice")
	ws := dbtest.Workspace(t, in.db, user, "zh")
	in.exec(`INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at)
		VALUES (?, ?, 'j1', '2026-11-30', '今天', '我去了北京', 'typed', ?, ?)`, user, ws, stamp, stamp)
	if err := (search.Indexer{DB: in.db, BooksDir: filepath.Join(in.dir, "books")}).Drain(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	expect(t, in.run(), doctor.CheckSearchIndex, "ok:ok")
	in.exec(`DELETE FROM search_docs`)
	r := in.run()
	expect(t, r, doctor.CheckSearchIndex, "missing:warning")
	rp := doctor.Repairer{DB: in.db, DataDir: in.dir, ActorName: "cli"}
	if _, err := rp.Run(context.Background(), doctor.RepairReindexSearch); err != nil {
		t.Fatal(err)
	}
	expect(t, in.run(), doctor.CheckSearchIndex, "ok:ok")

	// A read-only connection cannot run FTS5's integrity-check (it is an
	// INSERT): the check says it skipped it instead of calling it damaged.
	ro, err := db.OpenReadOnly(filepath.Join(in.dir, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	in.db = ro
	r = in.run()
	expect(t, r, doctor.CheckSearchIndex, "ok:ok")
	if f := r.Findings[slices.IndexFunc(r.Findings, func(f doctor.Finding) bool { return f.Check == doctor.CheckSearchIndex })]; f.Params["ftsChecked"] != false {
		t.Errorf("params %v", f.Params)
	}
}

func TestSecretsAndPushKey(t *testing.T) {
	in := newInstance(t)
	expect(t, in.run(), doctor.CheckSecret, "ok:ok")
	expect(t, in.run(), doctor.CheckPush, "notCreated:ok")
	in.exec(`INSERT INTO push_vapid (id, public_key, private_ct, private_nonce, secret_fp, created_at) VALUES (1, 'k', x'00', x'00', 'someone-else', ?)`, stamp)
	expect(t, in.run(), doctor.CheckSecret, "unsealable:problem")
	expect(t, in.run(), doctor.CheckPush, "unsealable:problem")

	in.env["QINQIN_SECRET"] = ""
	expect(t, in.run(), doctor.CheckSecret, "missing:warning", "unsealable:problem")
	expect(t, in.run(), doctor.CheckPush, "unavailable:warning")
	in.env["QINQIN_SECRET"] = "short"
	expect(t, in.run(), doctor.CheckSecret, "invalid:problem", "unsealable:problem")
}

func TestSecretRotationPending(t *testing.T) {
	in := newInstance(t)
	raw, _ := base64.StdEncoding.DecodeString(secretA)
	fpA := fingerprintOf(raw)
	in.env["QINQIN_SECRET"], in.env["QINQIN_SECRET_PREVIOUS"] = secretB, secretA
	in.exec(`INSERT INTO push_vapid (id, public_key, private_ct, private_nonce, secret_fp, created_at) VALUES (1, 'k', x'00', x'00', ?, ?)`, fpA, stamp)
	expect(t, in.run(), doctor.CheckSecret, "rotationPending:warning")
	expect(t, in.run(), doctor.CheckPush, "ok:ok")
}

func TestEveryFingerprintColumnIsChecked(t *testing.T) {
	sqlDB := dbtest.Open(t)
	rows, err := sqlDB.Query(`SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p
		WHERE m.type = 'table' AND p.name LIKE '%\_fp' ESCAPE '\'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var table, col string
		rows.Scan(&table, &col)
		n++
		if !slices.ContainsFunc(doctor.SealedColumns, func(c doctor.SealedColumn) bool { return c.Table == table && c.FP == col }) {
			t.Errorf("%s.%s holds a secret's fingerprint: add it to doctor.SealedColumns", table, col)
		}
	}
	if n != len(doctor.SealedColumns) {
		t.Errorf("%d fingerprint columns, SealedColumns has %d", n, len(doctor.SealedColumns))
	}
}

// TestPublicURLFromEnvironment (#578): QINQIN_PUBLIC_URL alone clears the
// check on a server without mail, wins over the email settings' address, and
// a mismatch with it names the variable as the fix.
func TestPublicURLFromEnvironment(t *testing.T) {
	in := newInstance(t)
	in.env["QINQIN_PUBLIC_URL"] = "http://localhost:8080/"
	r := in.run()
	expect(t, r, doctor.CheckMail, "notConfigured:ok")
	expect(t, r, doctor.CheckPublicURL, "ok:ok")
	if f := find(r, doctor.CheckPublicURL); f.Params["configured"] != "http://localhost:8080" {
		t.Errorf("configured = %v, want the normalised QINQIN_PUBLIC_URL", f.Params["configured"])
	}

	in.exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://qq.example.org', ?)`, stamp)
	in.req = &doctor.RequestView{Origin: "https://qq.example.org", Forwarded: true, PeerTrusted: true}
	r = in.run()
	expect(t, r, doctor.CheckPublicURL, "mismatch:warning")
	if f := find(r, doctor.CheckPublicURL); f.Fix == nil || f.Fix.Docs != doctor.PublicURLDocs {
		t.Errorf("fix = %+v, want the QINQIN_PUBLIC_URL wiki page", f.Fix)
	}
	in.req = &doctor.RequestView{Origin: "http://localhost:8080"}
	expect(t, in.run(), doctor.CheckPublicURL, "ok:ok")

	// Without the variable the email settings' address is used, and a
	// mismatch points to the email settings.
	delete(in.env, "QINQIN_PUBLIC_URL")
	r = in.run()
	expect(t, r, doctor.CheckPublicURL, "mismatch:warning")
	if f := find(r, doctor.CheckPublicURL); f.Fix == nil || f.Fix.Settings != "email" || f.Fix.Docs != "" {
		t.Errorf("fix = %+v, want the email settings", f.Fix)
	}
}

func TestMailPublicURLAndProxy(t *testing.T) {
	in := newInstance(t)
	r := in.run()
	expect(t, r, doctor.CheckMail, "notConfigured:ok")
	expect(t, r, doctor.CheckPublicURL, "missing:warning")
	expect(t, r, doctor.CheckProxy, "cliOnly:ok")

	in.exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://qq.example.org', ?)`, stamp)
	r = in.run()
	expect(t, r, doctor.CheckMail, "ok:ok")
	expect(t, r, doctor.CheckPublicURL, "ok:ok")

	in.req = &doctor.RequestView{Origin: "http://192.168.1.5:8080", Forwarded: true, PeerTrusted: false}
	r = in.run()
	expect(t, r, doctor.CheckPublicURL, "mismatch:warning")
	expect(t, r, doctor.CheckProxy, "untrusted:warning")
	in.req = &doctor.RequestView{Origin: "https://qq.example.org", Forwarded: true, PeerTrusted: true}
	r = in.run()
	expect(t, r, doctor.CheckPublicURL, "ok:ok")
	expect(t, r, doctor.CheckProxy, "ok:ok")

	in.exec(`UPDATE smtp_settings SET host = 'not a host'`)
	expect(t, in.run(), doctor.CheckMail, "invalid:problem")
}

func TestDiskOrphanFoldersAndBackupAge(t *testing.T) {
	in := newInstance(t)
	r := in.run()
	expect(t, r, doctor.CheckDisk, "ok:ok")
	expect(t, r, doctor.CheckUserDirsOrphans, "ok:ok")
	expect(t, r, doctor.CheckBackup, "none:warning")

	in.disk.FreeBytes = 5 << 30
	expect(t, in.run(), doctor.CheckDisk, "low:warning")
	in.disk.FreeBytes = 100 << 20
	expect(t, in.run(), doctor.CheckDisk, "critical:problem")

	os.MkdirAll(filepath.Join(in.dir, "journal", "9999"), 0o755)
	expect(t, in.run(), doctor.CheckUserDirsOrphans, "orphans:warning")
	rp := doctor.Repairer{DB: in.db, DataDir: in.dir, ActorName: "cli"}
	if n, err := rp.RemoveOrphans(context.Background()); err != nil || n != 1 {
		t.Fatalf("removed %d %v", n, err)
	}
	expect(t, in.run(), doctor.CheckUserDirsOrphans, "ok:ok")

	in.exec(`INSERT INTO auth_audit (at, action, actor_name, detail) VALUES (?, 'server_backup_created', 'x', '{}')`, "2026-11-20T10:00:00Z")
	expect(t, in.run(), doctor.CheckBackup, "old:warning")
	// A newer off-site backup (#233) counts too.
	in.exec(`INSERT INTO offsite_backup_runs (kind, trigger, target, status, started_at, finished_at) VALUES ('backup', 'schedule', 'local', 'ok', ?, ?)`, "2026-11-30T10:00:00Z", "2026-11-30T10:05:00Z")
	expect(t, in.run(), doctor.CheckBackup, "ok:ok")
}

func TestSeedStateAndPins(t *testing.T) {
	in := newInstance(t)
	r := in.run()
	expect(t, r, doctor.CheckSeedMissing, "noRoots:ok")
	expect(t, r, doctor.CheckSeedPins, "skipped:ok")

	root := t.TempDir()
	dict := dbtest.DictPack(t)
	if err := os.CopyFS(filepath.Join(root, "dbtest-dict"), os.DirFS(dict)); err != nil {
		t.Fatal(err)
	}
	in.root = []string{root}
	expect(t, in.run(), doctor.CheckSeedMissing, "missing:warning")
	// The first start installed another language: this pack is not missed.
	in.exec(`INSERT INTO server_meta (key, value) VALUES ('packs_seed_choice', '{"languages":["xx"],"meanings":[]}')`)
	expect(t, in.run(), doctor.CheckSeedMissing, "ok:ok")
	// Waiting for the first administrator's languages.
	in.exec(`INSERT INTO server_meta (key, value) VALUES ('packs_auto_seed', 'waiting')`)
	expect(t, in.run(), doctor.CheckSeedMissing, "waiting:warning")
	in.exec(`DELETE FROM server_meta WHERE key IN ('packs_seed_choice', 'packs_auto_seed')`)
	importPack(t, in.db, dict)
	expect(t, in.run(), doctor.CheckSeedMissing, "ok:ok")
	in.exec(`UPDATE dictionaries SET version = '0' WHERE pack_id = 'dbtest-dict'`)
	expect(t, in.run(), doctor.CheckSeedMissing, "outdated:warning")
	// Installed though another language was chosen: still checked for drift.
	in.exec(`INSERT INTO server_meta (key, value) VALUES ('packs_seed_choice', '{"languages":["xx"],"meanings":[]}')`)
	expect(t, in.run(), doctor.CheckSeedMissing, "outdated:warning")
	in.exec(`DELETE FROM server_meta WHERE key = 'packs_seed_choice'`)
	in.exec(`INSERT INTO server_meta (key, value) VALUES ('packs_auto_seed', 'running')`)
	expect(t, in.run(), doctor.CheckSeedMissing, "unfinished:warning", "outdated:warning")

	data, _ := os.ReadFile(filepath.Join(root, "dbtest-dict", "dictionary.json"))
	pins := sha(data) + "  dbtest-dict/dictionary.json\n" + strings.Repeat("0", 64) + "  dbtest-dict/gone.txt\n"
	os.WriteFile(filepath.Join(root, doctor.PinFile), []byte(pins), 0o644)
	expect(t, in.run(), doctor.CheckSeedPins, "missingFile:warning")
	os.WriteFile(filepath.Join(root, doctor.PinFile), []byte(sha(data)+"  dbtest-dict/dictionary.json\n"), 0o644)
	expect(t, in.run(), doctor.CheckSeedPins, "ok:ok")
	os.WriteFile(filepath.Join(root, "dbtest-dict", "dictionary.json"), append(data, ' '), 0o644)
	expect(t, in.run(), doctor.CheckSeedPins, "mismatch:problem")
	in.mode = doctor.Quick
	expect(t, in.run(), doctor.CheckSeedPins, "skipped:ok")
}

func TestManyFindingsAreCapped(t *testing.T) {
	in := newInstance(t)
	for i := 0; i < 30; i++ {
		in.exec(`INSERT INTO components (pack_id, char, parts) VALUES (?, '好', '[]')`, "gone"+string(rune('a'+i)))
	}
	got := findings(in.run(), doctor.CheckPacksOrphans)
	if len(got) != 21 || got[20] != "more:warning" {
		t.Errorf("%d findings, last %v", len(got), got[len(got)-1])
	}
}

func fingerprintOf(raw []byte) string { return secretbox.NewSealer(raw).Fingerprint() }

// find is the first finding of a check.
func find(r *doctor.Report, check string) doctor.Finding {
	for _, f := range r.Findings {
		if f.Check == check {
			return f
		}
	}
	return doctor.Finding{}
}
