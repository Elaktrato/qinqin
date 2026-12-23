package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
	"qinqin/internal/secretbox"
)

// OpenID Connect providers and linked sign-in accounts (#337,
// docs/contracts/auth/oidc.json): the stored side. A provider is an
// administrator's configuration with a sealed client secret; a link maps a
// provider's subject to a qinqin account. No token of a provider is ever
// stored. The flow itself (discovery, PKCE, ID token checks) lives in the
// api package.

// OIDC errors.
var (
	ErrOIDCProviderNotFound = errors.New("oidc provider not found")
	ErrOIDCProviderHasLinks = errors.New("oidc provider has linked accounts")
	ErrOIDCSlug             = errors.New("oidc slug invalid")
	ErrOIDCSlugTaken        = errors.New("oidc slug taken")
	ErrOIDCName             = errors.New("oidc name invalid")
	ErrOIDCIssuer           = errors.New("oidc issuer invalid")
	ErrOIDCClientID         = errors.New("oidc client id invalid")
	ErrOIDCScopes           = errors.New("oidc scopes invalid")
	ErrOIDCLinkNotFound     = errors.New("oidc link not found")
	ErrOIDCSubjectTaken     = errors.New("oidc subject linked to another account")
	ErrOIDCAlreadyLinked    = errors.New("account already linked to this provider")
	// ErrOIDCProviderDisabled: a provider sign-up waits for a provider that
	// is turned off now; its account could not sign in (#379).
	ErrOIDCProviderDisabled = errors.New("oidc provider disabled")
	ErrLastSignInMethod     = errors.New("last sign-in method")
	// ErrNoSealer: a client secret cannot be stored without QINQIN_SECRET.
	ErrNoSealer = errors.New("no QINQIN_SECRET to seal with")
)

// SecretState tells whether a provider has a client secret and whether this
// server can open it.
type SecretState string

const (
	SecretNone          SecretState = "none"          // no client secret stored
	SecretSet           SecretState = "set"           // stored, and this server's secret opens it
	SecretUndecryptable SecretState = "undecryptable" // sealed with another QINQIN_SECRET: enter it again
)

// OIDC limits.
const (
	maxOIDCSlug     = 32
	maxOIDCName     = 64
	maxOIDCIssuer   = 512
	maxOIDCClientID = 512
	maxOIDCSecret   = 1024
	maxOIDCScopes   = 256
	maxOIDCSubject  = 255
	maxOIDCEmail    = 320
)

// OIDCClientSecretAAD binds a sealed client secret to its provider row.
func OIDCClientSecretAAD(providerID int64) string {
	return "qinqin/oidc/v1|client_secret|" + strconv.FormatInt(providerID, 10)
}

// OIDCProvider is a provider as the administrator sees it (never the
// secret itself).
type OIDCProvider struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	// Kind is "oidc" or a built-in adapter (#343): "github", "discord", "x".
	Kind        string      `json:"kind"`
	Name        string      `json:"name"`
	Issuer      string      `json:"issuer"`
	ClientID    string      `json:"clientId"`
	Secret      SecretState `json:"secret"`
	Scopes      string      `json:"scopes"`
	Enabled     bool        `json:"enabled"`
	AllowSignup bool        `json:"allowSignup"`
	TrustMFA    bool        `json:"trustMfa"`
	// GroupsClaim names the ID token claim read for GroupRules (#379); ""
	// reads none.
	GroupsClaim string          `json:"groupsClaim"`
	GroupRules  []OIDCGroupRule `json:"groupRules"`
	CreatedAt   string          `json:"createdAt"`
	UpdatedAt   string          `json:"updatedAt"`
	// Links counts the accounts linked to the provider; OnlyMethod those
	// for whom it is the only way to sign in (no password, passkey or
	// other link).
	Links      int `json:"links"`
	OnlyMethod int `json:"onlyMethod"`
}

// OIDCProviderInput creates a provider. A nil ClientSecret makes a public
// client (PKCE only).
type OIDCProviderInput struct {
	Slug, Name, Issuer, ClientID string
	Kind                         string // "" is "oidc"
	ClientSecret                 *string
	Scopes                       string
	Enabled, AllowSignup         bool
	TrustMFA                     bool
	GroupsClaim                  string
	GroupRules                   []OIDCGroupRuleInput
}

// OIDCProviderUpdate changes the fields that are set. The issuer and the
// slug never change. ClientSecret "" removes the secret.
type OIDCProviderUpdate struct {
	Name         *string
	ClientID     *string
	ClientSecret *string
	Scopes       *string
	Enabled      *bool
	AllowSignup  *bool
	TrustMFA     *bool
	GroupsClaim  *string
	// GroupRules, when set, replace every rule.
	GroupRules *[]OIDCGroupRuleInput
}

// OIDCProviders is the provider store with the sealers of QINQIN_SECRET
// (and the previous one, for rotation).
type OIDCProviders struct {
	DB       *sql.DB
	Current  *secretbox.Sealer // nil: no usable QINQIN_SECRET
	Previous *secretbox.Sealer
}

// CleanOIDCSlug checks a slug: 1-32 of a-z, 0-9 and '-', not starting or
// ending with '-'.
func CleanOIDCSlug(slug string) (string, error) {
	if slug == "" || len(slug) > maxOIDCSlug || slug[0] == '-' || slug[len(slug)-1] == '-' {
		return "", ErrOIDCSlug
	}
	for _, r := range slug {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return "", ErrOIDCSlug
		}
	}
	return slug, nil
}

func cleanOIDCName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxOIDCName || strings.ContainsAny(name, "\r\n\t") {
		return "", ErrOIDCName
	}
	return name, nil
}

// IsLoopbackHost reports a host name that only reaches this machine.
func IsLoopbackHost(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// CheckIssuerURL accepts an issuer as discovery needs it: an absolute
// https URL without user info, query or fragment, or http for a loopback
// host (tests and development only).
func CheckIssuerURL(issuer string) error {
	if issuer == "" || len(issuer) > maxOIDCIssuer || strings.TrimSpace(issuer) != issuer {
		return ErrOIDCIssuer
	}
	u, err := url.Parse(issuer)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Contains(issuer, "#") || strings.Contains(issuer, "?") {
		return ErrOIDCIssuer
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !IsLoopbackHost(u.Hostname()) {
			return ErrOIDCIssuer
		}
	default:
		return ErrOIDCIssuer
	}
	return nil
}

func cleanOIDCClientID(id string) (string, error) {
	if id == "" || len(id) > maxOIDCClientID || strings.TrimSpace(id) != id || strings.ContainsAny(id, "\r\n\t ") {
		return "", ErrOIDCClientID
	}
	return id, nil
}

const oidcProviderCols = `p.id, p.slug, p.kind, p.name, p.issuer, p.client_id, p.secret_ct, p.secret_nonce, p.secret_fp, p.scopes,
	p.enabled, p.allow_signup, p.trust_mfa, p.groups_claim, p.created_at, p.updated_at,
	(SELECT COUNT(*) FROM oidc_links l WHERE l.provider_id = p.id),
	(SELECT COUNT(*) FROM oidc_links l JOIN users u ON u.id = l.user_id
	 WHERE l.provider_id = p.id AND u.hash = ''
	   AND NOT EXISTS (SELECT 1 FROM passkeys k WHERE k.user_id = l.user_id)
	   AND NOT EXISTS (SELECT 1 FROM oidc_links o WHERE o.user_id = l.user_id AND o.id <> l.id))`

type oidcRow struct {
	p         OIDCProvider
	ct, nonce []byte
	fp        string
}

func (s *OIDCProviders) scan(sc interface{ Scan(...any) error }) (oidcRow, error) {
	var r oidcRow
	var fp sql.NullString
	err := sc.Scan(&r.p.ID, &r.p.Slug, &r.p.Kind, &r.p.Name, &r.p.Issuer, &r.p.ClientID, &r.ct, &r.nonce, &fp, &r.p.Scopes,
		&r.p.Enabled, &r.p.AllowSignup, &r.p.TrustMFA, &r.p.GroupsClaim, &r.p.CreatedAt, &r.p.UpdatedAt, &r.p.Links, &r.p.OnlyMethod)
	if err != nil {
		return r, err
	}
	r.fp = fp.String
	r.p.GroupRules = []OIDCGroupRule{}
	r.p.Secret = SecretNone
	if len(r.ct) > 0 {
		r.p.Secret = SecretSet
		if _, err := s.open(r); err != nil {
			r.p.Secret = SecretUndecryptable
		}
	}
	return r, nil
}

func (s *OIDCProviders) open(r oidcRow) (string, error) {
	for _, sl := range []*secretbox.Sealer{s.Current, s.Previous} {
		if sl != nil && sl.Fingerprint() == r.fp {
			plain, err := sl.Open(r.ct, r.nonce, OIDCClientSecretAAD(r.p.ID))
			if err != nil {
				return "", secretbox.ErrOpen
			}
			return string(plain), nil
		}
	}
	return "", secretbox.ErrOpen
}

// List returns every provider, by id.
func (s *OIDCProviders) List(ctx context.Context) ([]OIDCProvider, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+oidcProviderCols+` FROM oidc_providers p ORDER BY p.id`)
	if err != nil {
		return nil, fmt.Errorf("list oidc providers: %w", err)
	}
	defer rows.Close()
	out := []OIDCProvider{}
	for rows.Next() {
		r, err := s.scan(rows)
		if err != nil {
			return nil, fmt.Errorf("scan oidc provider: %w", err)
		}
		out = append(out, r.p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rules, err := oidcGroupRules(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if rs := rules[out[i].ID]; rs != nil {
			out[i].GroupRules = rs
		}
	}
	return out, nil
}

func (s *OIDCProviders) row(ctx context.Context, where string, arg any) (oidcRow, error) {
	r, err := s.scan(s.DB.QueryRowContext(ctx, `SELECT `+oidcProviderCols+` FROM oidc_providers p WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return oidcRow{}, ErrOIDCProviderNotFound
	}
	if err != nil {
		return oidcRow{}, fmt.Errorf("load oidc provider: %w", err)
	}
	rules, err := oidcGroupRules(ctx, s.DB)
	if err != nil {
		return oidcRow{}, err
	}
	if rs := rules[r.p.ID]; rs != nil {
		r.p.GroupRules = rs
	}
	return r, nil
}

// Get returns one provider by id.
func (s *OIDCProviders) Get(ctx context.Context, id int64) (OIDCProvider, error) {
	r, err := s.row(ctx, `p.id = ?`, id)
	return r.p, err
}

// BySlug returns one provider by its slug.
func (s *OIDCProviders) BySlug(ctx context.Context, slug string) (OIDCProvider, error) {
	if _, err := CleanOIDCSlug(slug); err != nil {
		return OIDCProvider{}, ErrOIDCProviderNotFound
	}
	r, err := s.row(ctx, `p.slug = ?`, slug)
	return r.p, err
}

// ClientSecret opens the provider's client secret; "" for a public client,
// secretbox.ErrOpen when neither secret opens it.
func (s *OIDCProviders) ClientSecret(ctx context.Context, id int64) (string, error) {
	r, err := s.row(ctx, `p.id = ?`, id)
	if err != nil {
		return "", err
	}
	if len(r.ct) == 0 {
		return "", nil
	}
	return s.open(r)
}

// sealSecret stores secret ("" removes it) on the row inside tx.
func (s *OIDCProviders) sealSecret(ctx context.Context, tx *sql.Tx, id int64, secret string) error {
	if secret == "" {
		_, err := tx.ExecContext(ctx, `UPDATE oidc_providers SET secret_ct = NULL, secret_nonce = NULL, secret_fp = NULL WHERE id = ?`, id)
		return err
	}
	if s.Current == nil {
		return ErrNoSealer
	}
	if len(secret) > maxOIDCSecret {
		return ErrOIDCClientID
	}
	ct, nonce, err := s.Current.Seal([]byte(secret), OIDCClientSecretAAD(id))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE oidc_providers SET secret_ct = ?, secret_nonce = ?, secret_fp = ? WHERE id = ?`,
		ct, nonce, s.Current.Fingerprint(), id)
	return err
}

// Create validates and stores a provider (the secret sealed in the same
// transaction).
func (s *OIDCProviders) Create(ctx context.Context, in OIDCProviderInput) (OIDCProvider, error) {
	slug, err := CleanOIDCSlug(in.Slug)
	if err != nil {
		return OIDCProvider{}, err
	}
	name, err := cleanOIDCName(in.Name)
	if err != nil {
		return OIDCProvider{}, err
	}
	kind, err := cleanOIDCKind(in.Kind)
	if err != nil {
		return OIDCProvider{}, err
	}
	issuer, err := kindIssuer(kind, in.Issuer)
	if err != nil {
		return OIDCProvider{}, err
	}
	if err := checkKindGroups(kind, in.GroupsClaim, len(in.GroupRules)); err != nil {
		return OIDCProvider{}, err
	}
	clientID, err := cleanOIDCClientID(in.ClientID)
	if err != nil {
		return OIDCProvider{}, err
	}
	scopes, err := cleanOIDCScopes(kind, in.Scopes)
	if err != nil {
		return OIDCProvider{}, err
	}
	claim, err := cleanOIDCGroupsClaim(in.GroupsClaim)
	if err != nil {
		return OIDCProvider{}, err
	}
	rules, err := cleanOIDCGroupRules(ctx, s.DB, in.GroupRules)
	if err != nil {
		return OIDCProvider{}, err
	}
	if err := checkKindSecret(kind, in.ClientSecret == nil || *in.ClientSecret == ""); err != nil {
		return OIDCProvider{}, err
	}
	if in.ClientSecret != nil && *in.ClientSecret != "" && s.Current == nil {
		return OIDCProvider{}, ErrNoSealer
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return OIDCProvider{}, fmt.Errorf("begin create oidc provider: %w", err)
	}
	defer tx.Rollback()
	at := now()
	res, err := tx.ExecContext(ctx, `INSERT INTO oidc_providers (slug, kind, name, issuer, client_id, scopes, enabled, allow_signup, trust_mfa, groups_claim, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, slug, kind, name, issuer, clientID, scopes, in.Enabled, in.AllowSignup, in.TrustMFA, claim, at, at)
	if isUniqueViolation(err) {
		return OIDCProvider{}, ErrOIDCSlugTaken
	}
	if err != nil {
		return OIDCProvider{}, fmt.Errorf("insert oidc provider: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := replaceOIDCGroupRules(ctx, tx, id, rules); err != nil {
		return OIDCProvider{}, err
	}
	if in.ClientSecret != nil && *in.ClientSecret != "" {
		if err := s.sealSecret(ctx, tx, id, *in.ClientSecret); err != nil {
			return OIDCProvider{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return OIDCProvider{}, fmt.Errorf("commit oidc provider: %w", err)
	}
	return s.Get(ctx, id)
}

// Update changes the given fields of a provider.
func (s *OIDCProviders) Update(ctx context.Context, id int64, up OIDCProviderUpdate) (OIDCProvider, error) {
	cur, err := s.Get(ctx, id)
	if err != nil {
		return OIDCProvider{}, err
	}
	if up.Name != nil {
		if cur.Name, err = cleanOIDCName(*up.Name); err != nil {
			return OIDCProvider{}, err
		}
	}
	if up.ClientID != nil {
		if cur.ClientID, err = cleanOIDCClientID(*up.ClientID); err != nil {
			return OIDCProvider{}, err
		}
	}
	if up.Scopes != nil {
		if cur.Scopes, err = cleanOIDCScopes(cur.Kind, *up.Scopes); err != nil {
			return OIDCProvider{}, err
		}
	}
	if up.Enabled != nil {
		cur.Enabled = *up.Enabled
	}
	if up.AllowSignup != nil {
		cur.AllowSignup = *up.AllowSignup
	}
	if up.TrustMFA != nil {
		cur.TrustMFA = *up.TrustMFA
	}
	if up.GroupsClaim != nil {
		if cur.GroupsClaim, err = cleanOIDCGroupsClaim(*up.GroupsClaim); err != nil {
			return OIDCProvider{}, err
		}
		if err := checkKindGroups(cur.Kind, cur.GroupsClaim, 0); err != nil {
			return OIDCProvider{}, err
		}
	}
	var rules []OIDCGroupRuleInput
	if up.GroupRules != nil {
		if err := checkKindGroups(cur.Kind, cur.GroupsClaim, len(*up.GroupRules)); err != nil {
			return OIDCProvider{}, err
		}
		if rules, err = cleanOIDCGroupRules(ctx, s.DB, *up.GroupRules); err != nil {
			return OIDCProvider{}, err
		}
	}
	if up.ClientSecret != nil && *up.ClientSecret == "" && checkKindSecret(cur.Kind, true) != nil {
		return OIDCProvider{}, ErrOIDCSecretRequired
	}
	if up.ClientSecret != nil && *up.ClientSecret != "" && s.Current == nil {
		return OIDCProvider{}, ErrNoSealer
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return OIDCProvider{}, fmt.Errorf("begin update oidc provider: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE oidc_providers SET name = ?, client_id = ?, scopes = ?, enabled = ?, allow_signup = ?,
		trust_mfa = ?, groups_claim = ?, updated_at = ? WHERE id = ?`, cur.Name, cur.ClientID, cur.Scopes, cur.Enabled, cur.AllowSignup, cur.TrustMFA,
		cur.GroupsClaim, now(), id); err != nil {
		return OIDCProvider{}, fmt.Errorf("update oidc provider: %w", err)
	}
	if up.GroupRules != nil {
		if err := replaceOIDCGroupRules(ctx, tx, id, rules); err != nil {
			return OIDCProvider{}, err
		}
	}
	if up.ClientSecret != nil {
		if err := s.sealSecret(ctx, tx, id, *up.ClientSecret); err != nil {
			return OIDCProvider{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return OIDCProvider{}, fmt.Errorf("commit oidc provider: %w", err)
	}
	return s.Get(ctx, id)
}

// Delete removes a provider without links (ErrOIDCProviderHasLinks
// otherwise: unlinking is each person's decision, and it could strand a
// provider-only account), with its group rules and the sign-ups through it
// that wait for approval (they could never sign in).
func (s *OIDCProviders) Delete(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete oidc provider: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM oidc_providers WHERE id = ?1
		AND NOT EXISTS (SELECT 1 FROM oidc_links WHERE provider_id = ?1)`, id)
	if err != nil {
		return fmt.Errorf("delete oidc provider: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		for _, q := range []string{`DELETE FROM oidc_group_rules WHERE provider_id = ?`, `DELETE FROM registration_requests WHERE oidc_provider_id = ?`} {
			if _, err := tx.ExecContext(ctx, q, id); err != nil {
				return fmt.Errorf("delete oidc provider: %w", err)
			}
		}
		return tx.Commit()
	}
	tx.Rollback()
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return ErrOIDCProviderHasLinks
}

// Rotate re-seals client secrets sealed with Previous under Current.
func (s *OIDCProviders) Rotate(ctx context.Context) (int, error) {
	rot := secretbox.Rotator{Current: s.Current, Previous: s.Previous}
	if !rot.Active() {
		return 0, nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n, err := rot.Rotate(ctx, tx, OIDCSecretColumn)
	if err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

// OIDCSecretColumn describes the sealed client secret for rotation.
var OIDCSecretColumn = secretbox.Column{Table: "oidc_providers", Keys: []string{"id"}, Ct: "secret_ct", Nonce: "secret_nonce", FP: "secret_fp",
	NotNull: "secret_ct IS NOT NULL", Describe: "OIDC client secrets",
	AAD: func(keys []any) (string, error) {
		id, ok := keys[0].(int64)
		if !ok {
			return "", fmt.Errorf("oidc provider id %T", keys[0])
		}
		return OIDCClientSecretAAD(id), nil
	}}

// ── Links ───────────────────────────────────────────────────────────────

// OIDCLink is a linked sign-in account as its owner sees it (never the
// subject).
type OIDCLink struct {
	ID         int64   `json:"id"`
	ProviderID int64   `json:"providerId"`
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	Email      *string `json:"email"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

func cleanLinkEmail(email *string) *string {
	if email == nil {
		return nil
	}
	e := strings.TrimSpace(*email)
	if e == "" || len(e) > maxOIDCEmail || strings.ContainsAny(e, "\r\n") {
		return nil
	}
	return &e
}

// addOIDCLink inserts a link through ex.
func addOIDCLink(ctx context.Context, ex dbx.Execer, userID, providerID int64, subject string, email *string) (int64, error) {
	if subject == "" || len(subject) > maxOIDCSubject {
		return 0, ErrOIDCLinkNotFound
	}
	res, err := ex.ExecContext(ctx, `INSERT INTO oidc_links (user_id, provider_id, subject, email, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, providerID, subject, cleanLinkEmail(email), now())
	if isUniqueViolation(err) {
		if strings.Contains(err.Error(), "subject") {
			return 0, ErrOIDCSubjectTaken
		}
		return 0, ErrOIDCAlreadyLinked
	}
	if err != nil {
		return 0, fmt.Errorf("insert oidc link: %w", err)
	}
	return res.LastInsertId()
}

// AddOIDCLink links the user to a provider's subject (audited oidc_linked).
func AddOIDCLink(ctx context.Context, sqlDB *sql.DB, userID, providerID int64, subject string, email *string) (OIDCLink, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return OIDCLink{}, fmt.Errorf("begin link: %w", err)
	}
	defer tx.Rollback()
	// Which unique rule fails decides the error: check the subject first.
	var other int64
	switch err := tx.QueryRowContext(ctx, `SELECT user_id FROM oidc_links WHERE provider_id = ? AND subject = ?`, providerID, subject).Scan(&other); {
	case err == nil:
		return OIDCLink{}, ErrOIDCSubjectTaken
	case !errors.Is(err, sql.ErrNoRows):
		return OIDCLink{}, fmt.Errorf("check subject: %w", err)
	}
	id, err := addOIDCLink(ctx, tx, userID, providerID, subject, email)
	if err != nil {
		return OIDCLink{}, err
	}
	slug, err := providerSlug(ctx, tx, providerID)
	if err != nil {
		return OIDCLink{}, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "oidc_linked", ActorID: userID, TargetID: &userID, Detail: map[string]any{"provider": slug}}); err != nil {
		return OIDCLink{}, err
	}
	if err := tx.Commit(); err != nil {
		return OIDCLink{}, fmt.Errorf("commit link: %w", err)
	}
	return oidcLink(ctx, sqlDB, userID, id)
}

func providerSlug(ctx context.Context, q dbx.Querier, providerID int64) (string, error) {
	var slug string
	err := q.QueryRowContext(ctx, `SELECT slug FROM oidc_providers WHERE id = ?`, providerID).Scan(&slug)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrOIDCProviderNotFound
	}
	return slug, err
}

const oidcLinkCols = `l.id, l.provider_id, p.slug, p.name, l.email, l.created_at, l.last_used_at`

func scanLink(sc interface{ Scan(...any) error }) (OIDCLink, error) {
	var l OIDCLink
	var email, used sql.NullString
	if err := sc.Scan(&l.ID, &l.ProviderID, &l.Slug, &l.Name, &email, &l.CreatedAt, &used); err != nil {
		return l, err
	}
	if email.Valid {
		l.Email = &email.String
	}
	if used.Valid {
		l.LastUsedAt = &used.String
	}
	return l, nil
}

func oidcLink(ctx context.Context, sqlDB *sql.DB, userID, id int64) (OIDCLink, error) {
	l, err := scanLink(sqlDB.QueryRowContext(ctx, `SELECT `+oidcLinkCols+` FROM oidc_links l JOIN oidc_providers p ON p.id = l.provider_id
		WHERE l.id = ? AND l.user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return OIDCLink{}, ErrOIDCLinkNotFound
	}
	return l, err
}

// ListOIDCLinks returns the user's links, by id.
func ListOIDCLinks(ctx context.Context, sqlDB *sql.DB, userID int64) ([]OIDCLink, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT `+oidcLinkCols+` FROM oidc_links l JOIN oidc_providers p ON p.id = l.provider_id
		WHERE l.user_id = ? ORDER BY l.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list oidc links: %w", err)
	}
	defer rows.Close()
	out := []OIDCLink{}
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, fmt.Errorf("scan oidc link: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// OIDCLinkBySubject resolves a provider's subject to the linked user.
func OIDCLinkBySubject(ctx context.Context, sqlDB *sql.DB, providerID int64, subject string) (userID, linkID int64, err error) {
	err = sqlDB.QueryRowContext(ctx, `SELECT user_id, id FROM oidc_links WHERE provider_id = ? AND subject = ?`, providerID, subject).Scan(&userID, &linkID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, ErrOIDCLinkNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("find oidc link: %w", err)
	}
	return userID, linkID, nil
}

// TouchOIDCLink records a use of the link.
func TouchOIDCLink(ctx context.Context, sqlDB *sql.DB, linkID int64, at time.Time) error {
	_, err := sqlDB.ExecContext(ctx, `UPDATE oidc_links SET last_used_at = ? WHERE id = ?`, at.UTC().Format(time.RFC3339), linkID)
	return err
}

// otherSignInMethod is true when the user can still sign in without the
// link: a password, a passkey or another link.
const otherSignInMethod = `(EXISTS (SELECT 1 FROM users u WHERE u.id = ?1 AND u.hash <> '')
	OR EXISTS (SELECT 1 FROM passkeys k WHERE k.user_id = ?1)
	OR EXISTS (SELECT 1 FROM oidc_links o WHERE o.user_id = ?1 AND o.id <> ?2))`

// RemoveOIDCLink unlinks one of the user's links unless it is their last
// way to sign in (ErrLastSignInMethod); audited oidc_unlinked.
func RemoveOIDCLink(ctx context.Context, sqlDB *sql.DB, userID, linkID int64) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin unlink: %w", err)
	}
	defer tx.Rollback()
	var slug string
	err = tx.QueryRowContext(ctx, `SELECT p.slug FROM oidc_links l JOIN oidc_providers p ON p.id = l.provider_id
		WHERE l.id = ? AND l.user_id = ?`, linkID, userID).Scan(&slug)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOIDCLinkNotFound
	}
	if err != nil {
		return fmt.Errorf("load link: %w", err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM oidc_links WHERE id = ?2 AND user_id = ?1 AND `+otherSignInMethod, userID, linkID)
	if err != nil {
		return fmt.Errorf("unlink: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrLastSignInMethod
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "oidc_unlinked", ActorID: userID, TargetID: &userID, Detail: map[string]any{"provider": slug}}); err != nil {
		return err
	}
	return tx.Commit()
}

// HasPassword reports whether the user has a password (an account made
// through a provider has none until the person sets one).
func HasPassword(ctx context.Context, q dbx.Querier, userID int64) (bool, error) {
	var has bool
	err := q.QueryRowContext(ctx, `SELECT hash <> '' FROM users WHERE id = ?`, userID).Scan(&has)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrUserNotFound
	}
	return has, err
}

// CreateOIDCUser creates a password-less account linked to a provider's
// subject in one transaction, spending invite when it is not "" (a group
// invite joins the group). The email is stored unverified. groups are the
// values of the provider's groups claim (#379): what the rules map them to
// is read inside the transaction, after its first write (so a rule removed
// meanwhile grants nothing), its groups joined and the admin role given
// when a rule says so. ErrOIDCNotLinked when the provider was disabled or
// closed to sign-ups meanwhile. Audited oidc_user_created.
func CreateOIDCUser(ctx context.Context, sqlDB *sql.DB, invite string, nu NewUser, providerID int64, subject string, email *string, groups []string) (model.User, error) {
	nu.Hash, nu.EmailVerified, nu.Admin, nu.MustChange = "", false, false, false
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, fmt.Errorf("begin oidc registration: %w", err)
	}
	defer tx.Rollback()
	var u model.User
	if invite != "" {
		u, err = registerWithInviteTx(ctx, tx, invite, nu)
	} else {
		u, err = CreateUserWith(ctx, tx, nu)
	}
	if err != nil {
		return model.User{}, err
	}
	if _, err := addOIDCLink(ctx, tx, u.ID, providerID, subject, email); err != nil {
		return model.User{}, err
	}
	var slug string
	switch err := tx.QueryRowContext(ctx, `SELECT slug FROM oidc_providers WHERE id = ? AND enabled = 1 AND allow_signup = 1`, providerID).Scan(&slug); {
	case errors.Is(err, sql.ErrNoRows):
		return model.User{}, ErrOIDCNotLinked
	case err != nil:
		return model.User{}, fmt.Errorf("check provider: %w", err)
	}
	grant, err := MapOIDCGroups(ctx, tx, providerID, groups)
	if err != nil {
		return model.User{}, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "oidc_user_created", ActorID: u.ID, TargetID: &u.ID, Detail: map[string]any{"provider": slug}}); err != nil {
		return model.User{}, err
	}
	if err := applyOIDCGrant(ctx, tx, u.ID, slug, grant); err != nil {
		return model.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.User{}, fmt.Errorf("commit oidc registration: %w", err)
	}
	u.Admin = u.Admin || grant.Admin
	return u, nil
}
