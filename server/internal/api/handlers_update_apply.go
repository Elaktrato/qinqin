package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/model"
	"qinqin/internal/offsite"
	"qinqin/internal/periodic"
	"qinqin/internal/randx"
	"qinqin/internal/update"
)

// Applying an update through a deployment provider (#153, #155,
// docs/contracts/updates/). The provider is configured in the environment
// (WithUpdateProvider); nothing here ever returns its URL or token.

// BackupMaxAge is how old the newest server backup may be for the backup
// gate of an update.
const BackupMaxAge = time.Hour

// providerAnswerWait is how long the apply waits for the provider's answer
// before it counts the request as sent (Watchtower answers only after the
// pull, and stops this container on the way).
const providerAnswerWait = 10 * time.Second

// Reasons an update cannot be applied now (update_unavailable's reason,
// and the blocked field of GET /api/admin/update/apply).
const (
	blockNoProvider    = "no_provider"
	blockMisconfigured = "provider_misconfigured"
	blockCheckDisabled = "check_disabled"
	blockNoUpdate      = "no_update"
	blockTarget        = "target_changed"
	blockPinned        = "image_pinned"
	blockRunning       = "update_running"
)

// Reseeder reimports bundled packs that an image update changed (the
// one-click "run seed" after an update). cmd/qinqin implements it over the
// seed roots; nil: no seed roots, nothing is reported.
type Reseeder interface {
	// Due lists the ids of installed bundled packs whose stored copy differs
	// from the image's (version, licence terms or missing licence texts).
	Due(ctx context.Context) ([]string, error)
	// Run reimports the due packs and returns how many it imported.
	Run(ctx context.Context) (int, error)
}

// BackupClock reports when the newest server backup that holds the
// database was made (zero: none known). The default reads the audit log;
// off-site backups (#233) can add their own.
type BackupClock func(ctx context.Context) (time.Time, error)

// WithUpdateProvider sets the deployment provider and the image the
// container runs (QINQIN_IMAGE).
func WithUpdateProvider(p *update.Provider, image update.Image) Option {
	return func(s *server) { s.adminArea.apply.provider, s.adminArea.apply.image = p, image }
}

// WithReseeder sets the reseeder of the update page.
func WithReseeder(r Reseeder) Option { return func(s *server) { s.adminArea.apply.reseeder = r } }

// WithBackupClock replaces how the backup gate learns the newest backup.
func WithBackupClock(c BackupClock) Option { return func(s *server) { s.adminArea.apply.backups = c } }

// applyState is the update flow's part of the server.
type applyState struct {
	provider *update.Provider // nil: manual
	image    update.Image
	reseeder Reseeder
	backups  BackupClock

	mu       sync.Mutex
	applying bool // a provider call is under way in this process
	seeding  bool
	seedAt   time.Time
	seedErr  bool
	seedN    int
}

func (s *adminAPI) providerConfig() update.ProviderConfig {
	if s.apply.provider == nil {
		return update.ProviderConfig{Kind: update.KindManual}
	}
	return s.apply.provider.Config()
}

func (s *adminAPI) backupClock() BackupClock {
	if s.apply.backups != nil {
		return s.apply.backups
	}
	db := s.db
	// The newer of a downloaded server backup and a successful off-site
	// backup (#233): both hold the database.
	return func(ctx context.Context) (time.Time, error) {
		at, err := update.LastServerBackup(ctx, db)
		if err != nil {
			return at, err
		}
		off, err := offsite.LastSuccess(ctx, db)
		if err != nil {
			return at, err
		}
		if off.After(at) {
			at = off
		}
		return at, nil
	}
}

type backupView struct {
	LastAt        *string `json:"lastAt"`
	AgeSeconds    *int64  `json:"ageSeconds"`
	Fresh         bool    `json:"fresh"`
	MaxAgeSeconds int64   `json:"maxAgeSeconds"`
}

func (s *adminAPI) backupGate(ctx context.Context, now time.Time) (backupView, time.Time, error) {
	v := backupView{MaxAgeSeconds: int64(BackupMaxAge.Seconds())}
	at, err := s.backupClock()(ctx)
	if err != nil || at.IsZero() {
		return v, time.Time{}, err
	}
	stamp := at.UTC().Format(time.RFC3339)
	age := int64(now.Sub(at).Seconds())
	if age < 0 {
		age = 0
	}
	v.LastAt, v.AgeSeconds = &stamp, &age
	v.Fresh = now.Sub(at) <= BackupMaxAge
	return v, at, nil
}

type targetView struct {
	Version string `json:"version"`
	Tag     string `json:"tag"`
}

type seedView struct {
	Available bool     `json:"available"`
	Due       []string `json:"due"`
	Running   bool     `json:"running"`
	LastRunAt *string  `json:"lastRunAt"`
	LastCount int      `json:"lastCount"`
	Failed    bool     `json:"failed"`
}

type applyView struct {
	Provider    update.ProviderStatus `json:"provider"`
	Image       update.Image          `json:"image"`
	Installed   string                `json:"installed"`
	Target      *targetView           `json:"target"`
	Blocked     string                `json:"blocked"`
	Backup      backupView            `json:"backup"`
	Running     *update.Attempt       `json:"running"`
	Agent       *update.AgentStatus   `json:"agent"`
	Attempts    []update.Attempt      `json:"attempts"`
	Seed        seedView              `json:"seed"`
	WaitSeconds int64                 `json:"waitSeconds"`
}

// applyTarget is the release an update would install, from the cached
// release check (never a new request to GitHub), and why it cannot be
// applied now ("" when it can).
func (s *adminAPI) applyTarget(r *http.Request) (*targetView, string, error) {
	cfg := s.providerConfig()
	switch {
	case cfg.Kind == update.KindManual && cfg.Problem == "":
		return s.cachedTarget(r, blockNoProvider)
	case !cfg.Configured():
		return s.cachedTarget(r, blockMisconfigured)
	}
	t, blocked, err := s.cachedTarget(r, "")
	if err != nil || blocked != "" {
		return t, blocked, err
	}
	if cfg.Kind != update.KindAgent && s.apply.image.Pinning != update.PinMoving && s.apply.image.Pinning != update.PinUnknown {
		return t, blockPinned, nil
	}
	return t, "", nil
}

func (s *adminAPI) cachedTarget(r *http.Request, blocked string) (*targetView, string, error) {
	set, err := update.LoadSettings(r.Context(), s.db)
	if err != nil {
		return nil, "", err
	}
	if !set.Enabled || s.updates == nil {
		return nil, firstNonEmpty(blocked, blockCheckDisabled), nil
	}
	res := s.updates.Last(set.Prereleases)
	if res.Latest == nil || update.Relation(s.buildVersion(), res.Latest.Version) != update.RelAvailable {
		return nil, firstNonEmpty(blocked, blockNoUpdate), nil
	}
	return &targetView{Version: res.Latest.Version, Tag: res.Latest.Tag}, blocked, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// The routes below answer an anonymous caller 401 and a signed-in
// non-admin 403 (access admin-signed-in, like the storage routes, whose
// check they share), never an access token.

// handleGetUpdateApply serves GET /api/admin/update/apply: the state of applying a server update
// from the admin screen: the update provider, the installed and target versions, what blocks it,
// the backup taken first, the running and past attempts (never cached).
func (s *adminAPI) handleGetUpdateApply(w http.ResponseWriter, r *http.Request) {
	v, err := s.applyAnswer(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

func (s *adminAPI) applyAnswer(r *http.Request) (applyView, error) {
	ctx := r.Context()
	now := s.now()
	if err := s.settleUpdates(ctx, now); err != nil {
		return applyView{}, err
	}
	cfg := s.providerConfig()
	v := applyView{Provider: cfg.Status(), Image: s.apply.image, Installed: s.buildVersion(), WaitSeconds: int64(update.WaitLimit.Seconds())}
	var err error
	if v.Target, v.Blocked, err = s.applyTarget(r); err != nil {
		return applyView{}, err
	}
	if v.Backup, _, err = s.backupGate(ctx, now); err != nil {
		return applyView{}, err
	}
	if v.Running, err = update.RunningAttempt(ctx, s.db, now); err != nil {
		return applyView{}, err
	}
	if v.Running != nil && v.Blocked == "" {
		v.Blocked = blockRunning
	}
	if v.Attempts, err = update.ListAttempts(ctx, s.db, 10); err != nil {
		return applyView{}, err
	}
	if cfg.Kind == update.KindAgent && len(v.Attempts) > 0 {
		if st, ok := update.ReadAgentStatus(cfg.AgentDir()); ok && st.Nonce == v.Attempts[0].Nonce() {
			v.Agent = &st
		}
	}
	v.Seed = s.seedAnswer(ctx)
	return v, nil
}

func (s *adminAPI) seedAnswer(ctx context.Context) seedView {
	v := seedView{Due: []string{}}
	if s.apply.reseeder == nil {
		return v
	}
	v.Available = true
	if due, err := s.apply.reseeder.Due(ctx); err == nil && due != nil {
		v.Due = due
	} else if err != nil {
		log.Printf("update: seed check: %v", err)
	}
	s.apply.mu.Lock()
	defer s.apply.mu.Unlock()
	v.Running, v.Failed, v.LastCount = s.apply.seeding, s.apply.seedErr, s.apply.seedN
	if !s.apply.seedAt.IsZero() {
		at := s.apply.seedAt.UTC().Format(time.RFC3339)
		v.LastRunAt = &at
	}
	return v
}

// failKind is a provider error's kind (update.Fail*).
func failKind(err error) string {
	var pe *update.ProviderError
	if errors.As(err, &pe) {
		return pe.Kind
	}
	return update.FailUnreachable
}

// mayStillRun reports whether a failed provider call may still have reached
// the provider: it ran out its whole TriggerLimit (ctx) without an answer,
// as a slow image pull does. That is no refusal: the attempt runs on, and
// its settle completes it or holds the maintenance (#380 review). A quick
// failure (refused, unreachable, a dial timeout) changed nothing.
func mayStillRun(ctx context.Context, kind string) bool {
	return kind == update.FailTimeout && errors.Is(ctx.Err(), context.DeadlineExceeded)
}

// handleApplyUpdate serves POST /api/admin/update/apply {target, confirm,
// currentPassword, code?, skipBackup?}: the checks in the order of the
// contract, then the provider; 202 with the attempt.
func (s *adminAPI) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Target     string `json:"target"`
		Confirm    bool   `json:"confirm"`
		adminProof        // the acting administrator's re-authentication
		SkipBackup bool   `json:"skipBackup"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if !req.Confirm {
		writeError(w, http.StatusUnprocessableEntity, "confirm_required", "Confirm that the server restarts and that migrations cannot be undone.")
		return
	}
	ctx := r.Context()
	now := s.now()
	if err := s.settleUpdates(ctx, now); err != nil {
		writeInternal(w, r, err)
		return
	}
	target, blocked, err := s.applyTarget(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if blocked == "" && (target == nil || req.Target != target.Version) {
		blocked = blockTarget
	}
	if blocked == "" {
		if run, err := update.RunningAttempt(ctx, s.db, now); err != nil {
			writeInternal(w, r, err)
			return
		} else if run != nil {
			blocked = blockRunning
		}
	}
	if blocked == blockRunning {
		writeError(w, http.StatusConflict, "update_running", "An update is already under way.")
		return
	}
	if blocked != "" {
		writeError(w, http.StatusConflict, "update_unavailable", "This update cannot be applied now.", map[string]any{"reason": blocked})
		return
	}
	bv, backupAt, err := s.backupGate(ctx, now)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !bv.Fresh && !req.SkipBackup {
		writeError(w, http.StatusConflict, "backup_required", "Make a server backup first (at most an hour old), or explicitly skip it.",
			map[string]any{"backup": bv})
		return
	}
	if !bv.Fresh {
		backupAt = time.Time{}
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if ok, retry := s.authLimiter("update-apply").Allow("all"); !ok {
		writeRateLimitedAs(w, retry, "update requests")
		return
	}
	s.apply.mu.Lock()
	if s.apply.applying {
		s.apply.mu.Unlock()
		writeError(w, http.StatusConflict, "update_running", "An update is already under way.")
		return
	}
	s.apply.applying = true
	s.apply.mu.Unlock()
	release := func() {
		s.apply.mu.Lock()
		s.apply.applying = false
		s.apply.mu.Unlock()
	}
	nonce := randx.Hex(16)
	cfg := s.providerConfig()
	a, err := update.RecordAttempt(ctx, s.db, update.NewAttempt{ActorID: admin.ID, Provider: cfg.Kind, From: s.buildVersion(), Target: target.Version,
		Image: s.apply.image.Ref, BackupAt: backupAt, BackupSkipped: req.SkipBackup && !bv.Fresh, Nonce: nonce, Now: now})
	if err != nil {
		release()
		writeInternal(w, r, err)
		return
	}
	// #380: learners stop writing before the restart. A failure to switch
	// maintenance on is logged; the update the administrator asked for goes
	// on.
	if err := update.StartMaintenance(ctx, s.db, s.maint.sw, admin.ID, a, now); err != nil {
		log.Printf("update: switch maintenance on for attempt %d: %v", a.ID, err)
	}
	s.drainWrites(ctx)
	s.sendToProvider(w, r, admin, a, target.Version, release)
}

// writeDrainLimit is how long an update waits for the writes in flight to
// finish once maintenance is on, before it asks the provider anyway.
var writeDrainLimit = 15 * time.Second

// drainWrites waits until no write is in flight (maintenance refuses new
// ones), at most writeDrainLimit.
func (s *adminAPI) drainWrites(ctx context.Context) {
	deadline := time.Now().Add(writeDrainLimit)
	for s.maint.inFlight.Load() > 0 && time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(25 * time.Millisecond):
		}
	}
}

// settleUpdates settles the update log against the running version, then
// the maintenance the settled updates switched on (#380).
func (s *adminAPI) settleUpdates(ctx context.Context, now time.Time) error {
	if err := update.SettleAttempts(ctx, s.db, s.buildVersion(), now); err != nil {
		return err
	}
	return update.SettleMaintenance(ctx, s.db, s.maint.sw)
}

// markSent records that the provider accepted attempt id. A failure is
// logged, not answered: the provider already has the request, so the
// attempt stays "requested" until the new version completes it (#408).
func (s *adminAPI) markSent(ctx context.Context, id int64) {
	if err := update.MarkSent(ctx, s.db, id); err != nil {
		log.Printf("update: record attempt %d as sent: %v", id, err)
	}
}

// sendToProvider calls the provider in the background and waits up to
// providerAnswerWait for its answer: an answer decides (2xx sent, else
// rejected with the kind); no answer yet counts as sent, and a later
// refusal is still recorded. A call cut short by this server's shutdown
// records nothing (the update is what stops the server).
func (s *adminAPI) sendToProvider(w http.ResponseWriter, r *http.Request, admin *model.User, a update.Attempt, target string, release func()) {
	done := make(chan error, 1)
	parent := s.bg
	if parent == nil {
		parent = context.Background()
	}
	treq := update.TriggerRequest{AttemptID: a.ID, Nonce: a.Nonce(), Image: s.apply.image, Target: target}
	s.goBackground(func() {
		defer release()
		ctx, cancel := context.WithTimeout(parent, update.TriggerLimit)
		defer cancel()
		// A panicking provider is a refused trigger, so the attempt is not
		// recorded as sent (#596).
		err := periodic.Call("update: trigger", log.Printf, func() error { return s.apply.provider.Trigger(ctx, treq) })
		defer func() { done <- err }() // after the record, so the answer and the log agree
		if parent.Err() != nil {
			return // shutting down: most likely the update itself
		}
		dbctx := context.WithoutCancel(ctx)
		if err == nil {
			s.markSent(dbctx, a.ID)
			return
		}
		kind := failKind(err)
		if mayStillRun(ctx, kind) {
			s.markSent(dbctx, a.ID)
			log.Printf("update: the %s provider did not answer attempt %d in time; waiting for the new version", s.providerConfig().Kind, a.ID)
			return
		}
		if mErr := update.MarkRejected(dbctx, s.db, a.ID, kind, s.now()); mErr != nil {
			log.Printf("update: record the provider's refusal of attempt %d: %v", a.ID, mErr)
		}
		log.Printf("update: the %s provider refused attempt %d: %s", s.providerConfig().Kind, a.ID, kind)
		// Nothing was updated: the maintenance this update switched on ends.
		if mErr := update.SettleMaintenance(dbctx, s.db, s.maint.sw); mErr != nil {
			log.Printf("update: end maintenance after the refusal of attempt %d: %v", a.ID, mErr)
		}
	})
	// Scheduled before the answer: a client that leaves, or a refusal
	// that could not end the maintenance, still gets the attempt settled.
	s.settleAfterTheWait(update.WaitLimit + time.Minute)
	timer := time.NewTimer(providerAnswerWait)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			writeError(w, http.StatusBadGateway, "provider_failed", "The deployment provider did not accept the update.", map[string]any{"reason": failKind(err), "attemptId": a.ID})
			return
		}
		s.markSent(r.Context(), a.ID)
	case <-timer.C:
		s.markSent(r.Context(), a.ID)
	case <-r.Context().Done():
		s.markSent(context.WithoutCancel(r.Context()), a.ID)
		writeClientGone(w)
		return
	}
	cur, err := update.ListAttempts(r.Context(), s.db, 1)
	if err != nil || len(cur) == 0 || cur[0].ID != a.ID {
		if err == nil {
			err = errors.New("update: the started attempt is not the latest")
		}
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusAccepted, map[string]any{"attempt": cur[0], "waitSeconds": int64(update.WaitLimit.Seconds())})
}

// settleAfterTheWait settles the update log after delay, a minute past the
// wait, so an update that never brought up a new version times out and its
// maintenance shows "An update did not finish" without anyone opening the
// update page (#380). A new version settles earlier, as it starts.
func (s *adminAPI) settleAfterTheWait(delay time.Duration) {
	s.goBackground(func() {
		t := time.NewTimer(delay)
		defer t.Stop()
		select {
		case <-s.bg.Done():
			return
		case <-t.C:
		}
		if err := s.settleUpdates(s.bg, s.now()); err != nil && s.bg.Err() == nil {
			log.Printf("update: settle after the wait: %v", err)
		}
	})
}

// settleRunningUpdate schedules the settle of an update still under way when
// the server starts (it restarted on the same version within the wait).
func (s *adminAPI) settleRunningUpdate() {
	now := s.now()
	// Settled now too: the version that starts may be the one a slow
	// update brought up after its attempt timed out and held maintenance
	// (#380 review); learners should not wait for the update page.
	s.goBackground(func() {
		if err := s.settleUpdates(s.bg, now); err != nil && s.bg.Err() == nil {
			log.Printf("update: settle at start: %v", err)
		}
	})
	a, err := update.RunningAttempt(s.bg, s.db, now)
	if err != nil || a == nil {
		return
	}
	requested, err := time.Parse(time.RFC3339, a.RequestedAt)
	if err != nil {
		return
	}
	s.settleAfterTheWait(requested.Add(update.WaitLimit + time.Minute).Sub(now))
}

// handleTestUpdateProvider serves POST /api/admin/update/provider/test: a
// check that asks the provider for nothing (a connection, or a probe file).
func (s *adminAPI) handleTestUpdateProvider(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	cfg := s.providerConfig()
	if !cfg.Configured() {
		reason := blockNoProvider
		if cfg.Problem != "" {
			reason = blockMisconfigured
		}
		writeError(w, http.StatusConflict, "update_unavailable", "No deployment provider is configured.", map[string]any{"reason": reason})
		return
	}
	if ok, retry := s.authLimiter("update-test").Allow(int64Key(admin.ID)); !ok {
		writeRateLimitedAs(w, retry, "provider tests")
		return
	}
	out := map[string]any{"ok": true}
	if err := s.apply.provider.Probe(r.Context()); err != nil {
		out = map[string]any{"ok": false, "reason": failKind(err)}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// handleRunSeed serves POST /api/admin/update/seed: reimports the due
// packs in the background (one run at a time), audited packs_reseeded.
func (s *adminAPI) handleRunSeed(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	if s.apply.reseeder == nil {
		writeError(w, http.StatusConflict, "nothing_to_seed", "No bundled pack needs a new seed.")
		return
	}
	s.apply.mu.Lock()
	if s.apply.seeding {
		s.apply.mu.Unlock()
		writeError(w, http.StatusConflict, "seed_running", "A seed is already running.")
		return
	}
	s.apply.mu.Unlock()
	due, err := s.apply.reseeder.Due(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if len(due) == 0 {
		writeError(w, http.StatusConflict, "nothing_to_seed", "No bundled pack needs a new seed.")
		return
	}
	s.apply.mu.Lock()
	if s.apply.seeding {
		s.apply.mu.Unlock()
		writeError(w, http.StatusConflict, "seed_running", "A seed is already running.")
		return
	}
	s.apply.seeding = true
	s.apply.mu.Unlock()
	parent := s.bg
	if parent == nil {
		parent = context.Background()
	}
	actor := admin.ID
	s.goBackground(func() {
		var n int
		err := periodic.Call("update: seed", log.Printf, func() (err error) {
			// One import at a time with the pack routes and the per-language
			// installs and removals (a removal never races the reseed's list).
			s.dictArea.packMu.Lock()
			defer s.dictArea.packMu.Unlock()
			n, err = s.apply.reseeder.Run(parent)
			return err
		})
		if err != nil {
			log.Printf("update: seed after the update: %v", err)
		}
		detail := map[string]any{"count": n}
		if err != nil {
			detail["reason"] = "failed"
		}
		if aErr := auth.Audit(context.WithoutCancel(parent), s.db, auth.AuditEvent{Action: "packs_reseeded", ActorID: actor,
			Detail: detail}); aErr != nil {
			log.Printf("update: audit of the seed: %v", aErr)
		}
		s.apply.mu.Lock()
		s.apply.seeding, s.apply.seedErr, s.apply.seedN, s.apply.seedAt = false, err != nil, n, s.now()
		s.apply.mu.Unlock()
	})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusAccepted, map[string]any{"seed": s.seedAnswer(r.Context())})
}
