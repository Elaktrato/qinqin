-- Pronunciation feedback stage 3 (#430, docs/contracts/hearing/): a custom
-- AI endpoint may name a transcription model (an OpenAI-compatible
-- POST /audio/transcriptions, such as a Whisper server on the learner's
-- own machine). '' is none: the endpoint cannot hear.
ALTER TABLE ai_custom_providers ADD COLUMN hearing_model TEXT NOT NULL DEFAULT '';
