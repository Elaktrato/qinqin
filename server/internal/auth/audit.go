package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"qinqin/internal/dbx"
)

// ErrAuditDetail marks an audit event whose detail could hold a secret.
var ErrAuditDetail = errors.New("audit detail may hold a secret")

// AuditEvent is one row of auth_audit. ActorID 0 means no actor (a system
// action); TargetID nil means no target. The names are copied from users
// when the row is written, so they survive the user's deletion.
type AuditEvent struct {
	Action    string
	ActorName string // label for a system action (ActorID 0), such as "cli"
	ActorID   int64
	TargetID  *int64
	Detail    map[string]any // small, non-secret facts: scope, field, count
}

// auditKeys is the whole vocabulary of audit detail. A key outside it is
// refused, so a secret (password, token, code, address, host) cannot reach
// the log by naming; add a key here on purpose when a new action needs one.
var auditKeys = map[string]bool{
	"scope": true, "revoked": true, "forced": true, "signedOutOthers": true,
	"field": true, "to": true, "maxUses": true, "uses": true, "count": true, "enabled": true,
	"admin": true,
	// Personal access tokens: the row id, the expiry in days, whether the
	// token is limited to a workspace, and how many tokens a containment
	// action revoked. Never the name (user text) or the hint.
	"tokenId": true, "days": true, "limited": true, "tokens": true,
	// Storage actions (#310): how many bytes a removal freed.
	"bytes": true,
	// Storage quotas (#317): the limits a change set, in bytes (0: no
	// limit; a key left out is not set).
	"total": true, "books": true, "journalPhotos": true, "avatars": true,
	// Updates (#153, #155): the provider kind, whether the backup gate was
	// skipped, a failure's kind code; whether a server backup held the
	// database. Never a URL or a token.
	"provider": true, "backupSkipped": true, "reason": true, "db": true,
	// Passkeys (#156): the row id of a passkey and how many a reset removed.
	// Never the label, the credential id or the key.
	"passkeyId": true, "passkeys": true,
	// Groups (#313): the group's id (never its name, which is user text);
	// a role change's new role goes in "to", a removal's member count in "count".
	"groupId": true,
	// Registration approval (#321): whether a decision mail was queued.
	// Never the administrator's message.
	"notified": true,
	// Announcements (#320): the announcement's id (never its text).
	"announcementId": true,
	// Safety (#329): the report's id and the target's kind (a fixed name,
	// such as user or deck); the reason and the action are fixed codes in
	// "reason" and "to". Never the note or a warning's message.
	"reportId": true, "kind": true,
	// Shared decks (#142): the deck's id on a takedown or an approval.
	"deckId": true,
	// Dictionary corrections (#333): the correction's id; its kind goes in
	// "kind", its group in "groupId". Never the text, the reason or the note.
	"correctionId": true,
	// Uninstalls and removals (#367): a pack's manifest id (chosen by the
	// pack's maker; its type goes in "kind") and a language code. The AI
	// endpoint removal uses "provider" (the endpoint's server-made id).
	"packId": true, "language": true,
	// Group books (#583): the shared book's row id (never its title); the
	// group goes in "groupId".
	"bookId": true,
	// AI budgets (#342): the monthly limit of calls a change set ("tokens"
	// is its token limit; a key left out is not set). The server's key
	// uses "field" and "to", and "provider" (a provider id).
	"calls": true,
	// Branding and legal pages (#339): the published version of the terms
	// (a legal page's kind goes in "kind", its language count in "count").
	"termsVersion": true,
	// Problem reports: the report's id (its new status goes in "to"; never the person's text, the note or the
	// issue address) and a reader key's id (never its name or the key).
	"problemReportId": true, "keyId": true,
	// The first start's languages (Setup): the meaning languages besides
	// English, as codes ("language" holds the study languages, "count" the
	// packs installed).
	"meanings": true,
	// Sign-in providers (#337) use "provider" (the provider's slug, chosen by
	// an administrator) and "field"; never a subject, an email or a token.
}

// maxAuditValue caps a string detail value (in bytes).
const maxAuditValue = 64

func checkAuditDetail(d map[string]any) error {
	for k, v := range d {
		if !auditKeys[k] {
			return fmt.Errorf("%w: key %q is not allowed", ErrAuditDetail, k)
		}
		switch x := v.(type) {
		case bool, int, int32, int64, uint, uint32, uint64, float64:
		case string:
			if len(x) > maxAuditValue {
				return fmt.Errorf("%w: value of %q is too long", ErrAuditDetail, k)
			}
		default:
			return fmt.Errorf("%w: value of %q must be a short string, number or boolean", ErrAuditDetail, k)
		}
	}
	return nil
}

// Audit writes e through ex (a *sql.DB or a *sql.Tx, so a state change and
// its audit row can commit together).
func Audit(ctx context.Context, ex dbx.Execer, e AuditEvent) error {
	if err := checkAuditDetail(e.Detail); err != nil {
		return err
	}
	detail := "{}"
	if len(e.Detail) > 0 {
		b, err := json.Marshal(e.Detail)
		if err != nil {
			return fmt.Errorf("audit detail: %w", err)
		}
		detail = string(b)
	}
	var actor any
	if e.ActorID != 0 {
		actor = e.ActorID
	}
	var target any
	if e.TargetID != nil {
		target = *e.TargetID
	}
	_, err := ex.ExecContext(ctx, `
		INSERT INTO auth_audit (at, action, actor_id, actor_name, target_id, target_name, detail)
		VALUES (?, ?, ?, COALESCE((SELECT username FROM users WHERE id = ?), ?),
		        ?, COALESCE((SELECT username FROM users WHERE id = ?), ''), ?)`,
		now(), e.Action, actor, actor, e.ActorName, target, target, detail)
	if err != nil {
		return fmt.Errorf("write audit %s: %w", e.Action, err)
	}
	return nil
}
