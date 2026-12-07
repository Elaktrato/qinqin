package main

import (
	"context"
	"database/sql"
	"log"
	"path/filepath"
	"sync"
	"time"

	"qinqin/internal/ai"
	"qinqin/internal/announcements"
	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/config"
	"qinqin/internal/journal"
	"qinqin/internal/lemmapack"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/notify"
	"qinqin/internal/offsite"
	"qinqin/internal/permissions"
	"qinqin/internal/reminders"
)

// instance is what serve's wiring steps build and the later steps use (#420).
type instance struct {
	cfg  config.Config
	data string
	db   *sql.DB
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
}

// runJanitor runs fn as one of the janitors.
func (in *instance) runJanitor(fn func()) {
	in.janitors.Add(1)
	go func() {
		defer in.janitors.Done()
		fn()
	}()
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
