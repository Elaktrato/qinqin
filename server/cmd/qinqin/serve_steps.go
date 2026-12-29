package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/announcements"
	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/config"
	"qinqin/internal/datapkg"
	"qinqin/internal/inactivity"
	"qinqin/internal/journal"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lemmapack"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/netguard"
	"qinqin/internal/notify"
	"qinqin/internal/offsite"
	"qinqin/internal/packs"
	"qinqin/internal/periodic"
	"qinqin/internal/permissions"
	"qinqin/internal/reminders"
	"qinqin/internal/speech"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speechpack"
	"qinqin/internal/update"
	"qinqin/internal/webdist"
)

// instance is what serve's wiring steps build and the later steps use (#420).
type instance struct {
	cfg   config.Config
	data  string
	roots []string // the seed roots ($QINQIN_PACKS or plugins/data and its siblings), read once
	db    *sql.DB
	// bg is the background workers' context: cancelled (stopBg) only once
	// the HTTP server has stopped.
	bg     context.Context
	stopBg context.CancelFunc

	// janitors are the workers that stop with bg; serve waits for them
	// before it closes the database.
	janitors sync.WaitGroup

	ai       *ai.Service
	mail     *mail.Service
	mailDone chan struct{} // closed once the mail queue stopped
	maint    *maintenance.Switch
	offsite  *offsite.Runner
	tokens   auth.TokenPolicy
	tess     *journal.Tesseract
	speech   *engine.Manager // the natural voice's sidecars; nothing runs until a request
	// speechCache is the natural voice's one clip cache (reconcileSpeech).
	speechCache *speech.Cache
	pkgs        *datapkg.Builder
	pkgsDone    <-chan struct{} // closed once the package builder stopped
	build       api.Build
	updates     update.ProviderConfig
	apiJobs     api.Jobs // the API's background jobs (stage sweeper, staged imports, restores)
}

// runJanitor runs fn as one of the janitors. A panic that escapes fn (the
// periodic jobs already recover each pass) stops that janitor with a log
// line, not the server.
func (in *instance) runJanitor(fn func()) {
	in.janitors.Add(1)
	go func() {
		defer in.janitors.Done()
		periodic.Recover("janitor", log.Printf, fn)
	}()
}

// firstStart runs before anything else uses the database. A fresh instance
// gets its admin here (unless switched off), before the port opens, so first
// registration never decides who is admin; an invalid bootstrap name or
// password is the error that stops the start. Then the pack warnings: the
// Sources page shows the stored terms (say when seed is due), and data
// packages carry each pack's licence files (say which packs lack them).
func (in *instance) firstStart(ctx context.Context) error {
	if err := bootstrapFirstAdmin(ctx, in.db, in.cfg.Bootstrap, in.cfg.CommonPasswords, log.Printf); err != nil {
		return err
	}
	warnStalePackTerms(ctx, in.db, in.roots, log.Printf)
	warnMissingPackTexts(ctx, in.db, log.Printf)
	return nil
}

// startServices builds the services the API uses and starts the background
// workers: AI (and its call janitor), mail (rotated to a new QINQIN_SECRET,
// its queue running), the session janitor, the reminders, the inbox pushes
// and the announcement mails (paused by maintenance), the off-site backup
// runner, the token lifetimes, the rule-table watch, the orphan sweeps and
// the journal photo janitor. Start-up work runs under ctx; the workers under
// in.bg.
func (in *instance) startServices(ctx context.Context) {
	cfg, sqlDB, bg, sec := in.cfg, in.db, in.bg, in.cfg.Secrets
	in.ai = newAIService(sqlDB, cfg.AI, sec, log.Printf)
	in.mail = newMailService(sqlDB, sec, cfg.SMTPAllowPrivate, cfg.PublicURL, log.Printf)
	aiSvc, mailSvc := in.ai, in.mail
	in.runJanitor(func() { aiJanitor(bg, aiSvc, 15*time.Minute, log.Printf) })
	rotateSecrets(ctx, sqlDB, sec, mailSvc, log.Printf)
	in.mailDone = make(chan struct{})
	go func() {
		defer close(in.mailDone)
		periodic.Recover("mail queue", log.Printf, func() { mailSvc.Run(bg) })
	}()
	in.runJanitor(func() { auth.RunJanitor(bg, sqlDB, time.Hour, log.Printf) })
	// Study reminders by email and web push (#138, #139): one pass every few
	// minutes, only for accounts that opted in; it stops with bg.
	pushProvider := &reminders.PushProvider{DB: sqlDB, Cur: sec.Current, Prev: sec.Previous, Subject: cfg.VAPIDSubject}
	// Maintenance (#340) pauses the reminders and the package builds.
	in.maint = &maintenance.Switch{DB: sqlDB, Forced: cfg.Maintenance}
	maint := in.maint
	reminderJob := &reminders.Scheduler{DB: sqlDB, Mail: mailSvc, PublicURL: mailSvc.PublicURL, Push: pushProvider.SenderFor, Seal: sec.Current, Prev: sec.Previous, Logf: log.Printf,
		Paused: maint.Active}
	in.runJanitor(func() { reminderJob.Run(bg) })
	// The inbox's held pushes (#365): sent once a person's quiet hours end;
	// and the push for a group challenge's new phase (#364 part 2), for people
	// whose groups allow `social`.
	inboxPush := &notify.Pusher{DB: sqlDB, Push: pushProvider.SenderFor, Logf: log.Printf, Paused: maint.Active,
		Social: func(ctx context.Context, userID int64) (bool, error) {
			d, err := permissions.AllowedUser(ctx, sqlDB, userID, permissions.Social)
			return d.Allowed, err
		}}
	in.runJanitor(func() { inboxPush.Run(bg) })
	// Announcements sent by email (#320): one mail per recipient after the
	// start, paced by the mail service's hourly cap; it stops with bg.
	// Maintenance (#340) pauses it like the reminders.
	announcementMail := &announcements.Mailer{DB: sqlDB, Mail: mailSvc, PublicURL: mailSvc.PublicURL, Logf: log.Printf, Paused: maint.Active}
	in.runJanitor(func() { announcementMail.Run(bg) })
	in.offsite = newOffsiteRunner(ctx, sqlDB, in.data, sec, mailSvc, cfg.Backup, log.Printf)
	// After every start-up rotation: values no secret opens (#328).
	warnUnreadableSecrets(ctx, sqlDB, sec, log.Printf)
	// Personal access token lifetime; a lowered maximum applies to older tokens.
	in.tokens = tokenPolicy(cfg.Tokens, log.Printf)
	clampTokens(ctx, sqlDB, in.tokens, log.Printf)
	// Rule tables changed by another process (`qinqin seed` while serving)
	// take effect within half a minute (#176).
	in.runJanitor(func() { lemmapack.Watch(bg, sqlDB, lemmaWatchEvery, nil) })
	// So do form index packs (#716): the languages with one are served.
	in.runJanitor(func() { lemmaforms.Watch(bg, sqlDB, lemmaWatchEvery) })
	// Files of users that no longer exist (a deletion whose file removal failed).
	if n, err := auth.SweepOrphanUserDirs(ctx, sqlDB, in.data); err != nil {
		log.Printf("startup sweep of orphan user directories: %v", err)
	} else if n > 0 {
		log.Printf("startup sweep: removed %d orphan user director%s", n, map[bool]string{true: "y", false: "ies"}[n == 1])
	}
	// Interrupted restores and server backups leave staged files behind.
	api.CleanBackupTemp(in.data)
	var limiter *ai.Limiter
	if aiSvc != nil {
		limiter = aiSvc.Limiter
	}
	in.runJanitor(func() {
		journal.RunJanitor(bg, journal.Photos{DB: sqlDB, Dir: filepath.Join(in.data, "journal")}, limiter, 15*time.Minute, log.Printf)
	})
}

// detectOCR finds the offline OCR binary (QINQIN_TESSERACT, with the
// operator's TESSDATA_PREFIX) and logs what it found.
func (in *instance) detectOCR(ctx context.Context) {
	in.tess = journal.DetectTesseract(ctx, in.cfg.Tesseract.Path, in.cfg.Tesseract.DataPrefix)
	if in.tess.Available() {
		log.Printf("offline OCR: tesseract 5.x, languages: %s", strings.Join(in.tess.Languages(), ", "))
	} else {
		log.Printf("offline OCR: not available (tesseract not found)")
	}
}

// detectSpeech finds the speech engine (QINQIN_SPEECH_ENGINE) and makes
// the manager of its sidecars, which starts nothing until a learner asks
// for a clip. A missing or unusable engine only hides the natural voice.
func (in *instance) detectSpeech(ctx context.Context) {
	sp := in.cfg.Speech
	for _, w := range sp.Warnings {
		log.Print(w)
	}
	st := engine.Detect(ctx, sp.Engine, sp.ORTDylib)
	if st.Available {
		log.Printf("speech: engine protocol %d, ONNX Runtime %s", st.Protocol, st.ORTVersion)
	} else {
		log.Printf("speech: natural voice not available: %s", st.Reason)
	}
	in.speech = engine.NewManager(st, engine.Options{Path: sp.Engine, ORTDylib: sp.ORTDylib, Threads: sp.Threads, Idle: sp.Idle, Logf: log.Printf})
}

// reconcileSpeech checks the natural voice's files at start, before the
// listener: a speech pack whose files are missing (a restored backup leaves
// packs/speech/ out) is marked "Files missing: reinstall", and is never
// fetched on its own; a clip file without a row and a row without its file
// (speech-cache/ is not backed up either) are removed. It makes the one clip
// cache (QINQIN_SPEECH_CACHE_MB, decimal MB) that the API's speech routes
// fill and Server admin → Speech reports and empties. A failure is logged;
// the server starts anyway.
func (in *instance) reconcileSpeech(ctx context.Context) {
	in.speechCache = speech.NewCache(in.db, in.data, int64(in.cfg.Speech.CacheMB)*1_000_000)
	marked, err := speechpack.Reconcile(ctx, in.db, packs.SpeechStore(in.data))
	if err != nil {
		log.Printf("speech: check the speech packs: %v", err)
	}
	for _, id := range marked {
		log.Printf("speech: pack %s: files missing; reinstall it from Server admin → Packs → Available to install", id)
	}
	files, rows, err := in.speechCache.Reconcile(ctx)
	if err != nil {
		log.Printf("speech: check the clip cache: %v", err)
	}
	if files > 0 || rows > 0 {
		log.Printf("speech: clip cache: %d stray files removed, %d rows without a file dropped", files, rows)
	}
}

// installBundled installs what the bundled packs bring and starts the
// package builder.
func (in *instance) installBundled(ctx context.Context) {
	sqlDB, data := in.db, in.data
	// First start: install the bundled packs (not the demos) when nothing is
	// installed yet; synchronous, before the listener. A failure is logged and
	// the server starts anyway (the next start retries; `qinqin seed` works).
	// A signal aborts it: each pack is one transaction and the done marker is
	// set only after the whole seed, so the next start seeds again.
	if err := autoSeed(ctx, sqlDB, data, in.roots, autoSeedConfig{On: in.cfg.AutoSeed, Choice: in.cfg.SeedChoice, Chosen: in.cfg.SeedChosen}, log.Printf); err != nil {
		log.Printf("%v", err)
	}

	// Stroke data: install the bundled strokes pack when none is installed
	// (v0.3 shipped it in the web build); a failure only loses strokes.
	if err := autoInstallStrokes(ctx, sqlDB, in.roots, log.Printf); err != nil {
		log.Printf("%v", err)
	}

	// The Latin reading fonts (#234): installed when absent, so an upgraded
	// server offers them without a re-seed; an uninstall is respected.
	if err := autoInstallReadingFonts(ctx, sqlDB, filepath.Join(data, "fonts"), in.roots, log.Printf); err != nil {
		log.Printf("%v", err)
	}

	// Data packages: one builder goroutine; the startup reconcile builds what
	// is missing or stale in the background (the catalogue says building).
	// Lemmatizer rule tables first: sync the bundled lemma-rules packs (a
	// changed one kicks its package), then load every installed table over
	// the built-in ones (#176). The sync runs before the builder does: an
	// import commits its rows and its licence texts in two transactions, and
	// a build between them would publish a revision without the texts.
	in.pkgs, in.pkgsDone = startPackages(in.bg, sqlDB, data, log.Printf, func(b *datapkg.Builder) {
		b.SetPause(in.maint.Active, 30*time.Second)
		loadLemmaTables(ctx, sqlDB, in.roots, log.Printf, packs.WithOnChange(b.PackChanged))
	})
}

// settleUpdates prepares the updates applied from Settings (#153, #155): the
// deployment provider comes from the configuration (manual unless set; never
// the Docker socket), and an update asked for before this start is settled
// against the version that runs now.
func (in *instance) settleUpdates(ctx context.Context) {
	in.build = buildInfo()
	in.updates = update.NewProviderConfig(in.cfg.Update.Provider, os.ReadFile, in.data)
	log.Print(in.updates.LogLine())
	if err := update.SettleAttempts(ctx, in.db, in.build.Version, time.Now()); err != nil {
		log.Printf("update: settle the update log: %v", err)
	} else if err := update.SettleMaintenance(ctx, in.db, in.maint); err != nil {
		// #380: the new version runs, so the maintenance its update
		// switched on ends (a failed update keeps it on).
		log.Printf("update: settle maintenance after an update: %v", err)
	}
}

// serveHTTP serves the API and the web app until ctx ends: the metrics
// listener first (when configured; a failure to open it stops the start),
// then the main listener. A start stopped by a signal before listening
// returns nil without listening; a failed listener stops the background
// workers and returns its error.
func (in *instance) serveHTTP(ctx context.Context, listen func() (net.Listener, error)) error {
	cfg := in.cfg
	// Browser security headers (#326): HSTS when the public address is https.
	headerCfg := headerConfig(cfg.PublicURL)
	if headerCfg.HSTS {
		log.Printf("headers: Strict-Transport-Security on (QINQIN_PUBLIC_URL is https)")
	}
	var metricsLn net.Listener
	if cfg.Metrics.On() && ctx.Err() == nil {
		var err error
		if metricsLn, err = net.Listen("tcp", cfg.Metrics.Addr); err != nil {
			log.Printf("metrics listen: %v", err)
			in.stopWorkers()
			return fmt.Errorf("QINQIN_METRICS_ADDR: %w", err)
		}
		defer metricsLn.Close()
	}
	if ctx.Err() != nil {
		log.Printf("shutting down: stopped during startup, before listening")
		return nil
	}
	ln, err := listen()
	if err != nil {
		log.Printf("listen: %v", err)
		in.stopWorkers()
		return err
	}
	log.Printf("qinqin listening on %s (data: %s)", ln.Addr(), in.data)
	var instrument func(http.Handler) http.Handler
	var stopMetrics func()
	if metricsLn != nil {
		reg := newMetricsRegistry(in.db, in.data, in.mail)
		instrument = reg.Instrument
		msrv := newMetricsServer(reg.Handler(cfg.Metrics.Token))
		stopMetrics = serveMetrics(msrv, metricsLn, cfg.Metrics.Token != "", log.Printf)
	}
	handler := api.New(in.db, in.data, librarySources(in.data, in.db), in.apiOptions()...)
	// Scheduled off-site backups (#233): checked every minute once the
	// API has given the runner its backup slot; they stop with bg.
	in.runJanitor(func() { in.offsite.Run(in.bg, time.Minute) })
	srv := newHTTPServer(instrumented(instrument, rootHandler(webdist.Dist, handler, headerCfg)))
	if err := runHTTP(ctx, srv, ln, httpGrace, log.Printf); err != nil {
		log.Printf("%v", err)
	}
	if stopMetrics != nil {
		stopMetrics()
	}
	return nil
}

// stopWorkers stops the background workers after a failed start and waits
// for the mail queue and the package builder.
func (in *instance) stopWorkers() {
	in.stopBg()
	<-in.mailDone
	<-in.pkgsDone
}

// apiOptions are the API's services and settings, as the steps before built
// them.
func (in *instance) apiOptions() []api.Option {
	cfg := in.cfg
	// One seeder serves Setup's first-start choice and Packs → Languages.
	seeder := &firstSeeder{db: in.db, dataDir: in.data, roots: in.roots, on: cfg.AutoSeed, chosen: cfg.SeedChosen, onChange: in.pkgs.PackChanged, rebuild: in.pkgs.KickReconcile}
	opts := []api.Option{
		api.WithAI(in.ai),
		api.WithMail(in.mail),
		api.WithPush(cfg.VAPIDSubject, netguard.GuardPolicy{}),
		api.WithImportPolicy(importPolicy(cfg.ImportAllowPrivate, log.Printf)),
		api.WithSecrets(cfg.Secrets.Current, cfg.Secrets.Previous),
		api.WithTokenPolicy(in.tokens),
		api.WithOCR(in.tess),
		api.WithStageSweeper(in.bg, 5*time.Minute),
		api.WithOIDCPolicy(oidcPolicy(cfg.OIDCAllowPrivate, log.Printf)),
		api.WithInactivity(inactivity.DefaultEvery),
		api.WithCourseWarmUp(),
		api.WithHealthRefresh(time.Hour),
		api.WithBackgroundGroup(&in.apiJobs),
		api.WithTrustedProxies(cfg.TrustedProxies),
		api.WithExtensionOrigins(cfg.ExtensionOrigins),
		api.WithAppOrigins(cfg.AppOrigins),
		api.WithPublicURL(cfg.PublicURL),
		api.WithCommonPasswords(cfg.CommonPasswords),
		api.WithPackages(in.pkgs),
		api.WithPackRoots(in.roots),
		api.WithBuild(in.build),
		api.WithUpdateChecker(update.NewChecker(update.Config{Token: cfg.Update.Token})),
		api.WithUpdateProvider(update.NewProvider(in.updates), update.ParseImage(cfg.Update.Image)),
		api.WithReseeder(&bundledReseeder{db: in.db, dataDir: in.data, roots: in.roots, onChange: in.pkgs.PackChanged, rebuild: in.pkgs.KickReconcile}),
		api.WithFirstSeeder(seeder),
		api.WithLanguagePacks(seeder),
		api.WithOffsite(in.offsite),
		api.WithMaintenance(cfg.Maintenance),
		api.WithDoctorSettings(cfg.Doctor),
		// Available to install (QINQIN_PACK_FETCH) and Server admin → Speech.
		api.WithPackFetch(cfg.Speech.PackFetch),
	}
	// The natural voice's one clip cache (reconcileSpeech made it): the
	// speech routes fill it, Server admin → Speech reports and empties it.
	if in.speechCache != nil {
		opts = append(opts, api.WithSpeechCache(in.speechCache))
	}
	if in.speech != nil {
		opts = append(opts, api.WithSpeechEngine(in.speech))
	}
	return opts
}

// shutdown stops what runs once the HTTP server has stopped, in order: the
// speech sidecars (killed), the mail queue, the package builder, the API's
// background jobs, the janitors (sharing backgroundGrace), and last the
// database (closeDB).
func (in *instance) shutdown(closeDB func() error) {
	if shutdownHooks.afterHTTP != nil {
		shutdownHooks.afterHTTP(in.mailDone, in.pkgsDone)
	}

	in.stopBg()
	deadline := time.Now().Add(backgroundGrace)
	speechCtx, cancelSpeech := context.WithDeadline(context.Background(), deadline)
	if err := in.speech.Shutdown(speechCtx); err != nil {
		log.Printf("speech engine did not stop before the shutdown deadline; exiting anyway")
	} else {
		log.Printf("speech engine stopped")
	}
	cancelSpeech()
	waitStep("mail queue", in.mailDone, deadline, log.Printf)
	if n := in.mail.Pending(); n > 0 {
		log.Printf("mail: %d queued mail(s) not sent", n)
	}
	waitStep("package builder", in.pkgsDone, deadline, log.Printf)
	jobsDone := make(chan struct{})
	go func() {
		in.apiJobs.Wait()
		close(jobsDone)
	}()
	waitStep("background jobs", jobsDone, deadline, log.Printf)
	janitorsDone := make(chan struct{})
	go func() {
		in.janitors.Wait()
		close(janitorsDone)
	}()
	waitStep("janitors", janitorsDone, deadline, log.Printf)
	if shutdownHooks.afterJobs != nil {
		shutdownHooks.afterJobs(in.db)
	}
	if err := closeDB(); err != nil {
		log.Printf("close database: %v", err)
	}
	log.Printf("shutdown complete")
}
