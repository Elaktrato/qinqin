-- Read the sentence (#184, docs/contracts/cards/read-sentence.json): an own
-- sentence's translation may be written by AI with the learner's own key; the
-- mark is the provider and the model (both '' for a typed translation, a pack
-- sentence's, or none). Existing rows get no mark.
ALTER TABLE sentences ADD COLUMN translation_ai_provider TEXT NOT NULL DEFAULT '';
ALTER TABLE sentences ADD COLUMN translation_ai_model TEXT NOT NULL DEFAULT '';
