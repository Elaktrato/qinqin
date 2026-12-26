// The language profiles (#199, docs/contracts/languages/profiles.json): one
// core definition per language of what it has: its script, readings,
// segmentation, tones, strokes, kana, script variants, the card kinds a
// session may hold and the practice modes. Availability checks read a
// profile instead of comparing language codes; reading code itself (pinyin,
// kana, deinflection) stays language code. The Go table is
// server/internal/lang/profile.go; both are pinned to the fixture.

import { primaryLanguage } from './primary';
import type { StudyCardKind } from '#lib/studycore/types.ts';

export type Script = 'han' | 'latin' | 'other';
export type PracticeMode = 'decks' | 'levels' | 'characterMap';
/**
 * How typed answers and search queries match besides case (#709, docs/contracts/languages/stress.json): `umlauts`
 * (German ä ö ü ß also typed ae oe ue ss), `stress` (stress marks ignored), `yo` (ё and е match each other);
 * Portuguese (#735, docs/contracts/languages/diacritics.json): `diacritics` (accents, tilde and cedilla ignored in
 * search; a typed slip in them is corrected unless it spells another word), `ao1990` (a spelling from before the 1990
 * agreement is taken as the current one: acção is ação); Russian: `pre1918` (a word printed before the 1918 reform is
 * looked up as today's spelling by the server, and searched as one: хлѣбъ is хлеб; offline/pre1918.ts); Korean (#209,
 * docs/contracts/languages/hangul.json): `hangul` (search in NFC, a form also found by its Revised Romanization and by
 * its initial consonants: saram and ㅅㄹ find 사람; hangul.ts).
 */
export type Folding = 'umlauts' | 'stress' | 'yo' | 'diacritics' | 'ao1990' | 'pre1918' | 'accents' | 'hangul';
/**
 * Where a noun's gender comes from for the gender aids: `article` (German's article reading), `grammar` (the entry's
 * `grammar` attr, Russian, #721, Portuguese, #745, and Spanish, #207), or none.
 */
export type GenderAid = 'article' | 'grammar' | '';
/** A grammar drill a profile can name (#722). */
export type GrammarDrill =
	| 'genders'
	| 'aspect-pairs'
	| 'case-endings'
	| 'plurals'
	| 'verb-forms'
	| 'affixes'
	| 'classifiers'
	| 'particles'
	| 'polite-forms'
	| 'number-readings'
	| 'cases'
	| 'adjective-endings'
	| 'separable-verbs'
	| 'word-order';

export interface LanguageProfile {
	/** The primary subtag, or `*` for the fallback. */
	code: string;
	script: Script;
	/** The reading systems an entry carries (`pinyin`, `kana`). */
	readings: readonly string[];
	/** The reading types that are romanisation (#284: `pinyin`, `bopomofo`, `romaji`), each with its own Show switch. */
	romanisations: readonly string[];
	/** `dictionary`: words are found by dictionary lookup (no spaces); `spaces`: by the spaces between them. */
	segmentation: 'dictionary' | 'spaces';
	tones: boolean;
	strokes: boolean;
	kana: boolean;
	/** Traditional/simplified script variants. */
	variants: boolean;
	cardKinds: readonly StudyCardKind[];
	practiceModes: readonly PracticeMode[];
	/** The scripts the writing-system trainer teaches (#204): ids of its script data. Empty: the trainer does not appear. */
	writingSystems: readonly string[];
	/** How typed answers and search queries match besides case (#709). */
	folding: readonly Folding[];
	/** The gender aids' source: gender colours, the articles drill, the article on a reverse card (#709). */
	genderAid: GenderAid;
	/**
	 * The Reader reads whole words (dictionary segmentation, a shipped lemmatizer table, or a form index pack: Russian's
	 * ru-forms, #728): word counts, word states, uploads.
	 */
	wordCounts: boolean;
	/** The translation exercises' AI review is written for the language. */
	translation: boolean;
	/** The server reads an unmatched word of an alphabet as a compound of dictionary words (not Portuguese, #735). */
	compounds: boolean;
	/**
	 * The Practice drills of the language's grammar that read its own drill data (#722): `genders` (a noun's masculine,
	 * feminine or neuter gender), `aspect-pairs` (a verb's aspect partner) and `case-endings` (a noun's case in a short
	 * sentence), Russian's; `genders` (by the article o or a, el or la), `plurals` (a noun's plural that is not just -s) and
	 * `verb-forms` (a verb's form for a person and tense), Portuguese's (#746) and Spanish's (#207); `affixes` (a verb's
	 * prefixed form, meN-, di- or ber-, in a sentence) and `classifiers` (a noun's counting word), Malay's; `particles`
	 * (이/가, 은/는 or 을/를 in a short frame), `polite-forms` (a verb's polite present or past from its class) and
	 * `number-readings` (a number with a counter, native or Sino-Korean), Korean's (#209); `cases` (der, die, das, den,
	 * dem or des in a frame), `adjective-endings`, `plurals` (by German plural patterns), `separable-verbs` and
	 * `word-order`, German's.
	 */
	grammarDrills: readonly GrammarDrill[];
	/**
	 * The object pronouns a clitic rule can take off a verb joined to it by a hyphen (Portuguese, #741: chama-se, fazê-lo),
	 * each with the part of speech of its dictionary entry; the server's lookup lists, after the verb, the pronoun each
	 * rule's reason names. Empty elsewhere.
	 */
	clitics: Readonly<Record<string, string>>;
	/**
	 * The dictionaries give IPA transcriptions (readings of type `ipa`) that follow the workspace's Show IPA on cards
	 * setting (Portuguese, #745, Spanish, #207, ipaCards.ts): never a hint on a card's front, shown with the answer
	 * unless the setting says never, and the first one in the lookup popup. German's IPA stays a plain reading.
	 */
	ipa: boolean;
	/**
	 * The language writes words of Chinese origin in Hangul and keeps their Han characters in the word's `origin` attr
	 * (Korean, #209 K9): a search of Han characters also finds the words whose origin holds them (學 finds 학교), and a
	 * character page lists those words instead of the words that start with the character.
	 */
	hanja: boolean;
	/**
	 * The particles a separable verb leaves at the end of its clause (German: "Er steht um sieben auf" is aufstehen). A
	 * lookup sends the clause around the word (lookupWindow.ts) and the server also finds the verb written with its
	 * particle. Empty elsewhere.
	 */
	separableParticles: readonly string[];
	/**
	 * The language writes a word cut short before a vowel with an apostrophe joined to the next word (Italian l'uomo,
	 * dell'acqua; French l'homme, qu'il) or ends a word with one (Italian po'): an apostrophe after a letter belongs to
	 * the word a lookup sends (lookupWindow.ts), and the server reads the pieces up to each apostrophe, and on each side of
	 * a hyphen between letters (French dit-il) (lemma/README.md, "Elided words"). English has it for its contractions,
	 * cut the other way and only before its clitics ('s, 'll, 've, 'm, 're, 'd, the apostrophe starting the clitic; n't
	 * before the n of a verb that takes it: did + n't), never at a hyphen; a lookup at a clitic's apostrophe answers it.
	 */
	elision: boolean;
}

/** German's separable verb particles (aufstehen, zurückgeben, kennenlernen); the inseparable prefixes are left out. */
const DE_PARTICLES: readonly string[] = [
	'ab',
	'an',
	'auf',
	'aus',
	'bei',
	'beisammen',
	'dabei',
	'dagegen',
	'daher',
	'dahin',
	'daneben',
	'dar',
	'daran',
	'darauf',
	'davon',
	'dazu',
	'dazwischen',
	'durch',
	'ein',
	'empor',
	'entgegen',
	'entlang',
	'entzwei',
	'fehl',
	'fern',
	'fest',
	'fort',
	'frei',
	'gegenüber',
	'heim',
	'her',
	'herab',
	'heran',
	'herauf',
	'heraus',
	'herbei',
	'herein',
	'hernieder',
	'herüber',
	'herum',
	'herunter',
	'hervor',
	'herzu',
	'hin',
	'hinab',
	'hinauf',
	'hinaus',
	'hindurch',
	'hinein',
	'hinterher',
	'hinüber',
	'hinunter',
	'hinweg',
	'hinzu',
	'hoch',
	'kaputt',
	'kennen',
	'kund',
	'los',
	'mit',
	'nach',
	'nieder',
	'offen',
	'preis',
	'statt',
	'teil',
	'um',
	'unter',
	'vor',
	'voran',
	'voraus',
	'vorbei',
	'vorher',
	'vorüber',
	'vorweg',
	'weg',
	'weiter',
	'wieder',
	'zu',
	'zurecht',
	'zurück',
	'zusammen',
	'zuvor',
	'über'
];

/** The Spanish object pronouns joined to an infinitive, a gerund or an affirmative imperative without a hyphen (#207: dámelo, levantarse). */
const ES_CLITICS: Readonly<Record<string, string>> = {
	me: 'pronoun',
	te: 'pronoun',
	se: 'pronoun',
	nos: 'pronoun',
	os: 'pronoun',
	lo: 'pronoun',
	la: 'pronoun',
	los: 'pronoun',
	las: 'pronoun',
	le: 'pronoun',
	les: 'pronoun'
};

/** The European Portuguese object pronouns a clitic rule names (#741; o for -lo and -no too), and two joined (mo, lho). */
const PT_CLITICS: Readonly<Record<string, string>> = {
	me: 'pronoun',
	te: 'pronoun',
	se: 'pronoun',
	nos: 'pronoun',
	vos: 'pronoun',
	lhe: 'pronoun',
	lhes: 'pronoun',
	o: 'pronoun',
	a: 'pronoun',
	os: 'pronoun',
	as: 'pronoun',
	mo: 'contraction',
	ma: 'contraction',
	mos: 'contraction',
	mas: 'contraction',
	to: 'contraction',
	ta: 'contraction',
	tos: 'contraction',
	tas: 'contraction',
	lho: 'contraction',
	lha: 'contraction',
	lhos: 'contraction',
	lhas: 'contraction'
};

const ALL_PRACTICE: readonly PracticeMode[] = ['decks', 'levels', 'characterMap'];
const PLAIN_KINDS: readonly StudyCardKind[] = [
	'vocab',
	'sentence',
	'reverse',
	'cloze',
	'read',
	'listening',
	'dictation',
	'speaking'
];

/** The profiles in the fixture's order; the fallback is last. */
export const PROFILES: readonly LanguageProfile[] = [
	{
		code: 'zh',
		script: 'han',
		readings: ['pinyin'],
		romanisations: ['pinyin', 'bopomofo'],
		segmentation: 'dictionary',
		tones: true,
		strokes: true,
		kana: false,
		variants: true,
		cardKinds: [
			'vocab',
			'sentence',
			'writing',
			'tone',
			'reverse',
			'cloze',
			'read',
			'listening',
			'dictation',
			'speaking'
		],
		practiceModes: ALL_PRACTICE,
		writingSystems: ['bopomofo'],
		folding: [],
		genderAid: '',
		wordCounts: true,
		translation: true,
		compounds: true,
		grammarDrills: [],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'ja',
		script: 'han',
		readings: ['kana'],
		romanisations: ['romaji'],
		segmentation: 'dictionary',
		tones: false,
		strokes: false,
		kana: true,
		variants: false,
		cardKinds: ['vocab', 'sentence', 'writing', 'reverse', 'cloze', 'read', 'listening', 'dictation', 'speaking'],
		practiceModes: ALL_PRACTICE,
		writingSystems: ['hiragana', 'katakana'],
		folding: [],
		genderAid: '',
		wordCounts: true,
		translation: true,
		compounds: true,
		grammarDrills: [],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'es',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['diacritics'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['genders', 'plurals', 'verb-forms'],
		clitics: ES_CLITICS,
		ipa: true,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'de',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['umlauts'],
		genderAid: 'article',
		wordCounts: true,
		translation: true,
		compounds: true,
		grammarDrills: ['cases', 'adjective-endings', 'plurals', 'separable-verbs', 'word-order'],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: DE_PARTICLES,
		elision: false
	},
	{
		code: 'ko',
		script: 'other',
		readings: ['pron'],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: ['hangul'],
		folding: ['hangul'],
		genderAid: '',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['particles', 'polite-forms', 'number-readings'],
		clitics: {},
		ipa: false,
		hanja: true,
		separableParticles: [],
		elision: false
	},
	{
		code: 'ru',
		script: 'other',
		readings: ['stress'],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: ['cyrillic'],
		folding: ['stress', 'yo', 'pre1918'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: true,
		grammarDrills: ['genders', 'aspect-pairs', 'case-endings'],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'pt',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['diacritics', 'ao1990'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['genders', 'plurals', 'verb-forms'],
		clitics: PT_CLITICS,
		ipa: true,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'lt',
		script: 'latin',
		readings: ['stress'],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['accents', 'diacritics'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: [],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'ms',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: [],
		genderAid: '',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['affixes', 'classifiers'],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	},
	{
		code: 'it',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['diacritics'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['genders', 'plurals', 'verb-forms'],
		clitics: {},
		ipa: true,
		hanja: false,
		separableParticles: [],
		elision: true
	},
	{
		code: 'fr',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['diacritics'],
		genderAid: 'grammar',
		wordCounts: true,
		translation: true,
		compounds: false,
		grammarDrills: ['genders', 'plurals', 'verb-forms'],
		clitics: {},
		ipa: true,
		hanja: false,
		separableParticles: [],
		elision: true
	},
	{
		code: 'en',
		script: 'latin',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: ['diacritics'],
		genderAid: '',
		wordCounts: true,
		translation: false,
		compounds: false,
		grammarDrills: [],
		clitics: {},
		ipa: true,
		hanja: false,
		separableParticles: [],
		elision: true
	},
	{
		code: '*',
		script: 'other',
		readings: [],
		romanisations: [],
		segmentation: 'spaces',
		tones: false,
		strokes: false,
		kana: false,
		variants: false,
		cardKinds: PLAIN_KINDS,
		practiceModes: ['decks', 'levels'],
		writingSystems: [],
		folding: [],
		genderAid: '',
		wordCounts: false,
		translation: false,
		compounds: true,
		grammarDrills: [],
		clitics: {},
		ipa: false,
		hanja: false,
		separableParticles: [],
		elision: false
	}
];

const FALLBACK = PROFILES[PROFILES.length - 1];

/** profileOf resolves a language code by its primary subtag (`zh-TW` → zh); any other code gets the fallback. */
export function profileOf(code: string): LanguageProfile {
	const primary = primaryLanguage(code);
	return PROFILES.find((p) => p.code === primary && p.code !== '*') ?? FALLBACK;
}

/** hasCharacterMap: the language offers the character map (Stats → Characters, the map widget): `practiceModes`. */
export function hasCharacterMap(code: string): boolean {
	return profileOf(code).practiceModes.includes('characterMap');
}

/** writingSystemsOf: the scripts the trainer teaches in a language (empty: no trainer): `writingSystems`. */
export function writingSystemsOf(code: string): readonly string[] {
	return profileOf(code).writingSystems;
}

/**
 * The reading types written in the word itself, not over it (plan ruling 8.4): Russian stress (молоко́). The Reader's
 * ruby, its size and the Han fonts are not theirs; they are drawn in the word (#719, lib/components/StressedText).
 */
const IN_WORD_READINGS: ReadonlySet<string> = new Set(['stress']);

/** isInWordReading: a reading of this type is the word itself with marks (stress), never a row or ruby of its own. */
export function isInWordReading(type: string): boolean {
	return IN_WORD_READINGS.has(type.trim().toLowerCase());
}

/**
 * The pronunciation readings written beside the word in brackets, never over the text: Korean `pron`, the standard
 * pronunciation in Hangul (plan K7, ruling 8.4). The Reader does not draw them: a Reader match is the lemma's entry,
 * and the lemma's sound is not the sound of the inflected form on the page.
 */
const BRACKET_READINGS: ReadonlySet<string> = new Set(['pron']);

/** isBracketReading: a reading of this type is shown as `[학꾜]` beside the word, never as ruby over it. */
export function isBracketReading(type: string): boolean {
	return BRACKET_READINGS.has(type.trim().toLowerCase());
}

/**
 * soundsAsWritten: a bracket reading (Korean `pron`) that is the written form itself, spaces aside. It is shown
 * nowhere: the standard pronunciation matters only where the sound differs from the spelling (plan ruling 8.4:
 * 학교 [학꾜], 값 [갑]; not 나무 [나무]).
 */
export function soundsAsWritten(reading: { type: string; value: string }, written: string): boolean {
	return isBracketReading(reading.type) && reading.value.replace(/\s+/g, '') === written.replace(/\s+/g, '');
}

/**
 * hasReadings: entries carry a reading system drawn over the text (pinyin, kana), so the reader's Display tab
 * applies: `readings`, without the readings written in the word (stress) or beside it (Korean `pron`).
 */
export function hasReadings(code: string): boolean {
	return profileOf(code).readings.some((r) => !IN_WORD_READINGS.has(r) && !BRACKET_READINGS.has(r));
}

/**
 * hasInWordReadings: entries carry a reading written in the word (Russian stress, #719): the Reader draws it in the
 * text by its readings setting, and every screen shows the word with it.
 */
export function hasInWordReadings(code: string): boolean {
	return profileOf(code).readings.some((r) => IN_WORD_READINGS.has(r));
}

/** folds: the language matches typed answers and search queries with `folding` (#709). */
export function folds(code: string | null | undefined, folding: Folding): boolean {
	return profileOf(code ?? '').folding.includes(folding);
}
