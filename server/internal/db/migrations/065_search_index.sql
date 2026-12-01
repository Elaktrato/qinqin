-- #308: search your own content (docs/contracts/search/). A derived index of
-- the learner's journal entries, library books (one row per chapter), notes
-- and own sentences: never exported, rebuilt from the content.
--
-- search_docs holds one row per searchable piece; workspace_id is NULL for an
-- own sentence (it belongs to the user; language scopes it). search_fts is an
-- FTS5 trigram index over its title and body (external content, kept in step
-- by the three triggers below; secure-delete, so a deleted text leaves no
-- tokens behind). search_dirty is the queue of pieces to (re)index: the
-- indexer (internal/search) rewrites a queued piece from its content.
--
-- The triggers on the content tables queue a piece on every write of what is
-- indexed and remove a deleted piece (a delete, a tombstone) in the same
-- transaction, whatever path writes: the routes, the sync push of keyed rows,
-- a restore, a workspace or account delete. The last statements queue every
-- existing piece, so the index is built once after the upgrade.

CREATE TABLE search_docs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER REFERENCES workspaces(id),
    language TEXT NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('journal', 'book', 'note', 'sentence')),
    ref TEXT NOT NULL,
    part INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX idx_search_docs_piece ON search_docs (user_id, source, ref);
CREATE INDEX idx_search_docs_scope ON search_docs (user_id, workspace_id, language);

CREATE VIRTUAL TABLE search_fts USING fts5(
    title, body, content = 'search_docs', content_rowid = 'id', tokenize = 'trigram case_sensitive 1'
);
INSERT INTO search_fts (search_fts, rank) VALUES ('secure-delete', 1);

CREATE TRIGGER search_docs_ai AFTER INSERT ON search_docs BEGIN
    INSERT INTO search_fts (rowid, title, body) VALUES (NEW.id, NEW.title, NEW.body);
END;
CREATE TRIGGER search_docs_ad AFTER DELETE ON search_docs BEGIN
    INSERT INTO search_fts (search_fts, rowid, title, body) VALUES ('delete', OLD.id, OLD.title, OLD.body);
END;
CREATE TRIGGER search_docs_au AFTER UPDATE ON search_docs BEGIN
    INSERT INTO search_fts (search_fts, rowid, title, body) VALUES ('delete', OLD.id, OLD.title, OLD.body);
    INSERT INTO search_fts (rowid, title, body) VALUES (NEW.id, NEW.title, NEW.body);
END;

CREATE TABLE search_dirty (
    user_id INTEGER NOT NULL REFERENCES users(id),
    workspace_id INTEGER REFERENCES workspaces(id),
    source TEXT NOT NULL CHECK (source IN ('journal', 'book', 'note', 'sentence')),
    ref TEXT NOT NULL
);
CREATE UNIQUE INDEX idx_search_dirty_piece ON search_dirty (user_id, IFNULL(workspace_id, 0), source, ref);

-- Journal entries: one piece per entry (title and text).
CREATE TRIGGER search_journal_ai AFTER INSERT ON journal_entries BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'journal', NEW.id
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'journal' AND ref = NEW.id);
END;
CREATE TRIGGER search_journal_au AFTER UPDATE OF title, text ON journal_entries BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'journal', NEW.id
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'journal' AND ref = NEW.id);
END;
CREATE TRIGGER search_journal_ad AFTER DELETE ON journal_entries BEGIN
    DELETE FROM search_docs WHERE user_id = OLD.user_id AND source = 'journal' AND ref = OLD.id
        AND workspace_id = OLD.workspace_id;
    DELETE FROM search_dirty WHERE user_id = OLD.user_id AND source = 'journal' AND ref = OLD.id
        AND workspace_id = OLD.workspace_id;
END;

-- Library books: one piece per book (its chapters from the content file).
CREATE TRIGGER search_book_ai AFTER INSERT ON library_books BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'book', CAST(NEW.id AS TEXT)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'book' AND ref = CAST(NEW.id AS TEXT));
END;
CREATE TRIGGER search_book_au AFTER UPDATE OF title ON library_books BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'book', CAST(NEW.id AS TEXT)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'book' AND ref = CAST(NEW.id AS TEXT));
END;
CREATE TRIGGER search_book_ad AFTER DELETE ON library_books BEGIN
    DELETE FROM search_docs WHERE user_id = OLD.user_id AND source = 'book' AND ref = CAST(OLD.id AS TEXT);
    DELETE FROM search_dirty WHERE user_id = OLD.user_id AND source = 'book' AND ref = CAST(OLD.id AS TEXT);
END;

-- Notes: keyed rows note:<entryId> of a workspace (docs/contracts/notes/).
CREATE TRIGGER search_note_ai AFTER INSERT ON keyed_rows
WHEN substr(NEW.key, 1, 5) = 'note:' AND NEW.workspace_id IS NOT NULL BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'note', substr(NEW.key, 6)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'note' AND ref = substr(NEW.key, 6));
END;
CREATE TRIGGER search_note_au AFTER UPDATE ON keyed_rows
WHEN substr(NEW.key, 1, 5) = 'note:' AND NEW.workspace_id IS NOT NULL BEGIN
    DELETE FROM search_docs WHERE NEW.deleted_at IS NOT NULL AND user_id = NEW.user_id AND source = 'note'
        AND ref = substr(NEW.key, 6) AND workspace_id = NEW.workspace_id;
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NEW.workspace_id, 'note', substr(NEW.key, 6)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id = NEW.workspace_id
        AND source = 'note' AND ref = substr(NEW.key, 6));
END;
CREATE TRIGGER search_note_ad AFTER DELETE ON keyed_rows
WHEN substr(OLD.key, 1, 5) = 'note:' AND OLD.workspace_id IS NOT NULL BEGIN
    DELETE FROM search_docs WHERE user_id = OLD.user_id AND source = 'note' AND ref = substr(OLD.key, 6)
        AND workspace_id = OLD.workspace_id;
    DELETE FROM search_dirty WHERE user_id = OLD.user_id AND source = 'note' AND ref = substr(OLD.key, 6)
        AND workspace_id = OLD.workspace_id;
END;

-- Own sentences: rows of sentences with a user_id (saved, typed or kept AI examples).
CREATE TRIGGER search_sentence_ai AFTER INSERT ON sentences
WHEN NEW.user_id IS NOT NULL BEGIN
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NULL, 'sentence', CAST(NEW.id AS TEXT)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id IS NULL
        AND source = 'sentence' AND ref = CAST(NEW.id AS TEXT));
END;
CREATE TRIGGER search_sentence_au AFTER UPDATE ON sentences
WHEN NEW.user_id IS NOT NULL BEGIN
    DELETE FROM search_docs WHERE NEW.deleted_at IS NOT NULL AND user_id = NEW.user_id AND source = 'sentence'
        AND ref = CAST(NEW.id AS TEXT);
    INSERT INTO search_dirty (user_id, workspace_id, source, ref)
    SELECT NEW.user_id, NULL, 'sentence', CAST(NEW.id AS TEXT)
    WHERE NOT EXISTS (SELECT 1 FROM search_dirty WHERE user_id = NEW.user_id AND workspace_id IS NULL
        AND source = 'sentence' AND ref = CAST(NEW.id AS TEXT));
END;
CREATE TRIGGER search_sentence_ad AFTER DELETE ON sentences
WHEN OLD.user_id IS NOT NULL BEGIN
    DELETE FROM search_docs WHERE user_id = OLD.user_id AND source = 'sentence' AND ref = CAST(OLD.id AS TEXT);
    DELETE FROM search_dirty WHERE user_id = OLD.user_id AND source = 'sentence' AND ref = CAST(OLD.id AS TEXT);
END;

-- Everything that exists now is indexed once. (The triggers above test for a
-- queued row instead of INSERT OR IGNORE: an outer statement's conflict clause,
-- such as an upsert's, overrides a trigger's.)
INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
SELECT user_id, workspace_id, 'journal', id FROM journal_entries;
INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
SELECT user_id, workspace_id, 'book', CAST(id AS TEXT) FROM library_books;
INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
SELECT user_id, workspace_id, 'note', substr(key, 6) FROM keyed_rows
WHERE substr(key, 1, 5) = 'note:' AND workspace_id IS NOT NULL AND deleted_at IS NULL;
INSERT OR IGNORE INTO search_dirty (user_id, workspace_id, source, ref)
SELECT user_id, NULL, 'sentence', CAST(id AS TEXT) FROM sentences
WHERE user_id IS NOT NULL AND deleted_at IS NULL;
