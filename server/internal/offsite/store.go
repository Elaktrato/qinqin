package offsite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"qinqin/internal/netguard"
	"qinqin/internal/secretbox"
)

// Target kinds.
const (
	TargetS3     = "s3"
	TargetWebDAV = "webdav"
	TargetLocal  = "local"
)

// Keep bounds.
const (
	DefaultKeep = 7
	MaxKeep     = 90
)

// SecretState is what a reader may learn about the stored credential.
type SecretState string

// The credential is set and opens, absent, or sealed with another
// QINQIN_SECRET.
const (
	SecretSet           SecretState = "set"
	SecretNone          SecretState = "none"
	SecretUndecryptable SecretState = "undecryptable"
)

// SecretAAD binds the sealed S3 or WebDAV credential to its target kind.
func SecretAAD(target string) string { return "qinqin/offsite/v1|" + target + "|secret" }

// S3Settings are the S3 fields (the secret access key is never here).
type S3Settings struct {
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	Prefix    string `json:"prefix"`
	PathStyle bool   `json:"pathStyle"`
	AccessKey string `json:"accessKeyId"`
}

// WebDAVSettings are the WebDAV fields (the password is never here).
type WebDAVSettings struct {
	URL      string `json:"url"`
	Username string `json:"username"`
}

// KeyInfo is what a reader may learn about the backup key.
type KeyInfo struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
}

// Settings is the configuration without any secret: nothing in it can leak
// the credential or the key, whatever formats it.
type Settings struct {
	Enabled   bool           `json:"enabled"`
	Target    string         `json:"target"`
	S3        S3Settings     `json:"s3"`
	WebDAV    WebDAVSettings `json:"webdav"`
	Secret    SecretState    `json:"secret"`
	Frequency string         `json:"frequency"`
	Weekday   int            `json:"weekday"`
	Time      string         `json:"time"`
	TimeZone  string         `json:"timeZone"`
	Keep      int            `json:"keep"`
	Key       *KeyInfo       `json:"key"`
	UpdatedAt string         `json:"updatedAt"`
}

// Defaults is the form before anything is saved.
func Defaults() Settings {
	return Settings{Target: TargetS3, S3: S3Settings{PathStyle: true}, Secret: SecretNone, Frequency: string(Daily), Time: "03:00", TimeZone: "UTC", Keep: DefaultKeep}
}

// Schedule parses the stored schedule.
func (s Settings) Schedule() (Schedule, error) {
	return ParseSchedule(s.Frequency, s.Weekday, s.Time, s.TimeZone)
}

// Input is a full settings object from the admin form. SecretValue: nil
// keeps the stored one, "" clears it, anything else replaces it.
type Input struct {
	Settings
	SecretValue *string
}

// FieldError is a validation failure; Code is the API's error code.
type FieldError struct{ Code string }

// Error is "offsite: " and the code.
func (e *FieldError) Error() string { return "offsite: " + e.Code }

func field(code string) error { return &FieldError{Code: code} }

// Validation codes (docs/contracts/offsite-backup/).
const (
	ErrCodeTarget            = "invalid_target"
	ErrCodeEndpoint          = "invalid_endpoint"
	ErrCodeRegion            = "invalid_region"
	ErrCodeBucket            = "invalid_bucket"
	ErrCodePrefix            = "invalid_prefix"
	ErrCodeAccessKey         = "invalid_access_key"
	ErrCodeURL               = "invalid_url"
	ErrCodeUsername          = "invalid_username"
	ErrCodeSchedule          = "invalid_schedule"
	ErrCodeKeep              = "invalid_keep"
	ErrCodeSecretRequired    = "secret_required"
	ErrCodeReentry           = "secret_reentry_required"
	ErrCodeSecretUnavailable = "secret_unavailable"
	ErrCodeLocalDir          = "local_dir_unavailable"
	ErrCodeKeyRequired       = "key_required"
)

// Store keeps the settings row and the run log.
type Store struct {
	DB       *sql.DB
	Current  *secretbox.Sealer // nil: no usable QINQIN_SECRET
	Previous *secretbox.Sealer
	Policy   netguard.GuardPolicy
	// LocalDir is QINQIN_BACKUP_LOCAL_DIR as checked by CheckLocalDir; ""
	// when unset or unusable.
	LocalDir string
	Now      func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

type row struct {
	cfg    Settings
	ct, nc []byte
	fp     string
	key    Key
}

func (s *Store) load(ctx context.Context) (*row, error) {
	var r row
	var en, ps int
	var ct, nc, wrapped []byte
	var fp, keyID, rec, keyAt sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT enabled, target, s3_endpoint, s3_region, s3_bucket, s3_prefix, s3_path_style, s3_access_key,
		webdav_url, webdav_username, secret_ct, secret_nonce, secret_fp, frequency, weekday, at_time, time_zone, keep,
		key_id, key_recipient, key_wrapped, key_created_at, updated_at FROM offsite_backup_settings WHERE id = 1`).
		Scan(&en, &r.cfg.Target, &r.cfg.S3.Endpoint, &r.cfg.S3.Region, &r.cfg.S3.Bucket, &r.cfg.S3.Prefix, &ps, &r.cfg.S3.AccessKey,
			&r.cfg.WebDAV.URL, &r.cfg.WebDAV.Username, &ct, &nc, &fp, &r.cfg.Frequency, &r.cfg.Weekday, &r.cfg.Time, &r.cfg.TimeZone, &r.cfg.Keep,
			&keyID, &rec, &wrapped, &keyAt, &r.cfg.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("offsite: load settings: %w", err)
	}
	r.cfg.Enabled, r.cfg.S3.PathStyle = en == 1, ps == 1
	r.ct, r.nc, r.fp = ct, nc, fp.String
	r.cfg.Secret = SecretNone
	if len(ct) > 0 {
		r.cfg.Secret = SecretSet
		if _, err := s.open(&r); err != nil {
			r.cfg.Secret = SecretUndecryptable
		}
	}
	if keyID.Valid && rec.Valid && len(wrapped) > 0 {
		r.key = Key{ID: keyID.String, Recipient: rec.String, Wrapped: wrapped}
		r.cfg.Key = &KeyInfo{ID: keyID.String, CreatedAt: keyAt.String}
	}
	return &r, nil
}

func (s *Store) open(r *row) (string, error) {
	for _, sl := range []*secretbox.Sealer{s.Current, s.Previous} {
		if sl != nil && sl.Fingerprint() == r.fp {
			plain, err := sl.Open(r.ct, r.nc, SecretAAD(r.cfg.Target))
			if err != nil {
				return "", secretbox.ErrOpen
			}
			return string(plain), nil
		}
	}
	return "", secretbox.ErrOpen
}

// Load returns the stored settings, or Defaults() when none are saved.
func (s *Store) Load(ctx context.Context) (Settings, error) {
	r, err := s.load(ctx)
	if err != nil {
		return Settings{}, err
	}
	if r == nil {
		return Defaults(), nil
	}
	return r.cfg, nil
}

// remote reports whether a target kind needs a credential.
func remote(target string) bool { return target == TargetS3 || target == TargetWebDAV }

// normalise validates in's active target and schedule and returns the
// settings to store; the inactive target's fields are dropped.
func (s *Store) normalise(in Settings) (Settings, error) {
	out := Settings{Enabled: in.Enabled, Target: in.Target, Frequency: in.Frequency, Weekday: in.Weekday, Time: in.Time,
		TimeZone: strings.TrimSpace(in.TimeZone), Keep: in.Keep}
	switch in.Target {
	case TargetS3:
		u, err := ParseHTTPS(in.S3.Endpoint, s.Policy)
		if err != nil {
			return Settings{}, field(ErrCodeEndpoint)
		}
		out.S3.Endpoint = strings.TrimSuffix(u.String(), "/")
		out.S3.Region = strings.TrimSpace(in.S3.Region)
		if !ValidRegion(out.S3.Region) {
			return Settings{}, field(ErrCodeRegion)
		}
		out.S3.Bucket = strings.TrimSpace(in.S3.Bucket)
		if !ValidBucket(out.S3.Bucket) {
			return Settings{}, field(ErrCodeBucket)
		}
		if out.S3.Prefix, err = NormalisePrefix(in.S3.Prefix); err != nil {
			return Settings{}, field(ErrCodePrefix)
		}
		out.S3.PathStyle = in.S3.PathStyle
		out.S3.AccessKey = strings.TrimSpace(in.S3.AccessKey)
		if !ValidAccessKey(out.S3.AccessKey) {
			return Settings{}, field(ErrCodeAccessKey)
		}
	case TargetWebDAV:
		u, err := ParseHTTPS(in.WebDAV.URL, s.Policy)
		if err != nil {
			return Settings{}, field(ErrCodeURL)
		}
		if !strings.HasSuffix(u.Path, "/") {
			u.Path += "/"
			u.RawPath = ""
		}
		out.WebDAV.URL = u.String()
		out.WebDAV.Username = strings.TrimSpace(in.WebDAV.Username)
		if out.WebDAV.Username == "" || len(out.WebDAV.Username) > 256 || strings.ContainsAny(out.WebDAV.Username, ":\r\n\x00") {
			return Settings{}, field(ErrCodeUsername)
		}
	case TargetLocal:
		if s.LocalDir == "" {
			return Settings{}, field(ErrCodeLocalDir)
		}
	default:
		return Settings{}, field(ErrCodeTarget)
	}
	if _, err := ParseSchedule(out.Frequency, out.Weekday, out.Time, out.TimeZone); err != nil {
		return Settings{}, field(ErrCodeSchedule)
	}
	if out.Frequency == string(Daily) {
		out.Weekday = 0
	}
	if out.Keep < 1 || out.Keep > MaxKeep {
		return Settings{}, field(ErrCodeKeep)
	}
	return out, nil
}

// moved reports whether the remote target differs from the stored one in
// anything the credential is bound to: a new place needs it typed again,
// so a hijacked session cannot send the stored one elsewhere.
func moved(a, b Settings) bool {
	if a.Target != b.Target {
		return true
	}
	switch a.Target {
	case TargetS3:
		return a.S3.Endpoint != b.S3.Endpoint || a.S3.Region != b.S3.Region || a.S3.Bucket != b.S3.Bucket ||
			a.S3.PathStyle != b.S3.PathStyle || a.S3.AccessKey != b.S3.AccessKey
	case TargetWebDAV:
		return a.WebDAV.URL != b.WebDAV.URL || a.WebDAV.Username != b.WebDAV.Username
	}
	return false
}

// validate checks in against the stored row and returns the settings and
// the credential to store. It writes nothing.
func (s *Store) validate(ctx context.Context, in Input) (Settings, string, error) {
	cfg, err := s.normalise(in.Settings)
	if err != nil {
		return Settings{}, "", err
	}
	stored, err := s.load(ctx)
	if err != nil {
		return Settings{}, "", err
	}
	if cfg.Enabled && (stored == nil || stored.cfg.Key == nil) {
		return Settings{}, "", field(ErrCodeKeyRequired)
	}
	var secret string
	switch {
	case !remote(cfg.Target):
		// The local target needs no credential; a stored one is dropped.
	case in.SecretValue != nil && *in.SecretValue != "":
		secret = *in.SecretValue
		if len(secret) > 1024 || strings.ContainsAny(secret, "\r\n\x00") {
			return Settings{}, "", field(ErrCodeSecretRequired)
		}
	case in.SecretValue != nil: // cleared
		return Settings{}, "", field(ErrCodeSecretRequired)
	case stored != nil && stored.cfg.Secret != SecretNone:
		if moved(stored.cfg, cfg) || stored.cfg.Secret == SecretUndecryptable {
			return Settings{}, "", field(ErrCodeReentry)
		}
		if secret, err = s.open(stored); err != nil {
			return Settings{}, "", field(ErrCodeReentry)
		}
	default:
		return Settings{}, "", field(ErrCodeSecretRequired)
	}
	if secret != "" && s.Current == nil {
		return Settings{}, "", field(ErrCodeSecretUnavailable)
	}
	return cfg, secret, nil
}

// Validate runs Save's checks without writing (a typo costs the admin no
// re-authentication attempt).
func (s *Store) Validate(ctx context.Context, in Input) error {
	_, _, err := s.validate(ctx, in)
	return err
}

// Save validates and writes the settings (the key columns are kept) and
// returns what was stored.
func (s *Store) Save(ctx context.Context, in Input, by int64) (Settings, error) {
	cfg, secret, err := s.validate(ctx, in)
	if err != nil {
		return Settings{}, err
	}
	var ct, nc []byte
	var fp any
	if secret != "" {
		if ct, nc, err = s.Current.Seal([]byte(secret), SecretAAD(cfg.Target)); err != nil {
			return Settings{}, err
		}
		fp = s.Current.Fingerprint()
	}
	var who any
	if by != 0 {
		who = by
	}
	now := s.now().UTC().Format(time.RFC3339)
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO offsite_backup_settings (id, enabled, target, s3_endpoint, s3_region, s3_bucket, s3_prefix, s3_path_style, s3_access_key,
			webdav_url, webdav_username, secret_ct, secret_nonce, secret_fp, frequency, weekday, at_time, time_zone, keep, updated_at, updated_by)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET enabled=excluded.enabled, target=excluded.target, s3_endpoint=excluded.s3_endpoint,
			s3_region=excluded.s3_region, s3_bucket=excluded.s3_bucket, s3_prefix=excluded.s3_prefix, s3_path_style=excluded.s3_path_style,
			s3_access_key=excluded.s3_access_key, webdav_url=excluded.webdav_url, webdav_username=excluded.webdav_username,
			secret_ct=excluded.secret_ct, secret_nonce=excluded.secret_nonce, secret_fp=excluded.secret_fp, frequency=excluded.frequency,
			weekday=excluded.weekday, at_time=excluded.at_time, time_zone=excluded.time_zone, keep=excluded.keep,
			updated_at=excluded.updated_at, updated_by=excluded.updated_by, paused_by_restore=0`,
		cfg.Enabled, cfg.Target, cfg.S3.Endpoint, cfg.S3.Region, cfg.S3.Bucket, cfg.S3.Prefix, cfg.S3.PathStyle, cfg.S3.AccessKey,
		cfg.WebDAV.URL, cfg.WebDAV.Username, nullBytes(ct), nullBytes(nc), fp, cfg.Frequency, cfg.Weekday, cfg.Time, cfg.TimeZone, cfg.Keep, now, who)
	if err != nil {
		return Settings{}, fmt.Errorf("offsite: save settings: %w", err)
	}
	return s.Load(ctx)
}

// PausedByRestore reports whether this server runs from a server backup
// whose snapshot paused scheduled off-site backups (#579) and no admin has
// saved the settings since.
func (s *Store) PausedByRestore(ctx context.Context) (bool, error) {
	var p int
	err := s.DB.QueryRowContext(ctx, `SELECT paused_by_restore FROM offsite_backup_settings WHERE id = 1`).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("offsite: load settings: %w", err)
	}
	return p == 1, nil
}

// SetKey stores a new backup key (a row with the defaults, disabled, is
// created when none exists). The schedule's base is not moved.
func (s *Store) SetKey(ctx context.Context, k Key, by int64) error {
	d := Defaults()
	var who any
	if by != 0 {
		who = by
	}
	now := s.now().UTC().Format(time.RFC3339)
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO offsite_backup_settings (id, enabled, target, frequency, at_time, time_zone, keep, key_id, key_recipient, key_wrapped, key_created_at, updated_at, updated_by)
		VALUES (1, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET key_id=excluded.key_id, key_recipient=excluded.key_recipient, key_wrapped=excluded.key_wrapped,
			key_created_at=excluded.key_created_at`,
		d.Target, d.Frequency, d.Time, d.TimeZone, d.Keep, k.ID, k.Recipient, k.Wrapped, now, now, who)
	if err != nil {
		return fmt.Errorf("offsite: save key: %w", err)
	}
	return nil
}

func nullBytes(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// Ready is what a run needs: the settings, the key and the target with its
// credential opened. A missing piece is a coded error.
type Ready struct {
	Settings Settings
	Key      Key
	Target   Target
}

// Prepare loads the settings and builds the target (net: the client's
// network; its Policy is replaced by the store's).
func (s *Store) Prepare(ctx context.Context, n Net) (*Ready, error) {
	r, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fail(CodeNotConfigured, nil)
	}
	if r.cfg.Key == nil {
		return nil, fail(CodeNoKey, nil)
	}
	n.Policy = s.Policy
	rd := &Ready{Settings: r.cfg, Key: r.key}
	var secret string
	if remote(r.cfg.Target) {
		if r.cfg.Secret != SecretSet {
			if r.cfg.Secret == SecretNone {
				return nil, fail(CodeNotConfigured, nil)
			}
			return nil, fail(CodeSecretUnavailable, nil)
		}
		if secret, err = s.open(r); err != nil {
			return nil, fail(CodeSecretUnavailable, nil)
		}
	}
	switch r.cfg.Target {
	case TargetS3:
		u, err := ParseHTTPS(r.cfg.S3.Endpoint, s.Policy)
		if err != nil {
			return nil, fail(CodeBlocked, err)
		}
		rd.Target = &S3{Endpoint: u, Region: r.cfg.S3.Region, Bucket: r.cfg.S3.Bucket, Prefix: r.cfg.S3.Prefix, PathStyle: r.cfg.S3.PathStyle,
			AccessKey: r.cfg.S3.AccessKey, SecretKey: secret, Net: n, Now: s.Now}
	case TargetWebDAV:
		u, err := ParseHTTPS(r.cfg.WebDAV.URL, s.Policy)
		if err != nil {
			return nil, fail(CodeBlocked, err)
		}
		rd.Target = &WebDAV{Folder: u, Username: r.cfg.WebDAV.Username, Password: secret, Net: n}
	case TargetLocal:
		if s.LocalDir == "" {
			return nil, fail(CodeLocalDir, ErrLocalDir)
		}
		rd.Target = Local{Dir: s.LocalDir}
	default:
		return nil, fail(CodeNotConfigured, nil)
	}
	return rd, nil
}

// Rotate re-seals the stored credential with Current when Previous sealed
// it (QINQIN_SECRET_PREVIOUS). It returns how many moved (0 or 1).
func (s *Store) Rotate(ctx context.Context) (int, error) {
	rot := secretbox.Rotator{Current: s.Current, Previous: s.Previous}
	if !rot.Active() {
		return 0, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := rot.Rotate(ctx, tx, secretbox.Column{Table: "offsite_backup_settings", Keys: []string{"id", "target"}, Ct: "secret_ct", Nonce: "secret_nonce",
		FP: "secret_fp", NotNull: "secret_ct IS NOT NULL", Describe: "off-site backup credential",
		AAD: func(keys []any) (string, error) {
			t, ok := keys[1].(string)
			if !ok {
				return "", errors.New("offsite: target is not text")
			}
			return SecretAAD(t), nil
		}})
	if err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
