-- #337: single sign-on with OpenID Connect providers and linked sign-in
-- accounts (docs/contracts/auth/oidc.json).
--
-- oidc_providers: a provider an administrator configured. slug is the short
-- id in the start route (lower-case letters, digits, '-'); issuer cannot
-- change after creation (a subject is only unique per issuer). The client
-- secret is sealed with QINQIN_SECRET (secret_ct/secret_nonce/secret_fp, AAD
-- "qinqin/oidc/v1|client_secret|<id>"); all three NULL for a public client.
-- scopes are the extra scopes after "openid email profile". enabled: offered
-- on the sign-in page; allow_signup: an unknown subject may create an account
-- (the registration mode still applies); trust_mfa: a sign-in here counts as
-- both factors. Server data: in the server backup, never in an export.
--
-- oidc_links: a qinqin account linked to a provider's subject. One link per
-- (provider, subject) and per (user, provider). email is what the provider
-- showed at linking, for display only (never a proof of anything). No token
-- of the provider is stored. Security data: deleted with the account, never
-- in a personal export, kept on a personal restore.
--
-- Foreign keys are declarative only (db.go, decision #1): a provider with
-- links cannot be deleted (the api refuses), and account deletion removes
-- the links by an explicit statement (auth/delete.go).

CREATE TABLE oidc_providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE CHECK (length(slug) BETWEEN 1 AND 32),
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 64),
    issuer TEXT NOT NULL CHECK (length(issuer) BETWEEN 8 AND 512),
    client_id TEXT NOT NULL CHECK (length(client_id) BETWEEN 1 AND 512),
    secret_ct BLOB,
    secret_nonce BLOB,
    secret_fp TEXT,
    scopes TEXT NOT NULL DEFAULT '' CHECK (length(scopes) <= 256),
    enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
    allow_signup INTEGER NOT NULL DEFAULT 0 CHECK (allow_signup IN (0, 1)),
    trust_mfa INTEGER NOT NULL DEFAULT 0 CHECK (trust_mfa IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE oidc_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    provider_id INTEGER NOT NULL REFERENCES oidc_providers(id),
    subject TEXT NOT NULL CHECK (length(subject) BETWEEN 1 AND 255),
    email TEXT CHECK (email IS NULL OR length(email) <= 320),
    created_at TEXT NOT NULL,
    last_used_at TEXT,
    UNIQUE (provider_id, subject),
    UNIQUE (user_id, provider_id)
);
CREATE INDEX oidc_links_user ON oidc_links (user_id, id);
