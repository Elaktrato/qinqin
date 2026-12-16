# Security review for v0.14

The third independent review of the whole app, after #330 (v0.10.0) and [#424 (v0.13)](review-v0.13.md). Five
reviewers that did not build the code each took one focus area of the [threat model](threat-model.md) (authorization
and isolation; uploads and parsers; accounts, sessions and cryptography; the clients; infrastructure), with the
surfaces added since v0.13: the server-provided AI key and its budgets (#342), branding, legal pages and terms
acceptance (#339), the OIDC approval queue and group rules (#379), GitHub, Discord and X sign-in (#343), post-quantum
passkeys (#423), the pronunciation check (#430), per-workspace feature switches, large data packs fetched as release
archives (#421), the helper user for text recognition and speech (#574, #622) and the web app bundled in the Android
shell (#456). Each finding was confirmed with a test that failed, then checked again by hand.

**Result:** no high findings; 2 medium and 3 low. All 5 are fixed, each with the reproducer kept as a regression test.

## Fixed

| Severity | Finding | Fix | Test |
|---|---|---|---|
| Medium | One row of a Yomitan term bank was held and parsed whole, at about 20 times its size on the heap: a personal dictionary (any user, also the dry-run check, which uses no quota) with one 256 MiB row needed several GiB | A row over 2 MiB is refused before it is parsed (`yomitan.MaxRowBytes`), and a row keeps at most 256 glosses (`yomitan.MaxGlosses`) | `server/internal/yomitan/row_cap_test.go` |
| Medium | An Anki collection is the uploader's SQLite file: a generated column ran an expression the file chose on every row read, so a package of about 1 KB built strings of hundreds of MB per note in the import preview | A collection with a generated column is refused (`ankiimport.tables`), and the note's guid is read under a length guard like its fields | `server/internal/ankiimport/generated_column_test.go` |
| Low | A group admin denied `changeTheme` or `changeLanguage` set their own theme and interface language by applying their group's defaults to its members, themselves included | Applying a group's defaults skips, for the acting admin, the fields whose key they are denied (`defaults.ownFields`); members get the defaults as before | `server/internal/api/group_defaults_own_keys_test.go` |
| Low | The host update agent trusted the shared directory's own path: inside a directory the container owns (the data volume), the container could swap it for a link and steer the agent's moves of `request.json` and `status.json` into any host directory | The agent refuses a shared directory that is a link or has a parent that is a link or not root's; the install steps already keep it outside the data volume | `scripts/update-agent.test.mjs` |
| Low | The web client's own-API guard let `/<tab>/host/...` through, which the URL parser turns into another host; no caller passes such a path, but the session headers would have gone with it | Control characters are refused (`isOwnApiPath` in `apps/web/src/lib/api/client.ts`) | `apps/web/src/lib/api/ownApiPath.test.ts` |

## Checked and found sound

- **Authorization:** the terms gate in every principal path; the server AI key's provider and model, its budgets
  (checked before and recorded after each call; a month can end a little over, as documented) and group narrowing;
  OIDC approvals and group rules (admin only, re-checked in the transaction, a queued admin grant never applied by an
  approval); the pronunciation check's workspace and lane limits; personal and group dictionary scoping; group-admin
  nested ids; token workspace limits; the sync push in one transaction; every new route's maintenance class.
- **Uploads:** fetched data packs (https, netguard on every redirect, pinned size and SHA-256, tar members pinned, no
  links); intake; epub; Anki caps; themes; stored dictionary media; the branding logo (decoded and redrawn); the
  pronunciation take's WAV check and cap; the helper launcher and the speech engine's pack descriptors.
- **Accounts:** the OAuth adapters (state, PKCE, fixed endpoints, digit-only subjects, an email never finds or links an
  account, tokens revoked and never stored); OIDC ID token checks; the approval queue (a waiting or denied sign-up never
  signs in); ML-DSA passkeys (algorithms limited, body and key size capped); the sign-in plan; revocation on password
  change and disable; admin re-authentication.
- **Clients:** the legal pages' Markdown (no HTML sink, link schemes checked, no images); branding colour and logo;
  sign-in callbacks and redirects; no HTML sink in the app or the add-on; the service worker's partitions; the add-on's
  messaging; CORS; the Android shell's exported components, bridge and bundled mode (from the code).
- **Infrastructure:** the image and compose defaults; the non-root hand-over and helper user; the workflows (no
  `pull_request_target`, `permissions:` everywhere, values through `env:`, data-pack releases pinned); Dependabot's
  auto-merge; every outbound client on netguard; logs and the metrics token; backups.

Left as they are, by design: an account whose only second step is emailed codes can confirm a change with a provider
sign-in plus an emailed code (the mailbox alone already resets such an account); kept speaking takes and book photos
stay in the browser's storage after a session expires, keyed by user, and are deleted on sign-out.
