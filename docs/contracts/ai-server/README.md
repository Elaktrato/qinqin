# Admin-provided AI (#342, contract 183)

An administrator can store one AI provider key for the whole server. Members whose groups allow it, and who have no
key of their own, send their AI requests (journal reviews, conversations, examples, translations, AI voices, photo
reading, comprehension questions) with that key, within a monthly budget. Builds on the AI keys (`ai_keys`), custom
endpoints, permissions per group (`group-permissions/`, #319) and storage quotas' way of combining limits (#317).

Owner code: Go `server/internal/ai/serverkey.go`, `serverservice.go` (the key, sealed like a person's),
`server/internal/aibudget/` (budgets and spending), `server/internal/api/ai_server.go` (whose key a request uses,
the budget check, the status) and `handlers_admin_ai_server.go` (the admin routes); migration 131. Web:
`apps/web/src/lib/admin/AiServerAdmin.svelte`, `aiBudgetView.ts`, `lib/api/aiServer.ts`, and the status in
`lib/settings/AiSettings.svelte`.

| File | Rule | Decoded by |
| --- | --- | --- |
| `budget.json` | `resolution`, `check`, `months`, `nearShare`, `keepMonths`, `refusal` | Go: `server/internal/aibudget/contract_test.go` |
| `budget.json` | `meter`, `nearShare` | web: `apps/web/src/lib/admin/aiBudgetView.test.ts` |
| `api.json` | the answers (the live answers have exactly these keys) | Go: `server/internal/api/contract_ai_server_test.go`; web: `apps/web/src/lib/api/aiServer.test.ts` |

## The server's key

- One key at most (`ai_server_key`), for any enabled provider: a built-in one or a custom endpoint. Sealed with
  `QINQIN_SECRET`, bound to the provider (and a custom endpoint's address), rotated and forgotten with the other
  sealed values (`docs/wiki/Admin-secrets.md`). Without a usable secret it cannot be stored.
- `PUT /api/admin/ai/server` stores it after one check call to the provider (counted toward the administrator's own
  hourly limit), and re-authenticates the administrator (`auth/admin-reauth.json`). For the provider already stored,
  a body without a key changes only the model. `DELETE` removes it (re-authenticates too). Both are audited as
  `settings_changed` with `field: "aiServerKey"`; never the key or its hint.
- Deleting a custom endpoint removes the server's key when it is for that endpoint.
- The administrator chooses the model; members cannot change it. An AI voice on the server's key speaks with the
  provider's default speech model (a voice a member picks still applies).

## Whose key a request uses

For every AI call (the `aiOwnKey` parts in `group-permissions/keys.json`):

1. A person whose `aiOwnKey` is allowed and who has a key of their own selected uses it (as before #342). A broken
   own key (unreadable, its provider turned off) stays their own problem: the server's key does not stand in.
2. Otherwise, a person whose `aiServerKey` is allowed uses the server's key while one is stored and usable.
3. Otherwise: `aiOwnKey` denied answers 403 `permission_denied` (`permission: "aiOwnKey"`); else the usual `no_key`
   or `no_selection`.

An AI voice (#301) speaks with the voice's provider: the person's own key for that provider first, else the server's
key when it is for that provider.

`aiServerKey` is the only permission off by default: the administrator allows it per group (or turns its server
default on). Server administrators are always granted it.

The hourly limit and the one call in flight apply to both keys alike.

## Budgets

A budget counts what was sent with the server's key per calendar month in UTC: provider calls (failed ones and a
reply's repair calls too, as the hourly limit counts them) and tokens (input and output together). A person's own key
is never counted.

- A limit is `null` (not set here: inherit), `0` (no limit, set explicitly) or a number. Nothing set anywhere: no
  budget, only the hourly limit.
- **Per person**, per key: the person's override if set; else the most generous value among their active groups'
  budgets that set it (`0` beats any number); else the server default; else no limit (`budget.json` `resolution`,
  as storage quotas resolve). A group's budget is a budget for each member, not one pot for the group. Every active group of the person counts,
  also one that does not itself allow `aiServerKey` (as storage quotas count every group).
- **The server total** caps everyone's use of the key together.
- Before a request is sent, the person's calls, then their tokens, then the total's calls and tokens are compared
  with what was spent this month (`check`): one used up refuses it with 429 `budget_exhausted` (`scope` person or
  total, `key`, `resetsAt`, and for `person` `used` and `limit`; the total's numbers stay the administrator's;
  `Retry-After` counts the seconds to the next month). The request that
  crosses a limit is not cut short, so a month can end a little over it. A person who has used up their budget can
  still use a key of their own (when `aiOwnKey` allows it).
- `GET /api/ai/status` reports `source: "server"`, `server` (provider, name, model, vision, structured, speech) and
  `budget` (the month, `resetsAt`, each meter's `used` and `limit`, and `exhausted`: `""`, `person` or `total`). While
  a budget is used up the status is `available: false`, `reason: "budget_exhausted"`. `active` mirrors `server`, so
  every page reads one shape. A person never sees the total's numbers, only that it is used up. `server` is also
  present beside `source: "own"` whenever the person may use the server's key and it can be used, with `budget`, because
  an AI voice speaks with it (and spends the budget) when the person has no readable key of their own for the voice's
  provider.
- Near a limit: from `nearShare` (90 %) of it (`meter`).

Spending is kept per person and month (`ai_server_usage`) for `keepMonths` months (13, the current one included); the
AI janitor prunes older months. It goes with the account, is never exported and is kept on a restore. The server's
monthly total (`ai_server_usage_total`, no user column) is counted beside it and read by the "everyone together" budget and
the administrator's spending, so deleting an account does not lower what the month has already cost.

| Budget | Route | Stored |
| --- | --- | --- |
| the server default per person | `PUT /api/admin/ai/budgets/server` | `ai_budgets` scope `server` |
| the server total | `PUT /api/admin/ai/budgets/total` | `ai_budgets` scope `total` |
| a group (each member) | `PUT /api/admin/ai/budgets/groups/{id}` | `ai_budgets` scope `group`; goes with the group |
| a person | `PUT /api/admin/ai/budgets/users/{id}` | `user_ai_budgets`; goes with the account, not exported, kept on restore |

Both limits `null` removes that budget. Each change is audited as `ai_budget_changed` (`scope`, `groupId` or the
target user, and each limit set). `GET /api/admin/ai/budgets` lists every budget with names and this month's spending:
everyone together, per person (most tokens first, with the limits that apply to them) and per group (its active
members together; a person in two groups counts in both). Group admins cannot set budgets.

## Privacy

Requests with the server's key go through the administrator's account with the provider: the provider sees them as
the administrator's. Settings → AI says so to every person whose source is the server. The server stores the same
call rows as for a person's own key (kind, model, tokens; never the text) and the monthly sums above.
