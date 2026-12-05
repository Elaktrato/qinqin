-- Share a mnemonic with all my groups (#361, design §12; docs/contracts/shared-notes/).
--
-- all_groups = 1 (with group_id NULL): the note is seen by everyone who is an
-- active member of a group its author is also an active member of, decided
-- when it is read; 0: the whole server (group_id NULL) or one group.
ALTER TABLE shared_notes ADD COLUMN all_groups INTEGER NOT NULL DEFAULT 0 CHECK (all_groups IN (0, 1));
