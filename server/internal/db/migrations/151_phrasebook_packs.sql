-- Phrasebook packs: packs of type phrasebook (format phrasebook-json, docs/contracts/phrasebooks/). phrasebook_packs
-- is the registry row of a pack, like exam_packs, and holds its phrases: phrasebook_json is the pack's phrasebook.json
-- exactly as imported (validated by internal/phrasebooks), content_hash its sha256. The app reads the whole
-- phrasebook and keeps it for offline use. A server table, not a workspace table.
CREATE TABLE phrasebook_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    language TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    phrasebook_json TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
