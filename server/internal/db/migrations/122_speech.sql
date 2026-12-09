-- The natural voice (docs/contracts/speech/, plan docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md, task C1).
--
-- speech_packs is the registry of the pack type speech (docs/architecture/0008-pack-types.md): one row per Kokoro
-- speech pack (kokoro-ja, kokoro-zh). Its files live outside the database under <data>/packs/speech/<pack_id>/<version>/;
-- files is the manifest's file list (name, role, voice, bytes, sha256, as JSON) the installed files are checked
-- against, license_files the names of its licence files (a JSON array). state is ready, or files-missing when the
-- files are gone (a restored backup leaves them out): the pack is then reinstalled, never fetched on its own.
--
-- speech_clips is the shared cache of the clips the natural voice made (docs/contracts/speech/cache.json): one row
-- per WAV file under <data>/speech-cache/, keyed by an HMAC of the model, the voice, the speed and the token ids. No
-- text and no user column, ever: a clip is nobody's, and the per-user limits live in memory only. The cache is made
-- again on demand and is left out of server backups.
--
-- The administrator's switch for the natural voice is the server_meta key speech_enabled (absent: on, the default of
-- speech/fetch.json; nothing is offered until a pack is installed and the engine is present), where the other
-- server-wide switches live; no table for it (internal/speech: Enabled, SetEnabled).

CREATE TABLE speech_packs (
    id INTEGER PRIMARY KEY,
    pack_id TEXT NOT NULL UNIQUE,
    language TEXT NOT NULL,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    license TEXT NOT NULL,
    attribution TEXT NOT NULL,
    notice TEXT NOT NULL DEFAULT '',
    files TEXT NOT NULL DEFAULT '[]',
    license_files TEXT NOT NULL DEFAULT '[]',
    state TEXT NOT NULL DEFAULT 'ready' CHECK (state IN ('ready', 'files-missing')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE speech_clips (
    key TEXT PRIMARY KEY CHECK (length(key) = 64 AND key NOT GLOB '*[^0-9a-f]*'),
    bytes INTEGER NOT NULL CHECK (bytes > 0),
    seconds REAL NOT NULL CHECK (seconds >= 0),
    model_sha TEXT NOT NULL CHECK (length(model_sha) = 64),
    voice_sha TEXT NOT NULL CHECK (length(voice_sha) = 64),
    created_at TEXT NOT NULL,
    used_at TEXT NOT NULL
) WITHOUT ROWID;

CREATE INDEX speech_clips_lru ON speech_clips (used_at, key);
