-- The language a sentence pack translates its sentences into (its manifest's glossLanguage; English when the
-- manifest names none). An entry's examples put the sentences in the viewer's meaning language first, and of a
-- Tatoeba sentence two packs give, keep the copy in that language (fr-sentences-tatoeba-de and -en both file
-- "C'est ma maison."). The packs installed before it get the language from their id (the Tatoeba packs end in
-- -tatoeba-<code>); the next import of a pack writes it from the manifest. '' reads as English.
ALTER TABLE sentence_packs ADD COLUMN gloss_language TEXT NOT NULL DEFAULT '';

UPDATE sentence_packs SET gloss_language = substr(pack_id, length(pack_id) - 1)
WHERE pack_id GLOB '*-sentences-tatoeba-[a-z][a-z]';
