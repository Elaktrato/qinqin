-- Exam packs (#659): packs of type exam (format exam-json, docs/contracts/exam-packs/). exam_packs is the registry row
-- of a pack, like deck_packs, and holds its questions: exam_json is the pack's exam.json exactly as imported
-- (validated by internal/exampacks), content_hash its sha256, level the level it states (n1). A new version replaces
-- the questions; an exam report keeps its own copy of the questions it drew. A server table, not a workspace table.
CREATE TABLE exam_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    language TEXT NOT NULL,
    level TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    exam_json TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);
