-- Dictionary search with every study language installed (2026-12-24 speed check): the gloss tier of
-- internal/lexicon/search.go (glossTier) read every entry of the language for a one- or two-letter query and sorted
-- all its matches, about 1-2 s for 好, 中国, 猫, 사람 or a on a server with all packs.
--
-- idx_entries_rank orders a language's live entries the way the search ranks them (lexicon.rankOrder), so a scan
-- that wants the best ranked matches walks the index and stops at its LIMIT instead of sorting every match.
--
-- sense_glosses_vocab reads the terms (trigrams) of the gloss index sense_glosses_fts. It stores nothing: a short
-- query of caseless letters looks up the trigrams that begin with it and finds its candidate senses in the index.
CREATE INDEX idx_entries_rank ON entries (language, (uk = 1 AND pri > 0) DESC, pri DESC, id) WHERE deleted_at IS NULL;

CREATE VIRTUAL TABLE sense_glosses_vocab USING fts5vocab(sense_glosses_fts, row);
