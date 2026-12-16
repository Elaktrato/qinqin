-- Historical character forms (#312): packs of type glyph-forms (format glyph-forms-svg,
-- docs/contracts/glyph-forms/). glyph_form_packs is the registry row of a pack; content_hash fingerprints its rows
-- and drawings so an unchanged re-import writes nothing (record 0008). glyph_forms holds one row per character and
-- script with the credit of its drawing (author, licence, Commons file page, revision time); of_char is the
-- character the drawing is of (a traditional or other variant of char, or char itself). glyph_form_svgs holds each
-- drawing once, in canonical form; several rows may name one. Server data shared by every user.
CREATE TABLE glyph_form_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE glyph_form_svgs (
    pack_id TEXT NOT NULL,
    file TEXT NOT NULL,
    svg TEXT NOT NULL,
    PRIMARY KEY (pack_id, file)
);

CREATE TABLE glyph_forms (
    pack_id TEXT NOT NULL,
    char TEXT NOT NULL,
    script TEXT NOT NULL,
    file TEXT NOT NULL,
    of_char TEXT NOT NULL,
    author TEXT NOT NULL,
    license TEXT NOT NULL,
    page TEXT NOT NULL,
    revised TEXT NOT NULL,
    PRIMARY KEY (pack_id, char, script)
);

CREATE INDEX idx_glyph_forms_char ON glyph_forms (char);
