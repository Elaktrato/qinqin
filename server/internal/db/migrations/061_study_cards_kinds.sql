-- #184: migration 038 listed the six card kinds in a CHECK on study_cards, so
-- a Read the sentence card (kind 'read') could not be stored. The list of
-- card kinds now lives in Go only (rows.CardKinds; every push and restore is
-- validated against it), so a new kind needs no migration, as for the
-- feature ids in 055. SQLite cannot change a CHECK in place: create, copy
-- every row with its rowid (the paged pull's keyset is updated_at, rowid),
-- drop, rename, re-index (the indexes of 038 as written there). The other
-- CHECKs stay.

CREATE TABLE study_cards_new (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces(id),
    id TEXT NOT NULL,
    kind TEXT NOT NULL,
    entry_id INTEGER NOT NULL,
    written TEXT,
    entry_kind TEXT CHECK (entry_kind IS NULL OR entry_kind = 'character'),
    sentence_id INTEGER,
    skip_kinds TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(skip_kinds) AND json_type(skip_kinds) = 'array'),
    deck_ids TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(deck_ids) AND json_type(deck_ids) = 'array'),
    created_at TEXT NOT NULL,
    extra TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(extra) AND json_type(extra) = 'object'),
    version INTEGER NOT NULL,
    updated_at TEXT NOT NULL,
    modified_at TEXT NOT NULL,
    deleted_at TEXT,
    PRIMARY KEY (user_id, workspace_id, id)
);

INSERT INTO study_cards_new (rowid, user_id, workspace_id, id, kind, entry_id, written, entry_kind, sentence_id,
    skip_kinds, deck_ids, created_at, extra, version, updated_at, modified_at, deleted_at)
SELECT rowid, user_id, workspace_id, id, kind, entry_id, written, entry_kind, sentence_id,
    skip_kinds, deck_ids, created_at, extra, version, updated_at, modified_at, deleted_at FROM study_cards;

DROP TABLE study_cards;
ALTER TABLE study_cards_new RENAME TO study_cards;
CREATE INDEX idx_study_cards_updated ON study_cards (user_id, updated_at);
CREATE INDEX idx_study_cards_entry ON study_cards (user_id, workspace_id, entry_id);
