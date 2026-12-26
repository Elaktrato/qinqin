-- Word family packs: packs of type families (format families-tsv, docs/contracts/families/). family_packs is the
-- registry row of a pack; content_hash fingerprints its links so an unchanged re-import writes nothing (record 0008).
-- family_links holds one row per link of a pack: word is made from parent (Fahrer from fahren); word_key and
-- parent_key are their match keys (lower case, ё as е), ord the file order. Server data shared by every user, like
-- the other pack registries: no user owns a row.
CREATE TABLE family_packs (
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

CREATE TABLE family_links (
    pack_id TEXT NOT NULL,
    ord INTEGER NOT NULL,
    word TEXT NOT NULL,
    word_key TEXT NOT NULL,
    parent TEXT NOT NULL,
    parent_key TEXT NOT NULL,
    PRIMARY KEY (pack_id, ord)
);

CREATE INDEX idx_family_links_word ON family_links (pack_id, word);
CREATE INDEX idx_family_links_parent ON family_links (pack_id, parent);
CREATE INDEX idx_family_links_word_key ON family_links (pack_id, word_key);
CREATE INDEX idx_family_links_parent_key ON family_links (pack_id, parent_key);
