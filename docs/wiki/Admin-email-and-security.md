# Email, two-step sign-in and security

A checklist for a server on the internet (HTTPS, the proxy, secrets, backups, updates, what never to expose): [Hardening a server](Admin-hardening).

## Email (Admin → Email)

Email is optional and lives in the server itself. A mail server lets people reset passwords, confirm addresses and get sign-in codes, lets you require two-step sign-in, and lets accounts that opt in get [study reminders](Reminders) by email (one digest a day at most, with a one-click unsubscribe link and the `List-Unsubscribe` headers). The form starts with **Web address of this site** (the address people use to reach qinqin; it goes into reset links), then **Server**, **Port**, **Connection security**, **User name** and **SMTP password**, **Sender address** and **Sender name**. Saving with a required field empty marks each empty one with "Fill this in." and moves to the first. When `QINQIN_PUBLIC_URL` is set, it wins: every link and the site name in mails and push reminders come from it, and the form's address is only the fallback (the form still asks for one).

- **Connection security**: STARTTLS (port 587, the default; it must succeed and is never silently downgraded), TLS (port 465), or None (port 25, plain text, allowed only without a user name and password). Certificates are always verified.
- **The password** is encrypted with `QINQIN_SECRET`, never shown again and never logged: the form says "A password is saved" and offers **Replace** and **Remove**. Without a usable secret a password cannot be stored; a relay without a password still works. Changing the server, port, security, user name or the site address makes you type the password again, so a session cannot send it somewhere else.
- **Saving and removing** ask for your own password again and, if you have an authenticator app, a code from it: every reset link and sign-in code goes through these settings. **Remove email setup…** turns off password reset by email, email codes and required two-step sign-in; personal authenticator apps keep working.
- **Send test mail** (to your own address by default; it waits until the settings are saved) reports a category (`connect`, `blocked`, `tls`, `auth`, `sender`, `recipient`, `timeout`, `protocol`) and the SMTP reply code, never the mail server's own text. At most 10 test mails an hour.
- Mail goes out in the background through one queue, at most 200 mails an hour for the whole server; no address or code is ever logged. Each mail is written in the recipient's interface language (their setting, else the language of the browser that triggered it, else English; a reminder mail uses the language its workspaces share, else the account's).
- By default the server may not connect to loopback or private addresses; set `QINQIN_SMTP_ALLOW_PRIVATE=1` for a relay in your LAN or in the same stack. Cloud-metadata and link-local addresses are never allowed.

**Docker example:** a relay service `smtp` in the same stack, host `smtp`, port 25, security None, and `QINQIN_SMTP_ALLOW_PRIVATE=1` on qinqin.

**Trying it without a provider:** `python3 scripts/smtp-sink.py --port 2525 --dir ./mail` stores each message as an `.eml` file and prints only the subject. Use host `127.0.0.1` (or the container name), port 2525, security None.

Without email these features are hidden, not broken: forgot-password by mail, address confirmation, emailed codes, required two-step sign-in and sign-in by code. Removing the email setup switches them off again.

## Two-step sign-in

Everyone may add an **authenticator app** (TOTP, RFC 6238, 6 digits, 30 seconds) in Settings → Profile and sign-in, with 10 single-use recovery codes. It needs `QINQIN_SECRET`, not email. An authenticator code works once (a replay is refused). Where email works, an **emailed code** is a second method. Each code can be tried 5 times and lives 10 minutes; at most 10 wrong codes per account per 15 minutes (and 30 a day) count across all sign-ins.

In **Admin → Security** an administrator can:

- **Require two-factor authentication for everyone** (needs email). It applies at each person's next sign-in; tick **Sign everyone else out now** to apply it at once. A person without an address is sent to a setup page first. "Required, but inactive while no mail server is set up" means the mail settings are missing.
- **Allow signing in with an emailed code**: a password-free route. An account with an authenticator still asks for it, and while two steps are required an account without one must use the password.

A change that lowers a protection (turning the requirement off, allowing sign-in by emailed code, opening registration, lowering the email policy) or signs everyone else out asks for your own password (and authenticator code) first; tightening does not.

A password reset or reset link never removes two-step sign-in, and a reset link or emailed code is never accepted as a second step after itself. People whose only second step is an emailed code are protected by their mailbox alone, by construction: while email does not work they cannot sign in (503), and Admin → Email says how many people that is. Their sensitive changes (an access token, a passkey or authenticator, linking an account, the email address, restoring a backup, deleting the account, turning emailed codes off) ask for a code mailed for the change too. While email does not work, those changes are refused like their sign-in (they wait for mail, or for you to reset their two-step sign-in). Give them an authenticator app. Changing one's email address asks for the authenticator code too. A confirmed address only changes after the old address agrees through a link mailed to it and the new one is confirmed with a code (a password alone is not enough to move someone's recovery address); when it changes or is removed, open reset links are cancelled and the old address is told. A removal waits for the old address to agree; if you set the email policy to "required" before it does, the removal is cancelled instead (the link page says so), so no account loses its address under that policy. People who lost their old mailbox ask you: set the address under Server admin → Accounts (that cancels their pending change). Each step is in the audit log (`email_change_requested`, `email_change_old_confirmed`, `email_change_new_confirmed`, `email_changed`, `email_change_cancelled`, `email_change_expired`).

Locked-out users: a recovery code, an administrator's **Reset two-step sign-in** (Server admin → Accounts; see [Accounts, registration and invites](Admin-users-and-registration)), or `qinqin recover --username NAME --reset-mfa`.

## Passkeys

People can add passkeys (WebAuthn) in Settings → Profile and sign-in and sign in with them; a passkey always checks the person's
fingerprint, face or PIN, so it is a complete sign-in and also the second step after a password (it satisfies
"Require two-factor authentication for everyone"). Attestation is not asked for, so any authenticator works.

- **The address:** passkeys are bound to one address, the server's public address: `QINQIN_PUBLIC_URL` when set (see
  [Environment variables](Admin-environment-variables)), otherwise the **Address of this site** of Admin → Email. It must be
  `https://` with a domain name (`http://localhost` also works for testing). An IP address, plain http or no address
  turns passkeys off and Settings says why. Changing the host name later makes existing passkeys unusable (they stay
  listed and can be removed); people add new ones.
- **One address only:** a person who opens qinqin under another name (a second domain, the bare IP) is told to open
  the public address. Behind a reverse proxy, set `QINQIN_PUBLIC_URL` to the address people type.
- **Server admin → Accounts** shows how many passkeys someone has; **Reset two-step sign-in** removes all of them (audited
  `mfa_reset` with the count). The audit log records `passkey_added`, `passkey_renamed`, `passkey_removed` and
  `passkey_clone_warning` (a passkey whose signature counter went backwards, refused: a sign of a copied key).
- Passkey sign-ins are throttled like password sign-ins (per client and per account); asking for the sign-in options
  (once per visit of the sign-in page) has its own per-client limit of 30, then one every 2 seconds.
- Stored: public keys and their metadata only; deleted with the account, never in a personal export, kept in the
  server backup.

## Sign-in services (OpenID Connect)

Admin → **Sign-in providers** (**Add a sign-in service**) lets people sign in with an account at an OpenID Connect service: a self-hosted Keycloak,
Authentik or Authelia, or Google or Microsoft (#337), and with GitHub, Discord or X, which qinqin knows itself (#343,
see [GitHub, Discord and X](#github-discord-and-x) below).

- **Needs `QINQIN_PUBLIC_URL`** with an `https://` address and a domain name (or `http://localhost` for testing). The
  page shows the **callback URL** (`<QINQIN_PUBLIC_URL>/api/auth/oidc/callback`): register it as the redirect URI of
  an app (a "client") at the service, then copy the client ID and secret into qinqin. The secret is stored encrypted
  with `QINQIN_SECRET` and never shown again; without `QINQIN_SECRET` only public clients work.
- **The issuer** is checked strictly and cannot change later: Keycloak `https://<host>/realms/<realm>`, Authentik
  `https://<host>/application/o/<app-slug>/`, Authelia its own address, Google `https://accounts.google.com`,
  Microsoft `https://login.microsoftonline.com/<tenant-id>/v2.0` (your tenant; the multi-tenant `common` endpoint is
  refused). The service must answer over HTTPS; one at a private address (your LAN) needs
  `QINQIN_OIDC_ALLOW_PRIVATE=1`. Saving an enabled service checks that it can be reached.
- **New accounts** through a service need both the registration mode (open, invite only with an invite link, or with
  approval) and the service's **Allow new accounts through this service** switch (off by default). Such accounts have no password until
  the person sets one, and their email address is stored unverified. With approval (#379), the sign-up waits in
  **Sign-ups** like a password one ([Accounts and registration](Admin-users-and-registration#sign-ups-admin--sign-up));
  each later sign-in with the service says it still waits, and approving links the new account to the service.
- **Groups from the service** (#379): name the service's **Groups claim** (the claim of its ID token that lists the
  person's groups, often `groups`; Keycloak needs a group mapper that adds it, Authentik and Authelia send it with the
  `groups` scope; an object of roles, as some services send, counts by its keys) and add **Group rules** (**Add a rule**). A rule maps
  one exact value to one qinqin group or to **Server administrator**. Only the values a rule lists do anything: a
  service group called `admin` gives nothing without an administrator rule. The rules apply when an account is made
  through the service (the person joins the groups, and becomes an administrator with such a rule), not at later
  sign-ins. With approval, the mapped groups are pre-selected when you approve, and an administrator rule is only
  shown: approving never makes an administrator, so promote the account under **Accounts** if that is meant. Changing
  the claim or the rules asks for your own password (and code). Deleting a group deletes its rules.
- **Two-step sign-in:** after a service, qinqin asks for its own second step (authenticator, passkey, recovery code;
  never an emailed code). **Trust this service's two-step sign-in** (off by default) skips it: turn it on only if
  the service always asks for a second step.
- **No takeover by email:** a service sign-in finds an account only through a link the person made themselves while
  signed in. An address that matches an existing account never links or signs in; when the service vouches for it,
  the person is told to sign in and link it.
- **Turning a service off** keeps the links; the list counts the people who can sign in only through it. A service
  with links cannot be deleted; deleting one deletes the sign-ups through it that still wait. Creating or deleting a service, enabling it, allowing sign-ups, trusting its two-step
  sign-in and a new client ID or secret ask for your own password (and code).
- **Not stored:** the service's tokens. A link holds the service's account id and the email it showed at linking.
- **The Android app** does not offer these sign-ins yet (the service's page would open in the system browser); use a
  browser.

### GitHub, Discord and X

GitHub, Discord and X (#343) don't speak OpenID Connect; pick them as the
**Service** when adding one, and qinqin uses their fixed addresses (no issuer, no discovery). Register an app at
the service with the callback URL: GitHub *Settings › Developer settings › OAuth Apps*, Discord *Developer Portal ›
Applications › your app › OAuth2* (add it as a redirect), X *Developer Portal › User authentication settings* (type Web App). qinqin always asks for
`user:email` (GitHub), `identify email` (Discord) or `users.read tweet.read` (X), with PKCE. The person's
account id is what gets linked; the email is GitHub's primary address, Discord's address, or X's confirmed address
(only with `users.email` added to the extra scopes and "Request email from users" on at X), and each says whether
it is verified. GitHub needs the client secret (it has no public clients). The access token only reads the account
and is revoked at the service right away (a refresh token too, if one came). These services
have no groups claim, so they have no group rules. One difference to OpenID Connect: they don't tell qinqin when
someone last signed in, so confirming a sensitive action with them (instead of a password or passkey) proves the
account in this browser, not a fresh sign-in; GitHub shows its account picker and Discord its consent screen
again for it. So such a confirmation never stands for the second step: even with **Trust this service's two-step
sign-in** on, an account with a second step also gives its code (the trust still applies to signing in).

## Passwords, sessions and tokens

- Passwords are hashed with argon2id. Session tokens are 64 random hex characters; the database keeps only their SHA-256, so a stolen database or backup (taken after migration 032) hands out no live session. A session unused for 90 days, or signed in more than 365 days ago, stops working and is pruned.
- Personal access tokens (`qq_pat_…`) are stored the same way and never reach account, admin, backup or AI routes ([API access tokens](API-Access-tokens)).
- Every response carries a strict `Content-Security-Policy` and the other browser security headers; HSTS is on when `QINQIN_PUBLIC_URL` is https ([Security headers](Admin-proxy-and-rate-limiting#security-headers)).
- Secrets (AI keys, the server's AI key, the SMTP password, authenticator secrets, the push key, the off-site credential, sign-in services' client secrets) are sealed with `QINQIN_SECRET`; keep it safe. Where every secret lives, rotation and what backups hold: [Secrets at rest](Admin-secrets).
- **Password policy** (Admin → Security → Passwords, #316): new passwords need at least 12 characters (raise it up
  to 128), a number, an uppercase and a lowercase letter and a special character, and may not be the username. The rules cannot be switched off.
  The **common-password check** is optional: no list ships with qinqin (the terms of the data it comes from are
  not confirmed yet, [Sources](https://github.com/Elaktrato/qinqin/blob/develop/docs/sources.md)). To use one, build
  it with `node scripts/passwords/build-common.mjs --out <file>` (or bring your own: one password per line, plain or
  gzip) and set `QINQIN_COMMON_PASSWORDS_FILE` to its path; the server refuses to start when the file cannot be
  read. Admin → Security shows whether a list is installed, and the password forms list the rule only then. An optional maximum age (off by default) asks for a new password at the first sign-in
  after it. Existing passwords are not checked until you require new passwords.
- **Everyone at once** (Admin → Security, **Sign out or require new passwords…**) and **Select** (Server admin → Accounts, then the people): require a
  new password at the next sign-in, sign out on every device, or both, optionally revoking access tokens and
  emailing the people (verified addresses, when mail is set up). The dialog counts the people, sessions and tokens
  first. A required change also ends the sessions and tokens; passkeys and two-step sign-in stay, and someone who
  signs in with a passkey chooses the new password right after. You keep the session you are using and are never
  asked for a new password yourself (your other sessions end): change your own password if it may be known. It
  asks for your password plus your second step (authenticator or recovery code; a recovery code when your second
  step is a passkey), or a passkey confirmation; five runs, then one per 12 minutes. Every run is in the audit log,
  with one line per changed account. A group's page (Admin → Groups) has the same action for its active members (**Sign out or require new passwords for the members…**, #313).
- Sign-in, registration and code routes are throttled ([Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting#sign-in-throttling)).

## AI providers

Restricting providers, custom endpoints and the threat rules for them are on [AI providers and offline OCR](Admin-AI-and-OCR).

## Outbound requests

The server contacts other hosts only for these:

- **Reader imports** (Aozora Bunko, Gutenberg), only when a user asks, one work per request. The source client fetches only `https` URLs from that allow-list, checks every redirect hop and refuses loopback, private and other non-public addresses. Environment proxies (`HTTP_PROXY`, `HTTPS_PROXY`) are intentionally **not** used, because a proxy would bypass that check: behind a mandatory outbound proxy the imports do not work (epub uploads still do). Requests send `User-Agent: qinqin/<version> (+https://github.com/Elaktrato/qinqin)` (`<version>` is `dev` unless the binary was built with `-ldflags "-X main.version=1.2.3"`), wait at most 15 s for a connection and 15 s for the response headers, are limited to one per second per host, and are cached under `/data/cache/sources` (catalogues for 7 days, works for 1 day).
- **AI providers**, only when a user presses an AI button ([AI providers and offline OCR](Admin-AI-and-OCR)). The built-in providers honour `HTTPS_PROXY`; custom endpoints never use a proxy.
- **Your mail server**, for the mails above.
