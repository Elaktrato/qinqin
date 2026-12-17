-- The key words of a grammar lesson (a lessons.json lesson's optional `words`, docs/contracts/grammar/README.md
-- "Key words"): one row per lesson and word, written by the grammar import with the lesson. A word's entry page lists
-- the lessons that name it, and a learned point's words make no word salad or cloze card of their own. The rows
-- follow their lesson; a retired lesson or pack hides them through grammar_lessons.deleted_at and
-- grammar_packs.deleted_at. Lessons stored before this migration have no words: a pack names them from the version
-- that adds them, which the bundled reseed imports.
CREATE TABLE grammar_lesson_words (
    lesson_id INTEGER NOT NULL REFERENCES grammar_lessons(id),
    word TEXT NOT NULL,
    ord INTEGER NOT NULL,
    PRIMARY KEY (lesson_id, word)
);
CREATE INDEX idx_grammar_lesson_words_word ON grammar_lesson_words (word);
