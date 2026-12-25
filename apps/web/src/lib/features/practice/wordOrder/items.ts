// The items of the word-order drill (drill id `word-order`; docs/contracts/drills/README.md, "Grammar drills"): one
// per sentence of the German drill data (grammarData/de.json), its id the item. The sentence's leading blocks the data
// fixes (none or one) are shown in place; the learner taps the other blocks into order. Commas are no blocks: the
// sentence shows them with the answer. The order is right when it is the sentence's, or one of its other accepted
// orders. Every sentence is a candidate from the start, A1 before A2 before B1, the topics taken in turn within a
// level. The blocks are shuffled by the item and its answers so far, never in the right order.

import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import { stableOrder } from '../grammarData/drillData';
import { capitalise, COMMA, LEVELS, type WordOrderRule, type WordOrderSentence } from '../grammarData/german';

export const WORD_ORDER_DRILL = 'word-order';

/** The drill's one mode: put the blocks in order. */
export const ORDER_MODE = 'order';

/** The text that joins the blocks of a given answer (`extra.given`). */
export const GIVEN_JOIN = ' ';

export interface WordOrderItemData {
	rule: WordOrderRule;
	/** The blocks shown in place at the start. */
	fixed: string[];
	/** The blocks to place, in the order shown. */
	tiles: string[];
	/** The right orders of the blocks to place (the sentence's first). */
	orders: string[][];
	/** The whole sentence, capitalised, with its commas and its last mark. */
	sentence: string;
	en: string;
	hr: string;
	/** The question: the item and its answers so far (a new question starts empty). */
	question: string;
}

/** sentenceText: blocks joined into a sentence, commas against the word before, the first letter capitalised. */
export function sentenceText(parts: readonly string[], end: string): string {
	return capitalise(parts.reduce((s, p) => (p === COMMA ? `${s},` : s === '' ? p : `${s} ${p}`), '')) + end;
}

/** The sentences by level, then the topics in turn within a level (each topic's sentences in the file's order). */
function introductionOrder(sentences: readonly WordOrderSentence[]): WordOrderSentence[] {
	const out: WordOrderSentence[] = [];
	for (const level of LEVELS) {
		const byRule = new Map<WordOrderRule, WordOrderSentence[]>();
		for (const s of sentences.filter((x) => x.level === level))
			byRule.set(s.rule, [...(byRule.get(s.rule) ?? []), s]);
		const queues = [...byRule.values()];
		while (queues.some((q) => q.length > 0))
			for (const q of queues) if (q.length > 0) out.push(q.shift() as WordOrderSentence);
	}
	return out;
}

/** wordOrderItems: every sentence, each at its next question. */
export function wordOrderItems(
	sentences: readonly WordOrderSentence[],
	answers: readonly DrillAnswer[]
): DrillItem<WordOrderItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === WORD_ORDER_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	return introductionOrder(sentences).map((s) => {
		const blocks = s.parts.filter((p) => p !== COMMA);
		const fixed = blocks.slice(0, s.fixed);
		const orders = [blocks, ...s.accept.map((a) => a.filter((p) => p !== COMMA))].map((o) => o.slice(s.fixed));
		const question = `${s.id}#${count.get(s.id) ?? 0}`;
		const keyed = orders[0].map((b, i) => `${i}\u0000${b}`);
		let tiles = stableOrder(keyed, question).map((k) => k.slice(k.indexOf('\u0000') + 1));
		// Never shown already in a right order: turn it by one.
		if (orders.some((o) => o.join('\n') === tiles.join('\n'))) tiles = [...tiles.slice(1), tiles[0]];
		return {
			key: s.id,
			data: {
				rule: s.rule,
				fixed,
				tiles,
				orders,
				sentence: sentenceText(s.parts, s.end),
				en: s.en,
				hr: s.hr,
				question
			}
		};
	});
}

/** isRight: the blocks placed are in one of the right orders. */
export const isRight = (data: WordOrderItemData, placed: readonly string[]): boolean =>
	data.orders.some((o) => o.length === placed.length && o.every((b, i) => b === placed[i]));
