# Maintenance mode

Before an update or a restore, put the server into a **read-only** state so nothing is lost or half-written
(#340). Everyone sees a banner with your message; reading keeps working; every change is refused with a clear
"maintenance" answer until you end it.

## Switching it on and off

- **Server admin → Announcements → Maintenance**: write a message (at most 500 characters, shown to **everyone**, also on the
  sign-in page), optionally an expected end, then **Start maintenance**. **Save message** changes them while it is on;
  **End maintenance** ends it.
- **Command line**, also when the web is down (run it where the server's data directory is, for example
  `docker compose exec qinqin qinqin maintenance …`):

  ```sh
  qinqin maintenance on --message "Updating to v0.10.0, back at noon." --for 90m
  qinqin maintenance status
  qinqin maintenance off
  ```

  `--until 2026-12-02T12:00:00Z` names the end as a time instead of `--for`. A running server applies the change to
  its next request.
- **Environment**: `QINQIN_MAINTENANCE=on` (and optionally `QINQIN_MAINTENANCE_MESSAGE`) starts the server in
  maintenance whatever the database says, for example while you restore a backup by hand. It can only be ended by
  removing the variable and restarting. A value other than `on`/`off` (`1`/`0`, `true`/`false`) stops the start.

The expected end is information only (the banner shows it, and refused requests carry it as `Retry-After`):
**maintenance never ends by itself**. Every change is in the audit log (Settings → Server admin → Activity log).

## What keeps working

- **Reading**: words, books, stats, the reader's segmentation and look-ups, every page.
- **Studying**: reviews done during maintenance stay queued on the device (as when offline) and are sent when
  maintenance ends; the app sends them as soon as it notices the end.
- **Administrators** sign in (password or passkey) and use the admin pages. Other people who are signed in stay
  signed in and can read; nobody else can sign in until maintenance ends.
- **Signing out** and revoking sessions and access tokens (a stolen credential never waits); blocking someone,
  reporting harm and an administrator's moderation action (protection never waits).
- **Maintenance work**: applying an update ([Updates](Admin-updates)), re-seeding the packs, server backups,
  off-site backups and their restore test, the health repairs ([Health](Admin-health)), the storage rescan.
- Scheduled off-site backups, the mail queue and the search index.

## What is refused

Every other change, administrators' included (settings, users, groups, packs, languages): the answer is 503
`maintenance`. Sign-in by emailed code, registration, password reset and invites wait too. Study reminders, announcement
emails and data package builds pause and catch up afterwards.

Changes that had already started when you switched maintenance on finish; the page shows how many are still being
written. Wait until none are before you start an update.

## A typical update

1. Server admin → Announcements → Maintenance: start maintenance with a message.
2. Wait until no changes are being written; make a server backup ([Backup](Admin-backup-and-recovery)).
3. Apply the update ([Updates](Admin-updates)). The new version starts in maintenance too (the setting is in the
   database).
4. Check the server (Health), then end maintenance.
