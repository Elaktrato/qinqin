-- Branding and legal pages (#339, docs/contracts/branding/). One row of
-- branding: the server's own name and accent colour (both '' for none), its
-- logo (a PNG the server drew again from the upload; NULL for none, with the
-- hash that names it in the logo's URL), whether new and existing accounts
-- must accept the terms of use, and the published version of the terms (0:
-- never published). Who changed what is in auth_audit (branding_changed,
-- legal_page_changed), never here. Server data: in the server backup, never
-- in a personal export.

CREATE TABLE branding (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    name TEXT NOT NULL DEFAULT '',
    accent_color TEXT NOT NULL DEFAULT '',
    logo BLOB,
    logo_hash TEXT NOT NULL DEFAULT '',
    terms_required INTEGER NOT NULL DEFAULT 0 CHECK (terms_required IN (0, 1)),
    terms_version INTEGER NOT NULL DEFAULT 0 CHECK (terms_version >= 0),
    updated_at TEXT
);
INSERT INTO branding (id) VALUES (1);

-- The administrator's legal pages: the terms of use, the privacy policy and
-- the imprint, in Markdown, one row per page and interface language. A page
-- with no row has no text and is not linked.
CREATE TABLE legal_pages (
    kind TEXT NOT NULL CHECK (kind IN ('terms', 'privacy', 'imprint')),
    lang TEXT NOT NULL,
    body TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (kind, lang)
) WITHOUT ROWID;

-- Who accepted which version of the terms, and when (#339). A user's rows go
-- with the account; the personal export carries them.
CREATE TABLE terms_acceptances (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    version INTEGER NOT NULL CHECK (version >= 1),
    accepted_at TEXT NOT NULL,
    PRIMARY KEY (user_id, version)
) WITHOUT ROWID;

-- A waiting sign-up (#321) keeps the version of the terms it accepted; the
-- approval records it with the new account, at the time of the sign-up.
ALTER TABLE registration_requests ADD COLUMN terms_version INTEGER NOT NULL DEFAULT 0;
