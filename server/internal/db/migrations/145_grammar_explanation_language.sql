-- Grammar explanation language (#766): a grammar pack's manifest names the language its explanations are written in
-- (glossLanguage, en when absent) and, for a pack that explains another pack's lessons under the same ids, that pack
-- (translationOf). A workspace shows one pack of such a group, the one in its explanation language. Rows stored before
-- this migration read as English packs of their own; the next import of a pack writes its values.
ALTER TABLE grammar_packs ADD COLUMN gloss_language TEXT NOT NULL DEFAULT 'en';
ALTER TABLE grammar_packs ADD COLUMN translation_of TEXT NOT NULL DEFAULT '';
