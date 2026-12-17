-- Problem reports (docs/contracts/problem-reports/): what a person tells this server's administrators about a problem
-- in the app, sent from Settings → Report a problem without a GitHub account. created_by is the reporter (NULL once
-- their account is gone: the report stays, without them). kind and status are fixed codes; diagnostics is the JSON of
-- the scrubbed facts the person agreed to attach (NULL: none). issue_url is the issue the report was filed as (an
-- https address). The reader keys let a program the administrator chose (an AI that files the issues) read the
-- reports and mark them, without an admin session: only the SHA-256 of a key is kept, its first 6 hex digits as hint.
CREATE TABLE problem_reports (
    id INTEGER PRIMARY KEY,
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    kind TEXT NOT NULL CHECK (kind IN ('bug', 'content', 'idea', 'other')),
    summary TEXT NOT NULL CHECK (length(summary) BETWEEN 1 AND 120),
    details TEXT NOT NULL DEFAULT '' CHECK (length(details) <= 4000),
    diagnostics TEXT CHECK (diagnostics IS NULL OR length(diagnostics) <= 8192),
    status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'seen', 'filed', 'closed')),
    issue_url TEXT CHECK (issue_url IS NULL OR length(issue_url) <= 300),
    admin_note TEXT NOT NULL DEFAULT '' CHECK (length(admin_note) <= 1000),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    updated_by INTEGER REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_problem_reports_status ON problem_reports (status, id);
CREATE INDEX idx_problem_reports_created_by ON problem_reports (created_by, id);

CREATE TABLE problem_report_keys (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    key_hash TEXT NOT NULL UNIQUE,
    hint TEXT NOT NULL,
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL,
    last_used_at TEXT
);
