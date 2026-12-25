-- Saying packs: packs of type sayings (format sayings-jsonl, docs/contracts/sayings/). saying_packs is the registry
-- row of a pack; content_hash fingerprints its sayings so an unchanged re-import writes nothing (record 0008).
-- sayings holds one row per saying of a pack, ord its file order (the most notable first): text and variants (a JSON
-- array) are its spellings, reading its pronunciation, kind chengyu, yojijukugo, proverb or idiom, literal what it
-- says word for word, meanings and examples JSON arrays, origin where it comes from, rude 1 for a vulgar or offensive
-- one. words is its spellings' words in lower case between spaces (" das kind mit dem bade ausschütten ") and search
-- everything a search matches (spellings, reading, literal meaning, meanings) in lower case and again without accents and
-- tone marks. Server data shared by every user, like
-- the other pack registries: no user owns a row.
CREATE TABLE saying_packs (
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

CREATE TABLE sayings (
    pack_id TEXT NOT NULL,
    ord INTEGER NOT NULL,
    text TEXT NOT NULL,
    variants TEXT NOT NULL,
    reading TEXT NOT NULL,
    kind TEXT NOT NULL,
    literal TEXT NOT NULL,
    meanings TEXT NOT NULL,
    examples TEXT NOT NULL,
    origin TEXT NOT NULL,
    rude INTEGER NOT NULL,
    words TEXT NOT NULL,
    search TEXT NOT NULL,
    -- the reading folded and without its spaces (huashetianzu), which a search without spaces also matches
    reading_key TEXT NOT NULL,
    PRIMARY KEY (pack_id, ord)
);

CREATE INDEX idx_sayings_kind ON sayings (pack_id, kind, ord);
