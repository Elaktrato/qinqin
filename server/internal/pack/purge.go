package pack

// PurgeScopedSQL are the statements that remove the group and personal
// dictionaries matching where (#318), with everything they made: their
// senses, pictures and licence texts, the frequency packs of their files
// with their rows, and their headwords (y:~ keys: forms, readings, links go; the entry row stays as a tombstone with its key
// cleared, since a user's cards or notes may still name its id). where is a
// fixed condition over the scope columns of dictionaries and
// frequency_packs (scope, owner_user_id, owner_group_id), never input; its
// parameters are numbered (?1).
func PurgeScopedSQL(where string) []string {
	scoped := `scope <> '` + ScopeServer + `' AND ` + where
	dicts := `SELECT id FROM dictionaries WHERE ` + scoped
	packIDs := `SELECT pack_id FROM dictionaries WHERE ` + scoped
	heads := `SELECT id FROM entries WHERE ext_key LIKE '` + ScopedKeyPrefix + `%'
		AND substr(ext_key, 3, instr(substr(ext_key, 3), ':') - 1) IN (` + packIDs + `)`
	freqs := `SELECT id FROM frequency_packs WHERE ` + scoped
	// The corrections of the purged dictionaries' senses (#333).
	fixes := `SELECT id FROM dictionary_corrections WHERE dictionary_id IN (` + dicts + `)`
	return []string{
		`DELETE FROM reports WHERE content_kind = 'correction' AND content_id IN (` + fixes + `)`,
		`DELETE FROM hidden_content WHERE content_kind = 'correction' AND content_id IN (` + fixes + `)`,
		`DELETE FROM dictionary_corrections WHERE dictionary_id IN (` + dicts + `)`,
		// The offline files of the dictionaries (#455): their rows go now (nothing serves them from here on); the
		// files on disk follow at the next reconcile of internal/offlinedict.
		`DELETE FROM offline_dictionary_files WHERE dictionary_id IN (` + dicts + `)`,
		`DELETE FROM senses WHERE dictionary_id IN (` + dicts + `)`,
		`DELETE FROM dictionary_media WHERE dictionary_id IN (` + dicts + `)`,
		`DELETE FROM pack_texts WHERE pack_type = '` + TypeDictionary + `' AND pack_id IN (` + packIDs + `)`,
		`DELETE FROM pack_texts WHERE pack_type = '` + TypeFrequency + `' AND pack_id IN (SELECT pack_id FROM frequency_packs WHERE ` + scoped + `)`,
		`DELETE FROM forms WHERE entry_id IN (` + heads + `)`,
		`DELETE FROM readings WHERE entry_id IN (` + heads + `)`,
		`DELETE FROM entry_links WHERE from_id IN (` + heads + `) OR to_id IN (` + heads + `)`,
		`UPDATE entries SET deleted_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now'), updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now'),
			ext_key = '` + ScopedKeyPrefix + `gone:' || id WHERE id IN (` + heads + `)`,
		`DELETE FROM frequency WHERE pack_id IN (` + freqs + `)`,
		`DELETE FROM frequency_packs WHERE ` + scoped,
		`DELETE FROM dictionaries WHERE ` + scoped,
	}
}

// The where conditions of PurgeScopedSQL.
const (
	// PurgeUser: the personal dictionaries of user ?1.
	PurgeUser = `scope = '` + ScopePersonal + `' AND owner_user_id = ?1`
	// PurgeGroup: the group dictionaries of group ?1.
	PurgeGroup = `scope = '` + ScopeGroup + `' AND owner_group_id = ?1`
	// PurgeOne: the group or personal dictionary whose pack id is ?1 (and
	// the frequency pack of the same file).
	PurgeOne = `pack_id = ?1`
)
