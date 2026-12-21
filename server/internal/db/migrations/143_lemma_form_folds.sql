-- The search key of a form index row (#741, docs/contracts/lemma/README.md "Form index packs"): in a language whose
-- profile folds diacritics (Portuguese), the form in lower case without accents, tilde or cedilla (lang.FormFold:
-- pôde and pode share pode), so a typed answer can ask which inflected forms differ from it only in their marks
-- (lemmaforms.Others); empty in every other language, whose rows the index leaves out. lemmaforms.Import writes it;
-- no Portuguese form index pack existed before this migration.
ALTER TABLE lemma_forms ADD COLUMN fold TEXT NOT NULL DEFAULT '';

CREATE INDEX idx_lemma_forms_fold ON lemma_forms (fold) WHERE fold != '';
