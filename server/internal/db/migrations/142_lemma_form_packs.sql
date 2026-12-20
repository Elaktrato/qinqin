-- Form index packs (#716): packs of type lemma-forms (format forms-tsv, docs/contracts/lemma/README.md "Form index
-- packs"). lemma_form_packs is the registry row of a pack; content_hash fingerprints its file so an unchanged
-- re-import writes nothing (record 0008). The rows are kept small because a full Russian index has millions of forms:
-- lemma_form_lemmas holds each (lemma, part of speech) of a pack once and lemma_form_tags each grammeme list once,
-- and lemma_forms one row per form, keyed by the folded form (key: lower case, stress marks stripped, ё as е) that a
-- lookup reads. form is the form as written when it differs from key (ещё under еще), else ''; stressed the form
-- with its stress marks, '' when the pack gives none; ord the line of the file (a repeated line is stored once, at its
-- first line). Server data shared by every user: no user owns a row.
CREATE TABLE lemma_form_packs (
    pack_id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    language TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE lemma_form_lemmas (
    id INTEGER PRIMARY KEY,
    pack_id TEXT NOT NULL,
    lemma TEXT NOT NULL,
    pos TEXT NOT NULL,
    UNIQUE (pack_id, lemma, pos)
);

CREATE TABLE lemma_form_tags (
    id INTEGER PRIMARY KEY,
    pack_id TEXT NOT NULL,
    tags TEXT NOT NULL,
    UNIQUE (pack_id, tags)
);

CREATE TABLE lemma_forms (
    key TEXT NOT NULL,
    lemma_id INTEGER NOT NULL,
    tags_id INTEGER NOT NULL,
    form TEXT NOT NULL,
    stressed TEXT NOT NULL,
    ord INTEGER NOT NULL,
    PRIMARY KEY (key, lemma_id, tags_id, form, stressed)
) WITHOUT ROWID;
