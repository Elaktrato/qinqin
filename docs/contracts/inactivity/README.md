# The inactive account policy (#341, contract 99)

An administrator may have accounts that are not used for a long time warned by email, then disabled and/or deleted.
**Off by default** (owner decision 2026-11-27); when switched on, the suggested timeline is a warning at 11 months and
deletion at 12. Server: `server/internal/inactivity` (the planner, the hourly run, the dry run),
`server/internal/api/handlers_inactivity.go` (routes); migration 088.

Files: `inactivity.json` (the answers), `timeline.json` (the planner's cases and the dates a warning names),
`policy.json` (valid and invalid drafts).

## Activity

An account is active when it signs in (a new session) or makes any authenticated request with a session or a
personal access token (every sync and review upload is one). The server keeps the latest such moment per account
(`account_activity`, written by database triggers on the sessions' and tokens' last-use stamps, at most every 5
minutes). The **clock** starts at the latest of: that moment, the account's creation, an administrator re-enabling it,
and an administrator removing its exemption. At the upgrade, the last activity is taken from the server's evidence
(sessions, tokens, the server's write stamps of synced rows, the creation).

## The policy

| Field | Default | Rule |
|---|---|---|
| `enabled` | false | |
| `warnMonths` | 11 | 1–120; the warning always comes first |
| `disableMonths` | 0 (off) | 0, or after the warning (and before deletion when both are on) |
| `deleteMonths` | 12 | 0 (off), or after the warning (and after disabling) |
| `exemptTokenHolders` | true | an account with an unexpired access token is exempt |
| `exemptGroups` | [] | the active members of these groups (#313) are exempt; at most 100 |

At least one of disabling and deleting is on (`policy.json`; 422 `invalid_inactivity_policy` with `rule`).

## Who is never acted on

Administrators (also disabled ones), group admins (an active role in any group), accounts an administrator marked
exempt, active members of an exempt group, holders of an active access token (when `exemptTokenHolders`), and
accounts **an administrator disabled** (stage `skipped`). The deletion keeps the account deletion's own guard: the
last active administrator is never deleted.

## The timeline (`timeline.json`)

1. **Warn** at `warnMonths` after the clock start: one email (`mail` kind `inactive_warning`) to the **verified**
   address, naming the date of each later step and linking the sign-in page (never a sign-in token). The dates are
   stored; each is `max(clock + step, sentAt + (step − warnMonths))`, so a late warning still gives the full notice. A
   failed or capped mail is not a warning: the next run tries again, and nothing follows until one went out.
2. **Disable** (when on) on the named date: the existing disable (sessions, tokens and pending reset links end). A
   notice (`inactive_disabled`) names the deletion date when deletion is on.
3. **Delete** (when on) on the named date, through the normal account deletion (everything the deletion preview
   lists; files; the audit log keeps "deleted user #id").

An action never comes before its named date, and never before the clock reaches its month count (a lengthened
timeline postpones it). A warning without a date for the next step (the policy changed) is followed by a new warning.
A policy-disabled account without a named deletion date is first told one (`notify`).

**An account that cannot be warned** (no verified address, the email policy off, or no mail server) gets no mail and
is **disabled, never deleted**, at the first action point, and never sooner after the policy was switched on than a
warning's notice (`enabledAt + (first action − warnMonths)`).

**Using the account** after a warning clears it (`clear`) and restarts the clock. A disabled account cannot sign in;
an administrator re-enabling it restarts its clock and forgets what the policy had done.

## The run

Every hour (idempotent), at most 50 warnings, disables and deletions per run, paced by the mail service's hourly cap.
Each step is planned again inside the transaction that takes it, so a sign-in a moment before wins. Maintenance mode
(#340) pauses it.

## Routes

| Route | What |
|---|---|
| `GET /api/admin/inactivity` | the policy, the suggested timeline, `mail`, the accounts marked exempt |
| `PUT /api/admin/inactivity` | save; a policy that is on after the save needs strong re-authentication (`auth/admin-reauth.json`) |
| `POST /api/admin/inactivity/preview` | the dry run of a draft: who would be warned, disabled or deleted, and when; changes nothing |
| `PUT /api/admin/users/{id}/inactivity-exempt` | `{exempt}`: mark or unmark one account |

Administrators only, never an access token, never cached by the service worker. The web asks for a dry run of the
same draft before it offers to switch the policy on.

## Audit

By the policy (actor "inactivity policy"): `inactive_warned`, `inactive_notified`, `inactive_cleared`,
`inactive_disabled`, `inactive_deleted`. By an administrator: `inactivity_policy_changed` and
`inactivity_exempt_set` (detail `enabled`). No address and no date in the log.

## Stored data

`account_activity` and `inactivity_marks` are the account's (removed with it, never in a personal export, kept by a
restore); `inactivity_policy` and `inactivity_exempt_groups` are server settings (in the server backup; deleting a
group removes its exemption).
