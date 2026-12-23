-- Deck packs (#726): packs of type decks (format decks-json, docs/contracts/deck-packs/). deck_packs is the registry
-- row of a pack, like course_packs, and holds its decks: decks_json is the pack's decks.json exactly as imported
-- (validated by internal/deckpacks), content_hash its sha256. The words are not stored as entries: the server resolves
-- a deck's words against the installed dictionaries when it is asked for. A server table, not a workspace table: a
-- learner's copy of a deck is an ordinary deck.
CREATE TABLE deck_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    language TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    decks_json TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
