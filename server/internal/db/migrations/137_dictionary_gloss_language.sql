-- The gloss language of a dictionary: the language its meanings are written in (a language code like
-- dictionaries.language, from the pack manifest's glossLanguage). Every dictionary before it was English.
ALTER TABLE dictionaries ADD COLUMN gloss_language TEXT NOT NULL DEFAULT 'en';
