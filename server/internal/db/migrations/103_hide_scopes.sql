-- Hides belong to the scope that made them (#330 review authz-3,
-- docs/contracts/safety/).
--
-- hidden_content gains scope_group: 0 for a hide from the server's
-- administration, else the group whose admin hid the item from that group's
-- queue. An item may carry one hide per scope; any of them keeps it hidden.
-- A group admin's unhide lifts only their group's hide; a server admin's
-- lifts every one. A group id is never reused (user_groups is AUTOINCREMENT),
-- so a deleted group's hides stay until a server admin lifts them.
--
-- Existing rows: the hide of a report filed in a group by someone who is not
-- an administrator is that group's; every other one is the server's (the
-- stricter reading: only a server admin lifts it).
CREATE TABLE hidden_content_new (
    content_kind TEXT NOT NULL,
    content_id INTEGER NOT NULL,
    scope_group INTEGER NOT NULL DEFAULT 0,
    report_id INTEGER REFERENCES reports (id),
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (content_kind, content_id, scope_group)
);

INSERT INTO hidden_content_new (content_kind, content_id, scope_group, report_id, created_by, created_at)
SELECT h.content_kind, h.content_id,
    COALESCE((SELECT r.group_id FROM reports r WHERE r.id = h.report_id AND r.group_id IS NOT NULL
        AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = h.created_by AND u.admin)), 0),
    h.report_id, h.created_by, h.created_at
FROM hidden_content h;

DROP TABLE hidden_content;
ALTER TABLE hidden_content_new RENAME TO hidden_content;
