package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/journalshare"
)

// The rows a restore keeps (access tokens, the rows that name a workspace, the appearance row) and how they follow
// the restored workspaces.

// remapTokenWorkspaces moves the user's workspace-limited access tokens to
// the restored workspaces (old id -> new id of the archive) and deletes the
// ones whose workspace the archive does not hold, with one token_revoked
// audit row (scope "restore") when any went.
func remapTokenWorkspaces(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	rs, err := tx.QueryContext(ctx, `SELECT id, workspace_id FROM access_tokens WHERE user_id = ? AND workspace_id IS NOT NULL`, userID)
	if err != nil {
		return fmt.Errorf("backup: read access tokens: %w", err)
	}
	type bound struct{ id, ws int64 }
	var list []bound
	for rs.Next() {
		var b bound
		if err := rs.Scan(&b.id, &b.ws); err != nil {
			rs.Close()
			return fmt.Errorf("backup: scan access token: %w", err)
		}
		list = append(list, b)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	var dropped int64
	for _, b := range list {
		if to, ok := ws[b.ws]; ok {
			if _, err := tx.ExecContext(ctx, `UPDATE access_tokens SET workspace_id = ? WHERE id = ?`, to, b.id); err != nil {
				return fmt.Errorf("backup: remap access token: %w", err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM access_tokens WHERE id = ?`, b.id); err != nil {
			return fmt.Errorf("backup: drop access token: %w", err)
		}
		dropped++
	}
	if dropped == 0 {
		return nil
	}
	return auth.Audit(ctx, tx, auth.AuditEvent{Action: "token_revoked", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"scope": "restore", "count": dropped}})
}

// keptWorkspaceTable is a table kept on restore (auth.RestoreKeep) whose
// rows name a workspace of the user, with what happens to a row of a
// workspace the archive does not hold: what a workspace delete does
// (workspaces.Rules), or nothing when the row outlives its workspace.
type keptWorkspaceTable struct {
	name     string
	unmapped func(ctx context.Context, tx *sql.Tx, userID, workspaceID int64) error
}

func deleteByWorkspace(table string) func(context.Context, *sql.Tx, int64, int64) error {
	return func(ctx context.Context, tx *sql.Tx, userID, id int64) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE user_id = ? AND workspace_id = ?`, userID, id)
		return err
	}
}

// keptWorkspaceTables are remapped by remapKeptWorkspaceRows; access_tokens
// has its own remap (remapTokenWorkspaces, audited). The guard test
// TestEveryKeptWorkspaceTableIsRemapped holds the list to the registry.
var keptWorkspaceTables = []keptWorkspaceTable{
	{name: "reminder_facts", unmapped: deleteByWorkspace("reminder_facts")},
	{name: "journal_shares", unmapped: journalshare.DeleteWorkspaceTx},
	{name: "shared_decks"}, // a published deck outlives the workspace it came from
	{name: "challenge_members", unmapped: deleteByWorkspace("challenge_members")},
}

// RemappedWorkspaceTables names every table kept on restore whose
// workspace_id a restore moves to the workspace's new id.
func RemappedWorkspaceTables() []string {
	out := []string{"access_tokens"}
	for _, t := range keptWorkspaceTables {
		out = append(out, t.name)
	}
	return out
}

// remapKeptWorkspaceRows moves the user's kept rows from the old workspace
// ids to the new ones in one statement per table (a CASE over the old id, so
// an id that is both old and new cannot be moved twice), after handling the
// rows of workspaces the archive does not hold. The reactions to the user's
// milestones carry the workspace in their item id ("m:<workspace>:<id>").
func remapKeptWorkspaceRows(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	olds := make([]int64, 0, len(ws))
	for old := range ws {
		olds = append(olds, old)
	}
	slices.Sort(olds)
	for _, t := range keptWorkspaceTables {
		rs, err := tx.QueryContext(ctx, `SELECT DISTINCT workspace_id FROM `+t.name+` WHERE user_id = ?`, userID)
		if err != nil {
			return fmt.Errorf("backup: read %s: %w", t.name, err)
		}
		var gone []int64
		for rs.Next() {
			var id int64
			if err := rs.Scan(&id); err != nil {
				rs.Close()
				return fmt.Errorf("backup: scan %s: %w", t.name, err)
			}
			if _, ok := ws[id]; !ok {
				gone = append(gone, id)
			}
		}
		if err := closeRows(rs); err != nil {
			return err
		}
		if t.unmapped != nil {
			for _, id := range gone {
				if err := t.unmapped(ctx, tx, userID, id); err != nil {
					return fmt.Errorf("backup: %s of a workspace outside the archive: %w", t.name, err)
				}
			}
		}
		if len(olds) == 0 {
			continue
		}
		var b strings.Builder
		args := make([]any, 0, 3*len(olds)+1)
		b.WriteString(`UPDATE ` + t.name + ` SET workspace_id = CASE workspace_id`)
		for _, old := range olds {
			b.WriteString(` WHEN ? THEN ?`)
			args = append(args, old, ws[old])
		}
		b.WriteString(` END WHERE user_id = ? AND workspace_id IN (?` + strings.Repeat(`, ?`, len(olds)-1) + `)`)
		args = append(args, userID)
		for _, old := range olds {
			args = append(args, old)
		}
		if _, err := tx.ExecContext(ctx, b.String(), args...); err != nil {
			return fmt.Errorf("backup: remap %s: %w", t.name, err)
		}
	}
	return remapMilestoneReactions(ctx, tx, userID, ws)
}

// remapMilestoneReactions gives the reactions to the user's milestone items
// the item id of the restored workspace. A reaction to a milestone of a
// workspace the archive does not hold stays, as after a workspace delete.
func remapMilestoneReactions(ctx context.Context, tx *sql.Tx, userID int64, ws map[int64]int64) error {
	rs, err := tx.QueryContext(ctx, `SELECT item_id, user_id FROM activity_reactions WHERE target_id = ? AND item_id LIKE 'm:%'`, userID)
	if err != nil {
		return fmt.Errorf("backup: read reactions: %w", err)
	}
	type reaction struct {
		item string
		by   int64
	}
	var list []reaction
	for rs.Next() {
		var r reaction
		if err := rs.Scan(&r.item, &r.by); err != nil {
			rs.Close()
			return fmt.Errorf("backup: scan reaction: %w", err)
		}
		list = append(list, r)
	}
	if err := closeRows(rs); err != nil {
		return err
	}
	for _, r := range list {
		wsPart, rest, ok := strings.Cut(strings.TrimPrefix(r.item, "m:"), ":")
		if !ok {
			continue
		}
		old, err := strconv.ParseInt(wsPart, 10, 64)
		if err != nil {
			continue
		}
		to, ok := ws[old]
		if !ok {
			continue
		}
		item := "m:" + strconv.FormatInt(to, 10) + ":" + rest
		if _, err := tx.ExecContext(ctx, `UPDATE OR IGNORE activity_reactions SET item_id = ? WHERE target_id = ? AND item_id = ? AND user_id = ?`,
			item, userID, r.item, r.by); err != nil {
			return fmt.Errorf("backup: remap reaction: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM activity_reactions WHERE target_id = ? AND item_id = ? AND user_id = ?`, userID, r.item, r.by); err != nil {
			return fmt.Errorf("backup: remap reaction: %w", err)
		}
	}
	return nil
}

// appearanceKey is the account's appearance row (the theme choice and the
// reading settings; api/permissions.go gates its theme choice).
const appearanceKey = "appearance"

// keptRow is a keyed row a restore puts back as it was.
type keptRow struct {
	data     json.RawMessage
	version  int64
	modified sql.NullString
}

// withoutMember is raw (a JSON object) without key, and whether it had it.
func withoutMember(raw json.RawMessage, key string) (json.RawMessage, bool) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return raw, false
	}
	if _, ok := obj[key]; !ok {
		return raw, false
	}
	delete(obj, key)
	out, err := json.Marshal(obj)
	if err != nil {
		return raw, false
	}
	return out, true
}
