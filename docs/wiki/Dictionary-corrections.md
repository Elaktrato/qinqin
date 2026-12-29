# Dictionary corrections

Found a wrong reading, a missing meaning or a wrong measure word? Suggest a correction for everyone on this qinqin
server or for one of your [groups](Groups) (#333). A reviewer decides; approved corrections show for everyone in that scope and
survive dictionary updates.

## Suggesting one

On an entry's page, press **Suggest a correction** (under the dictionary's senses). Choose **What to correct**:

- **Reading**: the entry's readings, starting from the ones the page shows.
- **Meaning**: one sense of one dictionary, or **Add a meaning to <dictionary>**.
- **Part of speech** and **Measure word**: the same, for one sense. A measure word is written the way CC-CEDICT
  writes it, as a line `CL:个[ge4]`.
- **Example**: a sentence with its translation, added to the entry.

Choose **For**: **Everyone on this server** (the server administrators review it) or one of your groups (its group
admins review it; the correction then shows for that group's members only). A group can also correct its own
dictionaries; your personal dictionaries are yours to edit directly. Say why it is wrong (**Why is it wrong?**) and, if you can, add a
**Source link**, then **Send suggestion**. The form says the licence before you send: a correction of a share-alike dictionary (such as
CC-CEDICT, CC BY-SA) keeps that licence, any other is shared under CC BY-SA 4.0.

If you changed a reading for yourself (Edit this entry), the edit form offers **Suggest my edit to everyone**, which
opens the form with your reading filled in.

You can have up to 50 suggestions waiting and send 30 a day. **Your correction suggestions** (`/corrections`, linked
from the entry page) lists them under **All**, **Waiting** and **Decided** with their status (**Waiting for review**, **Approved**,
**Rejected**, **Taken back**) and the reviewer's note;
**Withdraw** takes back a waiting one. The reviewer is never named, and other learners never see who suggested a
correction.

## On the entry page

A corrected sense carries **Corrected on this server** or **Corrected in your group**; the entry page lists the
corrections applied to it with the group's name, and **Report** on each. Corrections apply on the entry page, in the
lookup popup (with the same labels), in the reader's furigana, in the reader's word actions, in the card browser and in
the offline dictionary on your devices. They do not apply yet in the drills, which build their questions from the packs. Your own edits
of an entry still come last and win.

## Reviewing (administrators and group admins)

Server administrators: **Server admin → Reports and reviews → Corrections**. Group admins: the group's page, **Manage**, where
**Dictionary corrections** shows under **Needs you** with a count while suggestions wait (`/groups/<id>/admin/corrections`).

- **Waiting**: each suggestion with the value before and after, the reason, the source, the author and the licence.
  **Approve**, **Edit and approve** (change the value first) or **Reject**, each with an optional note to the author.
- **Approved**: the corrections in force. When a dictionary update changes the value a correction was approved over,
  the correction stops applying and comes first here, flagged **Changed by a dictionary update** with the
  dictionary's value now: **Keep** (approve it again over the new value), **Edit and approve**, or **Revert**.
- **Closed**: rejected and reverted ones.
- **Export approved** downloads the approved corrections as a JSON file (with their licences, naming nobody) to send
  upstream to the dictionary's maintainers.

Every decision is in the audit log. A reviewer and an author who blocked each other do not see each other's
suggestions; another reviewer decides. A reported correction that a moderator hides stops applying.

## Your data

Deleting your account removes your waiting and rejected suggestions; approved ones stay, without your name. A
group's deletion removes its corrections. Suggestions are not in your personal export; the server's backup holds
them.
