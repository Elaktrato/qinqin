-- AI provided by the administrator, with monthly budgets (#342,
-- docs/contracts/ai-server/). Additive: five new tables.
--
-- ai_server_key: the server's own provider key, at most one row. Sealed with
-- QINQIN_SECRET like a user's key (ciphertext, nonce, secret_fp), bound to
-- the provider (and a custom endpoint's address). Members whose groups allow
-- aiServerKey and who have no key of their own send their AI requests with
-- it. Server data: in the server backup, never in a personal export.
CREATE TABLE ai_server_key (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    provider TEXT NOT NULL,
    ciphertext BLOB NOT NULL,
    nonce BLOB NOT NULL,
    secret_fp TEXT NOT NULL,
    hint TEXT NOT NULL,
    model TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    last_used_at TEXT
);

-- Monthly budgets for requests sent with the server's key: a number of
-- calls and of tokens (input and output together) per calendar month (UTC).
-- NULL: not set here (inherit); 0: no limit, set explicitly. No row
-- anywhere: no budget, only the hourly limit.
--
-- ai_budgets: the server default per person (scope 'server'), one row per
-- group (scope 'group', a per-member budget; the most generous of a
-- person's groups applies) and the server's monthly total over everyone
-- (scope 'total'). A group's row goes with the group (internal/groups).
--
-- user_ai_budgets: an administrator's override for one person; removed
-- with the account, not exported, kept on a restore.
CREATE TABLE ai_budgets (
    scope TEXT NOT NULL CHECK (scope IN ('server', 'group', 'total')),
    group_id INTEGER REFERENCES user_groups (id),
    calls INTEGER CHECK (calls >= 0),
    tokens INTEGER CHECK (tokens >= 0),
    updated_at TEXT NOT NULL,
    CHECK ((scope = 'group') = (group_id IS NOT NULL))
);
CREATE UNIQUE INDEX idx_ai_budgets_scope ON ai_budgets (scope, IFNULL(group_id, 0));

CREATE TABLE user_ai_budgets (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    calls INTEGER CHECK (calls >= 0),
    tokens INTEGER CHECK (tokens >= 0),
    updated_at TEXT NOT NULL
);

-- What each person spent of the server's key per month: provider calls
-- (failed ones too, as the hourly limit counts them) and tokens. Kept for 13
-- months (the janitor prunes older ones); removed with the account.
CREATE TABLE ai_server_usage (
    user_id INTEGER NOT NULL REFERENCES users (id),
    month TEXT NOT NULL,
    calls INTEGER NOT NULL DEFAULT 0,
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, month)
);
CREATE INDEX idx_ai_server_usage_month ON ai_server_usage (month);

-- The server's own monthly total of the same calls and tokens, over
-- everyone: the "everyone together" budget and the administrator's
-- spending read it. It has no user column, so deleting an account does not
-- lower what the month has already cost. Pruned with ai_server_usage.
CREATE TABLE ai_server_usage_total (
    month TEXT PRIMARY KEY,
    calls INTEGER NOT NULL DEFAULT 0,
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0
);
