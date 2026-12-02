-- Announcements to everyone or a group (#320, docs/contracts/announcements/).
--
-- announcements: a message of the server (group_id NULL) or of one group
-- (group_id set: written by its group admins, its audience exactly that
-- group). audience all | groups; severity info | important; lang is the main
-- text's language tag; times are RFC 3339 UTC to the second (they compare as
-- text). email asks for one mail per recipient after the start; mail_cursor
-- is the last user id mailed (a restart never mails twice) and mail_done_at
-- ends the run. created_by is cleared when the author's account goes (the
-- announcement speaks for the server or the group). Server data.
--
-- announcement_texts: translations into other interface languages.
-- announcement_groups: the audience when it is groups (a group's own
-- announcement lists exactly its group). Server data.
--
-- announcement_dismissals: who dismissed which banner. Personal data,
-- removed with the account (auth/delete.go), never exported.
--
-- Foreign keys are declarative only (db.go, decision #1): every delete is an
-- explicit statement (internal/announcements, internal/groups).
CREATE TABLE announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER REFERENCES user_groups (id),
    audience TEXT NOT NULL CHECK (audience IN ('all', 'groups')),
    severity TEXT NOT NULL CHECK (severity IN ('info', 'important')),
    lang TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    starts_at TEXT NOT NULL,
    ends_at TEXT,
    email INTEGER NOT NULL DEFAULT 0 CHECK (email IN (0, 1)),
    mail_cursor INTEGER NOT NULL DEFAULT 0,
    mail_done_at TEXT,
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK (group_id IS NULL OR audience = 'groups'),
    CHECK (ends_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX idx_announcements_group ON announcements (group_id) WHERE group_id IS NOT NULL;
CREATE INDEX idx_announcements_mail ON announcements (starts_at) WHERE email = 1 AND mail_done_at IS NULL;

CREATE TABLE announcement_texts (
    announcement_id INTEGER NOT NULL REFERENCES announcements (id),
    lang TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    PRIMARY KEY (announcement_id, lang)
);

CREATE TABLE announcement_groups (
    announcement_id INTEGER NOT NULL REFERENCES announcements (id),
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    PRIMARY KEY (announcement_id, group_id)
);
CREATE INDEX idx_announcement_groups_group ON announcement_groups (group_id);

CREATE TABLE announcement_dismissals (
    announcement_id INTEGER NOT NULL REFERENCES announcements (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    dismissed_at TEXT NOT NULL,
    PRIMARY KEY (announcement_id, user_id)
);
CREATE INDEX idx_announcement_dismissals_user ON announcement_dismissals (user_id);
