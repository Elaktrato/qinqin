-- Maintenance mode (#340, docs/contracts/maintenance/). One row: whether the
-- server is read-only, the administrator's message shown to everyone (plain
-- text, at most 500 characters), the expected end (optional; information
-- only, maintenance never ends by itself) and when it began. Who switched it
-- is in auth_audit (maintenance_started, maintenance_updated,
-- maintenance_ended), never here. Server data: in the server backup, never in
-- a personal export. QINQIN_MAINTENANCE=on forces it on whatever this row says.

CREATE TABLE maintenance_state (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    active INTEGER NOT NULL DEFAULT 0 CHECK (active IN (0, 1)),
    message TEXT NOT NULL DEFAULT '',
    until_at TEXT,
    since_at TEXT,
    updated_at TEXT
);
INSERT INTO maintenance_state (id) VALUES (1);
