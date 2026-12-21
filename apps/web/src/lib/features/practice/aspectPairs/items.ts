// The items of the aspect-pair drill (drill id `aspect-pairs`, #722; docs/contracts/drills/README.md, "Grammar
// drills"): the verbs of the learner's studied cards that the drill data lists in an aspect pair (matched by the
// entry's stressed spelling, so пи́сать is not писа́ть), in the order of their first review. The question shows the
// verb and asks its partner of the other aspect, among four verbs of that aspect from the list: the partner and three
// others, none of them a partner the verb's own grammar attr names (учи́ть: вы́учить, научи́ть, обучи́ть), chosen and
// ordered by the item, so a question looks the same each time. The item is the verb's entry id.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { stripStress } from '#lib/languages/stress.ts';
import type { DrillItem } from '../types';
import { stableOrder, type DrillData } from '../grammarData/drillData';
import { stressOf } from '../genders/items';

export const ASPECT_PAIRS_DRILL = 'aspect-pairs';

/** The choices of a question. */
export const CHOICES = 4;

export interface AspectItemData {
	written: string;
	stressed: string;
	/** The aspect of the verb shown; the answer has the other one. */
	aspect: 'imperfective' | 'perfective';
	gloss: string;
	/** Its partner, stressed. */
	answer: string;
	/** The four choices, stressed, in the order shown. */
	choices: string[];
}

const plain = (s: string): string => stripStress(s).toLowerCase();

/** aspectItems: the listed verbs of `ids` (in that order), each with its partner and choices. */
export function aspectItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<DrillData, 'aspectPairs'>
): DrillItem<AspectItemData>[] {
	const imperfectives = data.aspectPairs.map((p) => p[0]);
	const perfectives = data.aspectPairs.map((p) => p[1]);
	const out: DrillItem<AspectItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const g = wordGrammarOf(base.attrs);
		if (g === null || g.pos !== 'verb') continue;
		const stressed = stressOf(base);
		if (stressed === '') continue;
		const pair = data.aspectPairs.find((p) => p[0] === stressed || p[1] === stressed);
		if (pair === undefined) continue;
		const aspect = pair[0] === stressed ? 'imperfective' : 'perfective';
		const answer = aspect === 'imperfective' ? pair[1] : pair[0];
		const not = new Set([plain(stressed), plain(answer), ...g.aspectPartners.map(plain)]);
		const pool = (aspect === 'imperfective' ? perfectives : imperfectives).filter((v) => !not.has(plain(v)));
		const key = String(id);
		const choices = stableOrder([answer, ...stableOrder(pool, key).slice(0, CHOICES - 1)], `${key}:order`);
		out.push({
			key,
			data: { written: base.written, stressed, aspect, gloss: base.glosses?.[0] ?? '', answer, choices }
		});
	}
	return out;
}

/** isRight: the pick is the verb's partner. */
export function isRight(data: AspectItemData, picked: string): boolean {
	return picked === data.answer;
}
