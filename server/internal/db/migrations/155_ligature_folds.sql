-- The ligatures in search keys (docs/contracts/languages/diacritics.json, contract 323): lang.FormFold now writes
-- œ and æ as oe and ae (French cœur is coeur, encyclopædia encyclopaedia), so a learner who types coeur finds cœur.
-- The keys of forms installed before it are written the same way here; a key is already in lower case.
UPDATE forms SET fold = replace(replace(fold, 'œ', 'oe'), 'æ', 'ae') WHERE fold LIKE '%œ%' OR fold LIKE '%æ%';
UPDATE lemma_forms SET fold = replace(replace(fold, 'œ', 'oe'), 'æ', 'ae') WHERE fold LIKE '%œ%' OR fold LIKE '%æ%';
