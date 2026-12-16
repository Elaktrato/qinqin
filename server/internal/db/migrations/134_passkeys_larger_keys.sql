-- #423: a passkey's COSE public key may be up to 4,096 bytes, so an ML-DSA-87
-- passkey (2,602 bytes: a 2,592-byte key in its COSE map) fits next to
-- ML-DSA-44 and -65. SQLite cannot change a CHECK in place: the table is
-- rebuilt with the same columns, rows and index. Nothing references passkeys,
-- and migrations run with foreign_keys off, so the drop cascades nowhere.
CREATE TABLE passkeys_new (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    credential_id BLOB NOT NULL UNIQUE CHECK (length(credential_id) BETWEEN 16 AND 1023),
    public_key BLOB NOT NULL CHECK (length(public_key) BETWEEN 1 AND 4096),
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
INSERT INTO passkeys_new (id, user_id, credential_id, public_key, attestation_format, aaguid, sign_count, transports,
    backup_eligible, backup_state, name, created_at, last_used_at)
SELECT id, user_id, credential_id, public_key, attestation_format, aaguid, sign_count, transports,
    backup_eligible, backup_state, name, created_at, last_used_at FROM passkeys;
DROP TABLE passkeys;
ALTER TABLE passkeys_new RENAME TO passkeys;
CREATE INDEX passkeys_user ON passkeys (user_id, id);
