package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"qinqin/internal/pack"
	"strconv"
)

// ExportMode is the backup decision for a user table (the personal export
// of the backup design iterates the same registry, so a new user table
// cannot be forgotten by either feature).
type ExportMode int

const (
	ExportUnset ExportMode = iota // the schema guard fails on this
	ExportRows                    // the rows belong in a personal export
	ExportSkip                    // not exported; Reason says why
)

// RestoreMode is what restoring a personal backup does to a user table.
type RestoreMode int

const (
	RestoreUnset   RestoreMode = iota // the schema guard fails on this
	RestoreReplace                    // the user's rows are replaced by the archive's
	RestoreDrop                       // the user's rows are removed, nothing is restored (drafts)
	RestoreKeep                       // untouched: account identity and security data
)

// UserTable is one table that references a user: how deleting the user
// treats it, how the deletion preview counts it, and whether a personal
// export carries it.
type UserTable struct {
	Name string
	// Columns are the user-reference columns of the table (user_id,
	// created_by, updated_by, actor_id, target_id, workspace_id, owner_user_id, installed_by): the guard test requires
	// every such column of every table to be named by exactly one entry.
	Columns []string
	// Statements run in order inside the deletion transaction; ?1 is the
	// user's id. The list is empty for a table the deletion leaves alone
	// (and for a kept table whose rows are anonymised elsewhere).
	Statements []string
	// PreviewKey and Count: the preview field this table feeds and the
	// query (?1 = user id) that counts what goes.
	PreviewKey, Count string
	Export            ExportMode
	ExportReason      string // for ExportSkip
	// Restore decides what a restore does with the table; account state is
	// never resurrected from an archive (RestoreKeep).
	Restore RestoreMode
}

const (
	skipFriends       = "links to other people of this server (#236): their ids mean nothing elsewhere"
	skipJournalShares = "shared journal entries and the comments of other people of this server (#59): their ids mean nothing elsewhere"
	skipLibraryShares = "shared books and the choices about other people's books of this server (#322): their ids mean nothing elsewhere"
	skipSharedNotes   = "notes shared on this server, with other people's votes (#332): the personal note keeps a copy"
	skipCorrections   = "dictionary corrections suggested on this server (#333): reviewed server content, its ids mean nothing elsewhere"
	skipDeckFeedback  = "ratings and comments on decks shared on this server (#336): their ids mean nothing elsewhere"
	skipActivity      = "activity feed sharing and reactions between people of this server (#335): their ids mean nothing elsewhere"
	skipChallenges    = "group challenges of this server (#334): their ids mean nothing elsewhere"
	skipGroupBoard    = "the weekly group boards of this server the user is on: their ids mean nothing elsewhere"
	skipSecurity      = "security or account data: never part of a personal export"
	skipDraft         = "temporary drafts"
	skipIndex         = "a derived search index, rebuilt from the content"
)

// userTables lists every table whose rows are REMOVED with the user.
var userTables = []UserTable{
	{Name: "workspaces", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM workspaces WHERE user_id = ?1`},
		PreviewKey: "workspaces", Count: `SELECT COUNT(*) FROM workspaces WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_events", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_events WHERE user_id = ?1`},
		PreviewKey: "studyEvents", Count: `SELECT COUNT(*) FROM study_events WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "feature_switches", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM feature_switches WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "keyed_rows", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM keyed_rows WHERE user_id = ?1`},
		PreviewKey: "keyedRows", Count: `SELECT COUNT(*) FROM keyed_rows WHERE user_id = ?1 AND deleted_at IS NULL`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "user_edits", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_edits WHERE user_id = ?1`},
		PreviewKey: "overlays", Count: `SELECT COUNT(*) FROM user_edits WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "sentences", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM sentences WHERE user_id = ?1`},
		PreviewKey: "sentences", Count: `SELECT COUNT(*) FROM sentences WHERE user_id = ?1 AND deleted_at IS NULL`, Export: ExportRows, Restore: RestoreReplace},
	// AI examples (#186, migration 049): kept ones are own sentences (above);
	// the drafts are undecided output, the reports the user's feedback on the
	// AI. Neither is exported; a restore drops the drafts and keeps the reports.
	{Name: "example_drafts", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM example_drafts WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipDraft, Restore: RestoreDrop},
	{Name: "example_generations", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM example_generations WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "retry bookkeeping of AI calls (kept a day)", Restore: RestoreDrop},
	{Name: "example_reports", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM example_reports WHERE user_id = ?1`},
		PreviewKey: "exampleReports", Count: `SELECT COUNT(*) FROM example_reports WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: "feedback on the AI's sentences, not learning data", Restore: RestoreKeep},
	// Picture reports (#274, migration 057): the user's feedback on bundled
	// pictures, like the example reports.
	{Name: "picture_reports", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM picture_reports WHERE user_id = ?1`},
		PreviewKey: "pictureReports", Count: `SELECT COUNT(*) FROM picture_reports WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: "feedback on the bundled pictures, not learning data", Restore: RestoreKeep},
	{Name: "library_books", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM library_books WHERE user_id = ?1`},
		PreviewKey: "books", Count: `SELECT COUNT(*) FROM library_books WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "library_bookmarks", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM library_bookmarks WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "library_highlights", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM library_highlights WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// Typed study rows (migration 038): exported in their keyed form,
	// replaced on restore.
	{Name: "study_cards", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_cards WHERE user_id = ?1`},
		PreviewKey: "cards", Count: `SELECT COUNT(*) FROM study_cards WHERE user_id = ?1 AND deleted_at IS NULL`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_decks", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_decks WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_deck_settings", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_deck_settings WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_limits", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_limits WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_fsrs_sets", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_fsrs_sets WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "study_fsrs_active", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM study_fsrs_active WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// The library deletion log is sync bookkeeping: never exported, removed
	// with the user and on a restore (clients do a full pull after one).
	{Name: "library_deletions", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM library_deletions WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "sync bookkeeping (deletion log); clients pull in full after a restore", Restore: RestoreDrop},
	{Name: "user_time_zones", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_time_zones WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// The journal's documents (migration 044): exported in their keyed form,
	// replaced on restore.
	{Name: "journal_entries", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_entries WHERE user_id = ?1`},
		PreviewKey: "journalEntries", Count: `SELECT COUNT(*) FROM journal_entries WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "journal_reviews", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_reviews WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "journal_suggestions", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_suggestions WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	{Name: "journal_settings", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_settings WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// The conversations of the partner (migration 048, #185): one keyed document per conversation.
	{Name: "journal_conversations", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_conversations WHERE user_id = ?1`},
		PreviewKey: "journalConversations", Count: `SELECT COUNT(*) FROM journal_conversations WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "journal_messages", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_messages WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// The follow-up questions about corrections (migration 062, #298): one keyed document per entry or conversation.
	{Name: "journal_followups", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_followups WHERE user_id = ?1`}, Export: ExportRows, Restore: RestoreReplace},
	// Translation exercises (migration 067, #307): one keyed document per exercise
	// (journal:exercise:<id>); the AI prompt drafts are temporary.
	{Name: "translation_exercises", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM translation_exercises WHERE user_id = ?1`},
		PreviewKey: "translationExercises", Count: `SELECT COUNT(*) FROM translation_exercises WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	{Name: "translation_prompt_drafts", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM translation_prompt_drafts WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipDraft, Restore: RestoreDrop},
	// Your themes (migration 074, #311): user-global theme documents, exported
	// in account.json (ownThemes) and replaced on restore.
	{Name: "user_themes", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_themes WHERE user_id = ?1`},
		PreviewKey: "ownThemes", Count: `SELECT COUNT(*) FROM user_themes WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	// The profile picture (#189, migration 050): its row here, its files in
	// <data>/avatars/<id> (UserDirs). A personal export carries the picture as
	// account/avatar.jpg; a restore replaces it.
	{Name: "user_avatars", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_avatars WHERE user_id = ?1`},
		PreviewKey: "avatar", Count: `SELECT COUNT(*) FROM user_avatars WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreReplace},
	// Reminders (migration 052, #137-#139): the facts are a derived cache and the push
	// subscriptions and the delivery log belong to a device and a send, not to the
	// person's study data: none is exported, a restore leaves them (the facts are
	// published again by the next client).
	{Name: "reminder_facts", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM reminder_facts WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "a derived cache the clients publish again", Restore: RestoreKeep},
	{Name: "push_subscriptions", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM push_subscriptions WHERE user_id = ?1`}, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// The problem-report reader keys an administrator made go with them (#685; migration 146's trigger deletes them
	// with the users row too).
	{Name: "problem_report_keys", Columns: []string{"created_by"}, Statements: []string{`DELETE FROM problem_report_keys WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "reminder_deliveries", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM reminder_deliveries WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "a delivery log of this server", Restore: RestoreKeep},
	{Name: "journal_photos", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM journal_photos WHERE user_id = ?1`},
		PreviewKey: "journalPhotos", Count: `SELECT COUNT(*) FROM journal_photos WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipDraft, Restore: RestoreDrop},
	{Name: "ai_keys", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM ai_keys WHERE user_id = ?1`},
		PreviewKey: "aiKeys", Count: `SELECT COUNT(*) FROM ai_keys WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "ai_selection", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM ai_selection WHERE user_id = ?1`}, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "ai_calls", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM ai_calls WHERE user_id = ?1`}, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "sentence_explanations", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM sentence_explanations WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "saved AI explanations of sentences: a cache, asked again when needed", Restore: RestoreKeep},
	// AI voices (#301, migration 064): a cache of the clips an AI voice made, the
	// audio in <data>/ai-speech/<id> (UserDirs). Made again on demand, so never
	// exported; a restore keeps this server's cache.
	{Name: "ai_speech_clips", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM ai_speech_clips WHERE user_id = ?1`},
		PreviewKey: "aiAudio", Count: `SELECT COUNT(*) FROM ai_speech_clips WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: "a cache of generated audio, made again on demand", Restore: RestoreKeep},
	// Search own content (#308, migration 065): a derived index of the journal,
	// the books, the notes and the own sentences, and its queue. Never exported
	// (rebuilt from the content); a restore drops it before the archive's rows
	// go in, whose triggers queue them again.
	{Name: "search_docs", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM search_docs WHERE user_id = ?1`},
		PreviewKey: "searchIndex", Count: `SELECT COUNT(*) FROM search_docs WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: skipIndex, Restore: RestoreDrop},
	{Name: "search_dirty", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM search_dirty WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipIndex, Restore: RestoreDrop},
	{Name: "sessions", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM sessions WHERE user_id = ?1`},
		PreviewKey: "sessions", Count: `SELECT COUNT(*) FROM sessions WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Personal access tokens (only their hashes are stored): never exported,
	// kept on a personal restore (a restore is not a security action).
	{Name: "access_tokens", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM access_tokens WHERE user_id = ?1`},
		PreviewKey: "accessTokens", Count: `SELECT COUNT(*) FROM access_tokens WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Reset links of the user go; links the user issued for others stay,
	// without the issuer.
	{Name: "password_resets", Columns: []string{"user_id", "created_by"},
		Statements: []string{`DELETE FROM password_resets WHERE user_id = ?1`, `UPDATE password_resets SET created_by = NULL WHERE created_by = ?1`},
		Export:     ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Invites the user handed out go with them (a pending link stops working).
	{Name: "invites", Columns: []string{"created_by"}, Statements: []string{`DELETE FROM invites WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Group memberships (#313, migration 079): they end with the account. A
	// personal export lists them in account.json for information only; a
	// restore never changes them. A group whose last group admin goes stays
	// without one (the server admin sees it).
	{Name: "group_members", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM group_members WHERE user_id = ?1`},
		PreviewKey: "groups", Count: `SELECT COUNT(*) FROM group_members WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreKeep},
	// Defaults (#314, migration 087): the ledger of what a default wrote and
	// the deck grants. Bookkeeping: never exported; dropped on a restore, so
	// every restored value counts as the user's own.
	{Name: "default_marks", Columns: []string{"user_id", "workspace_id"}, Statements: []string{`DELETE FROM default_marks WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "bookkeeping of what a default wrote; a restored value counts as the user's own", Restore: RestoreDrop},
	// Announcement dismissals (#320, migration 085): which banners the user
	// closed. Display state of this server's announcements: never exported, a
	// restore keeps them.
	{Name: "announcement_dismissals", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM announcement_dismissals WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "display state of this server's announcements", Restore: RestoreKeep},
	// Terms acceptances (#339, migration 131): which version of this
	// server's terms the person accepted, and when. Theirs to take along;
	// a restore never changes what this server recorded.
	{Name: "terms_acceptances", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM terms_acceptances WHERE user_id = ?1`},
		Export: ExportRows, Restore: RestoreKeep},
	// Safety (#329, migration 089). Blocks: the blocker's list, removed with
	// either account; exported (the user's own choice), kept on restore (the
	// ids are this server's). Warnings: addressed to the warned person,
	// removed with them, exported, kept on restore; the moderator becomes
	// nobody.
	{Name: "user_blocks", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM user_blocks WHERE user_id = ?1 OR target_id = ?1`},
		PreviewKey: "blocks", Count: `SELECT COUNT(*) FROM user_blocks WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreKeep},
	{Name: "safety_warnings", Columns: []string{"user_id", "created_by"},
		Statements: []string{`DELETE FROM safety_warnings WHERE user_id = ?1`, `UPDATE safety_warnings SET created_by = NULL WHERE created_by = ?1`},
		PreviewKey: "warnings", Count: `SELECT COUNT(*) FROM safety_warnings WHERE user_id = ?1`, Export: ExportRows, Restore: RestoreKeep},
	// Friends (#236, migration 092): requests, friendships, the sharing
	// switches, nudges and shared goals. Links between this server's
	// accounts: removed with either person, never in a personal export (the
	// ids are other people of this server), kept on restore.
	{Name: "friend_requests", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM friend_requests WHERE user_id = ?1 OR target_id = ?1`},
		Export:     ExportSkip, ExportReason: skipFriends, Restore: RestoreKeep},
	{Name: "friends", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM friends WHERE user_id = ?1 OR target_id = ?1`},
		PreviewKey: "friends", Count: `SELECT COUNT(*) FROM friends WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipFriends, Restore: RestoreKeep},
	// friend_sharing holds the audience of each profile part (#364): listed in
	// account.json's profile for information, never restored (what others see
	// changes only by the person's own hand).
	{Name: "friend_sharing", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM friend_sharing WHERE user_id = ?1`},
		Export: ExportRows, Restore: RestoreKeep},
	// Profiles (#364, migration 116): what the person wrote on their profile
	// (name, about, face colour, languages shown). Removed with the account;
	// in account.json's profile for information, never restored (it is shown
	// to other people of this server).
	{Name: "profiles", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM profiles WHERE user_id = ?1`},
		Export: ExportRows, Restore: RestoreKeep},
	// The notification inbox (#365, migration 117): the person's items (and
	// every item whose other person they are) and their push state. Removed
	// with the account; the items in account.json's notifications for
	// information (other people by user name), never restored (another
	// server's people are not this one's).
	{Name: "notifications", Columns: []string{"user_id", "actor_id"},
		Statements: []string{`DELETE FROM notifications WHERE user_id = ?1 OR actor_id = ?1`},
		Export:     ExportRows, Restore: RestoreKeep},
	{Name: "notification_push", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM notification_push WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "the inbox's push state (#365)", Restore: RestoreKeep},
	{Name: "friend_nudges", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM friend_nudges WHERE user_id = ?1 OR target_id = ?1`},
		Export:     ExportSkip, ExportReason: skipFriends, Restore: RestoreKeep},
	{Name: "friend_goals", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM friend_goals WHERE user_id = ?1 OR target_id = ?1`},
		Export:     ExportSkip, ExportReason: skipFriends, Restore: RestoreKeep},
	// Journal sharing (#59, migration 094): the user's shares (with every
	// comment, correction, target and notice about them), their comments
	// and replies elsewhere (with the replies to them), the targets naming
	// them and their notices. Links to other people of this server: never in
	// a personal export, kept on restore. Reports and hidden marks of the
	// removed content go with it (safety.ForgetContent).
	{Name: "journal_shares", Columns: []string{"user_id", "workspace_id"},
		Statements: []string{
			`DELETE FROM reports WHERE content_kind = 'journalComment' AND content_id IN (SELECT c.id FROM journal_share_comments c
				WHERE c.user_id = ?1 OR c.share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)
				OR c.reply_to IN (SELECT id FROM journal_share_comments WHERE user_id = ?1))`,
			`DELETE FROM hidden_content WHERE content_kind = 'journalComment' AND content_id IN (SELECT c.id FROM journal_share_comments c
				WHERE c.user_id = ?1 OR c.share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)
				OR c.reply_to IN (SELECT id FROM journal_share_comments WHERE user_id = ?1))`,
			`DELETE FROM reports WHERE content_kind = 'journalShare' AND content_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)`,
			`DELETE FROM hidden_content WHERE content_kind = 'journalShare' AND content_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)`,
			`DELETE FROM journal_share_notices WHERE share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)`,
			`DELETE FROM journal_share_comments WHERE share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1) AND reply_to IS NOT NULL`,
			`DELETE FROM journal_share_comments WHERE share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)`,
			`DELETE FROM journal_share_targets WHERE share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1)`,
			`DELETE FROM journal_shares WHERE user_id = ?1`,
		},
		PreviewKey: "journalShares", Count: `SELECT COUNT(*) FROM journal_shares WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipJournalShares, Restore: RestoreKeep},
	{Name: "journal_share_comments", Columns: []string{"user_id"},
		Statements: []string{
			`DELETE FROM journal_share_comments WHERE reply_to IN (SELECT id FROM journal_share_comments WHERE user_id = ?1)`,
			`DELETE FROM journal_share_comments WHERE user_id = ?1`,
		},
		Export: ExportSkip, ExportReason: skipJournalShares, Restore: RestoreKeep},
	{Name: "journal_share_targets", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM journal_share_targets WHERE user_id = ?1 OR target_id = ?1`},
		Export:     ExportSkip, ExportReason: skipJournalShares, Restore: RestoreKeep},
	{Name: "journal_share_notices", Columns: []string{"user_id", "actor_id"},
		Statements: []string{`DELETE FROM journal_share_notices WHERE user_id = ?1 OR actor_id = ?1`},
		Export:     ExportSkip, ExportReason: skipJournalShares, Restore: RestoreKeep},
	// The shared reading library (#322, migration 095): the user's shares
	// (with the reports and hidden marks of the books they shared) and their
	// choices to show highlights. Links to other people of this server: never
	// in a personal export; a restore gives the books new ids, so it drops
	// the shares and keeps the choices (about other people's books). Members'
	// linked copies of a removed share stop reading at once and are pruned.
	{Name: "library_shares", Columns: []string{"user_id"},
		Statements: []string{
			`DELETE FROM reports WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE user_id = ?1)`,
			`DELETE FROM hidden_content WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE user_id = ?1)`,
			`DELETE FROM library_shares WHERE user_id = ?1`,
		},
		PreviewKey: "libraryShares", Count: `SELECT COUNT(DISTINCT book_id) FROM library_shares WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: skipLibraryShares, Restore: RestoreDrop},
	{Name: "library_share_readers", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM library_share_readers WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipLibraryShares, Restore: RestoreKeep},
	// Shared mnemonics (#332, migration 096): the user's shared notes with
	// every vote on them and their reports and hidden marks, and the user's
	// votes on others' notes. Shared on this server: never in a personal
	// export, kept on restore.
	{Name: "shared_notes", Columns: []string{"user_id"},
		Statements: []string{
			`DELETE FROM reports WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE user_id = ?1)`,
			`DELETE FROM hidden_content WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE user_id = ?1)`,
			`DELETE FROM shared_note_votes WHERE note_id IN (SELECT id FROM shared_notes WHERE user_id = ?1)`,
			`DELETE FROM shared_notes WHERE user_id = ?1`,
		},
		PreviewKey: "sharedNotes", Count: `SELECT COUNT(*) FROM shared_notes WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: skipSharedNotes, Restore: RestoreKeep},
	{Name: "shared_note_votes", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM shared_note_votes WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipSharedNotes, Restore: RestoreKeep},
	// Dictionary corrections (#333, migration 097): the user's waiting and
	// rejected suggestions go with their reports and hidden marks; approved
	// and reverted ones are reviewed server content and stay with the author
	// cleared; a reviewer's name is cleared. Never exported, kept on restore.
	{Name: "dictionary_corrections", Columns: []string{"user_id", "updated_by"},
		Statements: []string{
			`DELETE FROM reports WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE user_id = ?1 AND status IN ('pending', 'rejected'))`,
			`DELETE FROM hidden_content WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE user_id = ?1 AND status IN ('pending', 'rejected'))`,
			`DELETE FROM dictionary_corrections WHERE user_id = ?1 AND status IN ('pending', 'rejected')`,
			`UPDATE dictionary_corrections SET user_id = NULL WHERE user_id = ?1`,
			`UPDATE dictionary_corrections SET updated_by = NULL WHERE updated_by = ?1`,
		},
		PreviewKey: "corrections", Count: `SELECT COUNT(*) FROM dictionary_corrections WHERE user_id = ?1 AND status IN ('pending', 'rejected')`,
		Export: ExportSkip, ExportReason: skipCorrections, Restore: RestoreKeep},
	// The inactive account policy (#341, migration 088): the account's durable
	// last activity and the policy's state for it. This server's bookkeeping:
	// never exported, a restore keeps them.
	{Name: "account_activity", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM account_activity WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "this server's record of the account's last activity", Restore: RestoreKeep},
	// Personal dictionaries (#318, migration 091): the user's own Yomitan
	// files go with everything they made; a group dictionary they installed
	// stays with the group, without its installer. Never in a personal
	// export (a backup holds dictionary references only, as for every
	// dictionary).
	{Name: "dictionaries", Columns: []string{"owner_user_id", "installed_by"},
		Statements: append(pack.PurgeScopedSQL(pack.PurgeUser), `UPDATE dictionaries SET installed_by = NULL WHERE installed_by = ?1`),
		PreviewKey: "dictionaries", Count: `SELECT COUNT(*) FROM dictionaries WHERE scope = 'personal' AND owner_user_id = ?1 AND deleted_at IS NULL`,
		Export: ExportSkip, ExportReason: "the user's own dictionary files: a backup holds dictionary references only", Restore: RestoreKeep},
	{Name: "frequency_packs", Columns: []string{"owner_user_id"}, Statements: nil,
		Export: ExportSkip, ExportReason: "made from a personal dictionary file, removed with it (dictionaries)", Restore: RestoreKeep},
	// Storage quotas (#317, migration 090): an administrator's limit for the
	// account, not the user's data.
	{Name: "user_storage_quotas", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_storage_quotas WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "an administrator's storage limit for the account", Restore: RestoreKeep},
	// Admin-provided AI (#342, migration 132): an administrator's budget for
	// the account and what the account spent of the server's key.
	{Name: "user_ai_budgets", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM user_ai_budgets WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "an administrator's AI budget for the account", Restore: RestoreKeep},
	{Name: "ai_server_usage", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM ai_server_usage WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "this server's record of the account's use of its AI key", Restore: RestoreKeep},
	{Name: "inactivity_marks", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM inactivity_marks WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: "the inactive account policy's state for the account", Restore: RestoreKeep},
	// Shared decks (#142, migration 098): what the user published goes with
	// them, with the reports about it and its hidden marks. A publication of
	// this server: never in a personal export (the deck file moves a deck), a
	// restore keeps them.
	{Name: "shared_decks", Columns: []string{"user_id", "workspace_id"},
		Statements: []string{
			// Their decks' ratings, imports and comments (#336) first.
			`DELETE FROM reports WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE user_id = ?1))`,
			`DELETE FROM hidden_content WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE user_id = ?1))`,
			`DELETE FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE user_id = ?1)`,
			`DELETE FROM shared_deck_ratings WHERE deck_id IN (SELECT id FROM shared_decks WHERE user_id = ?1)`,
			`DELETE FROM shared_deck_imports WHERE deck_id IN (SELECT id FROM shared_decks WHERE user_id = ?1)`,
			`DELETE FROM hidden_content WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE user_id = ?1)`,
			`DELETE FROM reports WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE user_id = ?1)`,
			`DELETE FROM shared_decks WHERE user_id = ?1`},
		PreviewKey: "sharedDecks", Count: `SELECT COUNT(*) FROM shared_decks WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: "decks published on this server; the deck file moves a deck", Restore: RestoreKeep},
	// Classes (#187, migration 100): an assignment the user made as a group
	// admin stays with the class, without its author; the user's own done
	// marks go. Group content and a mark about it: never exported, a restore
	// keeps them.
	{Name: "class_assignments", Columns: []string{"user_id"},
		Statements: []string{`UPDATE class_assignments SET user_id = NULL WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: "assignments of a class on this server: they belong to the group", Restore: RestoreKeep},
	{Name: "class_assignment_marks", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM class_assignment_marks WHERE user_id = ?1`},
		PreviewKey: "assignmentMarks", Count: `SELECT COUNT(*) FROM class_assignment_marks WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: "done marks of a class's assignments on this server", Restore: RestoreKeep},
	// The group activity feed (#335, migration 102): the user's switches,
	// the groups they share with, their reactions and the reactions on their
	// items. Links to other people of this server: never exported, kept on
	// restore.
	{Name: "activity_sharing", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM activity_sharing WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipActivity, Restore: RestoreKeep},
	{Name: "activity_groups", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM activity_groups WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipActivity, Restore: RestoreKeep},
	{Name: "activity_reactions", Columns: []string{"user_id", "target_id"},
		Statements: []string{`DELETE FROM activity_reactions WHERE user_id = ?1 OR target_id = ?1`},
		Export:     ExportSkip, ExportReason: skipActivity, Restore: RestoreKeep},
	// Ratings and comments on shared decks (#336, migration 099): the user's
	// comments with the replies to them and their reports and hidden marks,
	// their ratings and import records. Community data of this server: never
	// in a personal export, kept on restore.
	{Name: "shared_deck_comments", Columns: []string{"user_id"},
		Statements: []string{
			`DELETE FROM reports WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE user_id = ?1 OR reply_to IN (SELECT id FROM shared_deck_comments WHERE user_id = ?1))`,
			`DELETE FROM hidden_content WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE user_id = ?1 OR reply_to IN (SELECT id FROM shared_deck_comments WHERE user_id = ?1))`,
			`DELETE FROM shared_deck_comments WHERE reply_to IN (SELECT id FROM shared_deck_comments WHERE user_id = ?1)`,
			`DELETE FROM shared_deck_comments WHERE user_id = ?1`,
		},
		PreviewKey: "deckComments", Count: `SELECT COUNT(*) FROM shared_deck_comments WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: skipDeckFeedback, Restore: RestoreKeep},
	{Name: "shared_deck_ratings", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM shared_deck_ratings WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipDeckFeedback, Restore: RestoreKeep},
	{Name: "shared_deck_imports", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM shared_deck_imports WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipDeckFeedback, Restore: RestoreKeep},
	// Group challenges (#334, migration 101): the challenges the user made
	// (with every target in them) and the user's own targets. Community data
	// of this server: never in a personal export, kept on restore.
	{Name: "challenges", Columns: []string{"user_id"},
		Statements: []string{
			`DELETE FROM challenge_members WHERE challenge_id IN (SELECT id FROM challenges WHERE user_id = ?1)`,
			`DELETE FROM challenges WHERE user_id = ?1`},
		PreviewKey: "challenges", Count: `SELECT COUNT(*) FROM challenges WHERE user_id = ?1`,
		Export: ExportSkip, ExportReason: skipChallenges, Restore: RestoreKeep},
	{Name: "challenge_members", Columns: []string{"user_id", "workspace_id"},
		Statements: []string{`DELETE FROM challenge_members WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipChallenges, Restore: RestoreKeep},
	// The weekly group boards the user is on (migration 140). Community data
	// of this server: never in a personal export, kept on restore.
	{Name: "group_board_members", Columns: []string{"user_id"},
		Statements: []string{`DELETE FROM group_board_members WHERE user_id = ?1`},
		Export:     ExportSkip, ExportReason: skipGroupBoard, Restore: RestoreKeep},
	// Two-factor data and pending one-time-code challenges: secrets, never exported.
	{Name: "mfa_totp", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM mfa_totp WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "mfa_recovery_codes", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM mfa_recovery_codes WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Passkeys (#156): public keys and their user handle, security data.
	{Name: "passkeys", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM passkeys WHERE user_id = ?1`},
		PreviewKey: "passkeys", Count: `SELECT COUNT(*) FROM passkeys WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "passkey_handles", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM passkey_handles WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Linked sign-in accounts (#337): the provider's subject of the user,
	// security data.
	{Name: "oidc_links", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM oidc_links WHERE user_id = ?1`},
		PreviewKey: "linkedAccounts", Count: `SELECT COUNT(*) FROM oidc_links WHERE user_id = ?1`, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	{Name: "auth_challenges", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM auth_challenges WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// A pending change of the confirmed address (#378): the hash of the old
	// address's link and the address asked for; security data.
	{Name: "email_changes", Columns: []string{"user_id"}, Statements: []string{`DELETE FROM email_changes WHERE user_id = ?1`},
		Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
}

// keptTables lists the tables that reference a user but outlive them,
// with what happens to the reference.
var keptTables = []UserTable{
	// Shared by every user: an admin-registered AI endpoint stays, its
	// creator becomes "nobody" (0).
	{Name: "ai_custom_providers", Columns: []string{"created_by"}, Statements: []string{`UPDATE ai_custom_providers SET created_by = 0 WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: "shared by every user", Restore: RestoreKeep},
	{Name: "auth_settings", Columns: []string{"updated_by"}, Statements: []string{`UPDATE auth_settings SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "instance settings", Restore: RestoreKeep},
	{Name: "smtp_settings", Columns: []string{"updated_by"}, Statements: []string{`UPDATE smtp_settings SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "instance settings", Restore: RestoreKeep},
	// Off-site backups (#233): the settings and the run log stay; who changed
	// or started them becomes nobody.
	{Name: "offsite_backup_settings", Columns: []string{"updated_by"}, Statements: []string{`UPDATE offsite_backup_settings SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "instance settings", Restore: RestoreKeep},
	{Name: "offsite_backup_runs", Columns: []string{"created_by"}, Statements: []string{`UPDATE offsite_backup_runs SET created_by = NULL WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: "instance settings", Restore: RestoreKeep},
	// The audit log keeps its rows; the user's name in them is replaced
	// (see DeleteUser).
	{Name: "auth_audit", Columns: []string{"actor_id", "target_id"}, Export: ExportSkip, ExportReason: skipSecurity, Restore: RestoreKeep},
	// Announcements (#320) speak for the server or a group: they stay, their
	// author becomes nobody.
	{Name: "announcements", Columns: []string{"created_by"}, Statements: []string{`UPDATE announcements SET created_by = NULL WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: "server content", Restore: RestoreKeep},
	// Reports (#329) are server data: reports about the user go (with the
	// hidden marks they set; the user's content goes too), reports by the
	// user stay without the reporter, the moderator becomes nobody.
	{Name: "reports", Columns: []string{"created_by", "target_id", "updated_by"},
		Statements: []string{
			`DELETE FROM hidden_content WHERE report_id IN (SELECT id FROM reports WHERE target_id = ?1)`,
			`DELETE FROM reports WHERE target_id = ?1`,
			`UPDATE reports SET created_by = NULL WHERE created_by = ?1`,
			`UPDATE reports SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "moderation records of this server", Restore: RestoreKeep},
	{Name: "hidden_content", Columns: []string{"created_by"}, Statements: []string{`UPDATE hidden_content SET created_by = NULL WHERE created_by = ?1`},
		Export: ExportSkip, ExportReason: "moderation records of this server", Restore: RestoreKeep},
	// Problem reports (docs/contracts/problem-reports/) are told to the server's administrators: a person's reports
	// stay without them, an administrator who changed one becomes nobody.
	{Name: "problem_reports", Columns: []string{"created_by", "updated_by"},
		Statements: []string{
			`UPDATE problem_reports SET created_by = NULL WHERE created_by = ?1`,
			`UPDATE problem_reports SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "reports to this server's administrators", Restore: RestoreKeep},
	// The inactive account policy (#341): who last changed it becomes nobody.
	{Name: "inactivity_policy", Columns: []string{"updated_by"}, Statements: []string{`UPDATE inactivity_policy SET updated_by = NULL WHERE updated_by = ?1`},
		Export: ExportSkip, ExportReason: "instance settings", Restore: RestoreKeep},
	// The update log (#153, #155) keeps its rows; who asked becomes nobody.
	{Name: "update_attempts", Columns: []string{"actor_id"}, Statements: []string{`UPDATE update_attempts SET actor_id = NULL WHERE actor_id = ?1`},
		Export: ExportSkip, ExportReason: "server log", Restore: RestoreKeep},
}

// UserDirs are the per-user directories under the data directory that the
// deletion removes after the commit.
// "backups/pre-restore" holds the safety exports a restore writes first,
// "avatars" the profile pictures.
// "ai-speech" the clips of AI voices (#301, aispeech.Dir).
var UserDirs = []string{"books", "journal", "avatars", "backups/pre-restore", "ai-speech"}

// UserTables returns the registry (deleted, then kept) for features that
// must make the same per-table decision, such as the personal export.
func UserTables() []UserTable {
	return append(append([]UserTable{}, userTables...), keptTables...)
}

// Preview is what deleting a user would remove, as counts.
type Preview struct {
	Workspaces           int `json:"workspaces"`
	StudyEvents          int `json:"studyEvents"`
	KeyedRows            int `json:"keyedRows"`
	Cards                int `json:"cards"`
	Books                int `json:"books"`
	JournalEntries       int `json:"journalEntries"`
	JournalConversations int `json:"journalConversations"`
	JournalPhotos        int `json:"journalPhotos"`
	AIKeys               int `json:"aiKeys"`
	Sessions             int `json:"sessions"`
	Overlays             int `json:"overlays"`
	Sentences            int `json:"sentences"`
	ExampleReports       int `json:"exampleReports"`
	PictureReports       int `json:"pictureReports"`
	AccessTokens         int `json:"accessTokens"`
	Avatar               int `json:"avatar"`               // 1 when the user has a profile picture
	AIAudio              int `json:"aiAudio"`              // the clips of AI voices (#301)
	TranslationExercises int `json:"translationExercises"` // #307
	SearchIndex          int `json:"searchIndex"`          // the indexed pieces of search own content (#308)
	Passkeys             int `json:"passkeys"`             // #156
	LinkedAccounts       int `json:"linkedAccounts"`       // #337
	OwnThemes            int `json:"ownThemes"`            // your themes (#311)
	Groups               int `json:"groups"`               // group memberships and requests that end (#313)
	Blocks               int `json:"blocks"`               // people the user blocked (#329)
	Warnings             int `json:"warnings"`             // moderators' warnings to the user (#329)
	Dictionaries         int `json:"dictionaries"`         // personal dictionaries (#318)
	Friends              int `json:"friends"`              // the user's friends (#236)
	JournalShares        int `json:"journalShares"`        // shared journal entries (#59)
	LibraryShares        int `json:"libraryShares"`        // books shared with groups (#322)
	SharedNotes          int `json:"sharedNotes"`          // shared mnemonics and notes (#332)
	Corrections          int `json:"corrections"`          // waiting and rejected dictionary corrections (#333)
	SharedDecks          int `json:"sharedDecks"`          // published decks (#142)
	AssignmentMarks      int `json:"assignmentMarks"`      // done marks of class assignments (#187)
	DeckComments         int `json:"deckComments"`         // comments on shared decks (#336)
	Challenges           int `json:"challenges"`           // group challenges the account made (#334)
}

// DeletionPreview counts what DeleteUser would remove, from the same
// registry, so the dialog cannot promise something the delete does not do.
func DeletionPreview(ctx context.Context, sqlDB *sql.DB, id int64) (Preview, error) {
	var exists int
	if err := sqlDB.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		return Preview{}, ErrUserNotFound
	} else if err != nil {
		return Preview{}, fmt.Errorf("read user: %w", err)
	}
	var p Preview
	fields := map[string]*int{"workspaces": &p.Workspaces, "studyEvents": &p.StudyEvents, "keyedRows": &p.KeyedRows, "cards": &p.Cards,
		"books": &p.Books, "journalEntries": &p.JournalEntries, "journalConversations": &p.JournalConversations, "journalPhotos": &p.JournalPhotos, "aiKeys": &p.AIKeys, "sessions": &p.Sessions,
		"overlays": &p.Overlays, "sentences": &p.Sentences, "exampleReports": &p.ExampleReports, "pictureReports": &p.PictureReports, "accessTokens": &p.AccessTokens, "avatar": &p.Avatar, "aiAudio": &p.AIAudio,
		"translationExercises": &p.TranslationExercises, "searchIndex": &p.SearchIndex, "passkeys": &p.Passkeys, "linkedAccounts": &p.LinkedAccounts, "ownThemes": &p.OwnThemes, "groups": &p.Groups,
		"blocks": &p.Blocks, "friends": &p.Friends, "journalShares": &p.JournalShares, "libraryShares": &p.LibraryShares, "sharedNotes": &p.SharedNotes, "corrections": &p.Corrections, "warnings": &p.Warnings, "dictionaries": &p.Dictionaries, "sharedDecks": &p.SharedDecks, "deckComments": &p.DeckComments, "assignmentMarks": &p.AssignmentMarks, "challenges": &p.Challenges}
	for _, t := range userTables {
		if t.PreviewKey == "" {
			continue
		}
		dst, ok := fields[t.PreviewKey]
		if !ok {
			return Preview{}, fmt.Errorf("preview key %q of %s has no field", t.PreviewKey, t.Name)
		}
		if err := sqlDB.QueryRowContext(ctx, t.Count, id).Scan(dst); err != nil {
			return Preview{}, fmt.Errorf("count %s: %w", t.Name, err)
		}
	}
	return p, nil
}

// DeleteOptions change who the audit row of a deletion names, and may refuse
// the deletion inside its transaction. The zero value is an administrator's
// or the user's own deletion (DeleteUser).
type DeleteOptions struct {
	// Action replaces the audit action (user_deleted / account_deleted), and
	// ActorName labels a system actor (actorID 0), such as the inactive
	// account policy (#341).
	Action, ActorName string
	// Guard runs first inside the deletion's transaction; an error rolls the
	// deletion back and is returned (the policy checks again that the account
	// is still due).
	Guard func(ctx context.Context, tx *sql.Tx) error
}

// DeleteUser removes the user and everything personal in ONE transaction
// whose first statement is the guarded delete of the users row (the last
// active administrator cannot go: ErrLastAdmin, nothing deleted). Every
// statement runs on tx. Files follow after the commit (a failure is logged,
// not fatal, like workspace deletion), and the audit log keeps its rows
// with the user's name replaced by "deleted user #<id>". actorID == id is a
// self-deletion (action account_deleted).
func (u *Users) DeleteUser(ctx context.Context, actorID, id int64, dataDir string) error {
	return u.DeleteUserWith(ctx, actorID, id, dataDir, DeleteOptions{})
}

// DeleteUserWith is DeleteUser with options (the same transaction, registry
// and guards).
func (u *Users) DeleteUserWith(ctx context.Context, actorID, id int64, dataDir string, o DeleteOptions) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete user: %w", err)
	}
	defer tx.Rollback()
	if o.Guard != nil {
		if err := o.Guard(ctx, tx); err != nil {
			return err
		}
	}
	// A disabled administrator is not counted as one, so removing them never
	// endangers the rule; everybody else may go as long as an active admin stays.
	res, err := tx.ExecContext(ctx, `
		DELETE FROM users WHERE id = ?1
		AND (admin = 0 OR disabled_at IS NOT NULL OR EXISTS (SELECT 1 FROM users WHERE id <> ?1 AND admin = 1 AND disabled_at IS NULL))`, id)
	if err != nil {
		return fmt.Errorf("delete user row: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var one int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&one); errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return fmt.Errorf("read user: %w", err)
		}
		return ErrLastAdmin
	}
	for _, t := range append(append([]UserTable{}, userTables...), keptTables...) {
		for _, stmt := range t.Statements {
			if _, err := tx.ExecContext(ctx, stmt, id); err != nil {
				return fmt.Errorf("delete from %s: %w", t.Name, err)
			}
		}
	}
	action := "user_deleted"
	if actorID == id {
		action = "account_deleted"
	}
	if o.Action != "" {
		action = o.Action
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: actorID, ActorName: o.ActorName, TargetID: &id}); err != nil {
		return err
	}
	gone := "deleted user #" + strconv.FormatInt(id, 10)
	if _, err := tx.ExecContext(ctx, `UPDATE auth_audit SET actor_name = ?1 WHERE actor_id = ?2`, gone, id); err != nil {
		return fmt.Errorf("anonymise audit actor: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_audit SET target_name = ?1 WHERE target_id = ?2`, gone, id); err != nil {
		return fmt.Errorf("anonymise audit target: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete user: %w", err)
	}
	for _, dir := range UserDirs {
		if err := os.RemoveAll(filepath.Join(dataDir, dir, strconv.FormatInt(id, 10))); err != nil {
			log.Printf("delete user %d: remove %s files: %v", id, dir, err)
		}
	}
	return nil
}

// OrphanUserDirs lists the per-user directories (UserDirs) of user ids that
// no longer exist, as "<dir>/<id>" with forward slashes, in UserDirs order and
// then by name. It removes nothing (qinqin doctor, #309). Names that are not
// plain numbers are left alone.
func OrphanUserDirs(ctx context.Context, sqlDB *sql.DB, dataDir string) ([]string, error) {
	var out []string
	for _, dir := range UserDirs {
		entries, err := os.ReadDir(filepath.Join(dataDir, dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return out, fmt.Errorf("list %s: %w", dir, err)
		}
		for _, e := range entries {
			id, perr := strconv.ParseInt(e.Name(), 10, 64)
			if perr != nil || !e.IsDir() || strconv.FormatInt(id, 10) != e.Name() {
				continue
			}
			var one int
			err := sqlDB.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ?`, id).Scan(&one)
			if err == nil {
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return out, fmt.Errorf("check user %d: %w", id, err)
			}
			out = append(out, dir+"/"+e.Name())
		}
	}
	return out, nil
}

// SweepOrphanUserDirs removes the per-user directories (UserDirs) of user
// ids that no longer exist (OrphanUserDirs): a deletion whose file removal
// failed, or a request that wrote a file just after the commit, leaves one
// behind. It returns how many it removed.
func SweepOrphanUserDirs(ctx context.Context, sqlDB *sql.DB, dataDir string) (int, error) {
	orphans, err := OrphanUserDirs(ctx, sqlDB, dataDir)
	removed := 0
	for _, rel := range orphans {
		if err := os.RemoveAll(filepath.Join(dataDir, filepath.FromSlash(rel))); err != nil {
			log.Printf("sweep: remove %s: %v", rel, err)
			continue
		}
		removed++
	}
	return removed, err
}
