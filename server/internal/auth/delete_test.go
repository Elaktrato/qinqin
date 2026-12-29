package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/auth"
)

// seedSQL gives one row per registry table for user ?1 (and, where the
// primary key needs it, a value derived from ?1 so two users can coexist).
var seedSQL = map[string][]string{
	"workspaces":                {`INSERT INTO workspaces (user_id, language, name, updated_at) VALUES (?1, 'zh', 'w', 't')`},
	"study_events":              {`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES ('ev' || ?1, ?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'd', 't', 'review', '{}', 't')`},
	"feature_switches":          {`INSERT INTO feature_switches (user_id, feature, enabled, updated_at) VALUES (?1, 'journal', 0, 't')`},
	"keyed_rows":                {`INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?1, NULL, 'home-layout', '{}', 1, 't', 't')`},
	"user_edits":                {`INSERT INTO user_edits (user_id, entry_id, updated_at) VALUES (?1, 1, 't')`},
	"sentences":                 {`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at) VALUES (1, 'user', ?1, 'h', 'p', 't', 't')`},
	"example_drafts":            {`INSERT INTO example_drafts (user_id, entry_id, request_id, hanzi, pinyin, translation, level, provider, model, created_at) VALUES (?1, 1, 'r', 'h', '', 't', 'beginner', 'p', 'm', 't')`},
	"example_generations":       {`INSERT INTO example_generations (user_id, entry_id, request_id, level, dropped, provider, model, created_at) VALUES (?1, 1, 'r', 'beginner', 0, 'p', 'm', 't')`},
	"picture_reports":           {`INSERT INTO picture_reports (user_id, entry_id, language, pack_id, concept, reason, created_at) VALUES (?1, 1, 'zh', 'p', 'c', 'wrong', 't')`},
	"example_reports":           {`INSERT INTO example_reports (user_id, entry_id, language, hanzi, pinyin, translation, reason, level, provider, model, created_at) VALUES (?1, 1, 'zh', 'h', '', 't', 'other', 'beginner', 'p', 'm', 't')`},
	"library_books":             {`INSERT INTO library_books (user_id, workspace_id, language, title, created_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'zh', 'B', 't')`},
	"library_bookmarks":         {`INSERT INTO library_bookmarks (user_id, book_id, position, created_at) VALUES (?1, (SELECT id FROM library_books WHERE user_id = ?1), '0:0', 't')`},
	"library_highlights":        {`INSERT INTO library_highlights (user_id, book_id, chapter, paragraph, start_cp, end_cp, text, created_at, updated_at) VALUES (?1, (SELECT id FROM library_books WHERE user_id = ?1), 0, 0, 0, 1, 'x', 't', 't')`},
	"study_cards":               {`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, created_at, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'c', 'vocab', 1, 't', 1, 't', 't')`},
	"study_decks":               {`INSERT INTO study_decks (user_id, workspace_id, id, name, created_at, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'd', 'n', 't', 1, 't', 't')`},
	"study_deck_settings":       {`INSERT INTO study_deck_settings (user_id, workspace_id, deck_id, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'general', 1, 't', 't')`},
	"study_limits":              {`INSERT INTO study_limits (user_id, workspace_id, deck_id, new_set, reviews_set, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), '', 0, 0, 1, 't', 't')`},
	"study_fsrs_sets":           {`INSERT INTO study_fsrs_sets (user_id, workspace_id, id, w, created_at, source, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 's', '[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]', 't', 'imported', 1, 't', 't')`},
	"study_fsrs_active":         {`INSERT INTO study_fsrs_active (user_id, workspace_id, version, updated_at, modified_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 1, 't', 't')`},
	"library_deletions":         {`INSERT INTO library_deletions (user_id, collection, row_id, workspace_id, deleted_at) VALUES (?1, 'books', 1000 + ?1, 1, 't')`},
	"user_time_zones":           {`INSERT INTO user_time_zones (user_id, seq, zone, created_at) VALUES (?1, 0, 'UTC', 't')`},
	"journal_entries":           {`INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at) VALUES (?1, 1, 'e', '2026-11-19', '', 't', 'typed', 't', 't')`},
	"journal_reviews":           {`INSERT INTO journal_reviews (user_id, workspace_id, entry_id, text_hash, annotations, overall, model, dropped, created_at) VALUES (?1, 1, 'e', 'h', '[]', '{}', 'm', '{}', 't')`},
	"journal_suggestions":       {`INSERT INTO journal_suggestions (user_id, workspace_id, items, model, created_at) VALUES (?1, 1, '[]', 'm', 't')`},
	"journal_settings":          {`INSERT INTO journal_settings (user_id, workspace_id, guidance, explanation_language, updated_at) VALUES (?1, 1, '', 'en', 't')`},
	"journal_conversations":     {`INSERT INTO journal_conversations (user_id, workspace_id, id, topic, level, created_at, updated_at) VALUES (?1, 1, 'c', '', 'beginner', 't', 't')`},
	"journal_messages":          {`INSERT INTO journal_messages (user_id, workspace_id, conversation_id, seq, role, text, annotations, turn_id, created_at) VALUES (?1, 1, 'c', 1, 'partner', 'x', '[]', 't1', 't')`},
	"journal_followups":         {`INSERT INTO journal_followups (user_id, workspace_id, source, source_id, threads, not_mistakes, updated_at) VALUES (?1, 1, 'entry', 'e', '[]', '[]', 't')`},
	"translation_exercises":     {`INSERT INTO translation_exercises (user_id, workspace_id, id, prompt_key, prompt, answer, annotations, translations, created_at) VALUES (?1, 1, 'x', 'tatoeba:1', '{}', 'a', '[]', '[]', 't')`},
	"user_themes":               {`INSERT INTO user_themes (user_id, theme_id, data, created_at, updated_at) VALUES (?1, 'own-x', '{}', 't', 't')`},
	"translation_prompt_drafts": {`INSERT INTO translation_prompt_drafts (user_id, workspace_id, id, seq, text, language, level, created_at) VALUES (?1, 1, 'd', 1, 'a', 'en', 'beginner', 't')`},
	"reminder_facts":            {`INSERT INTO reminder_facts (user_id, workspace_id, as_of, data, updated_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 't', '{}', 't')`},
	"push_subscriptions":        {`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, created_at) VALUES (?1, 'https://push.example/' || ?1, 'k', 'a', 't')`},
	"reminder_deliveries":       {`INSERT INTO reminder_deliveries (user_id, channel, kind, day, sent_at, outcome) VALUES (?1, 'email', 'due', '2026-11-25', 't', 'sent')`},
	"user_avatars":              {`INSERT INTO user_avatars (user_id, hash, updated_at) VALUES (?1, printf('%032d', ?1), 't')`},
	"journal_photos":            {`INSERT INTO journal_photos (id, user_id, workspace_id, created_at, last_seen_at) VALUES ('ph' || ?1, ?1, 1, 't', 't')`},
	"ai_keys":                   {`INSERT INTO ai_keys (user_id, provider, ciphertext, nonce, secret_fp, hint, model, created_at) VALUES (?1, 'anthropic', x'00', x'00', 'fp', 'h', 'm', 't')`},
	"ai_selection":              {`INSERT INTO ai_selection (user_id, provider, updated_at) VALUES (?1, 'anthropic', 't')`},
	"ai_calls":                  {`INSERT INTO ai_calls (user_id, kind, model, ok, at) VALUES (?1, 'k', 'm', 1, 't')`},
	"sentence_explanations":     {`INSERT INTO sentence_explanations (user_id, language, explanation_language, sentence, answer, provider, model, created_at) VALUES (?1, 'zh', 'en', 's', '{}', 'p', 'm', 't')`},
	"ai_speech_clips":           {`INSERT INTO ai_speech_clips (user_id, key, provider, model, voice, lang, media_type, ext, bytes, created_at, used_at) VALUES (?1, printf('%064d', ?1), 'openai', 'tts-1', 'nova', 'zh', 'audio/mpeg', 'mp3', 10, 't', 't')`},
	"search_docs":               {`INSERT INTO search_docs (user_id, workspace_id, language, source, ref, title, body, updated_at) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'zh', 'journal', 'e', '', 'x', 't')`},
	// The seeded content queued its pieces (triggers); the queue keeps one row.
	"search_dirty":       {`DELETE FROM search_dirty WHERE user_id = ?1`, `INSERT INTO search_dirty (user_id, workspace_id, source, ref) VALUES (?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'journal', 'e')`},
	"sessions":           {`INSERT INTO sessions (token_hash, user_id, created_at, last_used_at) VALUES ('th' || ?1, ?1, 't', 't')`},
	"access_tokens":      {`INSERT INTO access_tokens (user_id, name, token_hash, hint, scope, created_at, expires_at) VALUES (?1, 'n', 'ah' || ?1, 'abcdef', 'read', 't', '9999')`},
	"password_resets":    {`INSERT INTO password_resets (token_hash, user_id, created_at, expires_at) VALUES ('rh' || ?1, ?1, 't', 't')`},
	"mfa_totp":           {`INSERT INTO mfa_totp (user_id, secret_ct, secret_nonce, secret_fp, confirmed_at, created_at) VALUES (?1, x'00', x'00', 'fp', 't', 't')`},
	"mfa_recovery_codes": {`INSERT INTO mfa_recovery_codes (user_id, code_hash) VALUES (?1, 'rc' || ?1)`},
	"passkeys":           {`INSERT INTO passkeys (user_id, credential_id, public_key, name, created_at) VALUES (?1, randomblob(16), x'a5', 'k', 't')`},
	"passkey_handles":    {`INSERT INTO passkey_handles (user_id, handle, created_at) VALUES (?1, randomblob(32), 't')`},
	"oidc_links": {`INSERT OR IGNORE INTO oidc_providers (id, slug, name, issuer, client_id, created_at, updated_at) VALUES (900, 'seed', 'Seed', 'https://id.example.org', 'c', 't', 't')`,
		`INSERT INTO oidc_links (user_id, provider_id, subject, created_at) VALUES (?1, 900, 'sub-' || ?1, 't')`},
	"auth_challenges": {`INSERT INTO auth_challenges (token_hash, kind, user_id, expires_at, created_at) VALUES ('ch' || ?1, 'mfa', ?1, 't', 't')`},
	"email_changes":   {`INSERT INTO email_changes (user_id, new_email, new_email_norm, old_email_norm, token_hash, created_at, expires_at) VALUES (?1, 'n@example.org', 'n@example.org', 'o@example.org', 'ec' || ?1, 't', 't')`},
	"invites":         {`INSERT INTO invites (token_hash, max_uses, created_by, created_at) VALUES ('ih' || ?1, 1, ?1, 't')`},
	// #313: a group per seeded user (a group is server data and stays), and the membership.
	// #341: the durable last activity (a session's trigger may have written it
	// already) and the inactive account policy's state.
	"account_activity": {`INSERT INTO account_activity (user_id, last_active_at) VALUES (?1, 't') ON CONFLICT (user_id) DO NOTHING`},
	"inactivity_marks": {`INSERT INTO inactivity_marks (user_id, exempt, warned_at) VALUES (?1, 1, 't')`},
	"dictionaries": {`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, scope, owner_user_id, installed_by, local)
		VALUES ('~u' || ?1 || '.seed', 'd', '1', 'CC0', 'a', 't', 'personal', ?1, ?1, 1)`},
	"user_storage_quotas": {`INSERT INTO user_storage_quotas (user_id, total_bytes, updated_at) VALUES (?1, 100, 't')`},
	// #342: an AI budget for the account and its use of the server's key.
	"user_ai_budgets": {`INSERT INTO user_ai_budgets (user_id, calls, updated_at) VALUES (?1, 10, 't')`},
	"ai_server_usage": {`INSERT INTO ai_server_usage (user_id, month, calls) VALUES (?1, '2026-12', 1)`},
	// #320: an announcement the user wrote (kept, author cleared) and the
	// user's dismissal of it (removed).
	"announcement_dismissals": {`INSERT INTO announcements (audience, severity, lang, title, body, starts_at, created_by, created_at, updated_at) VALUES ('all', 'info', 'en', 'a' || ?1, 'b', 't', ?1, 't', 't')`,
		`INSERT INTO announcement_dismissals (announcement_id, user_id, dismissed_at) VALUES ((SELECT id FROM announcements WHERE title = 'a' || ?1), ?1, 't')`},
	// Problem reports: one the user sent and changed, and a reader key they made.
	"problem_reports":     {`INSERT INTO problem_reports (created_by, kind, summary, created_at, updated_at, updated_by) VALUES (?1, 'bug', 's' || ?1, 't', 't', ?1)`},
	"problem_report_keys": {`INSERT INTO problem_report_keys (name, key_hash, hint, created_by, created_at) VALUES ('k', 'h' || ?1, 'abcdef', ?1, 't')`},
	// #339: the user accepted the first version of the terms.
	"terms_acceptances": {`INSERT INTO terms_acceptances (user_id, version, accepted_at) VALUES (?1, 1, 't')`},
	// #329: the user blocks the first account and has a warning; reports and
	// hidden content are kept tables (internal/safety's deletion test).
	"user_blocks":     {`INSERT INTO user_blocks (user_id, target_id, created_at) SELECT ?1, MIN(id), 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	"safety_warnings": {`INSERT INTO safety_warnings (user_id, source, reason, created_at) VALUES (?1, 'server', 'spam', 't')`},
	// #236: a request to, a friendship with, a nudge to and a goal with the first account, and the switches.
	"friend_requests": {`INSERT INTO friend_requests (user_id, target_id, label, created_at) SELECT ?1, MIN(id), 'x', 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	"friends":         {`INSERT INTO friends (user_id, target_id, created_at) SELECT ?1, MIN(id), 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	"friend_sharing":  {`INSERT INTO friend_sharing (user_id, streak, updated_at) VALUES (?1, 1, 't')`},
	// #365: an item for the user from the first account, and the push state.
	"notifications":     {`INSERT INTO notifications (user_id, kind, actor_id, dedupe, created_at) SELECT ?1, 'cheer', MIN(id), 'seed' || ?1, 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	"notification_push": {`INSERT INTO notification_push (user_id, held) VALUES (?1, 1)`},
	// #364: the user's profile.
	"profiles":      {`INSERT INTO profiles (user_id, name, about, updated_at) VALUES (?1, 'n', 'a', 't')`},
	"friend_nudges": {`INSERT INTO friend_nudges (user_id, target_id, kind, created_at) SELECT ?1, MIN(id), 'keepGoing', 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	// #59: a share of the user's own (missing) entry with one target, a comment and a notice on it.
	"journal_shares":         {`INSERT INTO journal_shares (user_id, workspace_id, entry_id, created_at) SELECT ?1, MIN(id), 'seed', 't' FROM workspaces WHERE user_id = ?1`},
	"journal_share_targets":  {`INSERT INTO journal_share_targets (share_id, user_id, group_id, created_at) SELECT id, ?1, 1, 't' FROM journal_shares WHERE user_id = ?1`},
	"journal_share_comments": {`INSERT INTO journal_share_comments (share_id, user_id, kind, text, created_at, updated_at) SELECT id, ?1, 'comment', 'x', 't', 't' FROM journal_shares WHERE user_id = ?1`},
	"journal_share_notices":  {`INSERT INTO journal_share_notices (user_id, actor_id, share_id, what, created_at) SELECT ?1, ?1, id, 'comment', 't' FROM journal_shares WHERE user_id = ?1`},
	// #322: a share of the user's book with a group, and a choice to show highlights.
	"library_shares":        {`INSERT INTO library_shares (user_id, book_id, group_id, created_at) VALUES (?1, ?1, 1, 't')`},
	"library_share_readers": {`INSERT INTO library_share_readers (user_id, book_id, highlights, updated_at) VALUES (?1, ?1, 1, 't')`},
	// #332: a shared note of the user's and the user's vote on another note.
	"shared_notes":      {`INSERT INTO shared_notes (user_id, entry_id, language, text, created_at, updated_at) VALUES (?1, 1, 'en', 'x', 't', 't')`},
	"shared_note_votes": {`INSERT INTO shared_note_votes (note_id, user_id, created_at) VALUES (999999, ?1, 't')`},
	// #333: a waiting suggestion of the user's (it goes) and one they approved.
	"dictionary_corrections": {`INSERT INTO dictionary_corrections (entry_id, user_id, kind, patch, reason, license, created_at) VALUES (1, ?1, 'example', '{}', 'x', 'x', 't')`,
		`INSERT INTO dictionary_corrections (entry_id, kind, patch, reason, license, status, updated_by, created_at) VALUES (1, 'example', '{}', 'x', 'x', 'approved', ?1, 't')`},
	"friend_goals": {`INSERT INTO friend_goals (user_id, target_id, proposed_by, minutes, week, created_at) SELECT MIN(id), ?1, ?1, 20, '2026-11-30', 't' FROM users WHERE id < ?1 HAVING MIN(id) IS NOT NULL`},
	// #142: a published deck (its reports go with it: internal/shareddecks' deletion test).
	"shared_decks": {`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, created_at, updated_at)
		VALUES ('src' || ?1, ?1, (SELECT id FROM workspaces WHERE user_id = ?1), 'd', 'n', 'zh', 'CC0-1.0', 'a', 't', 't')`},
	// #336: the user's comment (with a reply to it), rating and import record on a deck.
	"shared_deck_comments": {`INSERT INTO shared_deck_comments (deck_id, user_id, text, created_at, updated_at) VALUES (999999, ?1, 'x', 't', 't')`,
		`INSERT INTO shared_deck_comments (deck_id, user_id, reply_to, text, created_at, updated_at) SELECT 999999, 0, MAX(id), 'r', 't', 't' FROM shared_deck_comments WHERE user_id = ?1`},
	"shared_deck_ratings": {`INSERT INTO shared_deck_ratings (deck_id, user_id, stars, created_at, updated_at) VALUES (999999, ?1, 4, 't', 't')`},
	"shared_deck_imports": {`INSERT INTO shared_deck_imports (deck_id, user_id, created_at) VALUES (999999, ?1, 't')`},
	// #334: a challenge the user made (with another person's target in it) and the user's own target.
	"challenges": {`INSERT INTO challenges (group_id, user_id, name, start_date, end_date, created_at) VALUES (1, ?1, 'c', '2026-12-01', '2026-12-07', 't')`,
		`INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) SELECT MAX(id), 0, 0, 'reviews', 1, 't' FROM challenges WHERE user_id = ?1`},
	"challenge_members":   {`INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES (999999, ?1, (SELECT MIN(id) FROM workspaces WHERE user_id = ?1), 'reviews', 1, 't')`},
	"group_board_members": {`INSERT INTO group_board_members (group_id, user_id, joined_at) VALUES (999999, ?1, 't')`},
	"group_members": {`INSERT INTO user_groups (name, name_norm, created_at, updated_at) VALUES ('g' || ?1, 'g' || ?1, 't', 't')`,
		`INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at) VALUES ((SELECT id FROM user_groups WHERE name_norm = 'g' || ?1), ?1, 'group_admin', 'active', ?1, 't', 't')`},
	// #187: an assignment the user made (kept, author cleared) and a done mark (goes).
	"class_assignments":      {`INSERT INTO class_assignments (group_id, user_id, kind, target, created_at, updated_at) VALUES (1, ?1, 'deck', 'x' || ?1, 't', 't')`},
	"class_assignment_marks": {`INSERT INTO class_assignment_marks (assignment_id, user_id, marked_at) VALUES (1, ?1, 't')`},
	// #335: the feed switches, a shared group and a reaction on the first account's item.
	"activity_sharing":   {`INSERT INTO activity_sharing (user_id, streak, updated_at) VALUES (?1, 1, 't')`},
	"activity_groups":    {`INSERT INTO activity_groups (user_id, group_id, created_at) VALUES (?1, 1, 't')`},
	"activity_reactions": {`INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) SELECT MIN(id), 'm:1:streak:7', ?1, 't' FROM users WHERE id <> ?1 HAVING MIN(id) IS NOT NULL`},
	// #314: a mark of what a default wrote.
	"default_marks": {`INSERT INTO default_marks (user_id, target, value, applied_at) VALUES (?1, 'interfaceLanguage', '"de"', 't')`},
}

// refColumns are the columns that point at a user; a table with one of
// them must be in the deletion or the kept registry.
var refColumns = []string{"user_id", "created_by", "updated_by", "actor_id", "target_id", "workspace_id", "owner_user_id", "installed_by"}

func TestSchemaGuardEveryUserTableIsListed(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	known := map[string][]string{}
	for _, tb := range auth.UserTables() {
		if _, dup := known[tb.Name]; dup {
			t.Errorf("%s is listed twice", tb.Name)
		}
		known[tb.Name] = tb.Columns
		if tb.Export == auth.ExportUnset {
			t.Errorf("%s has no export decision", tb.Name)
		}
		if tb.Export == auth.ExportSkip && tb.ExportReason == "" {
			t.Errorf("%s is skipped from export without a reason", tb.Name)
		}
	}
	rows, err := sqlDB.Query(`SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p
		WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	found := map[string][]string{}
	for rows.Next() {
		var table, col string
		rows.Scan(&table, &col)
		if slices.Contains(refColumns, col) {
			found[table] = append(found[table], col)
		}
	}
	for table, cols := range found {
		listed, ok := known[table]
		if !ok {
			t.Errorf("table %s references a user (%v) but is in neither userTables nor keptTables", table, cols)
			continue
		}
		for _, c := range cols {
			if !slices.Contains(listed, c) {
				t.Errorf("table %s column %s is not named by its registry entry %v", table, c, listed)
			}
		}
	}
	for table := range known {
		if _, ok := found[table]; !ok {
			t.Errorf("registry lists %s, which has no user reference column (stale entry)", table)
		}
	}
	// the registry must include the tables other work added
	for _, must := range []string{"user_time_zones", "sessions", "auth_audit", "password_resets", "invites"} {
		if _, ok := known[must]; !ok {
			t.Errorf("%s missing from the registry", must)
		}
	}
	for _, tb := range auth.UserTables() {
		if _, ok := seedSQL[tb.Name]; !ok && len(tb.Statements) > 0 && !slices.Contains([]string{"ai_custom_providers", "auth_settings", "smtp_settings", "update_attempts", "offsite_backup_settings", "offsite_backup_runs", "announcements", "reports", "hidden_content", "inactivity_policy"}, tb.Name) {
			t.Errorf("no seed row for %s: extend seedSQL so the deletion test covers it", tb.Name)
		}
	}
}

func seedUser(t *testing.T, sqlDB *sql.DB, id int64) {
	t.Helper()
	// workspaces first (others read it)
	order := []string{"workspaces"}
	for _, tb := range auth.UserTables() {
		if tb.Name != "workspaces" {
			order = append(order, tb.Name)
		}
	}
	for _, name := range order {
		for _, q := range seedSQL[name] {
			if _, err := sqlDB.Exec(q, id); err != nil {
				t.Fatalf("seed %s: %v", name, err)
			}
		}
	}
	sqlDB.Exec(`INSERT INTO ai_custom_providers (id, name, base_url, default_model, vision, structured, key_required, created_by, created_at) VALUES ('custom-'||?1, 'n', 'u', 'm', 0, 'none', 0, ?1, 't')`, id)
	sqlDB.Exec(`INSERT INTO update_attempts (requested_at, actor_id, provider, from_version, target_version, state) VALUES ('t', ?1, 'agent', '0.9.0', '0.10.0', 'completed')`, id)
}

func countFor(t *testing.T, sqlDB *sql.DB, table string, id int64) int {
	t.Helper()
	col := "user_id"
	switch table {
	case "invites", "problem_reports", "problem_report_keys":
		col = "created_by"
	case "dictionaries":
		col = "owner_user_id"
	case "friend_goals":
		col = "target_id" // the pair is stored lower id first (#236)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE `+col+` = ?`, id).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestDeleteUserRemovesEverythingPersonal(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "doomed", false)
	b := mkUser(t, sqlDB, "stays", false)
	seedUser(t, sqlDB, a)
	seedUser(t, sqlDB, b)
	data := t.TempDir()
	for _, dir := range auth.UserDirs {
		for _, id := range []int64{a, b} {
			p := filepath.Join(data, dir, strconv.FormatInt(id, 10))
			os.MkdirAll(p, 0o755)
			os.WriteFile(filepath.Join(p, "f"), []byte("x"), 0o644)
		}
	}
	auth.Audit(ctx, sqlDB, auth.AuditEvent{Action: "sessions_revoked", ActorID: a, TargetID: &admin, Detail: map[string]any{"scope": "all"}})
	auth.Audit(ctx, sqlDB, auth.AuditEvent{Action: "reset_link_issued", ActorID: admin, TargetID: &a})
	sqlDB.Exec(`UPDATE auth_settings SET updated_by = ?`, a)

	prev, err := auth.DeletionPreview(ctx, sqlDB, a)
	want := auth.Preview{Workspaces: 1, StudyEvents: 1, KeyedRows: 1, Cards: 1, Books: 1, JournalEntries: 1, JournalConversations: 1, JournalPhotos: 1, AIKeys: 1, Sessions: 1, Overlays: 1, Sentences: 1, ExampleReports: 1, PictureReports: 1, AccessTokens: 1, Avatar: 1, AIAudio: 1, TranslationExercises: 1, SearchIndex: 1, Passkeys: 1, LinkedAccounts: 1, OwnThemes: 1, Groups: 1, Blocks: 1, Warnings: 1, Dictionaries: 1, Friends: 1, JournalShares: 1, LibraryShares: 1, SharedNotes: 1, Corrections: 1, SharedDecks: 1, DeckComments: 1, AssignmentMarks: 1, Challenges: 1}
	if err != nil || prev != want {
		t.Fatalf("preview = %+v (%v), want %+v", prev, err, want)
	}
	if err := users.DeleteUser(ctx, admin, a, data); err != nil {
		t.Fatal(err)
	}
	for _, tb := range auth.UserTables() {
		if len(seedSQL[tb.Name]) == 0 {
			continue
		}
		if n := countFor(t, sqlDB, tb.Name, a); n != 0 {
			t.Errorf("%s: %d rows left for the deleted user", tb.Name, n)
		}
		if n := countFor(t, sqlDB, tb.Name, b); n != 1 {
			t.Errorf("%s: %d rows for the other user, want 1 (untouched)", tb.Name, n)
		}
	}
	var one int
	if err := sqlDB.QueryRow(`SELECT 1 FROM users WHERE id = ?`, a).Scan(&one); !errors.Is(err, sql.ErrNoRows) {
		t.Error("the users row is still there")
	}
	for _, dir := range auth.UserDirs {
		if _, err := os.Stat(filepath.Join(data, dir, strconv.FormatInt(a, 10))); !os.IsNotExist(err) {
			t.Errorf("%s/%d still exists", dir, a)
		}
		if _, err := os.Stat(filepath.Join(data, dir, strconv.FormatInt(b, 10), "f")); err != nil {
			t.Errorf("%s/%d of the other user is gone: %v", dir, b, err)
		}
	}
	var by int64
	sqlDB.QueryRow(`SELECT created_by FROM ai_custom_providers WHERE id = 'custom-' || ?`, a).Scan(&by)
	if by != 0 {
		t.Errorf("custom provider created_by = %d, want 0 (kept, shared)", by)
	}
	var ann, annOther int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM announcements WHERE created_by IS NULL AND title = 'a' || ?`, a).Scan(&ann)
	sqlDB.QueryRow(`SELECT COUNT(*) FROM announcements WHERE created_by = ?`, b).Scan(&annOther)
	if ann != 1 || annOther != 1 {
		t.Errorf("announcements: %d kept without author, %d of the other user; want 1 and 1", ann, annOther)
	}
	var cls int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM class_assignments WHERE user_id IS NULL AND target = 'x' || ?`, a).Scan(&cls)
	if cls != 1 {
		t.Errorf("class assignments kept without author = %d, want 1 (they belong to the class)", cls)
	}
	var kept, keptOther int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM update_attempts WHERE actor_id IS NULL`).Scan(&kept)
	sqlDB.QueryRow(`SELECT COUNT(*) FROM update_attempts WHERE actor_id = ?`, b).Scan(&keptOther)
	if kept != 1 || keptOther != 1 {
		t.Errorf("update attempts: %d anonymised, %d of the other user; want 1 and 1 (kept, the log of the server)", kept, keptOther)
	}
	var upd sql.NullInt64
	sqlDB.QueryRow(`SELECT updated_by FROM auth_settings`).Scan(&upd)
	if upd.Valid {
		t.Errorf("auth_settings.updated_by = %v, want NULL", upd)
	}
	rows, _ := sqlDB.Query(`SELECT action, actor_name, target_name FROM auth_audit ORDER BY id`)
	defer rows.Close()
	gone := "deleted user #" + strconv.FormatInt(a, 10)
	seen := 0
	for rows.Next() {
		var action, actor, target string
		rows.Scan(&action, &actor, &target)
		if strings.Contains(actor, "doomed") || strings.Contains(target, "doomed") {
			t.Errorf("audit row %s still names the user: %q %q", action, actor, target)
		}
		if actor == gone || target == gone {
			seen++
		}
	}
	if seen != 3 { // sessions_revoked (actor), reset_link_issued (target), user_deleted (target)
		t.Errorf("anonymised audit rows = %d, want 3", seen)
	}
}

func TestDeleteLastActiveAdminRefused(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	a := mkUser(t, sqlDB, "alice", true)
	seedUser(t, sqlDB, a)
	if err := users.DeleteUser(ctx, a, a, t.TempDir()); !errors.Is(err, auth.ErrLastAdmin) {
		t.Fatalf("err = %v, want ErrLastAdmin", err)
	}
	if n := countFor(t, sqlDB, "workspaces", a); n != 1 {
		t.Error("data deleted despite the refusal")
	}
	if err := users.DeleteUser(ctx, a, 9999, t.TempDir()); !errors.Is(err, auth.ErrUserNotFound) {
		t.Errorf("unknown user = %v", err)
	}
}

func TestDeleteUserRollsBackOnFailure(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "doomed", false)
	seedUser(t, sqlDB, a)
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "books", strconv.FormatInt(a, 10)), 0o755)
	if _, err := sqlDB.Exec(`CREATE TRIGGER boom BEFORE DELETE ON library_books BEGIN SELECT RAISE(ABORT, 'boom'); END`); err != nil {
		t.Fatal(err)
	}
	if err := users.DeleteUser(ctx, admin, a, data); err == nil {
		t.Fatal("delete succeeded despite the failing trigger")
	}
	for _, tb := range auth.UserTables() {
		if len(seedSQL[tb.Name]) == 0 {
			continue
		}
		if n := countFor(t, sqlDB, tb.Name, a); n != 1 {
			t.Errorf("%s: %d rows after the failed delete, want 1", tb.Name, n)
		}
	}
	var one int
	if err := sqlDB.QueryRow(`SELECT 1 FROM users WHERE id = ?`, a).Scan(&one); err != nil {
		t.Errorf("the users row is gone: %v", err)
	}
	if _, err := os.Stat(filepath.Join(data, "books", strconv.FormatInt(a, 10))); err != nil {
		t.Errorf("files removed although the transaction failed: %v", err)
	}
	if n := countFor(t, sqlDB, "sessions", a); n != 1 {
		t.Error("sessions removed by a failed delete")
	}
}

func TestSweepOrphanUserDirs(t *testing.T) {
	sqlDB, _ := usersFixture(t)
	live := mkUser(t, sqlDB, "alice", true)
	data := t.TempDir()
	mk := func(dir, name string) string {
		p := filepath.Join(data, dir, name)
		os.MkdirAll(p, 0o755)
		os.WriteFile(filepath.Join(p, "f"), []byte("x"), 0o644)
		return p
	}
	keep := []string{mk("books", strconv.FormatInt(live, 10)), mk("journal", strconv.FormatInt(live, 10)), mk("books", "notanumber"), mk("books", "007")}
	gone := []string{mk("books", "9999"), mk("journal", "9998")}
	// qinqin doctor (#309) lists them without removing anything.
	listed, err := auth.OrphanUserDirs(context.Background(), sqlDB, data)
	if err != nil || !slices.Equal(listed, []string{"books/9999", "journal/9998"}) {
		t.Fatalf("listed %v (%v)", listed, err)
	}
	for _, p := range gone {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("listing removed %s", p)
		}
	}
	n, err := auth.SweepOrphanUserDirs(context.Background(), sqlDB, data)
	if err != nil || n != 2 {
		t.Fatalf("removed %d (%v), want 2", n, err)
	}
	for _, p := range keep {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed", p)
		}
	}
	for _, p := range gone {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s survived", p)
		}
	}
	if n, err := auth.SweepOrphanUserDirs(context.Background(), sqlDB, t.TempDir()); err != nil || n != 0 {
		t.Errorf("empty data dir: %d %v", n, err)
	}
}

// TestExportAndRestoreDecisionsPerTable pins the backup decision of every
// user table: data the learner made is exported and replaced on restore;
// security and account state is never exported and never touched.
func TestExportAndRestoreDecisionsPerTable(t *testing.T) {
	rows := map[string]bool{"workspaces": true, "study_events": true, "keyed_rows": true, "feature_switches": true,
		"user_edits": true, "sentences": true, "library_books": true, "library_bookmarks": true,
		"library_highlights": true, "user_time_zones": true, "study_cards": true, "study_decks": true,
		"study_deck_settings": true, "study_limits": true, "study_fsrs_sets": true, "study_fsrs_active": true,
		"journal_entries": true, "journal_reviews": true, "journal_suggestions": true, "journal_settings": true,
		"journal_conversations": true, "journal_messages": true, "journal_followups": true, "user_avatars": true,
		"translation_exercises": true, "user_themes": true}
	for _, tb := range auth.UserTables() {
		if tb.Restore == auth.RestoreUnset {
			t.Errorf("%s has no restore decision", tb.Name)
		}
		switch {
		case rows[tb.Name]:
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreReplace {
				t.Errorf("%s must be exported and replaced", tb.Name)
			}
		case tb.Name == "group_members":
			// #313: listed in account.json for information, never restored.
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreKeep {
				t.Errorf("group_members: exported for information, kept on restore")
			}
		case tb.Name == "default_marks":
			// #314: bookkeeping of what a default wrote; after a restore every value counts as the user's own.
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("default_marks: skip export (bookkeeping), drop on restore")
			}
		case tb.Name == "sentence_explanations":
			// Saved "Explain this sentence" answers: in the export (explanations family) for information,
			// a restore keeps this server's.
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreKeep {
				t.Errorf("%s: exported for information, kept on restore", tb.Name)
			}
		case tb.Name == "terms_acceptances":
			// #339: the record of the terms the person accepted, listed in the
			// export for information; a restore never changes what this server recorded.
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreKeep {
				t.Errorf("%s: exported for information, kept on restore", tb.Name)
			}
		case tb.Name == "user_blocks" || tb.Name == "safety_warnings":
			// #329: listed in account.json for information (the ids are this
			// server's), never restored.
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreKeep {
				t.Errorf("%s: exported for information, kept on restore", tb.Name)
			}
		case tb.Name == "profiles" || tb.Name == "friend_sharing" || tb.Name == "notifications":
			// #364, #365: the profile, its audiences and the inbox are listed in
			// account.json for information; a restore never writes them (what
			// others see changes only by the person's own hand; the inbox names
			// this server's people).
			if tb.Export != auth.ExportRows || tb.Restore != auth.RestoreKeep {
				t.Errorf("%s: exported for information, kept on restore", tb.Name)
			}
		case tb.Name == "library_deletions":
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("library_deletions: skip export (sync bookkeeping), drop on restore")
			}
		case tb.Name == "library_shares":
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("library_shares: skip export (links to people of this server), drop on restore (the books get new ids)")
			}
		case tb.Name == "journal_photos":
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("journal_photos: skip export, drop on restore")
			}
		case tb.Name == "search_docs" || tb.Name == "search_dirty":
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("%s: skip export (a derived index), drop on restore (the restored rows queue it again)", tb.Name)
			}
		case tb.Name == "example_drafts" || tb.Name == "example_generations" || tb.Name == "translation_prompt_drafts":
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreDrop {
				t.Errorf("%s: skip export (undecided AI output, retry bookkeeping), drop on restore", tb.Name)
			}
		default:
			if tb.Export != auth.ExportSkip || tb.Restore != auth.RestoreKeep {
				t.Errorf("%s must be skipped from export and kept on restore (security or instance data)", tb.Name)
			}
		}
	}
	if !slices.Contains(auth.UserDirs, "backups/pre-restore") {
		t.Errorf("UserDirs %v lacks the safety export directory", auth.UserDirs)
	}
	if !slices.Contains(auth.UserDirs, "avatars") {
		t.Errorf("UserDirs %v lacks the profile pictures (#189)", auth.UserDirs)
	}
	if !slices.Contains(auth.UserDirs, "ai-speech") {
		t.Errorf("UserDirs %v lacks the AI voice clips (#301)", auth.UserDirs)
	}
}

// TestDeleteUserRemovesAIVoiceClips: the account deletion takes the clips of
// AI voices (#301), rows and files, and the preview counts them first.
func TestDeleteUserRemovesAIVoiceClips(t *testing.T) {
	sqlDB, users := usersFixture(t)
	mkUser(t, sqlDB, "alice", true)
	b := mkUser(t, sqlDB, "bobby", false)
	data := t.TempDir()
	dir := filepath.Join(data, "ai-speech", strconv.FormatInt(b, 10))
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, strings.Repeat("a", 64)+".mp3"), []byte("z"), 0o644)
	if _, err := sqlDB.Exec(`INSERT INTO ai_speech_clips (user_id, key, provider, model, voice, lang, media_type, ext, bytes, created_at, used_at)
		VALUES (?, ?, 'openai', 'tts-1', 'nova', 'zh', 'audio/mpeg', 'mp3', 1, 't', 't')`, b, strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	p, err := auth.DeletionPreview(context.Background(), sqlDB, b)
	if err != nil || p.AIAudio != 1 {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	if err := users.DeleteUser(context.Background(), b, b, data); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the AI voice clips survived the deletion: %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM ai_speech_clips WHERE user_id = ?`, b).Scan(&n)
	if n != 0 {
		t.Errorf("%d clip rows left", n)
	}
}

func TestDeleteUserRemovesSafetyExports(t *testing.T) {
	sqlDB, users := usersFixture(t)
	mkUser(t, sqlDB, "alice", true)
	b := mkUser(t, sqlDB, "bobby", false)
	data := t.TempDir()
	dir := filepath.Join(data, "backups", "pre-restore", strconv.FormatInt(b, 10))
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "x.zip"), []byte("z"), 0o644)
	if err := users.DeleteUser(context.Background(), b, b, data); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("safety export directory survived the deletion: %v", err)
	}
}

// The learner's keyboard shortcuts (#306, docs/contracts/shortcuts/) are a
// user-global keyed row: an account delete takes them, another user's stay.
func TestDeleteUserRemovesShortcutsRow(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "doomed", false)
	b := mkUser(t, sqlDB, "stays", false)
	for _, id := range []int64{a, b} {
		if _, err := sqlDB.Exec(`INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at)
			VALUES (?, NULL, 'shortcuts', '{"version":1,"keys":{"study.grade.1":"J"}}', 1, '2026-11-30T08:00:00Z', '2026-11-30T08:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := users.DeleteUser(ctx, admin, a, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	count := func(id int64) (n int) {
		sqlDB.QueryRow(`SELECT COUNT(*) FROM keyed_rows WHERE user_id = ? AND key = 'shortcuts'`, id).Scan(&n)
		return n
	}
	if count(a) != 0 || count(b) != 1 {
		t.Fatalf("shortcuts rows after the delete: deleted user %d, other user %d; want 0 and 1", count(a), count(b))
	}
}

// The learner's leech policy (#66, docs/contracts/study/leeches.json) is a
// user-global keyed row: an account delete takes it, another user's stays.
func TestDeleteUserRemovesLeechPolicyRow(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "doomed", false)
	b := mkUser(t, sqlDB, "stays", false)
	for _, id := range []int64{a, b} {
		if _, err := sqlDB.Exec(`INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at)
			VALUES (?, NULL, 'leech-policy', '{"version":1,"threshold":6,"action":"suspend"}', 1, '2026-11-30T08:00:00Z', '2026-11-30T08:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := users.DeleteUser(ctx, admin, a, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	count := func(id int64) (n int) {
		sqlDB.QueryRow(`SELECT COUNT(*) FROM keyed_rows WHERE user_id = ? AND key = 'leech-policy'`, id).Scan(&n)
		return n
	}
	if count(a) != 0 || count(b) != 1 {
		t.Fatalf("leech-policy rows after the delete: deleted user %d, other user %d; want 0 and 1", count(a), count(b))
	}
}

// DeleteUserWith (#341): a guard that refuses rolls the deletion back, and a
// system deletion is audited under its own action and actor label.
func TestDeleteUserWithGuardAndAuditAction(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "idle", false)
	seedUser(t, sqlDB, a)
	errNotDue := errors.New("not due")
	refuse := auth.DeleteOptions{Action: "inactive_deleted", ActorName: "inactivity policy",
		Guard: func(context.Context, *sql.Tx) error { return errNotDue }}
	if err := users.DeleteUserWith(ctx, 0, a, t.TempDir(), refuse); !errors.Is(err, errNotDue) {
		t.Fatalf("err = %v, want the guard's", err)
	}
	if n := countFor(t, sqlDB, "workspaces", a); n != 1 {
		t.Fatal("data deleted although the guard refused")
	}
	allow := refuse
	allow.Guard = func(context.Context, *sql.Tx) error { return nil }
	if err := users.DeleteUserWith(ctx, 0, a, t.TempDir(), allow); err != nil {
		t.Fatal(err)
	}
	var action, actor, target string
	if err := sqlDB.QueryRow(`SELECT action, actor_name, target_name FROM auth_audit WHERE target_id = ? ORDER BY id DESC LIMIT 1`, a).Scan(&action, &actor, &target); err != nil {
		t.Fatal(err)
	}
	if action != "inactive_deleted" || actor != "inactivity policy" || target != "deleted user #"+strconv.FormatInt(a, 10) {
		t.Errorf("audit = %q %q %q", action, actor, target)
	}
}

// Re-enabling an account (#341) starts the inactive account policy's clock
// again and forgets what it had warned or done.
func TestReenableRestartsInactivityClock(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "idle", false)
	if _, err := sqlDB.Exec(`INSERT INTO inactivity_marks (user_id, warned_at, delete_due_at, disabled_at) VALUES (?, '2020-01-01T00:00:00Z', '2020-02-01T00:00:00Z', '2020-01-15T00:00:00Z')`, a); err != nil {
		t.Fatal(err)
	}
	if err := users.SetDisabled(ctx, admin, a, true); err != nil {
		t.Fatal(err)
	}
	var warned sql.NullString
	sqlDB.QueryRow(`SELECT warned_at FROM inactivity_marks WHERE user_id = ?`, a).Scan(&warned)
	if !warned.Valid {
		t.Fatal("disabling cleared the policy's state")
	}
	if err := users.SetDisabled(ctx, admin, a, false); err != nil {
		t.Fatal(err)
	}
	var clock sql.NullString
	var gone int
	if err := sqlDB.QueryRow(`SELECT clock_from, (warned_at IS NULL AND delete_due_at IS NULL AND disabled_at IS NULL) FROM inactivity_marks WHERE user_id = ?`, a).Scan(&clock, &gone); err != nil {
		t.Fatal(err)
	}
	if !clock.Valid || clock.String < "2026" || gone != 1 {
		t.Errorf("after re-enabling: clock_from %v, state cleared %d", clock, gone)
	}
}

// An inbox item whose other person is deleted goes with them (#365): the
// deleted account must not stay named in someone else's inbox.
func TestDeleteUserRemovesTheirItemsFromOthersInboxes(t *testing.T) {
	sqlDB, users := usersFixture(t)
	ctx := context.Background()
	admin := mkUser(t, sqlDB, "alice", true)
	a := mkUser(t, sqlDB, "doomed", false)
	b := mkUser(t, sqlDB, "stays", false)
	for _, q := range []string{
		`INSERT INTO notifications (user_id, kind, actor_id, dedupe, created_at) VALUES (?2, 'cheer', ?1, 'cheer:a', 't')`,
		`INSERT INTO notifications (user_id, kind, actor_id, dedupe, created_at) VALUES (?2, 'cheer', ?3, 'cheer:admin', 't')`,
	} {
		if _, err := sqlDB.Exec(q, a, b, admin); err != nil {
			t.Fatal(err)
		}
	}
	if err := users.DeleteUser(ctx, admin, a, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var mine, other int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM notifications WHERE actor_id = ?`, a).Scan(&mine)
	sqlDB.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ?`, b).Scan(&other)
	if mine != 0 || other != 1 {
		t.Errorf("after deleting the actor: %d of their items left, %d items of the other person (want 0 and 1)", mine, other)
	}
}
