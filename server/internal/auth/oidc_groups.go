package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"qinqin/internal/dbx"
)

// A provider's groups claim mapped to qinqin groups and the admin role
// (#379, docs/contracts/auth/oidc.json). The rules are an allow-list: only
// an exact value a rule names does anything, and only a rule marked admin
// grants the admin role, so a provider group that happens to be called
// "admin" grants nothing by itself. The rules apply when an account is made
// through the provider (a sign-up, or the approval of a waiting one).

var (
	// ErrOIDCGroupsClaim: the claim name is not 0-64 printable ASCII.
	ErrOIDCGroupsClaim = errors.New("oidc groups claim invalid")
	// ErrOIDCGroupRule: a rule's value is empty, too long or not plain
	// text, it names neither or both of a group and the admin role, it
	// repeats another, or there are too many.
	ErrOIDCGroupRule = errors.New("oidc group rule invalid")
)

const (
	maxOIDCGroupsClaim = 64
	maxOIDCGroupValue  = 256
	// MaxOIDCGroupRules caps a provider's rules.
	MaxOIDCGroupRules = 100
	// maxOIDCClaimValues caps the values read from one ID token.
	maxOIDCClaimValues = 512
)

// OIDCGroupRule is a stored rule: the exact claim value and what it grants,
// a group (Admin false) or the admin role (Group nil).
type OIDCGroupRule struct {
	Value string   `json:"value"`
	Group *NameRef `json:"group"`
	Admin bool     `json:"admin"`
}

// OIDCGroupRuleInput is a rule as an administrator sends it.
type OIDCGroupRuleInput struct {
	Value   string `json:"value"`
	GroupID *int64 `json:"groupId"`
	Admin   bool   `json:"admin"`
}

// OIDCGroupGrant is what a provider account's groups claim maps to.
type OIDCGroupGrant struct {
	// Groups are the qinqin groups, sorted, each once.
	Groups []int64
	// Admin: a rule grants the server admin role.
	Admin bool
}

func cleanOIDCGroupsClaim(claim string) (string, error) {
	if len(claim) > maxOIDCGroupsClaim {
		return "", ErrOIDCGroupsClaim
	}
	for _, r := range claim {
		if r < 0x21 || r > 0x7e {
			return "", ErrOIDCGroupsClaim
		}
	}
	return claim, nil
}

func cleanOIDCGroupValue(v string) bool {
	if v == "" || len(v) > maxOIDCGroupValue || strings.TrimSpace(v) != v {
		return false
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f || r == '�' {
			return false
		}
	}
	return true
}

// cleanOIDCGroupRules checks rules and that every group exists (through q).
func cleanOIDCGroupRules(ctx context.Context, q dbx.Querier, in []OIDCGroupRuleInput) ([]OIDCGroupRuleInput, error) {
	if len(in) > MaxOIDCGroupRules {
		return nil, ErrOIDCGroupRule
	}
	type key struct {
		value string
		group int64
	}
	seen := map[key]bool{}
	out := make([]OIDCGroupRuleInput, 0, len(in))
	for _, r := range in {
		if !cleanOIDCGroupValue(r.Value) || (r.GroupID == nil) != r.Admin {
			return nil, ErrOIDCGroupRule
		}
		k := key{value: r.Value}
		if r.GroupID != nil {
			k.group = *r.GroupID
			var one int
			err := q.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, *r.GroupID).Scan(&one)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrGroupNotFound
			}
			if err != nil {
				return nil, fmt.Errorf("read group: %w", err)
			}
		}
		if seen[k] {
			return nil, ErrOIDCGroupRule
		}
		seen[k] = true
		out = append(out, r)
	}
	return out, nil
}

// replaceOIDCGroupRules stores rules (already clean) as the provider's.
// The delete takes the write lock first, so the groups are checked again
// inside the transaction: a group deleted since the first check is
// ErrGroupNotFound, never a rule left behind.
func replaceOIDCGroupRules(ctx context.Context, tx *sql.Tx, providerID int64, rules []OIDCGroupRuleInput) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM oidc_group_rules WHERE provider_id = ?`, providerID); err != nil {
		return fmt.Errorf("clear oidc group rules: %w", err)
	}
	if _, err := cleanOIDCGroupRules(ctx, tx, rules); err != nil {
		return err
	}
	for _, r := range rules {
		if _, err := tx.ExecContext(ctx, `INSERT INTO oidc_group_rules (provider_id, value, group_id, admin) VALUES (?, ?, ?, ?)`,
			providerID, r.Value, r.GroupID, r.Admin); err != nil {
			return fmt.Errorf("insert oidc group rule: %w", err)
		}
	}
	return nil
}

// oidcGroupRules returns the rules of every provider, by provider.
func oidcGroupRules(ctx context.Context, q dbx.Querier) (map[int64][]OIDCGroupRule, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT r.provider_id, r.value, r.group_id, COALESCE(g.name, ''), r.admin
		FROM oidc_group_rules r LEFT JOIN user_groups g ON g.id = r.group_id ORDER BY r.provider_id, r.id`)
	if err != nil {
		return nil, fmt.Errorf("list oidc group rules: %w", err)
	}
	defer rows.Close()
	out := map[int64][]OIDCGroupRule{}
	for rows.Next() {
		var pid int64
		var r OIDCGroupRule
		var group sql.NullInt64
		var name string
		if err := rows.Scan(&pid, &r.Value, &group, &name, &r.Admin); err != nil {
			return nil, fmt.Errorf("scan oidc group rule: %w", err)
		}
		if group.Valid {
			r.Group = &NameRef{ID: group.Int64, Name: name}
		}
		out[pid] = append(out[pid], r)
	}
	return out, rows.Err()
}

// OIDCClaimValues reads a groups claim as ID tokens carry it: an array of
// strings, one string, or an object whose keys are the values (as some
// providers send roles). Anything else is no values. At most 512 values;
// values that no rule could name are dropped.
func OIDCClaimValues(raw any) []string {
	var vals []string
	switch v := raw.(type) {
	case string:
		vals = []string{v}
	case []any:
		for _, e := range v {
			if s, ok := e.(string); ok {
				vals = append(vals, s)
			}
		}
	case map[string]any:
		for k := range v {
			vals = append(vals, k)
		}
		sort.Strings(vals)
	}
	out := make([]string, 0, min(len(vals), maxOIDCClaimValues))
	for _, s := range vals {
		if len(out) == maxOIDCClaimValues {
			break
		}
		if cleanOIDCGroupValue(s) {
			out = append(out, s)
		}
	}
	return out
}

// MapOIDCGroups returns what the provider's rules grant for the claim
// values: only exact matches count.
func MapOIDCGroups(ctx context.Context, q dbx.Querier, providerID int64, values []string) (OIDCGroupGrant, error) {
	var g OIDCGroupGrant
	if len(values) == 0 {
		return g, nil
	}
	have := map[string]bool{}
	for _, v := range values {
		have[v] = true
	}
	rows, err := q.QueryContext(ctx, `
		SELECT r.value, r.group_id, r.admin FROM oidc_group_rules r
		WHERE r.provider_id = ? AND (r.group_id IS NULL OR EXISTS (SELECT 1 FROM user_groups u WHERE u.id = r.group_id))`, providerID)
	if err != nil {
		return g, fmt.Errorf("read oidc group rules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var value string
		var group sql.NullInt64
		var admin bool
		if err := rows.Scan(&value, &group, &admin); err != nil {
			return g, fmt.Errorf("scan oidc group rule: %w", err)
		}
		if !have[value] {
			continue
		}
		if admin {
			g.Admin = true
		} else if group.Valid {
			g.Groups = append(g.Groups, group.Int64)
		}
	}
	if err := rows.Err(); err != nil {
		return g, err
	}
	slices.Sort(g.Groups)
	g.Groups = slices.Compact(g.Groups)
	return g, nil
}

// applyOIDCGrant makes the new account u an active member of the grant's
// groups (those that still exist) and, when it says so, an administrator,
// audited as the account's own sign-up through provider slug.
func applyOIDCGrant(ctx context.Context, tx *sql.Tx, userID int64, slug string, g OIDCGroupGrant) error {
	for _, id := range g.Groups {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, id).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read group: %w", err)
		}
		if err := ActivateMembership(ctx, tx, id, userID, RoleMember); err != nil {
			return err
		}
		if err := Audit(ctx, tx, AuditEvent{Action: "group_member_added", ActorID: userID, TargetID: &userID,
			Detail: map[string]any{"groupId": id, "provider": slug}}); err != nil {
			return err
		}
	}
	if !g.Admin {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET admin = 1, updated_at = ?2 WHERE id = ?1`, userID, now()); err != nil {
		return fmt.Errorf("grant admin: %w", err)
	}
	return Audit(ctx, tx, AuditEvent{Action: "admin_granted", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"provider": slug}})
}
