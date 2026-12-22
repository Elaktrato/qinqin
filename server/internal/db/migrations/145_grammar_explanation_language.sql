-- Grammar explanation language (#766): a grammar pack's manifest names the language its explanations are written in
-- (glossLanguage, en when absent) and, for a pack that explains another pack's lessons under the same ids, that pack
-- (translationOf). A workspace shows one pack of such a group, the one in its explanation language. Other rows stored
-- before this migration read as English packs of their own until the next import of the pack writes its values; the
-- bundled packs that state them are filled here, as their versions did not change (auto-seed would not re-import them).
ALTER TABLE grammar_packs ADD COLUMN gloss_language TEXT NOT NULL DEFAULT 'en';
ALTER TABLE grammar_packs ADD COLUMN translation_of TEXT NOT NULL DEFAULT '';
UPDATE grammar_packs SET gloss_language = 'de', translation_of = 'ru-grammar' WHERE pack_id = 'ru-grammar-de';
UPDATE grammar_packs SET gloss_language = 'de', translation_of = 'pt-grammar' WHERE pack_id = 'pt-grammar-de';
UPDATE grammar_packs SET gloss_language = 'hr' WHERE pack_id = 'de-grammar-hr';
