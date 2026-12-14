# Security review for v0.13 (#424)

The second independent review of the whole app, after #330 (v0.10.0). Five reviewers that did not build the code each
took one focus area of the [threat model](threat-model.md) (authorization and isolation; uploads and parsers;
accounts, sessions and cryptography; the clients; infrastructure), with the surfaces added since v0.10: the session
cookie and CSRF (#377), the email change (#378), PDFs (#469), photos (#467), video and subtitles (#470, #554), the
home-screen widget (#468), the Android 17 local-network permission (#459). Each finding was confirmed with a test that
failed, then checked again by hand. The items #330 left open were checked again.

**Result:** no high findings; 5 medium and 6 low. All 11 are fixed, each with the reproducer kept as a regression test
(the Android one as a check of the shortcut's target, since it needs a device to reproduce).

## Fixed

| Severity | Finding | Fix | Test |
|---|---|---|---|
| Medium | A journal share to a group stayed readable after its author left the group, also for members who joined later and for text written after leaving | A group target counts only while the author is an active member (`journalshare.liveTargetSQL`), in access, the shared list, the audience and reports | `journalshare/reach_test.go`, `api/journal_share_reach_test.go` |
| Medium | `POST /api/library/import` checked the books quota against the upload only: an epub's chapters, or a fetched page, were stored past it (the gap #330 closed on `/api/library/upload`) | The stored chapters are counted, as on the upload route | `api/textimport_quota_test.go` |
| Medium | The code that confirms an email address had no per-user budget, and a resend started fresh attempts: the six digits could be guessed in rounds, marking an address the caller cannot read as theirs | The code budget of the sign-in second step | `api/email_verify_budget_test.go` |
| Medium | An account whose only second step is an emailed code confirmed adding a passkey or an authenticator, an access token, deleting the account and turning the emailed step off with the password alone (the v0.10.0 notes named only the last) | Those changes ask such an account for a code mailed for the change (`POST /api/account/confirm/code`, migration 124), or a recovery code; turning emailed codes off asks for the second step whatever it is | `api/email_step_reauth_test.go` |
| Medium | Every personal restore kept a full safety export, all of those younger than 7 days, outside every quota: restoring one's own export again and again filled the disk | The newest three are kept, however old, and the oldest of the last 7 days | `backup/safety_bounded_test.go`, `backup/fixes_test.go` |
| Low | Unfriending did not end the pair's direct journal shares | `DELETE /api/friends/{id}` removes them (`journalshare.DropPeople`) | `api/journal_share_reach_test.go` |
| Low | Journal photos and text recognition capped pixels only: a small 16-bit PNG decoded to about 600 MB | The decoded-bytes cap of profile pictures, now shared (`imaging.MaxDecodedBytes`) | `journal/decode_cap_test.go` |
| Low | Sign-out race (left open by #330): a read the service worker was still answering re-created the deleted cache partition and kept the signed-out user's answer | The page marks the partition as signed out (`qinqin-revoked`) before deleting it; the worker neither opens nor fills a marked one | `pwa/sw/signoutRace.test.ts` |
| Low | Any web page could drive the browser add-on with synthetic pointer events: look up text it chose with the learner's token and place the popup | Only trusted pointer events look up | `addon/pageAgent.dom.test.ts` |
| Low | Any app on an Android phone could make the shell forget its saved server: the exported main activity acted on the "Change server" shortcut's action | The shortcut targets a new activity that is not exported, which tells the main activity in memory | `ServerChangeTest.java`, `apps/android/src/widget.test.ts` |
| Low | The image trusted forwarded client addresses from private networks unless run through `docker-compose.yml` (left open by #330) | `QINQIN_TRUSTED_PROXIES=none` in the image | (configuration) |

## Checked and found sound

- **Authorization:** the route table against the handlers (ids in bodies and paths, nested ids, group-admin scope,
  access-token workspace limits, sync push, personal restore); profiles, avatars, shared decks, notes and books.
- **Uploads:** intake limits (parts, sizes, sniffed types, zip rules), every zip reader, Anki, SVG and Yomitan content,
  how stored files are served (recorded type, `nosniff`, sandbox), SSRF through netguard on every outbound client,
  PDF, video and subtitle fields.
- **Accounts:** the cookie and CSRF split (#377), session lifetimes and revocation, TOTP, recovery codes, emailed codes,
  reset links, the email change (#378), OIDC, passkeys, admin re-authentication, rate limits. Post-quantum readiness:
  done (#422, #435, #449); only the watch items of #423 remain, waiting on the ecosystem.
- **Clients:** no HTML sink for user content, the CSP and Trusted Types, link and redirect guards, pdf.js settings,
  the add-on's messaging and storage, the Android bridge, file sharing and the widget.
- **Infrastructure:** download tickets, archive handling, off-site encryption, logs, AI keys, account deletion
  (PDFs, photos and videos are never stored on the server), metrics, the Dockerfile, the workflows and Dependabot's
  auto-merge, the host update agent.

A shared deck published to a group stays visible to that group after its author leaves; it is a frozen copy, not live
text, so it was left as it is.
