-- The notification inbox (#365, docs/contracts/notifications/): what happened
-- to a person (a friend request, a cheer, upvotes, a comment or a reply, a
-- group challenge's start, halfway and last day, a journal correction or
-- comment, an announcement, an accepted dictionary correction), read in the
-- app behind the bell.
--
-- notifications: one item per (user_id, dedupe); a new event with the same
-- key moves the item to the top and makes it unread again (count adds up
-- where the kind aggregates). actor_id is the other person (NULL: none, or
-- several, or anonymous); ref is the object's id (a deck, a note's entry, a
-- challenge, a share, an announcement, a correction); subject and detail are
-- short names (a deck's title, a headword, a group's name), never message
-- text. Items older than 90 days, and past the newest 200, are pruned.
--
-- notification_push: the push state of a person's inbox: held = 1 while a
-- push waits for the end of their quiet hours; last_sent the last push.
--
-- User data: removed with the account (either side: an item whose actor is
-- removed goes too); never in a personal export, never restored.
CREATE TABLE notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    kind TEXT NOT NULL,
    actor_id INTEGER REFERENCES users (id),
    ref INTEGER NOT NULL DEFAULT 0,
    subject TEXT NOT NULL DEFAULT '',
    detail TEXT NOT NULL DEFAULT '',
    phase TEXT NOT NULL DEFAULT '',
    count INTEGER NOT NULL DEFAULT 1,
    dedupe TEXT NOT NULL,
    created_at TEXT NOT NULL,
    read_at TEXT,
    UNIQUE (user_id, dedupe)
);
CREATE INDEX idx_notifications_user ON notifications (user_id, created_at);
CREATE INDEX idx_notifications_actor ON notifications (actor_id) WHERE actor_id IS NOT NULL;

CREATE TABLE notification_push (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    held INTEGER NOT NULL DEFAULT 0,
    last_sent TEXT
);
