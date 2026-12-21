// The items of the aspect-pair drill (drill id `aspect-pairs`, #722; docs/contracts/drills/README.md, "Grammar
// drills"): the verbs of the learner's studied cards that the drill data lists in an aspect pair (matched by the
// entry's stressed spelling and its aspect, so neither пи́сать nor the perfective проводи́ть "see off" is a listed
// verb), in the order of their first review. The question shows the verb and asks its partner of the other aspect,
// among four verbs of that aspect from the list: the partner and three others, none of them a partner the verb's own
// grammar attr names (учи́ть: вы́учить, научи́ть, обучи́ть) or a verb the drill data keeps out (есть, a homograph;
// встать for станови́ться), reflexive (-ся) like the partner where the list has enough, one of them with the same
// ending as the verb or the partner where there is one (вы́брать for брать: the prefix is the point), chosen and
// ordered by the item, so a question looks the same each time. The item is the verb's entry id.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import type { DrillItem } from '../types';
import { plain, stableOrder, type DrillData } from '../grammarData/drillData';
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

const reflexive = (s: string): boolean => /с[яь]$/u.test(plain(s));

/** A verb's letters without stress marks and a final -ся/-сь. */
const stem = (s: string): string => plain(s).replace(/с[яь]$/u, '');

/** The length of the common ending of two words. */
function commonEnding(a: string, b: string): number {
	let n = 0;
	while (n < a.length && n < b.length && a[a.length - 1 - n] === b[b.length - 1 - n]) n++;
	return n;
}

/**
 * sameEnding: the first candidate (in the order given) with the longest
 * common ending with the verb or its partner, when it is 4 letters or more or -йти (вы́брать for брать, войти́ for
 * уйти́); else undefined.
 */
function sameEnding(candidates: readonly string[], verb: string, answer: string): string | undefined {
	let best: string | undefined;
	let bestLength = 0;
	for (const c of candidates) {
		const length = Math.max(commonEnding(stem(c), stem(verb)), commonEnding(stem(c), stem(answer)));
		const ok = length >= 4 || (length >= 3 && stem(c).endsWith('йти'));
		if (ok && length > bestLength) {
			best = c;
			bestLength = length;
		}
	}
	return best;
}

/** aspectItems: the listed verbs of `ids` (in that order), each with its partner and choices. */
export function aspectItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>,
	data: Pick<DrillData, 'aspectPairs' | 'distractors'>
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
		// A homograph of another aspect (проводи́ть, pf. “see off”) is not the listed verb.
		if (g.aspect !== aspect) continue;
		const answer = aspect === 'imperfective' ? pair[1] : pair[0];
		const not = new Set([
			plain(stressed),
			plain(answer),
			...g.aspectPartners.map(plain),
			...data.distractors.never,
			...(data.distractors.notFor.get(plain(stressed)) ?? [])
		]);
		const pool = (aspect === 'imperfective' ? perfectives : imperfectives).filter((v) => !not.has(plain(v)));
		const key = String(id);
		// Verbs in -ся with verbs in -ся, the others with the others, so the ending gives nothing away.
		const ordered = stableOrder(pool, key);
		const same = ordered.filter((v) => reflexive(v) === reflexive(answer));
		const alike = [...same, ...ordered.filter((v) => reflexive(v) !== reflexive(answer))];
		const near = sameEnding(same.length >= CHOICES - 1 ? same : alike, stressed, answer);
		const wrong = near === undefined ? alike : [near, ...alike.filter((v) => v !== near)];
		const choices = stableOrder([answer, ...wrong.slice(0, CHOICES - 1)], `${key}:order`);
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
