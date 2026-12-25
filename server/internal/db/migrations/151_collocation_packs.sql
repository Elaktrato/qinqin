-- Collocation packs: packs of type collocations (format collocations-tsv, docs/contracts/collocations/).
-- collocation_packs is the registry row of a pack; content_hash fingerprints its rows so an unchanged re-import writes
-- nothing (record 0008). collocations holds one row per phrase of a pack: phrase is a typical phrase of word, partner
-- the part of it that goes with the word, reading and meaning may be empty; word_key and partner_key are match keys
-- (lower case, ё as е), ord the file order. Server data shared by every user, like the other pack registries: no user
-- owns a row.
CREATE TABLE collocation_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    language TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE collocations (
    pack_id TEXT NOT NULL,
    ord INTEGER NOT NULL,
    word TEXT NOT NULL,
    word_key TEXT NOT NULL,
    phrase TEXT NOT NULL,
    partner TEXT NOT NULL,
    partner_key TEXT NOT NULL,
    reading TEXT NOT NULL,
    meaning TEXT NOT NULL,
    PRIMARY KEY (pack_id, ord)
);

CREATE INDEX idx_collocations_word ON collocations (pack_id, word);
CREATE INDEX idx_collocations_word_key ON collocations (pack_id, word_key);
CREATE INDEX idx_collocations_partner_key ON collocations (pack_id, partner_key);
