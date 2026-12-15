-- #588: English (gloss) search reads a trigram index instead of scanning
-- every entry of the language (internal/lexicon/search.go, glossTier).
--
-- sense_glosses_fts is an FTS5 trigram index over senses.glosses (the JSON
-- array as stored), external content keyed by senses.id. Its LIKE finds the
-- candidate senses; the search then checks each with the same LIKE and
-- json_each test it ran before, so the index only narrows and never decides
-- a match. detail=none keeps it small: substring queries need no token
-- positions.
--
-- A new sense is queued in sense_glosses_pending rather than indexed by its
-- insert: FTS5 writes a segment at the end of every statement, so a pack
-- import of a quarter million senses would build the index one sense at a
-- time. Search reads the queued senses beside the index, so a queued sense
-- is found at once; the writers index the queue in one statement before
-- they commit (lexicon.IndexGlosses). A queued sense is not in the index,
-- so deleting or changing it only touches the queue; the triggers keep the
-- index in step with every other write (uninstall, restore). The last
-- statement indexes what exists now.

CREATE VIRTUAL TABLE sense_glosses_fts USING fts5(
    glosses, content = 'senses', content_rowid = 'id', tokenize = 'trigram', detail = 'none'
);

CREATE TABLE sense_glosses_pending (
    id INTEGER PRIMARY KEY
);

CREATE TRIGGER senses_glosses_ai AFTER INSERT ON senses BEGIN
    INSERT INTO sense_glosses_pending (id) VALUES (NEW.id);
END;
CREATE TRIGGER senses_glosses_ad AFTER DELETE ON senses BEGIN
    INSERT INTO sense_glosses_fts (sense_glosses_fts, rowid, glosses)
    SELECT 'delete', OLD.id, OLD.glosses WHERE NOT EXISTS (SELECT 1 FROM sense_glosses_pending WHERE id = OLD.id);
    DELETE FROM sense_glosses_pending WHERE id = OLD.id;
END;
CREATE TRIGGER senses_glosses_au AFTER UPDATE OF id, glosses ON senses BEGIN
    INSERT INTO sense_glosses_fts (sense_glosses_fts, rowid, glosses)
    SELECT 'delete', OLD.id, OLD.glosses WHERE NOT EXISTS (SELECT 1 FROM sense_glosses_pending WHERE id = OLD.id);
    DELETE FROM sense_glosses_pending WHERE id = OLD.id;
    INSERT INTO sense_glosses_pending (id) VALUES (NEW.id);
END;

INSERT INTO sense_glosses_fts (sense_glosses_fts) VALUES ('rebuild');
