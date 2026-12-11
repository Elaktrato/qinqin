-- The space an offline dictionary file takes on a device once kept (#455, docs/contracts/offline/README.md, the
-- catalogue's deviceBytes): the builder's estimate of the device database's bytes for that revision (the IndexedDB
-- records and index entries, uncompressed), shown before a person switches "Keep on this device" on. 0: no estimate
-- (a file built before this migration, until its next build, which fills it in). Derived from the file; no user
-- content.
ALTER TABLE offline_dictionary_files ADD COLUMN device_bytes INTEGER NOT NULL DEFAULT 0;
