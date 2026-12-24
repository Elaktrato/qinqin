// The items of the Malay counting-word drill (drill id `classifiers`; docs/contracts/drills/README.md, "Grammar
// drills"): the nouns of the learner's studied cards that the drill data lists (by the entry's letters), in the order
// of the first review; the item is the entry id. A question counts the noun with a number from dua to sembilan (tiga
// ___ kucing), fixed by the item, and offers four counting words: the noun's usual one and three it does not take, never
// one the data accepts for the noun, and never buah for a noun counted with neither orang nor ekor (buah counts things
// in general), in an order fixed by the item.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { stableOrder } from '../grammarData/drillData';
import type { Classifier, MalayDrillData } from '../grammarData/malay';
import type { DrillItem } from '../types';

export const CLASSIFIERS_DRILL = 'classifiers';

/** The numbers a question counts with (satu takes the prefix se-: seekor, so it is not asked). */
export const NUMBERS = ['dua', 'tiga', 'empat', 'lima', 'enam', 'tujuh', 'lapan', 'sembilan'] as const;

/** The general counting word for things. */
const GENERAL = 'buah';

const CHOICES = 4;

export interface ClassifierItemData {
	noun: string;
	gloss: string;
	number: string;
	/** The noun's usual counting word. */
	answer: string;
	/** Every counting word the noun takes. */
	accepted: string[];
	/** The four counting words with what each counts, in the order shown. */
	choices: Classifier[];
}

function numberOf(key: string): string {
	return stableOrder([...NUMBERS], `${key}:number`)[0];
}

/** classifierItems: the listed nouns of `ids` (in that order), each with its number and choices. */
export function classifierItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<MalayDrillData, 'classifiers' | 'counted'>
): DrillItem<ClassifierItemData>[] {
	const out: DrillItem<ClassifierItemData>[] = [];
	const asked = new Set<string>();
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const noun = data.counted.get(base.written.trim().toLowerCase());
		if (noun === undefined || asked.has(noun.noun)) continue;
		asked.add(noun.noun);
		const key = String(id);
		const accepted = new Set(noun.classifiers.map((w) => w.toLowerCase()));
		const living = accepted.has('orang') || accepted.has('ekor');
		const pool = data.classifiers.filter(
			(c) => !accepted.has(c.word.toLowerCase()) && (living || c.word.toLowerCase() !== GENERAL)
		);
		if (pool.length < CHOICES - 1) continue;
		const byWord = new Map(data.classifiers.map((c) => [c.word, c]));
		const answer = byWord.get(noun.classifiers[0]);
		if (answer === undefined) continue;
		const wrong = stableOrder(
			pool.map((c) => c.word),
			key
		).slice(0, CHOICES - 1);
		const order = stableOrder([answer.word, ...wrong], `${key}:order`);
		out.push({
			key,
			data: {
				noun: noun.noun,
				gloss: noun.gloss,
				number: numberOf(key),
				answer: answer.word,
				accepted: [...noun.classifiers],
				choices: order.map((w) => byWord.get(w) as Classifier)
			}
		});
	}
	return out;
}

/** isRight: the pick is a counting word the noun takes. */
export function isRight(data: ClassifierItemData, picked: string): boolean {
	return data.accepted.includes(picked);
}
