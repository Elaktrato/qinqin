-- Offline dictionary files (#455, docs/contracts/offline/README.md): each dictionary a person may see, and the stroke
-- data of a language, as chunks of gzip-compressed NDJSON the device writes into IndexedDB. One row per subject and
-- revision; the files live under <data>/offline/ (not backed up, rebuilt like <data>/packages).
--
-- subject is 'dictionary:<dictionaries.id>' or 'strokes:<language>'. revision follows the data package rule
-- (datapkg.NextRevision: +1 on a content change, never reused); revision 0 is the row of a subject with no file
-- yet (state building or failed). The current file of a subject is its ready row with deleted_at NULL. chunks is a
-- JSON array of {sha256, bytes}; items counts the entries (or characters). deleted_at is set when a newer revision
-- replaces a file or its dictionary is gone: the files are purged 7 days later and the row stays, so a download of
-- it answers "gone". sources (stroke files) lists the stroke packs the file was built from.
--
-- The rows of a group or personal dictionary go with the dictionary (pack.PurgeScopedSQL: its removal, the account's
-- deletion, the group's deletion); the files on disk follow at the next reconcile. No user content: the deletion
-- preview is unchanged and the personal backup holds nothing.

CREATE TABLE offline_dictionary_files (
    subject TEXT NOT NULL,
    dictionary_id INTEGER,
    language TEXT NOT NULL,
    revision INTEGER NOT NULL,
    format_version INTEGER NOT NULL,
    content_hash TEXT NOT NULL DEFAULT '',
    chunks TEXT NOT NULL DEFAULT '[]',
    bytes INTEGER NOT NULL DEFAULT 0,
    items INTEGER NOT NULL DEFAULT 0,
    sources TEXT NOT NULL DEFAULT '[]',
    state TEXT NOT NULL CHECK (state IN ('building', 'ready', 'failed')),
    error TEXT NOT NULL DEFAULT '',
    built_at TEXT,
    deleted_at TEXT,
    PRIMARY KEY (subject, revision)
);

CREATE INDEX idx_offline_dictionary_files_dictionary ON offline_dictionary_files (dictionary_id);
