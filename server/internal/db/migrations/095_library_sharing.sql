-- The shared reading library (#322, docs/contracts/library-sharing/): a
-- learner shares a library book with groups they are an active member of.
--
-- library_shares: one share of book_id (an original book of user_id, the
-- sharer) with group_id. Highlights: the sharer lets the group's readers see
-- each other's highlights on the book (off by default; each reader still
-- chooses to show theirs in library_share_readers).
--
-- library_share_readers: a reader's (user_id) choice for an original book
-- (book_id, another user's or their own): show their highlights and notes on
-- it to the groups it is shared with (off by default: no row).
--
-- A member's copy of a shared book is a library_books row of their own with
-- source 'shared' and source_id the original's id, and no content file: the
-- reader reads the original's text while the share reaches them.
--
-- All user data: removed with the sharer or the reader (auth/delete.go) and
-- with the shared book (library.Delete), never in a personal export.
CREATE TABLE library_shares (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id),
    book_id INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    highlights INTEGER NOT NULL DEFAULT 0 CHECK (highlights IN (0, 1)),
    created_at TEXT NOT NULL,
    UNIQUE (book_id, group_id)
);
CREATE INDEX idx_library_shares_user ON library_shares (user_id);
CREATE INDEX idx_library_shares_group ON library_shares (group_id);

CREATE TABLE library_share_readers (
    user_id INTEGER NOT NULL REFERENCES users (id),
    book_id INTEGER NOT NULL,
    highlights INTEGER NOT NULL DEFAULT 0 CHECK (highlights IN (0, 1)),
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id)
);
CREATE INDEX idx_library_share_readers_book ON library_share_readers (book_id);
