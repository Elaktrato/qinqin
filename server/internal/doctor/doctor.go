// Package doctor is qinqin's health check (#309, docs/contracts/health/):
// Run reads the database, the data directory, the seed roots and the
// settings and reports what is wrong and how to fix it; Repair applies the
// safe fixes. The checks only read. `qinqin doctor` (cmd/qinqin) and
// Settings → Admin → Health (GET /api/admin/health) share them.
package doctor

import (
	"context"
	"crypto/x509"
	"database/sql"
	"fmt"
	"net"
	"slices"
	"time"

	"qinqin/internal/storage"
)

// Level is a finding's level.
type Level string

// The levels, from fine to needing action.
const (
	OK      Level = "ok"
	Warning Level = "warning"
	Problem Level = "problem"
)

// Mode is how deep the checks read: Full (the CLI) runs integrity_check and
// hashes every blob and package file; Quick (the web) runs quick_check and
// compares sizes.
type Mode string

// The modes; see Mode.
const (
	Full  Mode = "full"
	Quick Mode = "quick"
)

// The checks, in report order.
const (
	CheckDBIntegrity     = "database.integrity"
	CheckDBForeignKeys   = "database.foreignKeys"
	CheckDBMigrations    = "database.migrations"
	CheckDBWAL           = "database.wal"
	CheckPacksManifest   = "packs.manifest"
	CheckPacksLicence    = "packs.licence"
	CheckPacksFiles      = "packs.files"
	CheckPacksOrphans    = "packs.orphans"
	CheckPackagesState   = "packages.state"
	CheckPackagesFiles   = "packages.files"
	CheckSearchIndex     = "search.index"
	CheckSecret          = "settings.secret"
	CheckMail            = "settings.mail"
	CheckPush            = "settings.push"
	CheckPublicURL       = "settings.publicUrl"
	CheckProxy           = "settings.proxy"
	CheckPostQuantum     = "settings.postQuantum"
	CheckDisk            = "storage.disk"
	CheckUserDirsOrphans = "storage.orphans"
	CheckBackup          = "storage.backup"
	CheckSeedMissing     = "seed.missing"
	CheckSeedPins        = "seed.pins"
)

// Checks is every check in report order (docs/contracts/health/report.json).
var Checks = []string{
	CheckDBIntegrity, CheckDBForeignKeys, CheckDBMigrations, CheckDBWAL,
	CheckPacksManifest, CheckPacksLicence, CheckPacksFiles, CheckPacksOrphans,
	CheckPackagesState, CheckPackagesFiles, CheckSearchIndex,
	CheckSecret, CheckMail, CheckPush, CheckPublicURL, CheckProxy, CheckPostQuantum,
	CheckDisk, CheckUserDirsOrphans, CheckBackup,
	CheckSeedMissing, CheckSeedPins,
}

// SlowChecks are the checks that read the whole database (on a server with
// every language installed, seconds each): Env.Fast leaves them out, so a
// page can show the rest at once and these when they are done.
var SlowChecks = []string{CheckDBIntegrity, CheckDBForeignKeys, CheckPacksOrphans}

// The safe repairs (Repair): none deletes user data.
const (
	RepairCheckpoint      = "checkpoint"
	RepairRebuildPackages = "rebuildPackages"
	RepairReindexSearch   = "reindexSearch"
)

// Repairs is every safe repair.
var Repairs = []string{RepairCheckpoint, RepairRebuildPackages, RepairReindexSearch}

// Fix is how a finding is fixed: a command to run, a Settings section of
// the Admin tab to open, a safe repair, or a wiki page (and anchor) that
// explains it, such as "Admin-hardening#post-quantum-key-exchange-at-the-proxy".
// Any may be empty.
type Fix struct {
	Command  string `json:"command"`
	Settings string `json:"settings"`
	Repair   string `json:"repair"`
	Docs     string `json:"docs"`
}

// Finding is one result of a check. Code is the check's stable outcome
// (the web words it), Params its numbers and names (never a secret or a
// user's content), Message the English line.
type Finding struct {
	Check   string         `json:"check"`
	Code    string         `json:"code"`
	Level   Level          `json:"level"`
	Params  map[string]any `json:"params"`
	Message string         `json:"message"`
	Fix     *Fix           `json:"fix"`
}

// Summary counts the findings per level.
type Summary struct {
	OK      int `json:"ok"`
	Warning int `json:"warning"`
	Problem int `json:"problem"`
}

// Report is one run of the checks.
type Report struct {
	Mode       Mode      `json:"mode"`
	StartedAt  string    `json:"startedAt"`
	DurationMs int64     `json:"durationMs"`
	Summary    Summary   `json:"summary"`
	Findings   []Finding `json:"findings"`
	// SchemaMatches: the database's migrations are the binary's, so a repair
	// may write to it.
	SchemaMatches bool            `json:"-"`
	skip          map[string]bool // the checks left out (Env.Fast)
}

// Repairable lists the distinct repairs the findings ask for, in Repairs
// order.
func (r *Report) Repairable() []string {
	want := map[string]bool{}
	for _, f := range r.Findings {
		if f.Fix != nil && f.Fix.Repair != "" {
			want[f.Fix.Repair] = true
		}
	}
	var out []string
	for _, rp := range Repairs {
		if want[rp] {
			out = append(out, rp)
		}
	}
	return out
}

// RequestView is what a request to the server showed, for the public URL
// and reverse proxy checks (the web only).
type RequestView struct {
	// Origin is the scheme and host the request reached the server as,
	// after the trusted proxy's forwarded headers (e.g. "https://qq.example").
	Origin string
	// Forwarded: the request carried X-Forwarded-For, -Proto or -Host.
	Forwarded bool
	// PeerTrusted: the TCP peer is in the trusted proxy set.
	PeerTrusted bool
}

// Env is what the checks read.
type Env struct {
	DB      *sql.DB
	DataDir string
	// Roots are the seed roots (QINQIN_PACKS, or plugins/data and its
	// siblings): the bundled packs and their pin files.
	Roots []string
	// Settings are the configuration values the checks read; the zero value
	// is an instance with none of them set.
	Settings Settings
	Now      func() time.Time
	Mode     Mode
	Request  *RequestView // nil: run from the CLI
	// DiskOf reads the data volume; nil: storage.DiskOf (tests replace it).
	DiskOf func(dir string) *storage.Disk
	// Dial is a test hook that replaces the post-quantum check's connection to
	// the public address (its lookup and dial); nil: the host is resolved, a
	// loopback, private or link-local one is not checked, and the network
	// guard's dialer connects (private targets not allowed). RootCAs verifies
	// the certificate; nil: the system's.
	Dial    func(ctx context.Context, network, addr string) (net.Conn, error)
	RootCAs *x509.CertPool
	// Fast leaves out SlowChecks: their findings are missing from the report.
	Fast bool
	// SlowOnly runs only SlowChecks (the server's background refresh of
	// them); it wins over Fast.
	SlowOnly bool
}

// Settings are the configuration values the checks read, as the operator
// set them (config.Load and config.LoadDoctor read them; the doctor never
// reads the environment). Raw: the checks word what is wrong with each.
type Settings struct {
	Secret           string // QINQIN_SECRET
	SecretPrevious   string // QINQIN_SECRET_PREVIOUS
	PublicURL        string // QINQIN_PUBLIC_URL
	SMTPAllowPrivate string // QINQIN_SMTP_ALLOW_PRIVATE
}

// String, GoString and Format keep the secrets out of every log line and
// %v/%+v/%#v.
func (s Settings) String() string { return "doctor.Settings{…}" }

// GoString keeps %#v free of secrets.
func (s Settings) GoString() string { return s.String() }

// Format prints the redacted form for every verb.
func (s Settings) Format(f fmt.State, _ rune) { fmt.Fprint(f, s.String()) }

func (e Env) now() time.Time {
	if e.Now != nil {
		return e.Now().UTC()
	}
	return time.Now().UTC()
}

// maxPerCheck caps the findings of one check; the rest are counted in a
// last finding.
const maxPerCheck = 20

// collector gathers one check's findings.
type collector struct {
	check string
	out   []Finding
	more  int
	level Level
}

func (c *collector) add(code string, level Level, params map[string]any, fix *Fix, format string, args ...any) {
	if len(c.out) >= maxPerCheck {
		c.more++
		if rank(level) > rank(c.level) {
			c.level = level
		}
		return
	}
	if params == nil {
		params = map[string]any{}
	}
	c.out = append(c.out, Finding{Check: c.check, Code: code, Level: level, Params: params, Message: fmt.Sprintf(format, args...), Fix: fix})
}

func rank(l Level) int {
	switch l {
	case Problem:
		return 2
	case Warning:
		return 1
	}
	return 0
}

// check runs one check; an error of the check itself is a problem finding
// ("error"), and a check that found nothing gets its ok finding.
func check(r *Report, name string, okMsg string, okParams map[string]any, fn func(c *collector) error) {
	if r.skip[name] {
		return
	}
	c := &collector{check: name}
	if err := fn(c); err != nil {
		c.add("error", Problem, map[string]any{"error": short(err.Error())}, nil, "The check could not run: %v", err)
	}
	if len(c.out) == 0 {
		c.add("ok", OK, okParams, nil, "%s", okMsg)
	}
	if c.more > 0 {
		c.out = append(c.out, Finding{Check: name, Code: "more", Level: c.level, Params: map[string]any{"count": c.more},
			Message: fmt.Sprintf("… and %d more.", c.more)})
	}
	r.Findings = append(r.Findings, c.out...)
}

// short cuts a technical message to one line of at most 200 bytes.
func short(s string) string {
	for i, r := range s {
		if r == '\n' {
			s = s[:i]
			break
		}
	}
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// Run runs every check against env and reports, in Checks order. It never
// writes. A cancelled ctx ends it early with what it found so far.
func Run(ctx context.Context, env Env) *Report {
	start := time.Now()
	if env.Mode == "" {
		env.Mode = Full
	}
	r := &Report{Mode: env.Mode, StartedAt: env.now().Format(time.RFC3339)}
	switch {
	case env.SlowOnly:
		r.skip = map[string]bool{}
		for _, c := range Checks {
			r.skip[c] = !slices.Contains(SlowChecks, c)
		}
	case env.Fast:
		r.skip = map[string]bool{}
		for _, c := range SlowChecks {
			r.skip[c] = true
		}
	}
	checkDatabase(ctx, env, r)
	checkPacks(ctx, env, r)
	checkPackages(ctx, env, r)
	checkSearch(ctx, env, r)
	checkSettings(ctx, env, r)
	checkStorage(ctx, env, r)
	checkSeed(ctx, env, r)
	r.count()
	r.DurationMs = time.Since(start).Milliseconds()
	return r
}

// count sets Summary from Findings.
func (r *Report) count() {
	r.Summary = Summary{}
	for _, f := range r.Findings {
		switch f.Level {
		case OK:
			r.Summary.OK++
		case Warning:
			r.Summary.Warning++
		case Problem:
			r.Summary.Problem++
		}
	}
}

// SlowFindings returns the findings of SlowChecks in r, in report order:
// what a server keeps to show again without reading the whole database.
func (r *Report) SlowFindings() []Finding {
	out := []Finding{}
	for _, f := range r.Findings {
		if slices.Contains(SlowChecks, f.Check) {
			out = append(out, f)
		}
	}
	return out
}

// WithSlowFindings returns a copy of r, a report without the slow checks
// (Env.Fast), with kept findings of SlowChecks (SlowFindings of an earlier
// run) put in their place in Checks order and the summary counted again.
func (r *Report) WithSlowFindings(kept []Finding) *Report {
	out := *r
	out.Findings = make([]Finding, 0, len(r.Findings)+len(kept))
	for _, f := range r.Findings {
		if !slices.Contains(SlowChecks, f.Check) {
			out.Findings = append(out.Findings, f)
		}
	}
	out.Findings = append(out.Findings, kept...)
	order := map[string]int{}
	for i, c := range Checks {
		order[c] = i
	}
	slices.SortStableFunc(out.Findings, func(a, b Finding) int { return order[a.Check] - order[b.Check] })
	out.count()
	return &out
}
