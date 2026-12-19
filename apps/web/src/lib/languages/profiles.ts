// The language profiles (#199, docs/contracts/languages/profiles.json): one
// core definition per language of what it has: its script, readings,
// segmentation, tones, strokes, kana, script variants, the card kinds a
// session may hold and the practice modes. Availability checks read a
// profile instead of comparing language codes; reading code itself (pinyin,
// kana, deinflection) stays language code. The Go table is
// server/internal/lang/profile.go; both are pinned to the fixture.

import type { StudyCardKind } from '#lib/studycore/types.ts';

export type Script = 'han' | 'latin' | 'other';
export type PracticeMode = 'decks' | 'levels' | 'characterMap';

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
}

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
		writingSystems: ['bopomofo']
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
		writingSystems: ['hiragana', 'katakana']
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
		writingSystems: []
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
		writingSystems: []
	},
	{
		code: 'ko',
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
		writingSystems: ['hangul']
	},
	{
		code: 'ru',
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
		writingSystems: ['cyrillic']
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
		writingSystems: []
	}
];

const FALLBACK = PROFILES[PROFILES.length - 1];

/** profileOf resolves a language code by its primary subtag (`zh-TW` → zh); any other code gets the fallback. */
export function profileOf(code: string): LanguageProfile {
	const primary = code.trim().toLowerCase().split(/[-_]/)[0] ?? '';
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

/** hasReadings: entries carry a reading system (pinyin, kana), so the reader's Display tab applies: `readings`. */
export function hasReadings(code: string): boolean {
	return profileOf(code).readings.length > 0;
}
