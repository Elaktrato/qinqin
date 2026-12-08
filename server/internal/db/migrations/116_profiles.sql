-- Profiles (#364, docs/contracts/profiles/): who sees each part of a profile,
-- and what a person writes on it.
--
-- friend_sharing's streak, goal, week and course now hold an audience: 0
-- only me, 1 friends, 2 friends and groups, 3 everyone. Today's switches were
-- 0 and 1, so every stored value keeps its meaning (nobody sees more after
-- this migration). about: the audience of the name, photo, about text, face
-- colour, joined month and languages (0: only me). group_requests: 1 lets the
-- person appear in the friend candidates of their group admins and members
-- (#236's rule, today's behaviour); 0 leaves them out.
--
-- profiles: the person's own name (1..40 characters, '' for none), about text
-- (at most 160 characters), face colour (0..3, the four face tints of every theme; NULL: from the name) and the
-- languages shown (a JSON array of their workspaces' language codes). User
-- data, removed with the account; never in a personal export (#364 ruling).
ALTER TABLE friend_sharing ADD COLUMN about INTEGER NOT NULL DEFAULT 0;
ALTER TABLE friend_sharing ADD COLUMN group_requests INTEGER NOT NULL DEFAULT 1;

CREATE TABLE profiles (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    name TEXT NOT NULL DEFAULT '',
    about TEXT NOT NULL DEFAULT '',
    tint INTEGER CHECK (tint IS NULL OR tint BETWEEN 0 AND 3),
    languages TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL
);
