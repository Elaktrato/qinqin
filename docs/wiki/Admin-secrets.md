# Secrets at rest, rotation and backups

Where qinqin keeps every secret, how each is protected, how to change `QINQIN_SECRET`, and what backups hold (#328).

## Outside the database

These never reach `/data`, a backup or a log. Keep them, and a copy of `QINQIN_SECRET`, in your password manager or
your deployment's secret store.

| Secret | Where |
|---|---|
| `QINQIN_SECRET` (and `QINQIN_SECRET_PREVIOUS` while rotating) | The environment. It seals the values listed below. Lost, those values are lost (users enter them again) |
| `QINQIN_UPDATE_URL`, `QINQIN_UPDATE_PROVIDER_TOKEN`, `QINQIN_UPDATE_TOKEN` | The environment, or a file named by `…_FILE` ([Updates](Admin-updates)) |
| `QINQIN_METRICS_TOKEN` | The environment, or `QINQIN_METRICS_TOKEN_FILE` ([Metrics](Admin-metrics)) |
| The backup passphrase | Only in your head or password manager; the server never stores it ([Off-site backups](Admin-backup-and-recovery#the-passphrase)) |
| `QINQIN_PASSWORD`, `QINQIN_BACKUP_PASSPHRASE`, `QINQIN_BOOTSTRAP_PASSWORD` | Read once by a command or the first start, never stored in plain text |

## In the database

Every column of the database whose name looks like a secret is classified in `server/internal/atrest/inventory.go`;
a test fails when a new one is not. The secrets:

**Sealed with `QINQIN_SECRET`** (AES-256-GCM, each value bound to its row, so a copy into another row does not open):

| Column | What |
|---|---|
| `ai_keys.ciphertext` | A user's AI provider key (bound to the user, the provider and a custom endpoint's address) |
| `ai_server_key.ciphertext` | The server's own AI provider key, which members may use within their budget (#342; bound to the provider and a custom endpoint's address) |
| `mfa_totp.secret_ct` | A confirmed authenticator (TOTP) secret |
| `mfa_totp.pending_ct` | An authenticator secret being set up (10 minutes) |
| `smtp_settings.password_ct` | The SMTP password |
| `offsite_backup_settings.secret_ct` | The S3 secret access key or the WebDAV password |
| `push_vapid.private_ct` | The server's web push (VAPID) private key |
| `oidc_providers.secret_ct` | A sign-in provider's OAuth client secret (#337) |

**Hashed** (only a one-way hash is stored; the value itself is shown once and never again):

| Column | What |
|---|---|
| `users.hash` | Passwords (argon2id) |
| `registration_requests.hash` | Passwords of sign-ups waiting for approval (argon2id, #321) |
| `mfa_recovery_codes.code_hash` | Recovery codes (SHA-256 of 80 random bits each, single use) |
| `sessions.token_hash` | Session tokens (SHA-256 of 256 random bits) |
| `sessions.old_token_hash` | The session token a move to the cookie replaced, until the new cookie is first used (SHA-256) |
| `access_tokens.token_hash` | [Personal access tokens](API-Access-tokens) (SHA-256) |
| `problem_report_keys.key_hash` | [Problem report](Problem-reports) reader keys (SHA-256) |
| `invites.token_hash` | Invite links (SHA-256) |
| `password_resets.token_hash` | Reset links (SHA-256) |
| `email_changes.token_hash` | Links that ask the old address to consent to an address change (SHA-256, 24 hours) |
| `auth_challenges.token_hash`, `auth_challenges.code_hash` | Pending sign-in steps and emailed codes (SHA-256, 10 minutes) |

**Encrypted with something else:** `offsite_backup_settings.key_wrapped`, the private half of the off-site backup key,
encrypted with the administrator's backup passphrase. The server cannot open it.

**Passkeys hold no secret on the server:** `passkeys.public_key`, `passkeys.credential_id` and
`passkey_handles.handle` are public by design (the private key never leaves the person's device), and a sign-in in
progress lives only in memory.

**Kept readable on purpose:** a browser's web push subscription (`push_subscriptions.endpoint`,
`push_subscriptions.p256dh`, `push_subscriptions.auth`). The server encrypts every push with these keys, so it must
read them; they let someone read only pushes they also intercept at the push service, which checks the sealed VAPID
key before it delivers anything.

Secrets are never in API answers (a key shows its last four characters, a token its first six), never in the audit log
(it accepts a fixed vocabulary only) and never in log lines: errors from providers, mail servers and storage are
logged as codes. A test runs the failure paths with marked secrets and checks the log.

## Files on disk

The server creates every file and directory for its own user only (umask 077). At start it also takes group and other
access away from the data directory, `qinqin.db` and its journal files, and `backups/`, so an older install that made
them readable by everyone on the host is tightened. `qinqin backup --out <file>` writes the archive readable by its
owner only.

## Checking and rotating `QINQIN_SECRET`

`qinqin secret status` counts the sealed values by the secret that sealed them: **current** (`QINQIN_SECRET`),
**previous** (`QINQIN_SECRET_PREVIOUS`) and **unreadable** (neither). It decrypts nothing and prints no secret or
fingerprint. At start `serve` logs a line when values are unreadable, for example after restoring a backup made with
another secret.

To change the secret:

1. Generate a new one: `head -c 32 /dev/urandom | base64`.
2. Re-seal everything in one transaction, with the old secret in `QINQIN_SECRET_PREVIOUS` and the new one in
   `QINQIN_SECRET` (the command reads the variables, never arguments, so the secrets stay out of the process list and
   your shell history):

   ```sh
   docker compose exec -e QINQIN_SECRET_PREVIOUS="$OLD" -e QINQIN_SECRET="$NEW" qinqin qinqin secret rotate
   ```

   It opens every value with the old secret and seals it with the new one, and checks every value already sealed with
   the new one. If anything opens with neither (a wrong old secret, a value from another server), **nothing is
   changed**, and the answer names the values and how many. Run it again with the right old secret, or clear those
   values first (`qinqin secret forget-unreadable`, [below](#restoring-with-a-different-qinqin_secret)).
3. Set `QINQIN_SECRET` to the new value in your stack and restart. Remove `QINQIN_SECRET_PREVIOUS`.

The older way still works: set both variables and restart once; `serve` re-seals what the previous secret sealed at
start and leaves values neither secret opens alone (they read as "enter it again").

## Backups and secrets

- **A personal backup** (Settings → Account → Your data) holds no secret: no password or hash, no token, no AI key, no
  authenticator secret or recovery code. A test checks an archive for each of them.
- **A server backup** holds the database: password hashes, hashed tokens and the sealed values above, and no secret
  in plain text (a test checks the archive). The sealed values open only with this server's `QINQIN_SECRET`; still,
  store the archive like the secret: someone with both has everything. The download link is single use and lives 60
  seconds; the archive written by `qinqin backup` is readable by its owner only.
- **Off-site backups** are encrypted before they leave the server, to a key only your passphrase opens
  ([Off-site backups](Admin-backup-and-recovery#off-site-backups)).

### Restoring with a different `QINQIN_SECRET`

If the secret of the server that made a backup is lost, the restore still works, and the server starts. Then:

- `serve` logs `secrets: N sealed values were sealed with a secret this server does not have` and `qinqin secret
  status` lists them as unreadable.
- Users see their AI keys as "enter it again"; the administrator enters the SMTP password and the off-site backup
  credential again. Web push reminders stop: the push key cannot be read.
- `qinqin secret forget-unreadable` clears what can be entered again, in one transaction: it deletes the unreadable AI
  keys and push key (with every push subscription made for it: people turn push notifications on again in Settings, which
  subscribes their browser to the new key), and empties the SMTP password, the off-site credential and sign-in provider client secrets. It
  never removes an authenticator: it names those users instead.
- **Users with an authenticator app cannot pass the second step with it**: they sign in with a passkey or a recovery
  code (hashed, so unaffected), or an administrator resets their two-step sign-in (Settings → Server admin → Accounts).
- Passwords, sessions, access tokens and passkeys do not depend on the secret and keep working (a passkey also
  needs the same `QINQIN_PUBLIC_URL`); see
  [Restoring a server backup](Admin-backup-and-recovery#restoring-a-server-backup-offline) for signing everyone out.

With the old secret, restore with it and rotate afterwards as above.
