-- Pitch-accent packs (#182): packs of type pitch (format pitch-tsv, docs/contracts/pitch/).
-- pitch_packs is the registry row of a pack; content_hash fingerprints its rows so an unchanged re-import writes
-- nothing (record 0008). pitch_accents holds one row per term and reading of a pack: key is the reading's lookup
-- key (katakana as hiragana), accents the canonical accents column, ord the file order. Server data shared by
-- every user, like the other pack registries: no user owns a row.
CREATE TABLE pitch_packs (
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

CREATE TABLE pitch_accents (
    pack_id TEXT NOT NULL,
    ord INTEGER NOT NULL,
    term TEXT NOT NULL,
    reading TEXT NOT NULL,
    key TEXT NOT NULL,
    accents TEXT NOT NULL,
    PRIMARY KEY (pack_id, ord)
);

CREATE INDEX idx_pitch_accents_key ON pitch_accents (key);
