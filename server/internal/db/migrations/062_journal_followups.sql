-- Follow-up questions about corrections (#298): one document per journal
-- entry or conversation, scoped to one workspace of one user like the other
-- journal documents (docs/contracts/journal/README.md#follow-up-questions).
-- `threads` holds the threads with their messages, `not_mistakes` the ids of
-- the annotations the learner marked as not a mistake. `review_at` is the
-- createdAt of the entry's review the document belongs to ('' for a
-- conversation): a new review deletes the document, and a read ignores one
-- of another review. Deleted with the entry or the conversation. Not in the
-- paged pull.

CREATE TABLE journal_followups (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces(id),
    source TEXT NOT NULL CHECK (source IN ('entry', 'conversation')),
    source_id TEXT NOT NULL CHECK (length(source_id) BETWEEN 1 AND 64),
    review_at TEXT NOT NULL DEFAULT '',
    threads TEXT NOT NULL CHECK (json_valid(threads) AND json_type(threads) = 'array'),
    not_mistakes TEXT NOT NULL CHECK (json_valid(not_mistakes) AND json_type(not_mistakes) = 'array'),
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, workspace_id, source, source_id)
);
