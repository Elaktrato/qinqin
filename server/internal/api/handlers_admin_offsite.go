package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/backup"
	"qinqin/internal/offsite"
)

// Off-site backups (#233, docs/contracts/offsite-backup/). Every route is
// admin-signed-in (anonymous 401, signed-in non-admin 403, never an access
// token). Saving the settings and making a new key re-authenticate the
// administrator: they decide where every password hash and every user's
// data goes. Nothing in an answer can carry the credential, the passphrase
// or the private key.

// offsiteRuns is how many runs GET answers.
const offsiteRuns = 10

// WithOffsite mounts the off-site backup runner; serve builds it (it also
// runs the schedule). Without it the routes use a runner without a local
// directory or failure mail.
func WithOffsite(r *offsite.Runner) Option { return func(s *server) { s.adminArea.offsite = r } }

// initOffsite fills in what the runner takes from the server: the shared
// one-server-backup slot and the backup's metadata with the pictures' lock.
func (s *adminAPI) initOffsite() {
	if s.offsite == nil {
		s.offsite = &offsite.Runner{DB: s.db, DataDir: s.dataDir, Store: &offsite.Store{DB: s.db, Current: s.sealCur, Previous: s.sealPrev}}
	}
	if s.offsite.Exclusive == nil {
		s.offsite.Exclusive = s.takeServerBackup
	}
	if s.offsite.Meta == nil {
		s.offsite.Meta = func(ctx context.Context) backup.Meta {
			return backup.Meta{AppVersion: backup.AppVersion, SchemaVersion: backup.SchemaVersion(ctx, s.db), Lock: s.users.WithUserLock}
		}
	}
}

// takeServerBackup takes the one-server-backup slot the download uses.
func (s *adminAPI) takeServerBackup() (func(), bool) {
	s.backups.mu.Lock()
	defer s.backups.mu.Unlock()
	if s.backups.server {
		return nil, false
	}
	s.backups.server = true
	return func() {
		s.backups.mu.Lock()
		s.backups.server = false
		s.backups.mu.Unlock()
	}, true
}

// offsiteView is GET /api/admin/offsite-backup.
type offsiteView struct {
	Settings    offsite.Settings `json:"settings"`
	Environment struct {
		// SecretAvailable: QINQIN_SECRET is usable (S3 and WebDAV credentials need it).
		SecretAvailable bool `json:"secretAvailable"`
		// LocalDir: QINQIN_BACKUP_LOCAL_DIR names a usable directory.
		LocalDir bool `json:"localDir"`
		// AllowPrivate: QINQIN_BACKUP_ALLOW_PRIVATE admits private addresses.
		AllowPrivate bool `json:"allowPrivate"`
	} `json:"environment"`
	Status struct {
		Running         *offsite.RunRecord `json:"running"`
		LastSuccess     *offsite.RunRecord `json:"lastSuccess"`
		LastFailure     *offsite.RunRecord `json:"lastFailure"`
		LastRestoreTest *offsite.RunRecord `json:"lastRestoreTest"`
		NextRunAt       *string            `json:"nextRunAt"`
		// PausedByRestore: this server was restored from a server backup,
		// which turned the schedule off and stops manual runs pruning
		// (#579), and the settings have not been saved since.
		PausedByRestore bool `json:"pausedByRestore"`
	} `json:"status"`
	Runs []offsite.RunRecord `json:"runs"`
}

func (s *adminAPI) offsiteView(ctx context.Context) (offsiteView, error) {
	var v offsiteView
	st := s.offsite.Store
	var err error
	if v.Settings, err = st.Load(ctx); err != nil {
		return v, err
	}
	v.Environment.SecretAvailable = st.Current != nil
	v.Environment.LocalDir = st.LocalDir != ""
	v.Environment.AllowPrivate = st.Policy.AllowPrivate
	if v.Runs, err = st.Runs(ctx, offsiteRuns); err != nil {
		return v, err
	}
	for i := range v.Runs {
		if v.Runs[i].Status == offsite.StatusRunning {
			v.Status.Running = &v.Runs[i]
			break
		}
	}
	if v.Status.LastSuccess, err = st.Last(ctx, offsite.KindBackup, offsite.StatusOK); err != nil {
		return v, err
	}
	if v.Status.LastFailure, err = st.Last(ctx, offsite.KindBackup, offsite.StatusFailed); err != nil {
		return v, err
	}
	if v.Status.LastRestoreTest, err = st.Last(ctx, offsite.KindRestoreTest, ""); err != nil {
		return v, err
	}
	if v.Status.PausedByRestore, err = st.PausedByRestore(ctx); err != nil {
		return v, err
	}
	next, err := s.offsite.NextRun(ctx)
	if err != nil {
		return v, err
	}
	if next != nil {
		at := next.UTC().Format(time.RFC3339)
		v.Status.NextRunAt = &at
	}
	return v, nil
}

func (s *adminAPI) writeOffsiteView(w http.ResponseWriter, r *http.Request) {
	v, err := s.offsiteView(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// handleGetOffsite serves GET /api/admin/offsite-backup: the off-site backup settings (S3 or
// WebDAV, secrets never shown), what the environment allows, the state of the running, last and
// next runs and the run history.
func (s *adminAPI) handleGetOffsite(w http.ResponseWriter, r *http.Request) {
	s.writeOffsiteView(w, r)
}

// offsiteBody is PUT /api/admin/offsite-backup. Secret: absent or null
// keeps the stored one, "" clears it, a string replaces it.
type offsiteBody struct {
	Enabled    bool                   `json:"enabled"`
	Target     string                 `json:"target"`
	S3         offsite.S3Settings     `json:"s3"`
	WebDAV     offsite.WebDAVSettings `json:"webdav"`
	Secret     *string                `json:"secret"`
	Frequency  string                 `json:"frequency"`
	Weekday    int                    `json:"weekday"`
	Time       string                 `json:"time"`
	TimeZone   string                 `json:"timeZone"`
	Keep       int                    `json:"keep"`
	adminProof                        // the acting administrator's re-authentication
}

func (b offsiteBody) input() offsite.Input {
	return offsite.Input{Settings: offsite.Settings{Enabled: b.Enabled, Target: b.Target, S3: b.S3, WebDAV: b.WebDAV, Frequency: b.Frequency,
		Weekday: b.Weekday, Time: b.Time, TimeZone: b.TimeZone, Keep: b.Keep}, SecretValue: b.Secret}
}

// writeOffsiteInputError maps a validation error of the store to its
// answer; false when err is not one.
func writeOffsiteInputError(w http.ResponseWriter, err error) bool {
	var fe *offsite.FieldError
	if !errors.As(err, &fe) {
		return false
	}
	bad := func(field, msg string) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_offsite_setting", msg, map[string]any{"field": field})
	}
	switch fe.Code {
	case offsite.ErrCodeTarget:
		bad("target", "The target must be s3, webdav or local.")
	case offsite.ErrCodeEndpoint:
		bad("endpoint", "Enter the endpoint as an https URL without a login, query or fragment. Private addresses need QINQIN_BACKUP_ALLOW_PRIVATE; metadata and link-local addresses are never allowed.")
	case offsite.ErrCodeRegion:
		bad("region", "Enter the region in lower case, such as eu-central-1.")
	case offsite.ErrCodeBucket:
		bad("bucket", "Enter the bucket name: 3 to 63 lower-case letters, digits, dots and hyphens.")
	case offsite.ErrCodePrefix:
		bad("prefix", "The folder may hold letters, digits, dots, hyphens, underscores and slashes between names.")
	case offsite.ErrCodeAccessKey:
		bad("accessKeyId", "Enter the access key id (printable characters, no spaces).")
	case offsite.ErrCodeURL:
		bad("url", "Enter the folder as an https URL without a login, query or fragment. Private addresses need QINQIN_BACKUP_ALLOW_PRIVATE.")
	case offsite.ErrCodeUsername:
		bad("username", "Enter the user name (one line, no colon).")
	case offsite.ErrCodeSchedule:
		bad("schedule", "The schedule needs daily or weekly, a weekday 0 to 6, a time HH:MM and a time zone such as Europe/Berlin.")
	case offsite.ErrCodeKeep:
		bad("keep", "Keep 1 to 90 backups.")
	case offsite.ErrCodeSecretRequired:
		writeError(w, http.StatusUnprocessableEntity, "secret_required", "Enter the secret access key or the password of the target.")
	case offsite.ErrCodeReentry:
		writeError(w, http.StatusUnprocessableEntity, "secret_reentry_required", "Enter the secret access key or the password again: the target changed (or the stored one cannot be read).")
	case offsite.ErrCodeSecretUnavailable:
		writeError(w, http.StatusConflict, "secret_unavailable", "QINQIN_SECRET is missing or invalid, so a credential cannot be stored. Set it, or use the local directory.")
	case offsite.ErrCodeLocalDir:
		writeError(w, http.StatusConflict, "local_dir_unavailable", "QINQIN_BACKUP_LOCAL_DIR does not name an existing directory outside the data directory.")
	case offsite.ErrCodeKeyRequired:
		writeError(w, http.StatusConflict, "key_required", "Set a backup passphrase before turning scheduled backups on.")
	default:
		return false
	}
	return true
}

// handlePutOffsite serves PUT /api/admin/offsite-backup: the whole
// settings object, validated first, then the administrator's password (and
// code), then saved and audited.
func (s *adminAPI) handlePutOffsite(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req offsiteBody
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	in := req.input()
	if err := s.offsite.Store.Validate(r.Context(), in); err != nil {
		if !writeOffsiteInputError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if _, err := s.offsite.Store.Save(r.Context(), in, admin.ID); err != nil {
		if !writeOffsiteInputError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "offsite_backup_configured", ActorID: admin.ID,
		Detail: map[string]any{"enabled": req.Enabled}}); err != nil {
		log.Printf("offsite: audit: %v", err)
	}
	s.writeOffsiteView(w, r)
}

// handleOffsiteKey serves POST /api/admin/offsite-backup/key {passphrase,
// currentPassword, code}: a new backup key, its private half wrapped with
// the passphrase. The passphrase is used here and forgotten.
func (s *adminAPI) handleOffsiteKey(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Passphrase string `json:"passphrase"`
		adminProof        // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if offsite.ValidPassphrase(req.Passphrase) != nil {
		writeError(w, http.StatusUnprocessableEntity, "passphrase_invalid", "The passphrase must be 12 to 1024 characters.")
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	var key offsite.Key
	// scrypt takes memory and a second: one at a time with password hashes.
	err := s.withHashGate(r.Context(), func() error {
		var e error
		key, e = offsite.NewKey(req.Passphrase)
		return e
	})
	if err == nil {
		err = s.offsite.Store.SetKey(r.Context(), key, admin.ID)
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "offsite_backup_key_created", ActorID: admin.ID}); err != nil {
		log.Printf("offsite: audit: %v", err)
	}
	s.writeOffsiteView(w, r)
}

// writeOffsiteStartError answers a job that cannot start: 409
// backup_running or offsite_not_ready with its reason.
func writeOffsiteStartError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, offsite.ErrRunning) {
		writeError(w, http.StatusConflict, "backup_running", "A server backup or an off-site backup job is already running.")
		return
	}
	var oe *offsite.Error
	if !errors.As(err, &oe) {
		writeInternal(w, r, err)
		return
	}
	writeError(w, http.StatusConflict, "offsite_not_ready", "Off-site backups are not set up completely; reason names what is missing.",
		map[string]any{"reason": oe.Code})
}

// startOffsite checks the setup (409 before any rate limit is spent),
// spends the limiter, begins a job (409 when one runs) and runs fn in the
// background; false when it answered.
func (s *adminAPI) startOffsite(w http.ResponseWriter, r *http.Request, kind, limiter, subject string, by int64, fn func(context.Context, *offsite.Job)) (*offsite.Job, bool) {
	if err := s.offsite.Ready(r.Context()); err != nil {
		writeOffsiteStartError(w, r, err)
		return nil, false
	}
	if s.offsite.Running() {
		writeOffsiteStartError(w, r, offsite.ErrRunning)
		return nil, false
	}
	if ok, retry := s.authLimiter(limiter).Allow("all"); !ok {
		writeRateLimitedAs(w, retry, subject)
		return nil, false
	}
	job, err := s.offsite.Begin(r.Context(), kind, offsite.TriggerManual, by)
	if err != nil {
		writeOffsiteStartError(w, r, err)
		return nil, false
	}
	if !s.goBackground(func() { fn(s.bg, job) }) {
		job.Abandon()
		writeError(w, http.StatusConflict, "conflict", "The server is shutting down.")
		return nil, false
	}
	return job, true
}

// handleOffsiteRun serves POST /api/admin/offsite-backup/run: a backup now
// (202 with the run's id; its result shows in GET).
func (s *adminAPI) handleOffsiteRun(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	job, ok := s.startOffsite(w, r, offsite.KindBackup, "offsite-run", "off-site backups", admin.ID, func(ctx context.Context, j *offsite.Job) {
		_ = j.Backup(ctx) // the run log holds the outcome
	})
	if !ok {
		return
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "offsite_backup_started", ActorID: admin.ID}); err != nil {
		log.Printf("offsite: audit: %v", err)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"run": job.ID})
}

// handleOffsiteRestoreTest serves POST /api/admin/offsite-backup/restore-test
// {passphrase}: downloads the newest backup and checks it would restore,
// without touching live data (202; the result shows in GET). The
// passphrase lives in memory for that job only.
func (s *adminAPI) handleOffsiteRestoreTest(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Passphrase string `json:"passphrase"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if req.Passphrase == "" || len(req.Passphrase) > 4*offsite.MaxPassphrase {
		writeError(w, http.StatusUnprocessableEntity, "passphrase_invalid", "Enter the backup passphrase.")
		return
	}
	pass := req.Passphrase
	job, ok := s.startOffsite(w, r, offsite.KindRestoreTest, "offsite-restore-test", "restore tests", admin.ID, func(ctx context.Context, j *offsite.Job) {
		_ = j.RestoreTest(ctx, pass) // the run log holds the outcome
	})
	if !ok {
		return
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "offsite_backup_restore_tested", ActorID: admin.ID}); err != nil {
		log.Printf("offsite: audit: %v", err)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"run": job.ID})
}
