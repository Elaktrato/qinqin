package datapkg

// pitchDef is a pitch-accent pack (arg: its pack id): its rows in file order
// (docs/contracts/pitch/).
var pitchDef = typeDef{
	tables: []tableDef{{
		Name:  "pitch",
		SQL:   "CREATE TABLE pitch (term TEXT NOT NULL, reading TEXT NOT NULL, key TEXT NOT NULL, accents TEXT NOT NULL)",
		Order: []string{"key", "term", "reading"},
		cols:  []string{"term", "reading", "key", "accents"},
		query: `SELECT a.term, a.reading, a.key, a.accents FROM pitch_accents a JOIN pitch_packs p ON p.pack_id = a.pack_id
			WHERE a.pack_id = ? AND p.deleted_at IS NULL ORDER BY a.ord`,
	}},
	indexes: []string{"CREATE INDEX pitch_key ON pitch (key)"},
}
