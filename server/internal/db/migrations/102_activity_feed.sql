-- The group activity feed (#335, docs/contracts/activity-feed/): milestones
-- only, opt-in per person and per kind.
--
-- activity_sharing: the kinds user_id shares (all off until switched on).
-- No row: nothing shared.
--
-- activity_groups: the groups user_id shares those kinds with. A row goes
-- when the person leaves the group or is removed, and with the group.
--
-- activity_reactions: one reaction (the clap) by user_id on the item
-- item_id of target_id (the item's author). Items are never stored: they
-- are read from the author's seen milestone rows and shared decks.
--
-- User data: removed with the account (auth/delete.go); never in a
-- personal export. Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE activity_sharing (
    user_id INTEGER PRIMARY KEY REFERENCES users (id),
    streak INTEGER NOT NULL DEFAULT 0 CHECK (streak IN (0, 1)),
    unit INTEGER NOT NULL DEFAULT 0 CHECK (unit IN (0, 1)),
    section INTEGER NOT NULL DEFAULT 0 CHECK (section IN (0, 1)),
    level INTEGER NOT NULL DEFAULT 0 CHECK (level IN (0, 1)),
    deck INTEGER NOT NULL DEFAULT 0 CHECK (deck IN (0, 1)),
    updated_at TEXT NOT NULL
);

CREATE TABLE activity_groups (
    user_id INTEGER NOT NULL REFERENCES users (id),
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, group_id)
);
CREATE INDEX idx_activity_groups_group ON activity_groups (group_id);

CREATE TABLE activity_reactions (
    target_id INTEGER NOT NULL REFERENCES users (id),
    item_id TEXT NOT NULL CHECK (length(item_id) BETWEEN 1 AND 300),
    user_id INTEGER NOT NULL REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (target_id, item_id, user_id)
);
CREATE INDEX idx_activity_reactions_user ON activity_reactions (user_id);
