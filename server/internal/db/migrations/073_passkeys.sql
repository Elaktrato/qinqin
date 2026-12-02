-- #156: passkeys (WebAuthn, docs/contracts/auth/passkeys.json).
--
-- passkey_handles: the WebAuthn user handle of a user, a random 32-byte value
-- (never the database id or the username: authenticators store it and other
-- software may read it). Made on the first registration.
--
-- passkeys: one registered credential. Only what verifying an assertion needs
-- and what the user sees: the credential id, the COSE public key, the sign
-- counter, the transports (comma separated), the AAGUID (display only), the
-- backup flags (BE must not change, the library checks it), the attestation
-- format, the user's label and the dates. Never a private key.
--
-- Both are security data: deleted with the account (and the passkeys by an
-- administrator's two-step reset), never in a personal export, kept on a
-- personal restore, carried by the server backup's database snapshot.

CREATE TABLE passkey_handles (
    user_id INTEGER PRIMARY KEY REFERENCES users(id),
    handle BLOB NOT NULL UNIQUE CHECK (length(handle) = 32),
    created_at TEXT NOT NULL
);

CREATE TABLE passkeys (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    credential_id BLOB NOT NULL UNIQUE CHECK (length(credential_id) BETWEEN 16 AND 1023),
    public_key BLOB NOT NULL CHECK (length(public_key) BETWEEN 1 AND 2048),
    attestation_format TEXT NOT NULL DEFAULT 'none',
    aaguid BLOB,
    sign_count INTEGER NOT NULL DEFAULT 0 CHECK (sign_count >= 0),
    transports TEXT NOT NULL DEFAULT '',
    backup_eligible INTEGER NOT NULL DEFAULT 0 CHECK (backup_eligible IN (0, 1)),
    backup_state INTEGER NOT NULL DEFAULT 0 CHECK (backup_state IN (0, 1)),
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 64),
    created_at TEXT NOT NULL,
    last_used_at TEXT
);
CREATE INDEX passkeys_user ON passkeys (user_id, id);
