# Dictionary corrections (#333)

A learner suggests a correction of **one field** of a dictionary entry, for the **whole server** or for **one of their
groups**; the scope's reviewers decide. Approved corrections form a **shared correction layer** applied on top of the
dictionary packs at read time (never written into them), so a pack update never loses them. Fixtures: `api.json`
(answers, kinds, limits, patch shapes), `rules.json` (the layer, the licence).

## A correction

| kind | patch | what it does |
|---|---|---|
| `reading` | `readings: [{type, value}]` (1–10) | replaces the entry's readings |
| `meaning`, `partOfSpeech`, `measureWord` | `sense: {dictionaryId, ord, pos, glosses}` | replaces sense `ord` of that dictionary (0-based, the dictionary's order on the entry), or adds a sense to it (`ord: -1`) |
| `example` | `example: {text, translation}` | adds an example to the entry (listed in the entry answer's `corrections`) |

A measure word is written the way CC-CEDICT writes it: a `CL:` gloss of the sense (`CL:个[ge4]`). Every correction
carries a **reason** (1–500 characters) and an optional **source** link (http or https).

## Scopes and reviewers

- **Server** (`groupId` null): reviewed by server administrators (`/api/admin/corrections…`). May correct server
  dictionaries only.
- **Group**: the author must be an active member; reviewed by the group's group admins
  (`/api/groups/{id}/corrections…`), not by a server administrator who is not one. May correct a server dictionary or
  the group's own dictionaries (`yomitan/` scopes, #318).
- A **personal dictionary** is never corrected (422).

## The layer

Order: the pack, then the server's corrections, then the viewer's groups' corrections (by group id), each scope in
approval order, and then the viewer's personal overlay (`overlays/`). Server corrections apply to every caller of the
entry and lookup answers (also anonymous ones); a group's to its active members. Applied in `GET|PUT
/api/entries/{id}`, `POST /api/entries/bases`, `GET /api/lookup` (each sense a correction changed or added carries
`corrected`: `server` or `group`, and the popup labels it, #381), the furigana of `POST /api/segment` with `readings`
(a corrected reading, under the caller's overlay, #381) and the offline overlay (`offline/corrections.json`). Not
yet in the drills, which build their items on the device from packs.

Each approved correction keeps `base`, the pack's value it was approved over. When a pack update changes that value,
the correction **stops applying** and the review queue shows it with `conflict: true` and the pack's value in `now`.
The reviewer approves it again (re-based on the current value), edits and approves, or reverts it. An added sense of a
dictionary without a sense on the entry is not applied.

## Routes (all signed in, no access tokens)

| route | what |
|---|---|
| `POST /api/entries/{id}/corrections` `{kind, groupId?, patch, reason, source}` | suggest (201); at most 50 waiting per person (422); spends the social budget `suggest` (30 a day) |
| `GET /api/corrections/mine` | `{corrections}` the caller suggested, newest first, with `status` and the reviewer's `note` (the reviewer is never named) |
| `DELETE /api/corrections/{id}` | withdraw one's own waiting suggestion (204); another's or a decided one: 404 |
| `GET /api/admin/corrections?status=` · `GET /api/groups/{id}/corrections?status=` | the scope's queue: `pending` (default), `approved` (with `conflict`), `closed` (rejected and reverted); at most 200, newest first; each with its `author` |
| `POST …/decision` `{action, patch?, note}` | `approve` (a waiting or approved one; `patch` edits it), `reject` (a waiting one), `revert` (an approved one); a wrong state: 409; every decision is audited (`correction_approved`, `correction_rejected`, `correction_reverted`) |
| `GET /api/admin/corrections/export` · `GET /api/groups/{id}/corrections/export` | the scope's approved corrections as a JSON file (`format: qinqin-corrections`), naming no person |

Bodies are strict (an unknown member is 400).

## Safety

The submit, queue and decision routes go through #329's social guard: a reviewer and an author who blocked each other
do not see each other's suggestions, and approving or rejecting one answers 404 (another reviewer decides); **revert**
works across a block. An applied correction is reportable (content kind `correction`): the subject is its author,
the group's admins moderate a group correction; a hidden correction stops applying. A correction whose author
deleted their account is not reportable.

## Licence and credit

A correction of a sense takes the corrected dictionary's licence when it is share-alike (`BY-SA`), otherwise CC BY-SA 4.0
(the project's own content). A reading or an example takes the licence of the first share-alike dictionary among the
entry's senses, otherwise CC BY-SA 4.0. The suggest form and the review dialog say which. The page labels corrections
"corrected on this server" or "corrected in <group>" and names nobody; the export credits "contributors of this
server".

## Stored data

`dictionary_corrections` (migration 097). Account deletion removes the person's waiting and rejected suggestions;
approved and reverted ones stay with the author cleared (deletion preview `corrections`). A group's deletion removes
its corrections; purging a group dictionary removes the corrections of its senses. Never in a personal export; the
server backup holds them.
