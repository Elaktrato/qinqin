// The data of the similar-words drill (drill id `similar-words`; docs/contracts/drills/README.md, "Similar words"): per
// study language, groups of two to four words with a similar meaning that learners mix up (Chinese 知道 · 认识, German
// wissen · kennen, Spanish ser · estar), each with a short gloss per word, a note on when to use which, and example
// sentences with a gap that only one of the words fills. Written for the project (CC BY-SA 4.0) and reviewed by agents
// acting as native teachers (REVIEW.md). The glosses, notes and translations are written in English and, where a file
// has them, in other interface languages (German explained in Croatian); a language a text lacks reads as English. A
// file with a problem is never used: the drill then has no items and entry pages show no comparison.

import { primaryLanguage } from '#lib/languages/primary.ts';

/** A text per interface language, English required. */
export type Localised = Readonly<Record<string, string>> & { readonly en: string };

/** A translation per interface language, none required (an English sentence needs no English translation). */
export type Translations = Readonly<Record<string, string>>;

/** One word of a group. */
export interface SimilarWord {
	/** The word as a dictionary writes it (simplified for Chinese). */
	text: string;
	/** The traditional form (Chinese), where it differs. */
	hant?: string;
	/** Its reading: pinyin for Chinese, kana for Japanese; none where the spelling is the reading. */
	reading?: string;
	/** What it means, short. */
	gloss: Localised;
}

/** One example: a sentence with one gap (`___`) that only `word` fills. */
export interface SimilarExample {
	text: string;
	/** The traditional sentence (Chinese). */
	hant?: string;
	/** The group word that fills the gap (its `text`). */
	word: string;
	/** The form in the gap where it is not the word as written (German weiß for wissen). */
	fill?: string;
	/** The sentence's translation, in the interface languages the file has (English unless the sentence is English). */
	meaning: Translations;
}

/** One group of words with a similar meaning: its item, its words, its note and its examples. */
export interface SimilarGroup {
	id: string;
	words: SimilarWord[];
	/** When to use which: one or two sentences. */
	note: Localised;
	examples: SimilarExample[];
}

export interface SimilarWordsData {
	language: string;
	groups: SimilarGroup[];
}

/** The gap of an example sentence. */
export const GAP = '___';

const MAX_WORD = 40;
const MAX_TEXT = 400;
const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const LANG = /^[a-z]{2,3}(-[A-Za-z]+)?$/;
const isText = (v: unknown, max: number): v is string =>
	typeof v === 'string' && v.trim() === v && v !== '' && v.length <= max;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** pick: the text in the interface `language` when it is written in it, else the English ('' when it has none). */
export function pick(text: Translations, language: string): string {
	const lang = primaryLanguage(language);
	return Object.hasOwn(text, lang) ? text[lang] : (text.en ?? '');
}

function parseTranslations(v: unknown): Translations | null {
	if (!isObject(v) || Object.keys(v).length === 0) return null;
	const out: Record<string, string> = {};
	for (const [k, s] of Object.entries(v)) {
		if (!LANG.test(k) || !isText(s, MAX_TEXT)) return null;
		out[k] = s;
	}
	return out;
}

function parseLocalised(v: unknown): Localised | null {
	const out = parseTranslations(v);
	return out !== null && typeof out.en === 'string' ? (out as Localised) : null;
}

function parseWord(v: unknown): SimilarWord | null {
	if (!isObject(v) || !isText(v.text, MAX_WORD)) return null;
	const gloss = parseLocalised(v.gloss);
	if (gloss === null) return null;
	const word: SimilarWord = { text: v.text, gloss };
	for (const key of ['hant', 'reading'] as const) {
		if (v[key] === undefined) continue;
		if (!isText(v[key], MAX_WORD)) return null;
		word[key] = v[key];
	}
	return word;
}

/** oneGap: a sentence with exactly one gap. */
const oneGap = (s: string): boolean => s.split(GAP).length === 2;

function parseExample(v: unknown, words: readonly SimilarWord[]): SimilarExample | null {
	if (!isObject(v) || !isText(v.text, MAX_TEXT) || !oneGap(v.text) || !isText(v.word, MAX_WORD)) return null;
	if (!words.some((w) => w.text === v.word)) return null;
	const meaning = parseTranslations(v.meaning);
	if (meaning === null) return null;
	const example: SimilarExample = { text: v.text, word: v.word, meaning };
	if (v.hant !== undefined) {
		if (!isText(v.hant, MAX_TEXT) || !oneGap(v.hant)) return null;
		example.hant = v.hant;
	}
	if (v.fill !== undefined) {
		if (!isText(v.fill, MAX_WORD)) return null;
		example.fill = v.fill;
	}
	return example;
}

function parseGroup(v: unknown): SimilarGroup | null {
	if (!isObject(v) || typeof v.id !== 'string' || !ID.test(v.id)) return null;
	if (!Array.isArray(v.words) || v.words.length < 2 || v.words.length > 4) return null;
	const words = v.words.map(parseWord);
	if (words.some((w) => w === null)) return null;
	const ws = words as SimilarWord[];
	if (new Set(ws.map((w) => w.text)).size !== ws.length) return null;
	const note = parseLocalised(v.note);
	if (note === null || !Array.isArray(v.examples)) return null;
	const examples = v.examples.map((e) => parseExample(e, ws));
	if (examples.some((e) => e === null)) return null;
	const es = examples as SimilarExample[];
	// Every word is the answer of at least one example, or the drill would never ask it.
	if (!ws.every((w) => es.some((e) => e.word === w.text))) return null;
	return { id: v.id, words: ws, note, examples: es };
}

/** parseSimilarWords: a file's data for `language`, or null when anything in it is wrong. */
export function parseSimilarWords(raw: unknown, language: string): SimilarWordsData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.license !== 'CC-BY-SA-4.0' || raw.language !== language) return null;
	if (!Array.isArray(raw.groups) || raw.groups.length === 0) return null;
	const groups: SimilarGroup[] = [];
	for (const g of raw.groups) {
		const parsed = parseGroup(g);
		if (parsed === null || groups.some((o) => o.id === parsed.id)) return null;
		groups.push(parsed);
	}
	return { language, groups };
}

/** The files, by primary language subtag (applies.ts lists the same languages; a test checks it). */
export const SIMILAR_WORD_FILES: Readonly<Record<string, () => Promise<{ default: unknown }>>> = Object.freeze({
	de: () => import('./de.json'),
	en: () => import('./en.json'),
	es: () => import('./es.json'),
	ja: () => import('./ja.json'),
	ko: () => import('./ko.json'),
	lt: () => import('./lt.json'),
	ms: () => import('./ms.json'),
	pt: () => import('./pt.json'),
	ru: () => import('./ru.json'),
	zh: () => import('./zh.json')
});

/** loadSimilarWords: the groups of a workspace language's primary subtag, or null (none, or a broken file). */
export async function loadSimilarWords(language: string): Promise<SimilarWordsData | null> {
	const primary = primaryLanguage(language);
	const file = SIMILAR_WORD_FILES[primary];
	if (file === undefined) return null;
	return parseSimilarWords((await file()).default, primary);
}
