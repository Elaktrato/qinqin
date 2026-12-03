-- Shared decks (#142, docs/contracts/shared-decks/).
--
-- shared_decks: a deck user_id published from their deck deck_id in
-- workspace workspace_id (publishing that deck again is an update: version
-- + 1, the same source_id). words is the JSON list of {written, reading}
-- in the author's order (no dictionary text), card_types the deck's opt-in
-- card kinds. group_id limits it to the active members of a group (the
-- decks of a deleted group go with it). status: published, or pending while
-- a server admin's approval is required. downloads counts imports.
-- User content of the author: removed with the account (with its reports
-- and hidden marks), kept when the workspace goes, never in a personal
-- export (the deck file moves it).
--
-- Foreign keys are declarative only (db.go, decision #1): every delete is an
-- explicit statement (internal/shareddecks, internal/groups, auth/delete.go).
CREATE TABLE shared_decks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_id TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES users (id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces (id),
    deck_id TEXT NOT NULL,
    group_id INTEGER REFERENCES user_groups (id),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    language TEXT NOT NULL,
    level TEXT NOT NULL DEFAULT '',
    licence TEXT NOT NULL,
    author TEXT NOT NULL,
    card_types TEXT NOT NULL DEFAULT '[]',
    words TEXT NOT NULL DEFAULT '[]',
    word_count INTEGER NOT NULL DEFAULT 0,
    version INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'pending')),
    downloads INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (user_id, workspace_id, deck_id)
);
CREATE INDEX idx_shared_decks_listing ON shared_decks (status, language, updated_at);
CREATE INDEX idx_shared_decks_group ON shared_decks (group_id) WHERE group_id IS NOT NULL;
