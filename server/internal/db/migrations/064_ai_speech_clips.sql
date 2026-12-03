-- #301: AI voices (docs/contracts/audio/). One row per clip an AI provider
-- made for a user; the audio lives at <data>/ai-speech/<user_id>/<key>.<ext>.
-- No text is stored: the key is a hash (audio/ai-voice.json cacheKey). A
-- cache of at most 200 MB per user (least recently used first): never in a
-- personal export or a server backup, deleted with the account.

CREATE TABLE ai_speech_clips (
    user_id INTEGER NOT NULL REFERENCES users(id),
    key TEXT NOT NULL CHECK (length(key) = 64),
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    voice TEXT NOT NULL,
    lang TEXT NOT NULL,
    media_type TEXT NOT NULL,
    ext TEXT NOT NULL CHECK (ext IN ('mp3', 'wav')),
    bytes INTEGER NOT NULL CHECK (bytes > 0),
    created_at TEXT NOT NULL,
    used_at TEXT NOT NULL,
    PRIMARY KEY (user_id, key)
);
CREATE INDEX ai_speech_clips_lru ON ai_speech_clips (user_id, used_at, key);
