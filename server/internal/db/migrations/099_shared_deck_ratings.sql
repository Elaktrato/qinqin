-- Ratings and comments on shared decks (#336, docs/contracts/shared-decks/).
--
-- shared_deck_imports: user_id imported deck_id through the server (once per
-- person; "only importers rate"). shared_deck_ratings: user_id's 1-5 stars
-- for deck_id, one per person. shared_deck_comments: a comment on deck_id,
-- or (reply_to set) the deck author's reply to one; plain text.
-- User data: removed with the deck (unpublish, takedown, the author's
-- account, the group) and with the person (auth/delete.go), comments with
-- their replies, reports and hidden marks; never in a personal export.
-- Foreign keys are declarative only (db.go, decision #1); deck_id names
-- shared_decks.id without one, as the decks outlive their workspace (the
-- workspace delete test reads foreign keys to find a workspace's children).
CREATE TABLE shared_deck_imports (
    deck_id INTEGER NOT NULL, -- shared_decks.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (deck_id, user_id)
);
CREATE INDEX idx_shared_deck_imports_user ON shared_deck_imports (user_id);

CREATE TABLE shared_deck_ratings (
    deck_id INTEGER NOT NULL, -- shared_decks.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    stars INTEGER NOT NULL CHECK (stars BETWEEN 1 AND 5),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (deck_id, user_id)
);
CREATE INDEX idx_shared_deck_ratings_user ON shared_deck_ratings (user_id);

CREATE TABLE shared_deck_comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    deck_id INTEGER NOT NULL, -- shared_decks.id
    user_id INTEGER NOT NULL REFERENCES users (id),
    reply_to INTEGER REFERENCES shared_deck_comments (id),
    text TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX idx_shared_deck_comments_deck ON shared_deck_comments (deck_id, created_at);
CREATE INDEX idx_shared_deck_comments_user ON shared_deck_comments (user_id);
CREATE INDEX idx_shared_deck_comments_reply ON shared_deck_comments (reply_to) WHERE reply_to IS NOT NULL;
