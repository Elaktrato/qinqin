-- The search key of a written form (#735, docs/contracts/languages/diacritics.json): in a language whose profile
-- folds diacritics (Portuguese), the form in lower case without accents, tilde or cedilla (café is cafe, ação acao),
-- so a learner who types cafe finds café; empty in every other language. lexicon.Store.Put writes it
-- (lang.FormFold); the index holds only the forms that have one.
ALTER TABLE forms ADD COLUMN fold TEXT NOT NULL DEFAULT '';

-- Forms written before this migration: a Portuguese one gets its key here (no Portuguese pack existed yet, but an
-- administrator may have added the language and its own words). SQLite's lower() folds only A-Z, so the letters
-- Portuguese marks are listed: what lang.FormFold gives for text in NFC.
UPDATE forms SET fold =
  replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(
  replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(
  replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(
  replace(replace(replace(replace(replace(replace(replace(replace(replace(replace(
  replace(replace(replace(replace(replace(replace(replace(replace(
    lower(text),
    'á', 'a'),
    'à', 'a'),
    'â', 'a'),
    'ã', 'a'),
    'ä', 'a'),
    'é', 'e'),
    'è', 'e'),
    'ê', 'e'),
    'ë', 'e'),
    'í', 'i'),
    'ì', 'i'),
    'î', 'i'),
    'ï', 'i'),
    'ó', 'o'),
    'ò', 'o'),
    'ô', 'o'),
    'õ', 'o'),
    'ö', 'o'),
    'ú', 'u'),
    'ù', 'u'),
    'û', 'u'),
    'ü', 'u'),
    'ç', 'c'),
    'ñ', 'n'),
    'Á', 'a'),
    'À', 'a'),
    'Â', 'a'),
    'Ã', 'a'),
    'Ä', 'a'),
    'É', 'e'),
    'È', 'e'),
    'Ê', 'e'),
    'Ë', 'e'),
    'Í', 'i'),
    'Ì', 'i'),
    'Î', 'i'),
    'Ï', 'i'),
    'Ó', 'o'),
    'Ò', 'o'),
    'Ô', 'o'),
    'Õ', 'o'),
    'Ö', 'o'),
    'Ú', 'u'),
    'Ù', 'u'),
    'Û', 'u'),
    'Ü', 'u'),
    'Ç', 'c'),
    'Ñ', 'n')
WHERE entry_id IN (SELECT id FROM entries WHERE language = 'pt' OR language LIKE 'pt-%' OR language LIKE 'pt\_%' ESCAPE '\');

CREATE INDEX idx_forms_fold ON forms (fold) WHERE fold != '';
