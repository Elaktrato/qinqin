# Notifications: the inbox behind the bell (#365, contract 146)

What happened to a person is kept as **notification items** on the server and read in the app behind the bell
(`/notifications`). The bell shows an accent dot while something is unread. Push keeps using today's channel (the
`reminders` row's push channel, `reminders/README.md`), with a switch per kind and the quiet hours; **the inbox gets
every item whatever is set**. Server: `server/internal/notify` (the kinds, the store, the sweep, the push rule and the
held pushes), `server/internal/api/handlers_notifications.go`, the producers in the handlers named below; migration
117. Web: `apps/web/src/lib/api/notifications.ts`, `lib/notifications/`, the bell (`lib/frame/Bell.svelte`).

File: `items.json` (the kinds, the answers, the challenge phases and the quiet-hours rule).

## Items

`{id, kind, at, read, actor, subject, detail, ref, count, phase, request}`. `actor` is the other person
(`{userId, username}`) or null (none, several, or anonymous); `subject` and `detail` are short names, never a message's
text; `ref` is the object's id; `request` is a friend request still open (else null).

| kind | made when | members | push switch | opens |
|---|---|---|---|---|
| `friendRequest` | someone's request reached you (`POST /api/friend-requests`; a request that reached nobody tells nobody) | actor, request | `friendRequests` | their profile; Accept / Not now in place |
| `cheer` | a friend nudged you (`phase` keepGoing or studyTogether); nothing from a friend you muted | actor, phase | `cheers` | their profile |
| `upvote` | someone upvoted your shared mnemonic (`count` = its votes; who voted is never said) | subject (headword), ref (entry), count | `social` | the entry |
| `deckComment` | someone commented on your shared deck (`count` adds up while unread) | actor (latest), subject (deck), ref (shared deck), count | `social` | the shared deck |
| `deckReply` | the deck's author replied to your comment | actor, subject, ref | `social` | the shared deck |
| `journalComment` | a comment or reply on your shared journal entry (#59) | actor, ref (share), count | — (#59's push, `journal`) | the shared entry |
| `journalCorrection` | a peer correction on your shared journal entry | actor, ref, count | — (#59's push, `journal`) | the shared entry |
| `challenge` | a group challenge of yours reaches its start, halfway or last day (the sweep; the server's pass for push) | subject (challenge), detail (group), ref, phase | `challenges` (#364 part 2) | the challenge |
| `announcement` | an announcement you see is active (the sweep) | subject (title), ref | — | the announcements |
| `correctionAccepted` | your dictionary correction was approved | subject (headword), detail (the group, or empty for the server), ref (correction) | — | your corrections |

A new event with the same key (one per kind and object; one per sender for requests and cheers) moves the item to the
top and makes it unread again. Items older than **90 days**, and past the newest **200**, are pruned; the list answers
the newest **50**. A person out of reach (`safety.CanInteract`: a block either way, a disabled account, the contact
rule) is left out of the list, and nothing is stored when the event itself was refused.

**The sweep** (on every list and unread read): each active announcement the person sees becomes an item once (at its
start); with the `social` permission, each running challenge of a group the person is an active member of adds the
item of its current phase once (`items.json` `challengePhase`, on the person's learner day). A swept item is never made
unread again.

## Push

A new item is pushed when **all** hold: reminders `enabled`, the `push` channel on, the kind's switch in the row's new
`people` member on (`reminders/settings.json`), and it is the person's **first unread item** (one push per batch of
news). Inside the quiet hours (the row's `quiet`, on the person's local clock of their current zone) the push is
**held** and sent by the server's pass (every 5 minutes) once they end, while something is still unread. Kinds without
a switch are never pushed by the inbox: the journal's notices already push (#59), an announcement has no moment, an
accepted correction waits for the app.

**Challenge phases** (#364 part 2, contract 152) have no event of their own: the same pass (every 5 minutes) looks at the
people who could be told — an active member of a group with a running challenge, with a push subscription, reminders
`enabled`, the `push` channel and the `challenges` switch on, and `social` allowed by their groups — sweeps in their
current phase, and tells about a **new** item by the rule above (the first unread item; held by the quiet hours). A
phase already swept in by reading the inbox is not pushed (the person saw it). Payload: `{"v": 1, "kind": "inbox", "count": <unread>, "route":
"/notifications"}`, no text and no names (the lock screen shows "Something new"). No email and no device notification.

## Routes

| Route | Answer |
|---|---|
| `GET /api/notifications` | `{items, unread}` (after the sweep) |
| `GET /api/notifications/unread` | `{unread}` (after the sweep): the bell |
| `POST /api/notifications/read {ids}` or `{all: true}` | 204; ids 1 to 200; another person's ids change nothing; both or neither is 422 |

All need a full session (anonymous 401), no access token; the service worker caches none. `GET /api/notifications` is
declared social (#329's guard: the actors, with a block probe).

## Stored data

`notifications` and `notification_push` (held, last sent): user data, removed with the account (an item whose actor is
removed goes too). Deleting a group removes the items about its challenges, announcements, shared decks and shared
notes (`notify.ForgetGroup`). The items are in the personal export's `account.json` (`notifications`, without ids, the
other person by user name) for information only, never restored; the push state is not exported.
