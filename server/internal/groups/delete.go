package groups

import (
	"context"
	"database/sql"
	"fmt"

	"qinqin/internal/activityfeed"
	"qinqin/internal/announcements"
	"qinqin/internal/classes"
	"qinqin/internal/dbx"
	"qinqin/internal/groupboard"
	"qinqin/internal/notify"
	"qinqin/internal/pack"
)

// Rule is what Delete does with one table that refers to groups (a group_id,
// owner_group_id or scope_group column, or a foreign key to user_groups). Keep is empty
// when the group's rows go, else why they stay (without the group). Also
// names the other group tables the same rule handles. TestEveryGroupTable
// HasADeleteRule fails for a table with no rule. Rows that name a group's
// content only by id in a text column (the inbox's ref and dedupe) are not
// found by that guard; notify.ForgetGroup clears them.
type Rule struct {
	Table string
	Also  []string
	Keep  string
}

// rule is a Rule with its statements (?1 is the group's id) or a function
// run in their place.
type rule struct {
	Rule
	sql []string
	fn  func(ctx context.Context, tx *sql.Tx, id int64) error
}

// gone deletes the group's rows of table.
func gone(table string) rule {
	return rule{Rule: Rule{Table: table}, sql: []string{`DELETE FROM ` + table + ` WHERE group_id = ?1`}}
}

// deleteRules are the rules in the order Delete runs them, after the group
// row itself and the inbox items about its content.
var deleteRules = []rule{
	gone("group_members"),
	gone("invites"),
	// A provider's group rules that grant this group (#379).
	gone("oidc_group_rules"),
	// A waiting sign-up from a group admin's invite stays in the queue
	// without its group (#321).
	{Rule: Rule{Table: "registration_requests", Keep: "a waiting sign-up stays in the queue without its group (#321)"},
		sql: []string{`UPDATE registration_requests SET group_id = NULL WHERE group_id = ?1`}},
	// Its announcements (#320): the group leaves every audience; one left
	// without groups goes, never widened to everyone.
	{Rule: Rule{Table: "announcements", Also: []string{"announcement_groups"}},
		fn: func(ctx context.Context, tx *sql.Tx, id int64) error { return announcements.ForgetGroup(ctx, tx, id) }},
	// Its reports and warnings (#329) stay with the server, without the group.
	{Rule: Rule{Table: "reports", Keep: "moderation records stay with the server, without the group (#329)"},
		sql: []string{`UPDATE reports SET group_id = NULL WHERE group_id = ?1`}},
	{Rule: Rule{Table: "safety_warnings", Keep: "moderation records stay with the server, without the group (#329)"},
		sql: []string{`UPDATE safety_warnings SET group_id = NULL WHERE group_id = ?1`}},
	// A group admin's hide (#329, migration 103: hidden_content.scope_group)
	// keeps hiding the item everywhere; a deleted group's hides stay until a
	// server admin lifts them.
	{Rule: Rule{Table: "hidden_content", Keep: "the item stays hidden: a deleted group's hide (scope_group) stays until a server admin lifts it (migration 103)"}},
	gone("inactivity_exempt_groups"), // its exemption from the inactive account policy (#341)
	gone("group_usage_days"),         // the dashboard's kept days (#382)
	// Its shared decks (#142, migration 098) go with it, never widened to
	// everyone, with their ratings, imports and comments (#336), reports
	// and hidden marks.
	{Rule: Rule{Table: "shared_decks"}, sql: []string{
		`DELETE FROM reports WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1))`,
		`DELETE FROM hidden_content WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1))`,
		`DELETE FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_deck_ratings WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_deck_imports WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM reports WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_decks WHERE group_id = ?1`,
	}},
	// Its challenges (#334, migration 101) with every target, and its switch.
	{Rule: Rule{Table: "challenges"}, sql: []string{
		`DELETE FROM challenge_members WHERE challenge_id IN (SELECT id FROM challenges WHERE group_id = ?1)`,
		`DELETE FROM challenges WHERE group_id = ?1`,
	}},
	gone("challenge_group_settings"),
	// Its library shares (#322, migration 095): a book shared with no other
	// group is no longer shared, so its reports and hidden marks go (as
	// libraryshare.RemoveFromGroup does); members' linked copies are pruned
	// when they next read.
	{Rule: Rule{Table: "library_shares"}, sql: []string{
		`DELETE FROM reports WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE group_id = ?1)
			AND content_id NOT IN (SELECT book_id FROM library_shares WHERE group_id <> ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE group_id = ?1)
			AND content_id NOT IN (SELECT book_id FROM library_shares WHERE group_id <> ?1)`,
		`DELETE FROM library_shares WHERE group_id = ?1`,
	}},
	// Its journal share targets (#59, migration 094): the shares stay with
	// their other targets.
	gone("journal_share_targets"),
	// Its storage quota (#317, migration 090).
	{Rule: Rule{Table: "storage_quotas"}, sql: []string{`DELETE FROM storage_quotas WHERE scope = 'group' AND group_id = ?1`}},
	// Its AI budget (#342, migration 132).
	{Rule: Rule{Table: "ai_budgets"}, sql: []string{`DELETE FROM ai_budgets WHERE scope = 'group' AND group_id = ?1`}},
	// Its shared notes (#332, migration 096) with their votes, reports and
	// hidden marks.
	{Rule: Rule{Table: "shared_notes"}, sql: []string{
		`DELETE FROM reports WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM shared_note_votes WHERE note_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM shared_notes WHERE group_id = ?1`,
	}},
	// Its dictionary corrections (#333, migration 097) with their reports
	// and hidden marks.
	{Rule: Rule{Table: "dictionary_corrections"}, sql: []string{
		`DELETE FROM reports WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE group_id = ?1)`,
		`DELETE FROM dictionary_corrections WHERE group_id = ?1`,
	}},
	// Its assignments (#187, migration 100) with the students' marks.
	{Rule: Rule{Table: "class_assignments"}, sql: classes.ForgetGroupSQL},
	// It leaves everyone's activity feed sharing (#335, migration 102).
	{Rule: Rule{Table: "activity_groups"}, sql: []string{activityfeed.ForgetGroupSQL}},
	// Its weekly board.
	{Rule: Rule{Table: "group_board_members"}, sql: []string{groupboard.ForgetGroupSQL}},
	// Its permissions (#319, migration 081).
	gone("group_permissions"),
	// Its dictionaries and frequency lists (#318, migration 091) go with
	// everything they made.
	{Rule: Rule{Table: "dictionaries", Also: []string{"frequency_packs"}}, sql: pack.PurgeScopedSQL(pack.PurgeGroup)},
	// Its default profile (#314, migration 087).
	gone("group_default_profiles"),
}

// Rules lists what Delete does with each table that refers to groups.
func Rules() []Rule {
	out := make([]Rule, len(deleteRules))
	for i, r := range deleteRules {
		out[i] = r.Rule
	}
	return out
}

// Delete removes a group and everything that is only the group's, and
// clears it from what outlives it (deleteRules), in one transaction
// (foreign keys do not cascade here: db.go, decision #1).
func (s *Store) Delete(ctx context.Context, actorID, id int64) error {
	tx, err := dbx.BeginWrite(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("begin delete group: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM user_groups WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	var members int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_members WHERE group_id = ?`, id).Scan(&members); err != nil {
		return fmt.Errorf("count group members: %w", err)
	}
	// The inbox items about the group's challenges, announcements, shared
	// decks, notes and accepted corrections (#365), before those rows go.
	if err := notify.ForgetGroup(ctx, tx, id); err != nil {
		return err
	}
	for _, r := range deleteRules {
		if r.fn != nil {
			if err := r.fn(ctx, tx.Tx, id); err != nil {
				return err
			}
		}
		for _, q := range r.sql {
			if _, err := tx.ExecContext(ctx, q, id); err != nil {
				return fmt.Errorf("delete group: %s: %w", r.Table, err)
			}
		}
	}
	if err := audit(ctx, tx.Tx, "group_deleted", actorID, nil, id, map[string]any{"count": members}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete group: %w", err)
	}
	return nil
}

// forgetMember drops what a person who leaves (or is removed from) a group
// had there: their marks of its assignments (#187), the group in their
// activity feed sharing (#335) and their place on its weekly board.
func forgetMember(ctx context.Context, tx *sql.Tx, groupID, userID int64) error {
	for _, q := range []string{classes.ForgetMemberSQL, activityfeed.ForgetMemberSQL, groupboard.ForgetMemberSQL} {
		if _, err := tx.ExecContext(ctx, q, groupID, userID); err != nil {
			return fmt.Errorf("forget member: %w", err)
		}
	}
	return nil
}
