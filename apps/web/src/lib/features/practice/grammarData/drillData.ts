// The data of the grammar drills (#722, Russian plan R9; docs/contracts/drills/README.md, "Grammar drills"): per study
// language, the aspect pairs the `aspect-pairs` drill asks, the sentence frames of the `case-endings` drill (one per
// case, `___` the gap), the form a frame's word takes before a vowel letter (о → об), and the words both noun drills
// leave out. Written for the project (CC BY 4.0) and reviewed by agents acting as native teachers (REVIEW.md). A file
// with a problem is never used: the drills then have no items.

import { stripStress } from '#lib/languages/stress.ts';

/** The cases a frame asks, in table order (the nominative is the word shown). */
export const FRAME_CASES = ['genitive', 'dative', 'accusative', 'instrumental', 'prepositional'] as const;
export type FrameCase = (typeof FRAME_CASES)[number];

/** The gap of a frame. */
export const GAP = '___';

export interface DrillData {
	language: string;
	/** Stressed or written forms of the words the gender and case drills leave out (numerals, adverbs tagged nouns). */
	skip: string[];
	/** [imperfective, perfective], stressed; every verb once. */
	aspectPairs: [string, string][];
	/** One sentence per case, stressed, with one gap. */
	caseFrames: Record<FrameCase, string>;
	/** The word right before the gap → its form before a word that begins with one of `vowels` (о → об). */
	beforeVowel: Record<string, string>;
	vowels: string;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** parseDrillData: a drill data file, or null when anything in it is wrong. */
export function parseDrillData(raw: unknown): DrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false) return null;
	if (!isText(raw.language) || !isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '')
		return null;
	const { skip, aspectPairs, caseFrames, beforeVowel, vowels } = raw;
	if (!Array.isArray(skip) || !skip.every(isText)) return null;
	if (!Array.isArray(aspectPairs) || typeof vowels !== 'string') return null;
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
	if (!isObject(beforeVowel)) return null;
	const before: Record<string, string> = {};
	for (const [word, form] of Object.entries(beforeVowel)) {
		if (!isText(form)) return null;
		before[word] = form;
	}
	return {
		language: raw.language,
		skip: [...skip],
		aspectPairs: pairs,
		caseFrames: frames,
		beforeVowel: before,
		vowels
	};
}

/** skipped: whether the data leaves out a word (by its stressed or its written form). */
export function skipped(data: Pick<DrillData, 'skip'>, stressed: string, written: string): boolean {
	return data.skip.includes(stressed) || data.skip.includes(written);
}

/**
 * applyFrame: the case's frame around the gap for an answer `form` (stressed): the text before and after the gap,
 * the word right before the gap in its vowel form when `form` begins with a vowel letter (о окне́ → об окне́).
 */
export function applyFrame(data: DrillData, c: FrameCase, form: string): { before: string; after: string } {
	const [head, after] = data.caseFrames[c].split(GAP);
	const first = stripStress(form).charAt(0).toLowerCase();
	const m = /(\S+)(\s+)$/u.exec(head);
	if (m === null || first === '' || !data.vowels.includes(first)) return { before: head, after };
	const vowelForm = data.beforeVowel[stripStress(m[1])];
	if (vowelForm === undefined) return { before: head, after };
	return { before: head.slice(0, m.index) + vowelForm + m[2], after };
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
	const primary = language.trim().toLowerCase().split(/[-_]/)[0];
	if (primary === 'ru') return parseDrillData((await import('./ru.json')).default);
	return null;
}
