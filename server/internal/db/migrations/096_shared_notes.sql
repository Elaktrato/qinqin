-- Shared mnemonics and notes on dictionary entries (#332,
-- docs/contracts/shared-notes/).
--
-- shared_notes: a note user_id (the author, always stored, also for an
-- anonymous note: moderation, edits and account deletion need it; never
-- shown to other users when anonymous) published on entry_id, to the whole
-- server (group_id NULL) or to one group they are an active member of.
-- language is the tag of the language it is written in.
--
-- shared_note_votes: one upvote by user_id on note_id.
--
-- User data: removed with the author or voter (auth/delete.go), a group's
-- notes with the group (groups.Delete); never in a personal export.
-- Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE shared_notes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    entry_id INTEGER NOT NULL,
    group_id INTEGER REFERENCES user_groups (id),
    language TEXT NOT NULL,
    text TEXT NOT NULL,
    anonymous INTEGER NOT NULL DEFAULT 0 CHECK (anonymous IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX idx_shared_notes_entry ON shared_notes (entry_id);
CREATE INDEX idx_shared_notes_user ON shared_notes (user_id);
CREATE INDEX idx_shared_notes_group ON shared_notes (group_id) WHERE group_id IS NOT NULL;

CREATE TABLE shared_note_votes (
    note_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (note_id, user_id)
);
CREATE INDEX idx_shared_note_votes_user ON shared_note_votes (user_id);
