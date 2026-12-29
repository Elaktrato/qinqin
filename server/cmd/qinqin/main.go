// Command qinqin serves the qinqin server (the API and the embedded web app
// for studying Chinese and Japanese) and administers its data. Every
// subcommand but backup-decrypt and packs takes --data, the data directory
// holding the SQLite database (default $QINQIN_DATA or ./data). serve (the
// default), seed, adduser, recover, secret and maintenance apply the pending
// migrations of server/internal/db when they open it; backup and doctor
// never migrate. packs fetch opens no database: it writes a pack folder for
// seed (a server without internet).
//
//	qinqin [serve] [--addr :8080] [--data ./data]
//	qinqin seed    --data <dir> --packs <dir>[,<dir>...]
//	qinqin adduser --data <dir> --username <name> [--admin]
//	qinqin recover --data <dir> --username <name> [--enable] [--admin] [--reset-mfa]
//	qinqin backup  --out <file|-> [--data <dir>] [--only db,books,packs,audio]
//	qinqin backup-decrypt --key <key file> --in <backup> --out <file|->
//	qinqin doctor  [--data <dir>] [--packs <dirs>] [--json] [--quick] [--fix] [--remove-orphans]
//	qinqin secret  status|rotate|forget-unreadable [--data <dir>]
//	qinqin maintenance on|off|status [--data <dir>] [--message <text>] [--until <time> | --for <duration>]
//	qinqin packs   fetch <id> [--out <dir>] [--print-hashes]
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"qinqin/internal/backup"
	"qinqin/internal/config"
	"qinqin/internal/db"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/library/sources"
	"qinqin/internal/library/sources/aozora"
	"qinqin/internal/library/sources/graded"
	"qinqin/internal/library/sources/gutenberg"
	"qinqin/internal/library/sources/librivox"
	"qinqin/internal/secheaders"
	"qinqin/internal/webdist"
)

// errUsage marks a command invoked with missing or invalid arguments.
var errUsage = errors.New("usage error")

func main() {
	setPrivateUmask()
	if err := dropRoot(os.Getenv); err != nil {
		log.Fatalf("qinqin: %v", err)
	}
	backup.AppVersion = version // every backup manifest (personal, server, off-site) names the release that wrote it
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serveCmd(args)
	case helperLauncherArg:
		err = helperLauncherCmd(args)
	case "seed":
		err = seedCmd(args, os.Stdout)
	case "adduser":
		err = adduserCmd(args, os.Stdin, os.Stderr)
	case "recover":
		err = recoverCmd(args, os.Stdin, os.Stderr)
	case "backup":
		err = backupCmd(args, os.Stdout, os.Stderr)
	case "backup-decrypt":
		err = backupDecryptCmd(args, os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	case "doctor":
		var code int
		code, err = doctorCmd(args, os.Stdout, os.Stderr)
		if err != nil && !errors.Is(err, flag.ErrHelp) {
			log.Print(err)
		}
		if err != nil && code == 0 {
			code = 1
		}
		if errors.Is(err, flag.ErrHelp) {
			code = 0
		}
		os.Exit(code)
	case "secret":
		err = secretCmd(args, os.Stdout, os.Stderr, os.Getenv)
	case "maintenance":
		err = maintenanceCmd(args, os.Stdout, os.Stderr, os.Getenv, time.Now)
	case "packs":
		err = packsCmd(args, os.Stdout, os.Stderr)
	default:
		err = fmt.Errorf("%w: unknown command %q (want serve, seed, adduser, recover, backup, backup-decrypt, doctor, secret, maintenance or packs)", errUsage, cmd)
	}
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
}

// registerLanguages registers the compile-time language packs: the zh
// pack normalizes pinyin readings and derives their bopomofo forms, the
// ja pack folds kana readings and derives their romaji. Every command
// that writes or searches entries needs them registered first.
func registerLanguages() {
	lang.Register(lang.Zh{})
	lang.Register(lang.Ja{})
}

// lemmaWatchEvery is how often serve checks for rule tables another
// process changed (lemmapack.Watch); tests shorten it.
var lemmaWatchEvery = 30 * time.Second

// defaultData is the --data default of every command: $QINQIN_DATA
// (set by the compose stack) or ./data.
func defaultData() string {
	if d := os.Getenv("QINQIN_DATA"); d != "" {
		return d
	}
	return "./data"
}

// openData creates the data directory if needed and opens (migrating)
// the SQLite database inside it, with the durable serving settings.
func openData(dataDir string) (*sql.DB, error) {
	return openDataWith(dataDir, db.Open)
}

// openDataForSeed is openData for bulk seeding: same directory handling,
// but synchronous=NORMAL (see db.OpenForSeed).
func openDataForSeed(dataDir string) (*sql.DB, error) {
	return openDataWith(dataDir, db.OpenForSeed)
}

func openDataWith(dataDir string, open func(string) (*sql.DB, error)) (*sql.DB, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory %s: %w", dataDir, err)
	}
	if changed := tightenData(dataDir); len(changed) > 0 {
		log.Printf("data directory: removed group and other access from %d entries (#328)", len(changed))
	}
	return open(filepath.Join(dataDir, "qinqin.db"))
}

func serveCmd(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address for the HTTP server")
	data := fs.String("data", defaultData(), "data directory holding the SQLite database and packs (default $QINQIN_DATA or ./data)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// SIGINT or SIGTERM (docker stop) starts the graceful shutdown; once it
	// has started, a second signal kills the process at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()
	return serve(ctx, *data, func() (net.Listener, error) { return net.Listen("tcp", *addr) })
}

// The shutdown budget (#170): requests in flight get httpGrace to finish,
// then the background workers share backgroundGrace to stop. docker-compose.yml
// gives the container 30 s (stop_grace_period) for both.
const (
	httpGrace       = 10 * time.Second
	backgroundGrace = 10 * time.Second
)

// serve runs the server on the data directory until ctx ends, then shuts
// down in order: the HTTP server (requests in flight get httpGrace), the
// speech sidecars, the mail queue, the package builder, the API's background jobs (stage sweeper,
// staged pack imports, restores), the janitors, and last the database. Startup steps run
// under ctx, so a signal during the first-start auto-seed aborts it and serve
// returns without listening. The background workers run under their own
// context, cancelled only once the HTTP server has stopped, so requests that
// finish during the grace period can still queue mail and kick builds.
// listen is called once startup is done. A shutdown, however it went, returns
// nil; errors are startup failures and a failed listener.
func serve(ctx context.Context, data string, listen func() (net.Listener, error)) error {
	cfg, err := loadServeConfig(os.Getenv, log.Printf)
	if err != nil {
		return err
	}
	registerLanguages()
	sqlDB, err := openData(data)
	if err != nil {
		return err
	}
	closeDB := sync.OnceValue(sqlDB.Close)
	defer func() {
		if err := closeDB(); err != nil {
			log.Printf("close the database: %v", err)
		}
	}()
	// A startup step that failed because a signal ended ctx is a stop, not
	// a startup failure.
	stopped := func(err error) error {
		if ctx.Err() != nil {
			log.Printf("shutting down: stopped during startup (%v)", err)
			return nil
		}
		return err
	}

	in := &instance{cfg: cfg, data: data, db: sqlDB, roots: defaultPacks()}
	if err := in.firstStart(ctx); err != nil {
		return stopped(err)
	}

	// Background workers live until the HTTP server has stopped.
	bg, cancelBg := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelBg()
	in.bg, in.stopBg = bg, cancelBg
	in.startServices(ctx)
	in.detectOCR(ctx)
	in.detectSpeech(ctx)
	in.reconcileSpeech(ctx)
	in.installBundled(ctx)
	in.settleUpdates(ctx)
	if err := in.serveHTTP(ctx, listen); err != nil {
		return err
	}
	in.shutdown(closeDB)
	return nil
}

// loadServeConfig is serve's first step: the configuration, read once from
// the environment and checked (config.Load), before anything is opened. A
// value that stops the start returns its error.
func loadServeConfig(getenv func(string) string, logf func(string, ...any)) (config.Config, error) {
	cfg, err := config.Load(getenv, os.ReadFile)
	if err != nil {
		return config.Config{}, err
	}
	if n := cfg.CommonPasswords.Len(); n > 0 {
		logf("password policy: common-password list with %d entries", n)
	}
	// Maintenance mode (#340): QINQIN_MAINTENANCE=on starts the server
	// read-only whatever the database says.
	if cfg.Maintenance != nil {
		logf("maintenance: on (QINQIN_MAINTENANCE): writes are refused until it is removed and the server restarted")
	}
	return cfg, nil
}

// shutdownHooks are test seams of serve's shutdown: afterHTTP runs once the
// HTTP server stopped and before the workers are told to stop, afterJobs
// once every worker stopped and before the database closes.
var shutdownHooks struct {
	afterHTTP func(mailDone, pkgsDone <-chan struct{})
	afterJobs func(sqlDB *sql.DB)
}

// runHTTP serves srv on ln until ctx ends, then stops accepting and gives
// the requests in flight grace to finish; what still runs after that (a long
// download) is closed. An error is a failed listener or a forced close.
func runHTTP(ctx context.Context, srv *http.Server, ln net.Listener, grace time.Duration, logf func(string, ...any)) error {
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}
	logf("shutting down: no new connections; requests in flight get %s", grace)
	sctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		logf("http server: requests still running after %s; closing them", grace)
		_ = srv.Close() // the forced close; Serve's answer below says how it ended
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			logf("http server: %v", err)
		}
		return fmt.Errorf("http server: shutdown: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		logf("http server: %v", err)
	}
	logf("http server stopped")
	return nil
}

// waitStep waits until done is closed or the deadline passes, and logs
// which of the two it was for the named shutdown step.
func waitStep(name string, done <-chan struct{}, deadline time.Time, logf func(string, ...any)) {
	select {
	case <-done: // already stopped, even after the deadline
		logf("%s stopped", name)
		return
	default:
	}
	t := time.NewTimer(time.Until(deadline))
	defer t.Stop()
	select {
	case <-done:
		logf("%s stopped", name)
	case <-t.C:
		logf("%s did not stop before the shutdown deadline; exiting anyway", name)
	}
}

// instrumented wraps h in the metrics middleware when metrics are on; off,
// h is served as is (no cost).
func instrumented(instrument func(http.Handler) http.Handler, h http.Handler) http.Handler {
	if instrument == nil {
		return h
	}
	return instrument(h)
}

// serveMetrics serves the metrics listener in the background and returns
// the function that stops it (the main server has stopped by then; a scrape
// in flight gets a moment to finish).
func serveMetrics(srv *http.Server, ln net.Listener, withToken bool, logf func(string, ...any)) func() {
	auth := "no token (loopback only)"
	if withToken {
		auth = "bearer token required"
	}
	logf("metrics listening on %s (/metrics, %s)", ln.Addr(), auth)
	if metricsListening != nil {
		metricsListening(ln.Addr())
	}
	served := make(chan struct{})
	go func() {
		defer close(served)
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logf("metrics server: %v", err)
		}
	}()
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			srv.Close()
		}
		<-served
		logf("metrics server stopped")
	}
}

// newHTTPServer is the HTTP server of serve (#170): a client gets 10 s to
// send its request headers and an idle keep-alive connection is closed after
// 125 s (longer than Caddy's 2-minute upstream keep-alive, so the proxy
// closes first), so slow-header connections cannot pile up. There is deliberately no
// ReadTimeout or WriteTimeout: uploads, package downloads and the streamed
// full event list set their own deadlines (api stream_deadline.go).
func newHTTPServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       125 * time.Second,
	}
}

// version is sent in the User-Agent of requests to the text sources and
// reported by GET /api/version to signed-in users; set it at build time with -ldflags "-X
// main.version=1.2.3" (see commit and buildDate in buildinfo.go).
var version = "dev"

// librarySources builds the text sources: the graded readers (embedded, first: the Sources page opens on the first
// source of the workspace language), the public-domain sources and the LibriVox audiobooks shelf (whose recordings
// are fetched into the same cache), which share one
// HTTP client (rate limits and cache under <data>/cache/sources).
// Gutenberg's Chinese titles are indexed by pinyin from the lexicon in
// sqlDB.
func librarySources(dataDir string, sqlDB *sql.DB) []sources.Source {
	c := sources.NewHTTPClient(filepath.Join(dataDir, "cache", "sources"),
		"qinqin/"+version+" (+https://github.com/Elaktrato/qinqin)")
	return []sources.Source{graded.Source{}, aozora.New(c), gutenberg.New(c, lexiconPinyin(lexicon.Store{DB: sqlDB})), librivox.New(c)}
}

// lexiconPinyin converts text to toneless pinyin through the lexicon; a
// failed lookup converts to "" (the work stays searchable as written).
func lexiconPinyin(st lexicon.Store) sources.Phonetics {
	return func(ctx context.Context, text string) string {
		p, err := st.Pinyin(ctx, text)
		if err != nil {
			return ""
		}
		return p
	}
}

// rootHandler mounts the API on /api/, /hanzi/, /fonts/ and /healthz and the web frontend on
// everything else. The SPA handler must never shadow the API, and the API's
// own mux stays the sole owner of its routes. Every response carries the
// browser security headers (#326, docs/contracts/headers/): the web app's
// content security policy, which names the hashes of the inline scripts of
// the build's index.html (SvelteKit's bootstrap), or the API's.
func rootHandler(web fs.FS, apiHandler http.Handler, cfg secheaders.Config) http.Handler {
	hashes, err := webdist.InlineScriptHashes(web)
	if err != nil {
		// The policy then allows no inline script: the page stays blank
		// rather than open.
		log.Printf("%v; the web app's inline scripts are not allowed", err)
	}
	api := secheaders.API(apiHandler)
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/healthz", api)
	// Stroke files come from the installed strokes pack (same URL as the
	// static files of v0.3, so old shells and the worker keep working).
	mux.Handle("/hanzi/", api)
	// Font pack slices (#97) come from <data>/fonts through the API.
	mux.Handle("/fonts/", api)
	// The trailing-slash form would otherwise fall through to the SPA and
	// answer 200 HTML to a health probe.
	mux.Handle("/healthz/{$}", secheaders.API(http.RedirectHandler("/healthz", http.StatusPermanentRedirect)))
	mux.Handle("/", secheaders.App(hashes, webdist.Handler(web)))
	return secheaders.Every(cfg, mux)
}

// headerConfig is what the browser headers depend on: HSTS when the
// public address (QINQIN_PUBLIC_URL, as config.Load read it) is https
// (owner decision, 2026-11-27).
func headerConfig(publicURL string) secheaders.Config {
	return secheaders.Config{HSTS: secheaders.HSTSFromPublicURL(publicURL)}
}
