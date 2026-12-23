# Groups

A group brings people on one qinqin server together: a family, a class, a book club, a team (#313). You can be in
several groups. Groups are where the shared features happen: [group challenges](Group-challenges), [classes and
assignments](Classes), the [activity feed](Group-activity-feed), the [shared library](Shared-library), [shared
mnemonics](Shared-mnemonics), group [dictionary corrections](Dictionary-corrections) and [journal
sharing](Journal-sharing). This page is the member's side; what server administrators do with groups is on
[Accounts, registration and invites](Admin-users-and-registration#groups-admin--groups).

## Finding your groups

Groups are a tab of the **Community** place (**Community → Groups**, `/community?tab=groups`; `/groups` opens it too).
It lists:

- **Invitations**: groups that asked you to join ("You’re invited"), with their group admins and how many members
  they have. **Accept** or **No thanks**.
- **Your groups**: each with its number of members, whether you are a group admin there and whether leaving is
  locked. A row opens the group's
  page (`/groups/<id>`).
- **Join a group**: paste an invite link or type its code (**Invite link or code**), then **Continue**. qinqin shows
  the group's name and description and what its group admins will see of you, and **Join <group>** joins it.
- **Start a group** (server administrators only): only a server administrator creates groups and chooses their group
  admins (Server admin → Groups).

Apart from server administrators, nobody can browse a list of all the groups on a server: you see a group only once
you are invited or in it.

## Getting in

There are two ways in, both from a group admin or a server administrator:

- **An invitation by name.** A group admin invites your account by its exact user name. The invitation waits under
  **Invitations** (and on the group's page) until you accept or decline it. Until you accept, you are not a member:
  the group's permissions, announcements and shared things do not apply to you yet.
- **An invite link.** Opening a link of the form `/groups#join=…` opens the join sheet with the code filled in. A
  group admin's link always expires (after 1 to 90 days) and works for 1 to 100 uses. Where the server
  allows it for the group, a second link (**Link for new accounts**) also creates an account for someone who has
  none yet; otherwise "This link works only for people who already have an account here."

Before you join, the sheet says what the group admins will see: "your username, how active you are, as numbers: when
you last studied and how many reviews you did in the last 7 and 30 days, and whether you finished the group's
assignments. They never see your decks, journal or study history."

## Members and group admins

A group has **members** and one or more **group admins**. A server administrator decides who is a group admin.

- **Members** see the group's page, its group admins, its running challenge, what is assigned to them, the latest
  shared milestones and the decks shared with it. Members do not see each other in the group: the **Members** tab
  shows them only the group admins ("Only the group admins see who is in the group").
- **Group admins** see every member, and on the group's page find **Invite** (the invite links) and **Manage**:
  **Members and settings** (the description, **Members can leave**, **Members can: Start challenges**, inviting
  someone by user name, withdrawing an invitation, removing a member), **Invite links**, **Announcements** to the
  group, **What members can do** (they can only narrow what the server allows), **Defaults for new members**,
  **Group dictionaries**, **Member activity** (numbers only), **Milestones** and **Class progress**. **Needs you**
  lists open reports and waiting dictionary corrections. Only group admins reach these pages.
- A group admin cannot rename or delete the group, make someone else a group admin, or touch anyone's account. They
  never see anyone's decks, journal or study history.

## The group's page

The head shows the group's name, description, how many members it has, whether you are a group admin and its group admins' faces. Below
it are three tabs:

- **Now**: the group's running [challenge](Group-challenges) (and **Make a challenge** where you may), what is
  [assigned](Classes) to you, and **Latest**: the newest milestones members shared with the group, with **All
  milestones** leading to the group's [activity feed](Group-activity-feed) (`/groups/<id>/feed`), where you choose
  what you share yourself under **Your sharing**.
- **Shared**: the [shared decks](Flashcards-decks-limits-vacation#shared-decks) published for this group.
- **Members**: as described above. The ⋯ menu beside a person has **Report** and **Block**.

Other things a group brings do not live on its page: books shared with it are in the Reader's library under **Shared
with you** ([Shared library](Shared-library)), its dictionaries in your dictionary list (Settings → Dictionaries and
packs), its announcements as a banner and behind the bell ([Notifications](Notifications)), and its mnemonics on the entry
pages ([Shared mnemonics](Shared-mnemonics)).

## What a group changes for you

- **Permissions.** A group can switch features off for its members, for example uploading your own books, AI with
  your own key, changing the theme or the interface language, friends and challenges, or the sharing features. The
  app then hides them and says why ("Your group's settings …"). If one of your groups denies something, it is denied,
  whatever your other groups allow. A group can also give its members **AI from the server**, so they need no key of
  their own ([AI from your server](Journal-and-AI#ai-from-your-server)). The list of permissions is on [Permissions per
  group](Admin-users-and-registration#permissions-per-group).
- **Defaults.** When you join, the group's defaults fill in what you have not chosen yourself: the interface
  language, the appearance, feature switches, workspaces with decks and study settings. A default never overwrites a
  choice you made ([Defaults for new accounts and members](Admin-users-and-registration#defaults-for-new-accounts-and-members)).
- **Contact.** With **Contact other members** off, members reach only their group admins and the server
  administrators, never each other.

## Leaving

**Leave the group** is at the bottom of the group's page; it asks first ("You need a new invitation to join again").
A group admin can lock leaving, for example for a class: the page then says "This group is locked. Ask a group admin
if you want to leave it." The last group admin of a group cannot leave until there is another one.

Leaving, or being removed, ends your part in the group: its permissions and shared things no longer apply, your done
marks of its assignments are deleted, you stop sharing milestones with it (and it stays off if you rejoin), and books
shared with you only through it disappear from your library. Your own cards, decks and study history are never
touched.

## Your data

The groups you are in (name, role and since when) are listed in your [personal export](Your-data) for information; a
restore never changes your groups. Deleting your account removes your memberships.
