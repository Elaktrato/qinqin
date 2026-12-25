-- Explain this sentence (docs/contracts/explain/): the answer the learner's AI provider wrote for one sentence of the
-- Reader, saved so asking again costs nothing. One row per user, language of the sentence, explanation language
-- and sentence (white space folded to single spaces and trimmed); answer is the cleaned answer as JSON (translation, words, grammar
-- with the lesson links as written; links to lessons that are no longer installed are dropped when read). provider
-- and model name what wrote it.
CREATE TABLE sentence_explanations (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id),
    language TEXT NOT NULL,
    explanation_language TEXT NOT NULL,
    sentence TEXT NOT NULL,
    answer TEXT NOT NULL,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (user_id, language, explanation_language, sentence)
);
