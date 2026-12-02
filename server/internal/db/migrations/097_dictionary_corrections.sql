-- Dictionary corrections (#333, docs/contracts/corrections/).
--
-- A correction of one field (kind) of lexicon entry entry_id, suggested by
-- user_id for the whole server (group_id NULL) or for one group, reviewed by
-- the scope's reviewers (updated_by: who decided last). patch is the new
-- value as JSON (the reviewer may edit it before approving), base the pack's
-- value it was approved over (the conflict check after a pack update);
-- dictionary_id is the corrected dictionary of a sense correction (NULL for
-- a reading or an example). license is the licence the correction is shared
-- under. status: pending, approved, rejected, reverted.
--
-- user_id is cleared when the author's account goes (approved and reverted
-- rows stay: reviewed server content); waiting and rejected ones go with the
-- account (auth/delete.go). A group's rows go with the group, a scoped
-- dictionary's with its purge. Foreign keys are declarative only (db.go,
-- decision #1).
CREATE TABLE dictionary_corrections (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    entry_id INTEGER NOT NULL,
    group_id INTEGER REFERENCES user_groups (id),
    user_id INTEGER REFERENCES users (id),
    kind TEXT NOT NULL CHECK (kind IN ('reading', 'meaning', 'partOfSpeech', 'measureWord', 'example')),
    dictionary_id INTEGER,
    patch TEXT NOT NULL,
    base TEXT NOT NULL DEFAULT '{}',
    reason TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT '',
    license TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'reverted')),
    review_note TEXT NOT NULL DEFAULT '',
    updated_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    decided_at TEXT
);
CREATE INDEX idx_dictionary_corrections_entry ON dictionary_corrections (entry_id, status);
CREATE INDEX idx_dictionary_corrections_user ON dictionary_corrections (user_id);
