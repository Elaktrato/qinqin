// The conjugation drill's items (docs/contracts/drills/README.md: `<entryId>:<family>`): the learner's studied
// Japanese words, first reviewed first, each with the families switched on that it has. A question asks one form of
// the family (it rotates with the item's answers) and is recognised first and after a wrong answer, produced
// otherwise.

import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { FAMILY_FORMS, isConjugationFamily, type ConjugationFamily } from '#lib/exercises/conjugationSettings.ts';
import type { DrillItem } from '../types';
import type { ConjugationWord } from './words';

export const CONJUGATION_DRILL = 'conjugation';

export type ConjugationMode = 'produce' | 'recognise';

export interface ConjugationItemData {
	word: ConjugationWord;
	family: ConjugationFamily;
	form: string;
	mode: ConjugationMode;
}

/** A conjugation drill's item key: `<entryId>:<family>` (a table language's family is a tense). */
export function itemKey(entryId: number, family: string): string {
	return `${entryId}:${family}`;
}

/** Reads a conjugation item key; null when it is malformed or names an unknown family. */
export function parseItemKey(key: string): { entryId: number; family: ConjugationFamily } | null {
	const m = /^([1-9][0-9]*):(.+)$/.exec(key);
	if (m === null || !isConjugationFamily(m[2])) return null;
	return { entryId: Number(m[1]), family: m[2] };
}

/** studiedEntryIds: the entries of the workspace's word cards that have a review, in the order of their first review. */
export function studiedEntryIds(history: Pick<StudyHistory, 'cards' | 'reviews'>): number[] {
	const entryOf = new Map(history.cards.filter((c) => c.entryKind !== 'character').map((c) => [c.id, c.entryId]));
	const first = new Map<number, string>();
	for (const r of history.reviews) {
		const entry = entryOf.get(r.payload.cardId);
		if (entry === undefined) continue;
		const at = first.get(entry);
		if (at === undefined || r.ts < at) first.set(entry, r.ts);
	}
	return [...first.entries()].sort((a, b) => (a[1] < b[1] ? -1 : a[1] > b[1] ? 1 : a[0] - b[0])).map(([id]) => id);
}

/** Words marked known the drill takes at most, after the studied ones (each one is a base to load). */
export const KNOWN_CAP = 500;

/**
 * drillEntryIds: the words the drill asks about: the studied ones (studiedEntryIds), then the words marked known
 * without a card (Setup's "I know up to N4"), at most KNOWN_CAP of them in the order they were marked.
 */
export function drillEntryIds(history: Pick<StudyHistory, 'cards' | 'reviews' | 'known'>): number[] {
	const studied = studiedEntryIds(history);
	const seen = new Set(studied);
	const out = [...studied];
	let taken = 0;
	for (const id of history.known ?? []) {
		if (taken === KNOWN_CAP) break;
		if (seen.has(id)) continue;
		seen.add(id);
		out.push(id);
		taken++;
	}
	return out;
}

/** questionOf: the form and the direction of the next question of a word × family, from the item's answers. */
export function questionOf(
	word: ConjugationWord,
	family: ConjugationFamily,
	answers: readonly DrillAnswer[]
): { form: string; mode: ConjugationMode } {
	const forms = FAMILY_FORMS[family].filter((f) => (word.forms[f]?.length ?? 0) > 0);
	const key = itemKey(word.id, family);
	const mine = answers.filter((a) => a.drill === CONJUGATION_DRILL && a.item === key);
	const last = mine.at(-1);
	return {
		form: forms[mine.length % Math.max(forms.length, 1)] ?? FAMILY_FORMS[family][0],
		mode: last === undefined || last.grade === 1 ? 'recognise' : 'produce'
	};
}

/** conjugationItems: word × switched-on family, in the words' order, families in family order. */
export function conjugationItems(
	entryIds: readonly number[],
	words: ReadonlyMap<number, ConjugationWord>,
	families: readonly ConjugationFamily[],
	answers: readonly DrillAnswer[]
): DrillItem<ConjugationItemData>[] {
	const out: DrillItem<ConjugationItemData>[] = [];
	for (const id of entryIds) {
		const word = words.get(id);
		if (word === undefined) continue;
		for (const family of families) {
			if (!word.families.includes(family)) continue;
			const { form, mode } = questionOf(word, family, answers);
			if ((word.forms[form]?.length ?? 0) === 0) continue;
			out.push({ key: itemKey(id, family), data: { word, family, form, mode } });
		}
	}
	return out;
}
