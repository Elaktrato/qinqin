-- Classes (#187, docs/contracts/classes/): a class is a group (#313), its
-- teachers are its group admins.
--
-- class_assignments: one thing a group admin assigned to group_id: kind
-- deck (target: a shared deck id, #142), text (an original book id shared
-- with the group, #322), grammarLesson ("<packId>:<lessonId>") or
-- courseUnit ("<courseId>/<unitId>"), with an optional note and due date
-- (YYYY-MM-DD). user_id is the group admin who made it; it is cleared when
-- that account goes (the assignment stays with the class). Titles are
-- resolved when read, never stored.
--
-- class_assignment_marks: a student's own "done" mark. Grammar lessons and
-- course units are also done by the student's own events (read, never
-- stored here). A member's marks of a group go when they leave it or are
-- removed; all of a user's marks go with the account.
--
-- Foreign keys are declarative only (db.go, decision #1): every delete is an
-- explicit statement (internal/classes, internal/groups, auth/delete.go).
CREATE TABLE class_assignments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id INTEGER NOT NULL REFERENCES user_groups (id),
    user_id INTEGER REFERENCES users (id),
    kind TEXT NOT NULL CHECK (kind IN ('deck', 'text', 'grammarLesson', 'courseUnit')),
    target TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    due_date TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (group_id, kind, target)
);
CREATE INDEX idx_class_assignments_user ON class_assignments (user_id) WHERE user_id IS NOT NULL;

CREATE TABLE class_assignment_marks (
    assignment_id INTEGER NOT NULL REFERENCES class_assignments (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    marked_at TEXT NOT NULL,
    PRIMARY KEY (assignment_id, user_id)
);
CREATE INDEX idx_class_assignment_marks_user ON class_assignment_marks (user_id);
