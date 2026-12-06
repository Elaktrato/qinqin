# #446 — group permissions: the "Saved." status and the controls under concurrent loads

Issue: `group-permissions.spec.ts` once missed "Saved." in CI (`141705d7`, run 47529935319 attempt 1, job e2e:
`getByRole('status').filter({ hasText: 'Saved.' })` not found for 10 s after the group admin unchecked the theme).
#369 (Ruling 12) fixed the likely causes; it never reproduced. This follow-up looks for every remaining way the status
can be missed or replaced, fixes the real ones test-first, and proves the spec under CPU throttling in all three
interface-language projects.

## What the code shows (before this change)

The three permission screens (`lib/admin/PermissionDefaults.svelte`, `lib/admin/GroupPermissionsAdmin.svelte`,
`lib/groups/GroupPermissionsNarrow.svelte`) each keep `data`/`error`/`notice`/`busy` and a `<p role="status">`.

| Way the status could be missed or replaced | Finding |
| --- | --- |
| Cleared by a timer | No timer in any of the three; the layout's own notice region is a different status (the spec reads the section's). |
| Two saves (selectOption firing twice, a click while busy) | `selectOption` fires one `change`; the controls are disabled while busy and `save` returns early when busy. A second save kept "Saved." on two screens (#369), but **PermissionDefaults still blanks it** at the start of every save. |
| A reload after save | No code reloads the permission screens after a save; their parents load once (GroupSubpage's `resource` has no key; GroupAdminDetail loads in `onMount`). |
| Status region re-mounted | The parents are keyed by the group id and tool (`{#key}`), which do not change on this page; `{#key app.session}` changes only when the signed-in user changes. But **`.notice:empty { display: none }`** takes the empty region out of the accessibility tree: it enters the tree at the same moment as its text, which a screen reader (and Playwright's role query) treat like a region created with its text. |
| A server answer arriving after navigation / a group change | The load guard (#369) compares only "a save since"; **an older load (or a save) for the previous `groupId` answering late is applied** to the next group. Parents re-mount on a group change today, so this is latent, not the CI cause. |
| Optimistic UI vs a server error | `SwitchRow` flips itself on click and `Select` keeps the picked option; **a refused save leaves the control showing a value the server never stored** (data unchanged, so nothing puts it back). |

The CI failure's artefact (screenshot/trace) could not be fetched here (its storage host is not reachable from this
environment), so which of these, if any, was the 141705d7 cause stays unconfirmed: the spec then still used the old
checkbox page; the log shows the status not found, not a second status (no strict-mode error).

## Tasks

1. Tests first (DOM, controlled promises) for each screen: a refused save puts the control back to the stored value; a
   second save keeps "Saved." until its own answer; a late load or save for the group shown before is dropped after a
   group change; the status region is in the document (and not `display: none`) before any save. See them red.
2. One shared save/load state for the three screens (`lib/groups/permissionsForm.svelte.ts`): every load and save takes
   a ticket, the newest started wins and older answers are dropped; a save's pending value is what the control shows
   until the answer; "Saved." stays until the next answer; the empty status is not hidden.
3. The spec: assert the section's empty status exists before the change, run it in `chromium-de`/`chromium-ja` too
   (names escaped for RegExp), then `--repeat-each=30` under 4× CPU throttling in all three projects.
4. Release note, gates, Execution record.

## Rulings

1. Ruling: the newest started load or save wins and every older answer is dropped (one ticket counter instead of
   #369's "a save since" check) — it also covers an answer for the group shown before — cost if wrong: a load started
   during a save for the same group could show the older state; no code starts one (loads run on mount / group change).
2. Ruling: the control shows the pending value during the save and the stored value after it (put back on a refusal),
   not a permanently optimistic one — the more honest state — cost: none.
3. Ruling: the empty status takes no space but stays in the accessibility tree (`:empty` sets no margin instead of
   `display: none`) — a live region must exist before its text — cost: none visible.
4. Ruling: `group-permissions.spec.ts` joins `phone-width.spec.ts` in the `chromium-de`/`chromium-ja` projects — the
   brief asks it proven there and it reads every text through `msg()` — cost: two more runs per CI e2e job (~10 s).

## Local follow-up

- Whether the spec stays green on CI (the 141705d7 cause is not confirmed; see above).

## Execution record

(filled in at the end)
