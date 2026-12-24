package workspaces

import (
	"context"
	"database/sql"

	"qinqin/internal/auth"
	"qinqin/internal/journal"
	"qinqin/internal/journalshare"
	"qinqin/internal/library"
	"qinqin/internal/study"
)

// Rule is what deleting a workspace does to one table with a workspace_id
// column. Keep is empty for a table whose rows of the workspace go, else
// the reason they stay: a rule has a reason exactly when it deletes nothing
// (TestARuleKeepsExactlyWhenItDeletesNothing). TestEveryWorkspaceTableHasADeleteRule
// fails on a table of the schema without a rule.
type Rule struct {
	Table string
	Keep  string
}

// rule is a Rule with its statement: del removes the workspace's rows on
// tx and notes in d what the caller must clean up after the commit.
type rule struct {
	Rule
	del func(ctx context.Context, tx *sql.Tx, d *Deleted, userID, id int64) error
}

// byWorkspace deletes every row of the workspace from table.
func byWorkspace(table string) rule {
	return rule{Rule: Rule{Table: table}, del: func(ctx context.Context, tx *sql.Tx, _ *Deleted, _, id int64) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE workspace_id = ?`, id)
		return err
	}}
}

// rules are the delete rules in the order Delete runs them: the study
// events, the keyed rows (user-global rows have no workspace and
// stay), the typed study rows (migration 038), the journal's documents
// (migration 044), the access tokens limited
// to the workspace, the library books with their bookmarks and highlights,
// the journal photos, the journal shares.
func rules() []rule {
	// The search index (#308) and its queue: the content's triggers already
	// remove what its deletes remove; these catch the rest of the workspace.
	out := []rule{byWorkspace("study_events"), byWorkspace("keyed_rows"), byWorkspace("reminder_facts"),
		byWorkspace("search_docs"), byWorkspace("search_dirty"),
		// What a default wrote in the workspace, and its deck grants (#314).
		byWorkspace("default_marks")}
	for _, table := range study.Tables() {
		out = append(out, byWorkspace(table))
	}
	for _, table := range journal.Tables() {
		out = append(out, byWorkspace(table))
	}
	return append(out,
		rule{Rule: Rule{Table: "access_tokens"}, del: deleteTokens},
		rule{Rule: Rule{Table: "library_books"}, del: func(ctx context.Context, tx *sql.Tx, d *Deleted, userID, id int64) error {
			books, err := library.DeleteWorkspaceBooks(ctx, tx, userID, id)
			d.Books = books
			return err
		}},
		rule{Rule: Rule{Table: "journal_photos"}, del: func(ctx context.Context, tx *sql.Tx, d *Deleted, userID, id int64) error {
			photos, err := journal.DeleteWorkspacePhotosTx(ctx, tx, userID, id)
			d.Photos = photos
			return err
		}},
		rule{Rule: Rule{Table: "shared_decks", Keep: "a published deck (#142) outlives the workspace it came from: " +
			"it is the author's publication, removed when they unpublish it or with their account"}},
		// The shares of the workspace's entries with their targets,
		// comments, notices and reports (#59).
		rule{Rule: Rule{Table: "journal_shares"}, del: func(ctx context.Context, tx *sql.Tx, _ *Deleted, userID, id int64) error {
			return journalshare.DeleteWorkspaceTx(ctx, tx, userID, id)
		}},
		// The person's challenge targets in the workspace (#334): they leave those challenges.
		byWorkspace("challenge_members"),
		rule{Rule: Rule{Table: "library_deletions", Keep: "the sync log of deleted library rows: the delete of " +
			"the books writes their rows here, so a device that pulls every workspace learns that the books, " +
			"bookmarks and highlights are gone; removed with the user and on a restore"}},
	)
}

// Rules lists the delete rule of every table with a workspace_id column.
func Rules() []Rule {
	var out []Rule
	for _, r := range rules() {
		out = append(out, r.Rule)
	}
	return out
}

// deleteTokens removes the access tokens limited to the workspace (foreign
// keys are off), audited like every other revocation.
func deleteTokens(ctx context.Context, tx *sql.Tx, _ *Deleted, userID, id int64) error {
	res, err := tx.ExecContext(ctx, `DELETE FROM access_tokens WHERE workspace_id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return auth.Audit(ctx, tx, auth.AuditEvent{Action: "token_revoked", ActorID: userID, TargetID: &userID,
			Detail: map[string]any{"scope": "workspace", "count": n}})
	}
	return nil
}

// Deleted names what a workspace delete removed whose files the caller
// removes after the commit: the library books (their content files) and
// the journal photos.
type Deleted struct {
	Books  []int64
	Photos []string
}

// Delete deletes one of the user's workspaces and everything scoped to it
// (rules) in one transaction. Foreign keys are not enforced in this
// database, so every table is deleted from explicitly; user-scoped data
// (overlays, own sentences, feature switches) is not the workspace's and
// stays. The first statement deletes the workspace row only when the user
// keeps another one: being a write, it takes SQLite's write lock before
// reading, so concurrent deletes serialise and two of them can never
// remove a user's last two workspaces together. Errors: ErrNotFound
// (unknown and foreign ids), ErrLastWorkspace (a user without any would
// get every installed language back as defaults on the next list).
func Delete(ctx context.Context, db *sql.DB, userID, id int64) (Deleted, error) {
	return deleteWorkspace(ctx, db, userID, id, false)
}

// derived names the workspace tables whose rows are no learner's work:
// the search index and its queue, and the reminder snapshot a client
// publishes. The ledger of a default's writes (default_marks) counts: a
// deck a group default grants is only a mark until the client copies it.
var derived = map[string]bool{"search_docs": true, "search_dirty": true, "reminder_facts": true}

// learnerRows narrows a table's rows to the learner's work where some are
// not: a "session" study event only says the app was opened in the
// workspace (the web app records one on the active workspace when it
// loads, so the first default before Setup ran), and keeps no workspace.
var learnerRows = map[string]string{"study_events": ` AND type <> 'session'`}

// Derived reports whether DeleteIfEmpty ignores table's rows.
func Derived(table string) bool { return derived[table] }

// DeleteIfEmpty is Delete for a workspace that holds nothing: when it has
// a name or settings, or any table of the rules other than the derived
// ones has a row of the workspace (learnerRows), it deletes nothing and returns ErrNotEmpty. Setup uses it to
// drop the untouched default workspaces of languages the learner did not
// pick; the check runs in the delete's transaction, so a write cannot
// slip in between.
func DeleteIfEmpty(ctx context.Context, db *sql.DB, userID, id int64) (Deleted, error) {
	return deleteWorkspace(ctx, db, userID, id, true)
}

// holdsSomething reports whether a table that is the learner's work has a
// row of workspace id.
func holdsSomething(ctx context.Context, tx *sql.Tx, id int64) (bool, error) {
	for _, r := range rules() {
		if r.del == nil || derived[r.Table] {
			continue
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM `+r.Table+` WHERE workspace_id = ?`+learnerRows[r.Table]+`)`, id).Scan(&n); err != nil {
			return false, err
		}
		if n == 1 {
			return true, nil
		}
	}
	return false, nil
}

func deleteWorkspace(ctx context.Context, db *sql.DB, userID, id int64, onlyEmpty bool) (Deleted, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Deleted{}, err
	}
	defer tx.Rollback()
	// With onlyEmpty the row itself must be untouched too: no name, no settings.
	res, err := tx.ExecContext(ctx, `
		DELETE FROM workspaces WHERE id = ?1 AND user_id = ?2
		AND EXISTS (SELECT 1 FROM workspaces WHERE user_id = ?2 AND id <> ?1)
		AND (?3 = 0 OR (name = '' AND settings = '{}'))`, id, userID, onlyEmpty)
	if err != nil {
		return Deleted{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return Deleted{}, err
	} else if n == 0 {
		owned, err := Owned(ctx, tx, userID, id)
		if err != nil {
			return Deleted{}, err
		}
		if owned {
			if onlyEmpty {
				var others bool
				if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM workspaces WHERE user_id = ? AND id <> ?)`,
					userID, id).Scan(&others); err != nil {
					return Deleted{}, err
				}
				if others {
					return Deleted{}, ErrNotEmpty // named, or with settings
				}
			}
			return Deleted{}, ErrLastWorkspace
		}
		return Deleted{}, ErrNotFound
	}
	if onlyEmpty {
		if full, err := holdsSomething(ctx, tx, id); err != nil {
			return Deleted{}, err
		} else if full {
			return Deleted{}, ErrNotEmpty
		}
	}
	var d Deleted
	for _, r := range rules() {
		if r.del == nil {
			continue // a kept table
		}
		if err := r.del(ctx, tx, &d, userID, id); err != nil {
			return Deleted{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Deleted{}, err
	}
	return d, nil
}
