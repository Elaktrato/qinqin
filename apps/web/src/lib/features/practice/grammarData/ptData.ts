// The data of the Portuguese grammar drills (#746, Portuguese plan P9; docs/contracts/drills/README.md, "Grammar
// drills"): the articles the gender drill offers (o, a), the sentence frames of the `verb-forms` drill (one per tense
// and person, `___` the gap) and the words the drills leave out (in every drill or in one). Written for the project
// (CC BY 4.0) and reviewed by agents acting as native European Portuguese teachers (REVIEW.md). A file with a problem
// is never used: the drills then have no items.

import { GAP } from './drillData';

/** The tenses the verb-form drill asks, in table order. */
export const VERB_TENSES = ['present', 'preterite'] as const;
export type VerbTense = (typeof VERB_TENSES)[number];

/** The persons it asks: eu, tu, ele/ela, nós, eles/elas (vós is folded away in European Portuguese, P8.6). */
export const VERB_PERSONS = ['1s', '2s', '3s', '1p', '3p'] as const;
export type VerbPerson = (typeof VERB_PERSONS)[number];

/** The drills a skip list names. */
export const PT_DRILLS = ['genders', 'plurals', 'verb-forms'] as const;
export type PtDrill = (typeof PT_DRILLS)[number];

export interface PtDrillData {
	language: string;
	/** The definite article of each gender: the gender drill's choices. */
	articles: { m: string; f: string };
	/**
	 * The words left out, by their letters in lower case (accents kept): by both noun drills (`nouns`: words tagged as
	 * nouns that a learner meets as other words, não, ser) or by one drill.
	 */
	skip: Record<'nouns' | PtDrill, Set<string>>;
	/** One sentence per tense and person, with one gap. */
	verbFrames: Record<VerbTense, Record<VerbPerson, string>>;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const sameKeys = (o: Record<string, unknown>, keys: readonly string[]): boolean =>
	Object.keys(o).length === keys.length && keys.every((k) => k in o);

/** ptKey: a word's key in the lists, its letters in lower case (Portuguese accents are letters, kept). */
export const ptKey = (s: string): string => s.normalize('NFC').toLowerCase();

const SKIP_LISTS = ['nouns', ...PT_DRILLS] as const;

function wordSet(v: unknown): Set<string> | null {
	return Array.isArray(v) && v.every(isText) ? new Set(v.map(ptKey)) : null;
}

function parseSkip(raw: unknown): PtDrillData['skip'] | null {
	if (!isObject(raw) || !sameKeys(raw, SKIP_LISTS)) return null;
	const out = {} as PtDrillData['skip'];
	for (const k of SKIP_LISTS) {
		const set = wordSet(raw[k]);
		if (set === null) return null;
		out[k] = set;
	}
	return out;
}

function parseFrames(raw: unknown): PtDrillData['verbFrames'] | null {
	if (!isObject(raw) || !sameKeys(raw, VERB_TENSES)) return null;
	const out = {} as PtDrillData['verbFrames'];
	for (const t of VERB_TENSES) {
		const rows = raw[t];
		if (!isObject(rows) || !sameKeys(rows, VERB_PERSONS)) return null;
		const frames = {} as Record<VerbPerson, string>;
		for (const p of VERB_PERSONS) {
			const f = rows[p];
			if (!isText(f) || f.split(GAP).length !== 2) return null;
			frames[p] = f;
		}
		out[t] = frames;
	}
	return out;
}

/** parsePtDrillData: a Portuguese drill data file, or null when anything in it is wrong. */
export function parsePtDrillData(raw: unknown): PtDrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false) return null;
	if (!isText(raw.language) || !isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '')
		return null;
	const { articles } = raw;
	if (!isObject(articles) || !sameKeys(articles, ['m', 'f']) || !isText(articles.m) || !isText(articles.f))
		return null;
	const skip = parseSkip(raw.skip);
	const verbFrames = parseFrames(raw.verbFrames);
	if (skip === null || verbFrames === null) return null;
	return { language: raw.language, articles: { m: articles.m, f: articles.f }, skip, verbFrames };
}

/** ptSkipped: whether a drill leaves out a word (its dictionary form): its own list, and a noun drill's `nouns`. */
export function ptSkipped(data: Pick<PtDrillData, 'skip'>, drill: PtDrill, written: string): boolean {
	const key = ptKey(written);
	return (drill !== 'verb-forms' && data.skip.nouns.has(key)) || data.skip[drill].has(key);
}

/** splitFrame: a frame's text before and after its gap. */
export function splitFrame(frame: string): { before: string; after: string } {
	const [before, after] = frame.split(GAP);
	return { before, after };
}

/**
 * taughtEntry: an entry of Portugal or of both (pt-words' `variety` and `spelling` attrs): not a Brazilian word, a
 * spelling from before the 1990 agreement or another spelling, which the drills never teach (plan §4).
 */
export function taughtEntry(attrs: Readonly<Record<string, string>>): boolean {
	return attrs.variety !== 'BR' && attrs.variety !== 'pre1990' && (attrs.spelling ?? '') === '';
}

/** loadPtDrillData: the Portuguese drills' data of a workspace language's primary subtag, or null. */
export async function loadPtDrillData(language: string): Promise<PtDrillData | null> {
	const primary = language.trim().toLowerCase().split(/[-_]/)[0];
	if (primary === 'pt') return parsePtDrillData((await import('./pt.json')).default);
	return null;
}
