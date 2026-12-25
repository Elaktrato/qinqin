package storage

import (
	"slices"
	"strings"

	"qinqin/internal/auth"
	"qinqin/internal/pack"
)

// The groups of the database's tables (docs/contracts/storage/).
const (
	GroupUserData    = "userData"
	GroupPackContent = "packContent"
	GroupSearchIndex = "searchIndex"
	GroupServer      = "server"
	GroupFree        = "free"
	GroupOther       = "other"
)

// Groups is the order the report lists them in.
var Groups = []string{GroupUserData, GroupPackContent, GroupSearchIndex, GroupServer, GroupFree, GroupOther}

// searchPrefix starts every table of the search index (#308: search_docs,
// the FTS5 table search_fts and its shadow tables).
const searchPrefix = "search_"

// packTable counts a pack type's rows in one content table: Query answers
// (registry key, rows) per pack, the key being the registry's integer id
// (ByID) or its pack_id. A Query of three columns answers (type, pack_id,
// rows) and Type is "".
type packTable struct {
	Type, Table, Query string
	ByID               bool
}

// packTables are the content tables of the pack types, beside their
// registries (pack.All), which count as one row per pack.
var packTables = []packTable{
	{pack.TypeDictionary, "senses", `SELECT dictionary_id, COUNT(*) FROM senses GROUP BY 1`, true},
	{pack.TypeDictionary, "dictionary_media", `SELECT dictionary_id, COUNT(*) FROM dictionary_media GROUP BY 1`, true},
	{pack.TypeFrequency, "frequency", `SELECT pack_id, COUNT(*) FROM frequency GROUP BY 1`, true},
	{pack.TypeLevels, "levels", `SELECT scheme_id, COUNT(*) FROM levels GROUP BY 1`, true},
	{pack.TypeLevels, "level_members", `SELECT l.scheme_id, COUNT(*) FROM level_members m JOIN levels l ON l.id = m.level_id GROUP BY 1`, true},
	{pack.TypeSentences, "sentences", `SELECT source_pack, COUNT(*) FROM sentences WHERE source_pack IS NOT NULL AND source_pack <> '' GROUP BY 1`, false},
	{pack.TypeGrammar, "grammar_lessons", `SELECT pack_id, COUNT(*) FROM grammar_lessons GROUP BY 1`, true},
	{pack.TypeGrammar, "grammar_lesson_words", `SELECT l.pack_id, COUNT(*) FROM grammar_lesson_words w JOIN grammar_lessons l ON l.id = w.lesson_id GROUP BY 1`, true},
	{pack.TypeAudio, "audio_clips", `SELECT pack_id, COUNT(*) FROM audio_clips GROUP BY 1`, true},
	{pack.TypeComponents, "components", `SELECT pack_id, COUNT(*) FROM components GROUP BY 1`, false},
	{pack.TypeComponents, "component_parts", `SELECT pack_id, COUNT(*) FROM component_parts GROUP BY 1`, false},
	{pack.TypeStrokes, "strokes", `SELECT pack_id, COUNT(*) FROM strokes GROUP BY 1`, false},
	{pack.TypeOrigins, "origins", `SELECT pack_id, COUNT(*) FROM origins GROUP BY 1`, false},
	{pack.TypeGlyphForms, "glyph_forms", `SELECT pack_id, COUNT(*) FROM glyph_forms GROUP BY 1`, false},
	{pack.TypeGlyphForms, "glyph_form_svgs", `SELECT pack_id, COUNT(*) FROM glyph_form_svgs GROUP BY 1`, false},
	{pack.TypePitch, "pitch_accents", `SELECT pack_id, COUNT(*) FROM pitch_accents GROUP BY 1`, false},
	{pack.TypeFamilies, "family_links", `SELECT pack_id, COUNT(*) FROM family_links GROUP BY 1`, false},
	{pack.TypeSayings, "sayings", `SELECT pack_id, COUNT(*) FROM sayings GROUP BY 1`, false},
	{pack.TypeCollocations, "collocations", `SELECT pack_id, COUNT(*) FROM collocations GROUP BY 1`, false},
	{pack.TypeLemmaForms, "lemma_form_lemmas", `SELECT pack_id, COUNT(*) FROM lemma_form_lemmas GROUP BY 1`, false},
	{pack.TypeLemmaForms, "lemma_form_tags", `SELECT pack_id, COUNT(*) FROM lemma_form_tags GROUP BY 1`, false},
	{pack.TypeLemmaForms, "lemma_forms", `SELECT l.pack_id, COUNT(*) FROM lemma_forms f JOIN lemma_form_lemmas l ON l.id = f.lemma_id GROUP BY 1`, false},
	{pack.TypeImages, "image_map", `SELECT pack_id, COUNT(*) FROM image_map GROUP BY 1`, false},
	{pack.TypeImages, "image_pictures", `SELECT pack_id, COUNT(*) FROM image_pictures GROUP BY 1`, false},
	{pack.TypeTheme, "themes", `SELECT pack_id, COUNT(*) FROM themes GROUP BY 1`, false},
	{pack.TypeFont, "font_slices", `SELECT pack_id, COUNT(*) FROM font_slices GROUP BY 1`, false},
	{"", "pack_texts", `SELECT pack_type, pack_id, COUNT(*) FROM pack_texts GROUP BY 1, 2`, false},
}

// lexiconTables hold the lexicon every dictionary feeds together: pack
// content no single pack owns.
var lexiconTables = []string{"entries", "forms", "readings", "entry_links",
	// #588: the gloss search index of senses, its FTS5 shadow tables and queue
	"sense_glosses_fts", "sense_glosses_fts_data", "sense_glosses_fts_idx", "sense_glosses_fts_docsize",
	"sense_glosses_fts_config", "sense_glosses_pending",
	// the index's term list (a view of sense_glosses_fts; it stores nothing)
	"sense_glosses_vocab"}

// serverTables belong to the server: settings, the audit log, the package
// registry, the schema's bookkeeping and the tables of no one user.
var serverTables = []string{
	"ai_custom_providers", "auth_audit", "auth_settings", "invites", "languages", "offsite_backup_runs", "offsite_backup_settings", "package_files", "packages",
	"offline_dictionary_files", // #455: the offline dictionary files per subject and revision; no user column
	"push_vapid", "schema_migrations", "server_meta", "smtp_settings", "update_settings", "update_attempts",
	// #320: announcements, their translations and audiences; dismissals are user data
	"announcements", "announcement_texts", "announcement_groups",
	"inactivity_policy", "inactivity_exempt_groups", // #341: the policy and its exempt groups; the per-account state is user data
	"group_usage_days",                         // #382: a group dashboard's kept closed days, totals only; no user column
	"user_groups",                              // #313: the groups themselves; their memberships are user data
	"oidc_providers",                           // #337: the sign-in providers an administrator configured; the links are user data
	"oidc_group_rules",                         // #379: a provider's groups claim mapped to groups and the admin role; no user column
	"user_groups",                              // #313: the groups themselves; their memberships are user data
	"permission_defaults", "group_permissions", // #319: server defaults and what each group gives; no user column
	"reports", "hidden_content", // #329: moderation records; blocks and warnings are user data
	"storage_quotas",                                       // #317: the server default and the group quotas; a user's override is user data
	"ai_server_key", "ai_budgets", "ai_server_usage_total", // #342: the server's AI key, the default, total and group budgets and the monthly total; overrides and per-person spending are user data
	"maintenance_state",       // #340: the maintenance switch, its message and expected end
	"branding", "legal_pages", // #339: the server's name, accent colour and logo, and its legal pages; acceptances are user data
	"registration_requests",                            // #321: waiting sign-ups, nobody's account until approved
	"server_default_profile", "group_default_profiles", // #314: the default profiles; no user column
	"challenge_group_settings",               // #334: a group's switch for member-made challenges; no user column
	"problem_reports", "problem_report_keys", // problem reports for the administrators (kept without their sender once the account is gone) and the reader keys
	"speech_clips", // the natural voice's shared clip cache (docs/contracts/speech/cache.json): no user and no text column
	"sqlite_schema", "sqlite_master", "sqlite_sequence", "sqlite_stat1", "sqlite_stat4",
}

// userTable is a table whose rows carry their owner's user_id; usersTable
// is the users table itself (the owner is the row's id).
const usersTable = "users"

// classifier decides the group of a table.
type classifier struct {
	pack   map[string]bool
	user   map[string]bool
	server map[string]bool
}

func newClassifier() classifier {
	c := classifier{pack: map[string]bool{}, user: map[string]bool{usersTable: true}, server: map[string]bool{}}
	for _, d := range pack.All {
		c.pack[d.Registry] = true
	}
	for _, pt := range packTables {
		c.pack[pt.Table] = true
	}
	for _, t := range lexiconTables {
		c.pack[t] = true
	}
	for _, t := range auth.UserTables() {
		if slices.Contains(t.Columns, "user_id") {
			c.user[t.Name] = true
		}
	}
	for _, t := range serverTables {
		c.server[t] = true
	}
	return c
}

// group is the table's group: the search index by its prefix first, then
// pack content (a table such as sentences holds pack rows and user rows; it
// is pack content and its user rows still count for their owners), user
// data, the server's tables, and other for a table nobody named.
func (c classifier) group(table string) string {
	switch {
	case strings.HasPrefix(table, searchPrefix):
		return GroupSearchIndex
	case c.pack[table]:
		return GroupPackContent
	case c.user[table]:
		return GroupUserData
	case c.server[table]:
		return GroupServer
	}
	return GroupOther
}

// ownedByUser reports whether the table's rows count for a user by user_id
// (users: by id).
func (c classifier) ownedByUser(table string) bool {
	return c.user[table] && !strings.HasPrefix(table, searchPrefix)
}
