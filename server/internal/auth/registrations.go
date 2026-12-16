package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
)

// The registration approval queue (#321, docs/contracts/auth/registrations.json).
// A waiting sign-up is a row of registration_requests, not an account: no
// users row exists until an administrator approves it, so no session, token,
// reset link, passkey or data can exist for it.

var (
	// ErrAccountPending: the right password of a waiting sign-up (no session).
	ErrAccountPending = errors.New("account waiting for approval")
	// ErrQueueFull: MaxWaitingRegistrations sign-ups are already waiting.
	ErrQueueFull = errors.New("registration queue full")
	// ErrRequestNotFound: no waiting sign-up with that id (decided or expired).
	ErrRequestNotFound = errors.New("registration request not found")
)

const (
	// RegistrationLifetime is how long a sign-up waits before it is deleted.
	RegistrationLifetime = 30 * 24 * time.Hour
	// MaxWaitingRegistrations caps the queue.
	MaxWaitingRegistrations = 200
	// MaxDecisionMessageRunes caps the administrator's message in a decision mail.
	MaxDecisionMessageRunes = 500
)

// RegistrationRequest is a waiting sign-up as an administrator sees it.
// Provider is the sign-in provider it came through (#379), null for a
// password sign-up; ProviderGroups the groups its groups claim maps to
// (pre-selected on approval) and ProviderAdmin whether it maps to the admin
// role, which an approval never gives.
type RegistrationRequest struct {
	ID             int64     `json:"id"`
	Username       string    `json:"username"`
	Email          *string   `json:"email"`
	CreatedAt      string    `json:"createdAt"`
	ExpiresAt      string    `json:"expiresAt"`
	Group          *NameRef  `json:"group"`
	Provider       *NameRef  `json:"provider"`
	ProviderGroups []NameRef `json:"providerGroups"`
	ProviderAdmin  bool      `json:"providerAdmin"`
}

// oidcRequest is the provider account of a waiting provider sign-up.
type oidcRequest struct {
	providerID int64
	subject    string
	email      *string
	grant      OIDCGroupGrant
}

// Decision is what a decided request leaves for its mail: the address as
// typed, the language picked at sign-up, and whether a mail is due (mail
// configured and an address given).
type Decision struct {
	Email    *string
	Language string
	Notified bool
	// Provider names the sign-in provider of an approved provider sign-up
	// (#379), "" otherwise.
	Provider string
}

// SubmitRegistration queues nu (its Hash already computed; the email
// unverified). invite, when set, is a group admin's invite (InviteQueues):
// one use is spent in the same transaction and the request carries its group.
// ErrUsernameTaken when an account or another waiting sign-up has the name,
// ErrQueueFull, ErrInviteInvalid.
func SubmitRegistration(ctx context.Context, sqlDB *sql.DB, nu NewUser, language, invite string) error {
	return submitRegistration(ctx, sqlDB, nu, language, invite, nil)
}

// submitRegistration is SubmitRegistration, for a provider account when o
// is set (ErrAccountPending when it already waits).
func submitRegistration(ctx context.Context, sqlDB *sql.DB, nu NewUser, language, invite string, o *oidcRequest) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin registration request: %w", err)
	}
	defer tx.Rollback()
	at := nowFunc().UTC()
	key := model.UsernameKey(nu.Username)
	// A write first, so concurrent submissions serialize before they count.
	if _, err := tx.ExecContext(ctx, `DELETE FROM registration_requests WHERE username_key = ? AND expires_at <= ?`,
		key, at.Format(time.RFC3339)); err != nil {
		return fmt.Errorf("drop an expired request: %w", err)
	}
	var oidcProvider, oidcSubject, oidcEmail, oidcGroups any
	oidcGroups, oidcAdmin := "[]", false
	if o != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM registration_requests WHERE oidc_provider_id = ? AND oidc_subject = ? AND expires_at <= ?`,
			o.providerID, o.subject, at.Format(time.RFC3339)); err != nil {
			return fmt.Errorf("drop an expired request: %w", err)
		}
		// Checked under the write lock: a provider deleted, disabled or
		// closed to sign-ups since the sign-in began queues nothing.
		var one int
		switch err := tx.QueryRowContext(ctx, `SELECT 1 FROM oidc_providers WHERE id = ? AND enabled = 1 AND allow_signup = 1`,
			o.providerID).Scan(&one); {
		case errors.Is(err, sql.ErrNoRows):
			return ErrOIDCNotLinked
		case err != nil:
			return fmt.Errorf("check provider: %w", err)
		}
		groups, err := json.Marshal(append([]int64{}, o.grant.Groups...))
		if err != nil {
			return err
		}
		oidcProvider, oidcSubject, oidcGroups, oidcAdmin = o.providerID, o.subject, string(groups), o.grant.Admin
		if o.email != nil {
			oidcEmail = *o.email
		}
	}
	var waiting int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM registration_requests WHERE expires_at > ?`,
		at.Format(time.RFC3339)).Scan(&waiting); err != nil {
		return fmt.Errorf("count requests: %w", err)
	}
	if waiting >= MaxWaitingRegistrations {
		return ErrQueueFull
	}
	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE username_key = ? OR username = ? COLLATE NOCASE`, key, nu.Username).Scan(&one)
	if err == nil {
		return ErrUsernameTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check username: %w", err)
	}
	var group any
	if invite != "" {
		var g sql.NullInt64
		err := tx.QueryRowContext(ctx, `
			UPDATE invites AS i SET uses = uses + 1 WHERE i.token_hash = ?1 AND `+inviteLive+` AND `+inviteMakesAccounts+`
			RETURNING group_id`, hashToken(invite), now()).Scan(&g)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInviteInvalid
		}
		if err != nil {
			return fmt.Errorf("spend invite: %w", err)
		}
		if g.Valid {
			group = g.Int64
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO registration_requests (username, username_key, hash, email, email_norm, language, group_id, terms_version, created_at, expires_at,
			oidc_provider_id, oidc_subject, oidc_email, oidc_groups, oidc_admin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nu.Username, key, nu.Hash, nu.Email, nu.EmailNorm, language, group, nu.TermsVersion,
		at.Format(time.RFC3339), at.Add(RegistrationLifetime).Format(time.RFC3339),
		oidcProvider, oidcSubject, oidcEmail, oidcGroups, oidcAdmin)
	if isUniqueViolation(err) && strings.Contains(err.Error(), "oidc_subject") {
		return ErrAccountPending
	}
	if isUniqueViolation(err) {
		return ErrUsernameTaken
	}
	if err != nil {
		return fmt.Errorf("insert registration request: %w", err)
	}
	return tx.Commit()
}

// InviteQueues reports whether a live invite that can create accounts sends
// its user to the queue in approval mode: true unless its creator is an
// active server admin now (a group admin's invite queues, #321).
// ErrInviteInvalid for every bad token.
func InviteQueues(ctx context.Context, sqlDB *sql.DB, token string) (bool, error) {
	var vouched bool
	err := sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM users v WHERE v.id = i.created_by AND v.admin = 1 AND v.disabled_at IS NULL)
		FROM invites i WHERE i.token_hash = ?1 AND `+inviteLive+` AND `+inviteMakesAccounts,
		hashToken(token), now()).Scan(&vouched)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrInviteInvalid
	}
	if err != nil {
		return false, fmt.Errorf("check invite: %w", err)
	}
	return !vouched, nil
}

// ListRegistrations returns the waiting sign-ups, oldest first (expired
// ones are not listed even before the janitor deletes them).
func ListRegistrations(ctx context.Context, sqlDB *sql.DB) ([]RegistrationRequest, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT r.id, r.username, r.email, r.created_at, r.expires_at, r.group_id, COALESCE(g.name, ''),
			r.oidc_provider_id, COALESCE(p.name, ''), r.oidc_admin,
			(SELECT COALESCE(json_group_array(json_object('id', ug.id, 'name', ug.name)), '[]')
			 FROM (SELECT u2.id, u2.name FROM json_each(r.oidc_groups) j JOIN user_groups u2 ON u2.id = j.value ORDER BY u2.name, u2.id) ug)
		FROM registration_requests r LEFT JOIN user_groups g ON g.id = r.group_id
		LEFT JOIN oidc_providers p ON p.id = r.oidc_provider_id
		WHERE r.expires_at > ? ORDER BY r.id`, now())
	if err != nil {
		return nil, fmt.Errorf("list registration requests: %w", err)
	}
	defer rows.Close()
	out := []RegistrationRequest{}
	for rows.Next() {
		var r RegistrationRequest
		var email sql.NullString
		var group, provider sql.NullInt64
		var groupName, providerName, mapped string
		if err := rows.Scan(&r.ID, &r.Username, &email, &r.CreatedAt, &r.ExpiresAt, &group, &groupName,
			&provider, &providerName, &r.ProviderAdmin, &mapped); err != nil {
			return nil, fmt.Errorf("scan registration request: %w", err)
		}
		r.ProviderGroups = []NameRef{}
		if err := json.Unmarshal([]byte(mapped), &r.ProviderGroups); err != nil {
			return nil, fmt.Errorf("read a request's provider groups: %w", err)
		}
		if provider.Valid {
			r.Provider = &NameRef{ID: provider.Int64, Name: providerName}
		}
		if email.Valid {
			r.Email = &email.String
		}
		if group.Valid {
			r.Group = &NameRef{ID: group.Int64, Name: groupName}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// waitingRequest is a request with what approval needs.
type waitingRequest struct {
	username, hash, language string
	email, emailNorm         *string
	termsVersion             int    // the terms accepted when signing up (#339)
	createdAt                string // when they were
	// A provider sign-up (#379): the account to link.
	oidcProvider sql.NullInt64
	oidcSubject  string
	oidcEmail    *string
}

func takeRequest(ctx context.Context, tx *sql.Tx, id int64) (waitingRequest, error) {
	var w waitingRequest
	var email, norm, subject, oidcEmail sql.NullString
	err := tx.QueryRowContext(ctx, `
		DELETE FROM registration_requests WHERE id = ? AND expires_at > ?
		RETURNING username, hash, email, email_norm, language, terms_version, created_at, oidc_provider_id, oidc_subject, oidc_email`, id, now()).
		Scan(&w.username, &w.hash, &email, &norm, &w.language, &w.termsVersion, &w.createdAt, &w.oidcProvider, &subject, &oidcEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return w, ErrRequestNotFound
	}
	if err != nil {
		return w, fmt.Errorf("take registration request: %w", err)
	}
	if email.Valid {
		w.email = &email.String
	}
	if norm.Valid {
		w.emailNorm = &norm.String
	}
	w.oidcSubject = subject.String
	if oidcEmail.Valid {
		w.oidcEmail = &oidcEmail.String
	}
	return w, nil
}

// ApproveRegistration makes the waiting sign-up an account (its password
// as chosen, its address unverified) and an active member of each group, and
// deletes the request, in one transaction. A provider sign-up (#379) gets no
// password and is linked to its provider account; the admin role its groups
// claim may map to is never given here. mailOK: mail is configured.
// ErrRequestNotFound, ErrGroupNotFound, ErrUsernameTaken (an account took the
// name meanwhile), ErrOIDCSubjectTaken (an account linked the provider
// account meanwhile), ErrOIDCProviderNotFound (its provider is gone),
// ErrOIDCProviderDisabled (its provider is turned off: the account could
// not sign in).
func ApproveRegistration(ctx context.Context, sqlDB *sql.DB, actorID, id int64, groupIDs []int64, mailOK bool) (model.User, Decision, error) {
	groups := slices.Clone(groupIDs)
	slices.Sort(groups)
	groups = slices.Compact(groups)
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, Decision{}, fmt.Errorf("begin approval: %w", err)
	}
	defer tx.Rollback()
	w, err := takeRequest(ctx, tx, id)
	if err != nil {
		return model.User{}, Decision{}, err
	}
	for _, g := range groups {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, g).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, Decision{}, ErrGroupNotFound
		}
		if err != nil {
			return model.User{}, Decision{}, fmt.Errorf("read group: %w", err)
		}
	}
	u, err := CreateUserWith(ctx, tx, NewUser{Username: w.username, Hash: w.hash, Email: w.email, EmailNorm: w.emailNorm,
		TermsVersion: w.termsVersion, TermsAcceptedAt: w.createdAt})
	if err != nil {
		return model.User{}, Decision{}, err
	}
	if w.oidcProvider.Valid {
		if err := linkApprovedOIDC(ctx, tx, u.ID, w); err != nil {
			return model.User{}, Decision{}, err
		}
	}
	for _, g := range groups {
		if err := ActivateMembership(ctx, tx, g, u.ID, RoleMember); err != nil {
			return model.User{}, Decision{}, err
		}
		if err := Audit(ctx, tx, AuditEvent{Action: "group_member_added", ActorID: actorID, TargetID: &u.ID,
			Detail: map[string]any{"groupId": g}}); err != nil {
			return model.User{}, Decision{}, err
		}
	}
	dec := Decision{Email: w.email, Language: w.language, Notified: mailOK && w.email != nil}
	if w.oidcProvider.Valid {
		if err := tx.QueryRowContext(ctx, `SELECT name FROM oidc_providers WHERE id = ?`, w.oidcProvider.Int64).Scan(&dec.Provider); err != nil {
			return model.User{}, Decision{}, fmt.Errorf("read provider name: %w", err)
		}
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "registration_approved", ActorID: actorID, TargetID: &u.ID,
		Detail: map[string]any{"count": len(groups), "notified": dec.Notified}}); err != nil {
		return model.User{}, Decision{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.User{}, Decision{}, fmt.Errorf("commit approval: %w", err)
	}
	return u, dec, nil
}

// linkApprovedOIDC links the account just made from a provider sign-up to
// its provider account (audited oidc_user_created, like a sign-up).
func linkApprovedOIDC(ctx context.Context, tx *sql.Tx, userID int64, w waitingRequest) error {
	var slug string
	var enabled bool
	switch err := tx.QueryRowContext(ctx, `SELECT slug, enabled FROM oidc_providers WHERE id = ?`, w.oidcProvider.Int64).Scan(&slug, &enabled); {
	case errors.Is(err, sql.ErrNoRows):
		return ErrOIDCProviderNotFound
	case err != nil:
		return fmt.Errorf("read provider: %w", err)
	case !enabled:
		return ErrOIDCProviderDisabled
	}
	var other int64
	switch err := tx.QueryRowContext(ctx, `SELECT user_id FROM oidc_links WHERE provider_id = ? AND subject = ?`,
		w.oidcProvider.Int64, w.oidcSubject).Scan(&other); {
	case err == nil:
		return ErrOIDCSubjectTaken
	case !errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("check subject: %w", err)
	}
	if _, err := addOIDCLink(ctx, tx, userID, w.oidcProvider.Int64, w.oidcSubject, w.oidcEmail); err != nil {
		return err
	}
	return Audit(ctx, tx, AuditEvent{Action: "oidc_user_created", ActorID: userID, TargetID: &userID, Detail: map[string]any{"provider": slug}})
}

// DenyRegistration deletes the waiting sign-up. The audit line names
// nobody: the person never had an account. ErrRequestNotFound.
func DenyRegistration(ctx context.Context, sqlDB *sql.DB, actorID, id int64, mailOK bool) (Decision, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Decision{}, fmt.Errorf("begin denial: %w", err)
	}
	defer tx.Rollback()
	w, err := takeRequest(ctx, tx, id)
	if err != nil {
		return Decision{}, err
	}
	dec := Decision{Email: w.email, Language: w.language, Notified: mailOK && w.email != nil}
	if err := Audit(ctx, tx, AuditEvent{Action: "registration_denied", ActorID: actorID,
		Detail: map[string]any{"notified": dec.Notified}}); err != nil {
		return Decision{}, err
	}
	if err := tx.Commit(); err != nil {
		return Decision{}, fmt.Errorf("commit denial: %w", err)
	}
	return dec, nil
}

// pruneRegistrations deletes the requests that waited RegistrationLifetime
// (one audit line with the count, naming nobody).
func pruneRegistrations(ctx context.Context, sqlDB *sql.DB, at time.Time) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin prune requests: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM registration_requests WHERE expires_at <= ?`, at.UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("prune registration requests: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "registration_expired", ActorName: "janitor",
		Detail: map[string]any{"count": n}}); err != nil {
		return err
	}
	return tx.Commit()
}

// pendingHash is the password hash of a live waiting sign-up with exactly
// this username ("" for none).
func pendingHash(ctx context.Context, q dbx.Querier, username string) (string, error) {
	var hash string
	err := q.QueryRowContext(ctx, `SELECT hash FROM registration_requests WHERE username = ? AND expires_at > ?`,
		username, now()).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return hash, err
}

// usernameWaiting reports whether a live waiting sign-up holds the name.
func usernameWaiting(ctx context.Context, q dbx.Querier, name string) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM registration_requests WHERE username_key = ? AND expires_at > ?`,
		model.UsernameKey(name), now()).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
