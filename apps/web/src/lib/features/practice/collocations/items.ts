// The items of the collocation drill (drill id `collocations`; docs/contracts/collocations/README.md, "The drill's
// words"): the typical phrases of the learner's studied words, from POST /api/drills/collocations/words (500 ids a
// request), in the order of the words' first review and the pack's order of their phrases. The item is
// `<entryId>:<phrase>` with `_` for each run of white space (`7:eine_Entscheidung_treffen`), so a phrase keeps its
// schedule when a pack update adds, drops or reorders phrases; a phrase too long for a key is left out. A question hides the partner in the phrase
// and offers the server's four choices in their order. The answer is read defensively: a word or phrase that breaks
// the shape is dropped.

import type { api as apiFn } from '#lib/api/client.ts';
import { decodeCollocation, splitAtPartner, type Collocation } from '#lib/entry/collocations.ts';
import type { DrillItem } from '../types';
import { validItemKey } from '#lib/studycore/drills.ts';

type Api = typeof apiFn;

export const COLLOCATIONS_DRILL = 'collocations';

/** The ids a request asks for (the route takes 1 to 500). */
const CHUNK = 500;

/** How many choices a question shows. */
const CHOICES = 4;

export interface CollocationItemData extends Collocation {
	/** The word the phrase belongs to, and its language. */
	word: string;
	language: string;
	/** The four choices in the order shown, the partner among them. */
	choices: string[];
	/** The phrase around the partner: [before, after]. */
	frame: [string, string];
}

/** One word of the answer with its phrases. */
export interface DrillWord {
	id: number;
	word: string;
	language: string;
	phrases: (Collocation & { choices: string[] })[];
}

const record = (v: unknown): Record<string, unknown> | null =>
	typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Record<string, unknown>) : null;

const text = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '';

/** parseDrillWords reads the route's answer; a malformed answer is no words. */
export function parseDrillWords(raw: unknown): DrillWord[] {
	const list = record(raw)?.words;
	if (!Array.isArray(list)) return [];
	const out: DrillWord[] = [];
	for (const w of list) {
		const r = record(w);
		if (r === null || typeof r.id !== 'number' || !Number.isSafeInteger(r.id) || r.id <= 0 || !text(r.word))
			continue;
		const phrases: DrillWord['phrases'] = [];
		for (const p of Array.isArray(r.collocations) ? r.collocations : []) {
			const c = decodeCollocation(p);
			const choices = record(p)?.choices;
			if (c === null || !Array.isArray(choices)) continue;
			const texts = choices.filter(text);
			if (texts.length !== CHOICES || new Set(texts).size !== CHOICES || !texts.includes(c.partner)) continue;
			phrases.push({ ...c, choices: texts });
		}
		if (phrases.length > 0)
			out.push({ id: r.id, word: r.word, language: text(r.language) ? r.language : '', phrases });
	}
	return out;
}

/** loadDrillWords asks for the drill's words among `ids` (500 a request, one after the other). */
export async function loadDrillWords(api: Api, ids: readonly number[]): Promise<DrillWord[]> {
	const out: DrillWord[] = [];
	for (let i = 0; i < ids.length; i += CHUNK) {
		out.push(
			...parseDrillWords(
				await api<unknown>('/api/drills/collocations/words', {
					method: 'POST',
					body: { ids: ids.slice(i, i + CHUNK) }
				})
			)
		);
	}
	return out;
}

/** collocationItems: the items of the words, in their order and their phrases' order. */
export function collocationItems(words: readonly DrillWord[]): DrillItem<CollocationItemData>[] {
	const out: DrillItem<CollocationItemData>[] = [];
	const seen = new Set<number>();
	for (const w of words) {
		if (seen.has(w.id)) continue;
		seen.add(w.id);
		for (const p of w.phrases) {
			const key = `${w.id}:${p.phrase.trim().replace(/\s+/g, '_')}`;
			if (!validItemKey(key)) continue;
			const [before, , after] = splitAtPartner(p);
			out.push({
				key,
				data: { ...p, word: w.word, language: w.language, frame: [before, after] }
			});
		}
	}
	return out;
}
