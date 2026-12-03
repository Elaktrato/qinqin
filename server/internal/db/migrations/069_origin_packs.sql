-- Character origin packs (#230): packs of type origins (format origins-jsonl, docs/contracts/origins/).
-- origin_packs is the registry row of a pack; content_hash fingerprints its records so an unchanged re-import
-- writes nothing (record 0008). origins holds one row per character of a pack: record is the character's origin
-- as its canonical JSON line (internal/origins Marshal). Server data shared by every user, like the other pack
-- registries: no user owns a row.
CREATE TABLE origin_packs (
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

CREATE TABLE origins (
    pack_id TEXT NOT NULL,
    char TEXT NOT NULL,
    record TEXT NOT NULL,
    PRIMARY KEY (pack_id, char)
);

CREATE INDEX idx_origins_char ON origins (char);
