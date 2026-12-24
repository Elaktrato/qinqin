// The data of the grammar drills (#722, Russian plan R9; docs/contracts/drills/README.md, "Grammar drills"): per study
// language, the aspect pairs the `aspect-pairs` drill asks and the verbs kept out of its wrong choices, the sentence
// frames of the `case-endings` drill (one per case, `___` the gap) with the form a preposition before the gap takes
// (о → об, с → со), the words the noun drills leave out (in both, in one drill, or in one case) and the nouns a case
// is asked of when only some are (the dative). Written for the
// project (CC BY-SA 4.0) and reviewed by agents acting as native teachers (REVIEW.md). A file with a problem is never
// used: the drills then have no items.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { stripStress } from '#lib/languages/stress.ts';

/** The cases a frame asks, in table order (the nominative is the word shown). */
export const FRAME_CASES = ['genitive', 'dative', 'accusative', 'instrumental', 'prepositional'] as const;
export type FrameCase = (typeof FRAME_CASES)[number];

/** The gap of a frame. */
export const GAP = '___';

/** The noun drills a skip list names. */
export type NounDrill = 'genders' | 'case-endings';

/** The words the noun drills leave out, by their letters without stress marks, lowercased. */
export interface SkipLists {
	/** Left out of both drills (numerals, adverbs and pronouns tagged as nouns, greetings). */
	all: Set<string>;
	genders: Set<string>;
	/** Left out of every case question. */
	'case-endings': Set<string>;
	/** Left out of one case's questions. */
	cases: Record<FrameCase, Set<string>>;
}

/** A preposition right before a frame's gap that takes another form before some words (о → об, с → со). */
export interface PrepositionForm {
	form: string;
	/** The other form comes before an answer form, lowercased without stress marks, that this matches … */
	before: RegExp;
	/** … and for these nouns (dictionary forms, lowercased without stress marks: рот → со ртом). */
	words: Set<string>;
}

export interface DrillData {
	language: string;
	skip: SkipLists;
	/** The cases asked only of the nouns listed (the dative: Мы ра́ды ___ fits people, food, weather, events, gifts). */
	askOnly: Partial<Record<FrameCase, Set<string>>>;
	/** [imperfective, perfective], stressed; every verb once. */
	aspectPairs: [string, string][];
	/** Verbs (without stress marks) never offered as a wrong choice, and per asked verb those not offered for it. */
	distractors: { never: Set<string>; notFor: Map<string, Set<string>> };
	/** One sentence per case, stressed, with one gap. */
	caseFrames: Record<FrameCase, string>;
	/** The preposition right before the gap (without stress marks) → its other form. */
	prepositions: Map<string, PrepositionForm>;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const isFrameCase = (v: unknown): v is FrameCase => FRAME_CASES.includes(v as FrameCase);

/** No skip lists and no allow-lists: the noun drills of a language without drill data leave nothing out. */
export const NO_SKIPS: Pick<DrillData, 'skip' | 'askOnly'> = {
	skip: {
		all: new Set(),
		genders: new Set(),
		'case-endings': new Set(),
		cases: {
			genitive: new Set(),
			dative: new Set(),
			accusative: new Set(),
			instrumental: new Set(),
			prepositional: new Set()
		}
	},
	askOnly: {}
};

/** plain: a word's letters without stress marks, lowercased (the key of every list). */
export const plain = (s: string): string => stripStress(s).toLowerCase();

/** A list of words as a set of plain keys, or null. */
function wordSet(v: unknown): Set<string> | null {
	return Array.isArray(v) && v.every(isText) ? new Set(v.map(plain)) : null;
}

function parseSkip(raw: unknown): SkipLists | null {
	if (!isObject(raw) || !isObject(raw.cases)) return null;
	const all = wordSet(raw.all);
	const genders = wordSet(raw.genders);
	const caseEndings = wordSet(raw['case-endings']);
	if (all === null || genders === null || caseEndings === null) return null;
	if (!Object.keys(raw.cases).every(isFrameCase)) return null;
	const cases = {} as Record<FrameCase, Set<string>>;
	for (const c of FRAME_CASES) {
		const words = wordSet(raw.cases[c] ?? []);
		if (words === null) return null;
		cases[c] = words;
	}
	return { all, genders, 'case-endings': caseEndings, cases };
}

function parseAskOnly(raw: unknown): DrillData['askOnly'] | null {
	if (!isObject(raw)) return null;
	const out: DrillData['askOnly'] = {};
	for (const [c, words] of Object.entries(raw)) {
		const set = wordSet(words);
		if (!isFrameCase(c) || set === null) return null;
		out[c] = set;
	}
	return out;
}

function parseDistractors(raw: unknown): DrillData['distractors'] | null {
	if (!isObject(raw) || !isObject(raw.notFor)) return null;
	const never = wordSet(raw.never);
	if (never === null) return null;
	const notFor = new Map<string, Set<string>>();
	for (const [verb, words] of Object.entries(raw.notFor)) {
		const set = wordSet(words);
		if (set === null) return null;
		notFor.set(plain(verb), set);
	}
	return { never, notFor };
}

function parsePrepositions(raw: unknown): Map<string, PrepositionForm> | null {
	if (!isObject(raw)) return null;
	const out = new Map<string, PrepositionForm>();
	for (const [word, v] of Object.entries(raw)) {
		if (!isObject(v) || !isText(v.form) || !isText(v.before)) return null;
		const words = wordSet(v.words);
		if (words === null) return null;
		let before: RegExp;
		try {
			before = new RegExp(v.before, 'u');
		} catch {
			return null;
		}
		out.set(plain(word), { form: v.form, before, words });
	}
	return out;
}

/** parseDrillData: a drill data file, or null when anything in it is wrong. */
export function parseDrillData(raw: unknown): DrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false) return null;
	if (!isText(raw.language) || !isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '')
		return null;
	const { aspectPairs, caseFrames } = raw;
	const skip = parseSkip(raw.skip);
	const askOnly = parseAskOnly(raw.askOnly);
	const distractors = parseDistractors(raw.distractors);
	const prepositions = parsePrepositions(raw.prepositions);
	if (skip === null || askOnly === null || distractors === null || prepositions === null) return null;
	if (!Array.isArray(aspectPairs)) return null;
	const seen = new Set<string>();
	const pairs: [string, string][] = [];
	for (const p of aspectPairs) {
		if (!Array.isArray(p) || p.length !== 2 || !p.every(isText)) return null;
		for (const v of p) {
			if (seen.has(v)) return null;
			seen.add(v);
		}
		pairs.push([p[0], p[1]]);
	}
	if (!isObject(caseFrames) || Object.keys(caseFrames).length !== FRAME_CASES.length) return null;
	const frames = {} as Record<FrameCase, string>;
	for (const c of FRAME_CASES) {
		const f = caseFrames[c];
		if (!isText(f) || f.split(GAP).length !== 2) return null;
		frames[c] = f;
	}
	return { language: raw.language, skip, askOnly, aspectPairs: pairs, distractors, caseFrames: frames, prepositions };
}

/**
 * skipped: whether a noun drill leaves out a word (its dictionary form, matched by its letters): for the case drill,
 * in the case `c` (a case's skip list, or its allow-list without the word), or in every case when `c` is not given.
 */
export function skipped(
	data: Pick<DrillData, 'skip' | 'askOnly'>,
	drill: NounDrill,
	written: string,
	c?: FrameCase
): boolean {
	const key = plain(written);
	const { skip } = data;
	if (skip.all.has(key) || skip[drill].has(key)) return true;
	if (drill !== 'case-endings' || c === undefined) return false;
	const only = data.askOnly[c];
	return skip.cases[c].has(key) || (only !== undefined && !only.has(key));
}

/**
 * applyFrame: the case's frame around the gap for an answer `form` (stressed) of the noun `word`: the text before
 * and after the gap, the preposition right before the gap in its other form where the data says (о окне́ → об окне́,
 * с столо́м → со столо́м).
 */
export function applyFrame(
	data: Pick<DrillData, 'caseFrames' | 'prepositions'>,
	c: FrameCase,
	form: string,
	word: string
): { before: string; after: string } {
	const [head, after] = data.caseFrames[c].split(GAP);
	const m = /(\S+)(\s+)$/u.exec(head);
	const prep = m === null ? undefined : data.prepositions.get(plain(m[1]));
	if (m === null || prep === undefined) return { before: head, after };
	if (!prep.before.test(plain(form)) && !prep.words.has(plain(word))) return { before: head, after };
	return { before: head.slice(0, m.index) + prep.form + m[2], after };
}

/** A small stable hash (FNV-1a) of a string. */
function hash(s: string): number {
	let h = 0x811c9dc5;
	for (let i = 0; i < s.length; i++) {
		h ^= s.charCodeAt(i);
		h = Math.imul(h, 0x01000193) >>> 0;
	}
	return h;
}

/** stableOrder: `values` in an order fixed by `seed` (an item's choices look the same each time it is asked). */
export function stableOrder(values: readonly string[], seed: string): string[] {
	return values
		.map((v) => ({ v, h: hash(`${seed}\u0000${v}`) }))
		.sort((a, b) => a.h - b.h || (a.v < b.v ? -1 : a.v > b.v ? 1 : 0))
		.map((x) => x.v);
}

/** loadDrillData: the grammar drills' data of a workspace language's primary subtag, or null. */
export async function loadDrillData(language: string): Promise<DrillData | null> {
	const primary = primaryLanguage(language);
	if (primary === 'ru') return parseDrillData((await import('./ru.json')).default);
	return null;
}
