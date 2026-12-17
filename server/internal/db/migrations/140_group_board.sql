-- The weekly group board (docs/contracts/group-board/): user_id shows their
-- week (days active, reviews, study minutes) to the other members of
-- group_id who show theirs. Opt-in: no row, not on the board. The row goes
-- when they leave or are removed from the group, with the group, and with
-- their account (groups.Leave, groups.RemoveMember, groups.Delete,
-- auth/delete.go); never in a personal export.
-- Foreign keys are declarative only (db.go, decision #1).
CREATE TABLE group_board_members (
    group_id INTEGER NOT NULL, -- user_groups.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    joined_at TEXT NOT NULL,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX idx_group_board_members_user ON group_board_members (user_id);
