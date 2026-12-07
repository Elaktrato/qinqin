package main

import (
	"context"
	"database/sql"
	"log"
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
	"qinqin/internal/journal"
	"qinqin/internal/lemmapack"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/notify"
	"qinqin/internal/offsite"
	"qinqin/internal/packs"
	"qinqin/internal/permissions"
	"qinqin/internal/reminders"
	"qinqin/internal/update"
)

// instance is what serve's wiring steps build and the later steps use (#420).
type instance struct {
	cfg   config.Config
	data  string
	roots []string // the seed roots ($QINQIN_PACKS or plugins/data and its siblings), read once
	db    *sql.DB
	// bg is the background workers' context: cancelled only once the HTTP
	// server has stopped.
	bg context.Context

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
	pkgs     *datapkg.Builder
	pkgsDone <-chan struct{} // closed once the package builder stopped
	build    api.Build
	updates  update.ProviderConfig
}

// runJanitor runs fn as one of the janitors.
func (in *instance) runJanitor(fn func()) {
	in.janitors.Add(1)
	go func() {
		defer in.janitors.Done()
		fn()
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
	in.mail = newMailService(sqlDB, sec, cfg.SMTPAllowPrivate, log.Printf)
	aiSvc, mailSvc := in.ai, in.mail
	in.runJanitor(func() { aiJanitor(bg, aiSvc, 15*time.Minute, log.Printf) })
	rotateSecrets(ctx, sqlDB, sec, mailSvc, log.Printf)
	in.mailDone = make(chan struct{})
	go func() {
		mailSvc.Run(bg)
		close(in.mailDone)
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

// installBundled installs what the bundled packs bring and starts the
// package builder.
func (in *instance) installBundled(ctx context.Context) {
	sqlDB, data := in.db, in.data
	// First start: install the bundled packs (not the demos) when nothing is
	// installed yet; synchronous, before the listener. A failure is logged and
	// the server starts anyway (the next start retries; `qinqin seed` works).
	// A signal aborts it: each pack is one transaction and the done marker is
	// set only after the whole seed, so the next start seeds again.
	if err := autoSeed(ctx, sqlDB, data, in.roots, in.cfg.AutoSeed, log.Printf); err != nil {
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
	}
}
