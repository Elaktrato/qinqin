-- Spanish search keys (#207, Spanish plan S1; docs/contracts/languages/diacritics.json): Spanish's profile now folds
-- diacritics like Portuguese's (migration 141), so a learner who types arbol finds árbol and nino niño (after the
-- forms written as typed: ano before año). lexicon.Store.Put writes the key of every form stored from now on
-- (lang.FormFold); the Spanish forms stored before (the es-demo pack, a learner's own words) get it here, with the
-- same letter list as migration 141.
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
WHERE entry_id IN (SELECT id FROM entries WHERE language = 'es' OR language LIKE 'es-%' OR language LIKE 'es\_%' ESCAPE '\');
