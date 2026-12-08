-- The profile's Shared part (#364 part 2, docs/contracts/profiles/): the audience of the decks and named mnemonics a
-- person shared, as they appear on their profile (0 only me, 1 friends, 2 friends and groups, 3 everyone). Every
-- person starts at only me: nobody sees more after this migration. The items themselves stay where they are
-- (shared_decks, shared_notes); a viewer is shown only those they already see in the shared lists.
ALTER TABLE friend_sharing ADD COLUMN shared INTEGER NOT NULL DEFAULT 0;
