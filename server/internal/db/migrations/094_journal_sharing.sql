-- Journal sharing (#59, docs/contracts/journal-sharing/): a learner shares a
-- journal entry with chosen friends or groups; those who see it comment and
-- propose peer corrections in the review's annotation shape.
--
-- journal_shares: one share of entry_id in the owner's (user_id) workspace;
-- the entry is read live. A share whose entry is gone is pruned.
--
-- journal_share_targets: whom a share reaches; exactly one of target_id (a
-- person) or group_id (the active members of a group). user_id repeats the
-- share's owner (the deletion rule and the storage report count by it).
--
-- journal_share_comments: comments, replies (reply_to: a top-level comment
-- or correction of the same share) and peer corrections (kind
-- 'correction': quote, prefix, suffix, correction, explanation, mark,
-- status). user_id is the author.
--
-- journal_share_notices: what a recipient (user_id) has not seen yet: a
-- share, a comment, a correction, a reply or a decision by actor_id.
--
-- All user data: removed with the owner, the author or the recipient
-- (auth/delete.go), never in a personal export, never restored.
CREATE TABLE journal_shares (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    workspace_id INTEGER NOT NULL,
    entry_id TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (user_id, workspace_id, entry_id)
);

CREATE TABLE journal_share_targets (
    share_id INTEGER NOT NULL REFERENCES journal_shares (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER REFERENCES users (id),
    group_id INTEGER,
    created_at TEXT NOT NULL,
    CHECK ((target_id IS NULL) <> (group_id IS NULL))
);
CREATE UNIQUE INDEX idx_journal_share_targets_person ON journal_share_targets (share_id, target_id) WHERE target_id IS NOT NULL;
CREATE UNIQUE INDEX idx_journal_share_targets_group ON journal_share_targets (share_id, group_id) WHERE group_id IS NOT NULL;
CREATE INDEX idx_journal_share_targets_target ON journal_share_targets (target_id) WHERE target_id IS NOT NULL;
CREATE INDEX idx_journal_share_targets_group_id ON journal_share_targets (group_id) WHERE group_id IS NOT NULL;

CREATE TABLE journal_share_comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    share_id INTEGER NOT NULL REFERENCES journal_shares (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    reply_to INTEGER REFERENCES journal_share_comments (id),
    kind TEXT NOT NULL CHECK (kind IN ('comment', 'correction')),
    text TEXT NOT NULL,
    quote TEXT NOT NULL DEFAULT '',
    prefix TEXT NOT NULL DEFAULT '',
    suffix TEXT NOT NULL DEFAULT '',
    correction TEXT NOT NULL DEFAULT '',
    mark TEXT NOT NULL DEFAULT '' CHECK (mark IN ('', 'mistake', 'suggestion')),
    status TEXT NOT NULL DEFAULT '' CHECK (status IN ('', 'open', 'accepted', 'dismissed')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX idx_journal_share_comments_share ON journal_share_comments (share_id);
CREATE INDEX idx_journal_share_comments_user ON journal_share_comments (user_id);

CREATE TABLE journal_share_notices (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    actor_id INTEGER NOT NULL REFERENCES users (id),
    share_id INTEGER NOT NULL REFERENCES journal_shares (id),
    what TEXT NOT NULL CHECK (what IN ('shared', 'comment', 'correction', 'reply', 'accepted', 'dismissed')),
    created_at TEXT NOT NULL,
    seen_at TEXT
);
CREATE INDEX idx_journal_share_notices_user ON journal_share_notices (user_id, seen_at);
CREATE INDEX idx_journal_share_notices_share ON journal_share_notices (share_id);
