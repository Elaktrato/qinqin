-- #299: Yomitan dictionaries, local packs (docs/contracts/yomitan/).
--
-- dictionaries.local and frequency_packs.local mark the server's own copy of
-- a user's dictionary file (a dictionary of format yomitan and the frequency
-- pack made from it): never in a data package, never answered to an
-- anonymous caller. dictionaries.content_hash fingerprints a Yomitan file, so
-- an unchanged one writes nothing on a re-import (the other formats keep '').
-- senses.rich holds a sense's sanitised structured content and tag notes as
-- JSON ('' for none: every sense imported before this migration).
-- dictionary_media holds the pictures of a dictionary's structured content
-- (PNG, JPEG, GIF, WebP), removed with the dictionary.

ALTER TABLE dictionaries ADD COLUMN local INTEGER NOT NULL DEFAULT 0;
ALTER TABLE dictionaries ADD COLUMN content_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE frequency_packs ADD COLUMN local INTEGER NOT NULL DEFAULT 0;
ALTER TABLE senses ADD COLUMN rich TEXT NOT NULL DEFAULT '';

CREATE TABLE dictionary_media (
    dictionary_id INTEGER NOT NULL REFERENCES dictionaries(id),
    path TEXT NOT NULL,
    mime TEXT NOT NULL,
    data BLOB NOT NULL,
    PRIMARY KEY (dictionary_id, path)
);
