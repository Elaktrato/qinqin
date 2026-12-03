-- Safety for the social features (#329, docs/contracts/safety/).
--
-- user_blocks: user_id blocks target_id. A block works both ways in effect
-- (safety.CanInteract) and is silent. Personal data of the blocker: removed
-- with either account (auth/delete.go), exported, kept on a restore.
--
-- reports: a report by created_by (cleared when the reporter's account
-- goes) about target_id (the reported person, or the owner of the reported
-- content at the time; the report goes with that account) on a target
-- (content_kind, content_id: 'user' and the user's id, or a content kind a
-- social feature registers). group_id is the group it happened in (cleared
-- when the group goes). status open | closed; resolution is the last
-- moderation action; updated_by the moderator (cleared when their account
-- goes). Server data.
--
-- hidden_content: content a moderator hid; it stays stored for review and
-- goes with the content (safety.ForgetContent). Server data.
--
-- safety_warnings: a moderator's warning to user_id (source server: from the
-- server's administration; group: from the admins of group_id, which is
-- cleared when the group goes), shown once. Personal data
-- of the warned person: removed with the account, exported, kept on restore.
--
-- Foreign keys are declarative only (db.go, decision #1): every delete is an
-- explicit statement (internal/safety, internal/groups, auth/delete.go).
CREATE TABLE user_blocks (
    user_id INTEGER NOT NULL REFERENCES users (id),
    target_id INTEGER NOT NULL REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (user_id, target_id),
    CHECK (user_id <> target_id)
);
CREATE INDEX idx_user_blocks_target ON user_blocks (target_id);

CREATE TABLE reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_by INTEGER REFERENCES users (id),
    target_id INTEGER NOT NULL REFERENCES users (id),
    content_kind TEXT NOT NULL,
    content_id INTEGER NOT NULL,
    group_id INTEGER REFERENCES user_groups (id),
    reason TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    resolution TEXT,
    updated_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    resolved_at TEXT
);
CREATE INDEX idx_reports_status ON reports (status, created_at);
CREATE INDEX idx_reports_target ON reports (target_id);
CREATE INDEX idx_reports_content ON reports (content_kind, content_id);
CREATE INDEX idx_reports_group ON reports (group_id) WHERE group_id IS NOT NULL;
CREATE INDEX idx_reports_reporter ON reports (created_by) WHERE created_by IS NOT NULL;

CREATE TABLE hidden_content (
    content_kind TEXT NOT NULL,
    content_id INTEGER NOT NULL,
    report_id INTEGER REFERENCES reports (id),
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (content_kind, content_id)
);

CREATE TABLE safety_warnings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    source TEXT NOT NULL CHECK (source IN ('server', 'group')),
    group_id INTEGER REFERENCES user_groups (id),
    reason TEXT NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    seen_at TEXT
);
CREATE INDEX idx_safety_warnings_user ON safety_warnings (user_id);
