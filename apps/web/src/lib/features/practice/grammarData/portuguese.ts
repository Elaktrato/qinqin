// The data of the European Portuguese grammar drills (#746, Portuguese plan P9; docs/contracts/drills/README.md,
// "Grammar drills"): the definite articles of each gender (the gender drill's choices, o and a, and the plural drill's
// os and as), the tenses the verb drill asks and one sentence frame per tense and person (`___` the gap), and the words
// the drills leave out (in all of them or in one). Written for the project (CC BY 4.0) and reviewed by agents acting as
// native European Portuguese teachers (REVIEW-pt.md). A file with a problem is never used: the drills then have no
// items. The words, genders, plurals and tables come from the installed pt-words at run time.

import type { Tense } from '#lib/entry/inflection.ts';
import { GAP } from './drillData';

/** The Portuguese drills a skip list names. */
export type PtDrill = 'genders' | 'plurals' | 'verb-forms';
const PT_DRILLS: readonly PtDrill[] = ['genders', 'plurals', 'verb-forms'];

/** The two genders of Portuguese, in the order the gender drill offers them. */
export const PT_GENDERS = ['m', 'f'] as const;
export type PtGender = (typeof PT_GENDERS)[number];

/** The persons the verb drill asks, in table order: eu, tu, ele, nós, eles (vós is not taught, #745). */
export const PT_PERSONS = ['1s', '2s', '3s', '1p', '3p'] as const;
export type PtPerson = (typeof PT_PERSONS)[number];

/** The tenses a verb drill file may name: the indicative's simple tenses of the tables. */
const VERB_TENSES = ['present', 'preterite', 'imperfect', 'pluperfect', 'future', 'conditional'] as const;
export type PtTense = (typeof VERB_TENSES)[number] & Tense;

export interface PtDrillData {
	language: string;
	/**
 * The words left out, by their letters (lowercased, accents kept): `all`, or per drill. In the gender and plural drills
 * an entry `word:detail` leaves out only the entries of the word with that gender (`cor:m`) or that plural (`cão:cãos`):
 * a homograph entry with a wrong article or plural, beside the right one (entry ids differ between servers).
 */
	skip: { all: Set<string> } & Record<PtDrill, Set<string>>;
	/** Each gender's definite article, singular and plural (o, os; a, as). */
	articles: Record<PtGender, { singular: string; plural: string }>;
	/** The tenses the verb drill asks, in the order of the file. */
	verbTenses: PtTense[];
	/** Per tense and person, one sentence with one gap. */
	verbFrames: Record<PtTense, Record<PtPerson, string>>;
}

const MAX_TEXT = 200;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** ptKey: a Portuguese word's key in the lists, lowercased with its accents kept (pôr is not por). */
export const ptKey = (s: string): string => s.normalize('NFC').toLowerCase();

function wordSet(v: unknown, details: boolean): Set<string> | null {
	if (!Array.isArray(v) || !v.every(isText)) return null;
	if (v.some((w) => w.split(':').length > (details ? 2 : 1) || w.split(':').some((part) => part.trim() === '')))
		return null;
	return new Set(v.map(ptKey));
}

/** The drills whose skip entries may name a detail (a gender, a plural). */
const DETAILED: ReadonlySet<PtDrill> = new Set(['genders', 'plurals']);

function parseSkip(raw: unknown): PtDrillData['skip'] | null {
	if (!isObject(raw) || !Object.keys(raw).every((k) => k === 'all' || PT_DRILLS.includes(k as PtDrill))) return null;
	const all = wordSet(raw.all ?? [], false);
	if (all === null) return null;
	const out = { all } as PtDrillData['skip'];
	for (const d of PT_DRILLS) {
		const set = wordSet(raw[d] ?? [], DETAILED.has(d));
		if (set === null) return null;
		out[d] = set;
	}
	return out;
}

function parseArticles(raw: unknown): PtDrillData['articles'] | null {
	if (!isObject(raw) || Object.keys(raw).length !== PT_GENDERS.length) return null;
	const out = {} as PtDrillData['articles'];
	for (const g of PT_GENDERS) {
		const pair = raw[g];
		if (!Array.isArray(pair) || pair.length !== 2 || !pair.every(isText)) return null;
		out[g] = { singular: pair[0], plural: pair[1] };
	}
	return out;
}

function parseFrames(rawTenses: unknown, rawFrames: unknown): Pick<PtDrillData, 'verbTenses' | 'verbFrames'> | null {
	if (!Array.isArray(rawTenses) || rawTenses.length === 0 || !isObject(rawFrames)) return null;
	if (new Set(rawTenses).size !== rawTenses.length) return null;
	if (!rawTenses.every((t) => VERB_TENSES.includes(t))) return null;
	const tenses = rawTenses as PtTense[];
	if (Object.keys(rawFrames).length !== tenses.length) return null;
	const frames = {} as Record<PtTense, Record<PtPerson, string>>;
	for (const tense of tenses) {
		const rows = rawFrames[tense];
		if (!isObject(rows) || Object.keys(rows).length !== PT_PERSONS.length) return null;
		const out = {} as Record<PtPerson, string>;
		for (const p of PT_PERSONS) {
			const f = rows[p];
			if (!isText(f) || f.split(GAP).length !== 2) return null;
			out[p] = f;
		}
		frames[tense] = out;
	}
	return { verbTenses: tenses, verbFrames: frames };
}

/** parsePtDrillData: a Portuguese drill data file, or null when anything in it is wrong. */
export function parsePtDrillData(raw: unknown): PtDrillData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.humanReviewed !== false) return null;
	if (!isText(raw.language) || !isText(raw.license) || typeof raw.attribution !== 'string' || raw.attribution === '')
		return null;
	const skip = parseSkip(raw.skip);
	const articles = parseArticles(raw.articles);
	const verbs = parseFrames(raw.verbTenses, raw.verbFrames);
	if (skip === null || articles === null || verbs === null) return null;
	return { language: raw.language, skip, articles, ...verbs };
}

/**
 * ptSkipped: whether a Portuguese drill leaves out a word (its dictionary form, by its letters), or the entry of the
 * word with this `detail` (its gender in the gender drill, its plural in the plural drill).
 */
export function ptSkipped(data: Pick<PtDrillData, 'skip'>, drill: PtDrill, written: string, detail?: string): boolean {
	const key = ptKey(written);
	if (data.skip.all.has(key) || data.skip[drill].has(key)) return true;
	return detail !== undefined && data.skip[drill].has(`${key}:${ptKey(detail)}`);
}

/** loadPtDrillData: the Portuguese grammar drills' data for a workspace language, or null for another language. */
export async function loadPtDrillData(language: string): Promise<PtDrillData | null> {
	const primary = language.trim().toLowerCase().split(/[-_]/)[0];
	if (primary === 'pt') return parsePtDrillData((await import('./pt.json')).default);
	return null;
}
