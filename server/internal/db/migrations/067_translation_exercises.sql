-- Translation exercises (#307, docs/contracts/translation/): the learner
-- translates a prompt into the studied language and the AI reviews the answer
-- with the learner's own key. Scoped to one workspace of one user like the
-- journal's documents; not in the paged pull.
--
-- translation_exercises: one reviewed exercise. `id` is the client's ULID (it
-- is also the id of the exercise's drill.translation event), `prompt_key` the
-- drill item (tatoeba:<id>, course:<pack>:<unit>:<line>, ai:<draft id>),
-- `prompt` the prompt as shown ({source, text, language, original?, credit?,
-- course?, ai?}), `annotations` the review's corrections of `answer` in the
-- journal's shape, `translations` the model translations. Deleted with the
-- workspace and the account; in a backup as journal:exercise:<id>.
CREATE TABLE translation_exercises (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces(id),
    id TEXT NOT NULL CHECK (length(id) BETWEEN 1 AND 64),
    prompt_key TEXT NOT NULL CHECK (length(prompt_key) BETWEEN 1 AND 200),
    prompt TEXT NOT NULL CHECK (json_valid(prompt) AND json_type(prompt) = 'object'),
    answer TEXT NOT NULL,
    annotations TEXT NOT NULL CHECK (json_valid(annotations) AND json_type(annotations) = 'array'),
    summary TEXT NOT NULL DEFAULT '',
    translations TEXT NOT NULL CHECK (json_valid(translations) AND json_type(translations) = 'array'),
    model TEXT NOT NULL DEFAULT '',
    provider TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, workspace_id, id)
);
CREATE INDEX idx_translation_exercises_key ON translation_exercises (user_id, workspace_id, prompt_key);

-- translation_prompt_drafts: the AI prompts of the latest generation of a
-- workspace (a new generation replaces them; an exercise of one removes it).
-- Temporary: never in a backup, removed with the workspace and the account.
CREATE TABLE translation_prompt_drafts (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces(id),
    id TEXT NOT NULL CHECK (length(id) BETWEEN 1 AND 64),
    seq INTEGER NOT NULL,
    text TEXT NOT NULL,
    language TEXT NOT NULL,
    level TEXT NOT NULL,
    provider TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, workspace_id, id)
);

-- The follow-up questions (#298) of an exercise use the journal's table with
-- the source 'exercise'. SQLite cannot change a CHECK in place: create, copy
-- every row, drop, rename (as 055).
CREATE TABLE journal_followups_new (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER NOT NULL REFERENCES workspaces(id),
    source TEXT NOT NULL CHECK (source IN ('entry', 'conversation', 'exercise')),
    source_id TEXT NOT NULL CHECK (length(source_id) BETWEEN 1 AND 64),
    review_at TEXT NOT NULL DEFAULT '',
    threads TEXT NOT NULL CHECK (json_valid(threads) AND json_type(threads) = 'array'),
    not_mistakes TEXT NOT NULL CHECK (json_valid(not_mistakes) AND json_type(not_mistakes) = 'array'),
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, workspace_id, source, source_id)
);

INSERT INTO journal_followups_new (rowid, user_id, workspace_id, source, source_id, review_at, threads, not_mistakes, updated_at)
SELECT rowid, user_id, workspace_id, source, source_id, review_at, threads, not_mistakes, updated_at FROM journal_followups;

DROP TABLE journal_followups;
ALTER TABLE journal_followups_new RENAME TO journal_followups;
