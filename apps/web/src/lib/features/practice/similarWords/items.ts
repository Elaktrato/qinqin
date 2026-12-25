// The items of the similar-words drill (drill id `similar-words`; docs/contracts/drills/README.md, "Similar words"): one
// per group of the language's data, in the file's order. A question shows one example sentence of the group with its
// gap and translation, and the group's words to choose from. The example is the group's answers so far modulo its
// examples (every example in turn); the order of the choices is fixed by the item and that count, so a question looks
// the same when the page is opened again but changes from one question to the next. A wrong answer brings the group
// back sooner (its own schedule), so the pairs a learner mixes up come up most.

import { chineseScript } from '../lookAlikes/sets';
import { stableOrder } from '../grammarData/drillData';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import { primaryLanguage } from '#lib/languages/primary.ts';
import { GAP, type SimilarGroup, type SimilarWord, type SimilarWordsData } from './data';

export const SIMILAR_WORDS_DRILL = 'similar-words';

/** The drill's one mode: choose the word that fits the sentence. */
export const CHOOSE_MODE = 'choose';

export interface SimilarItemData {
	/** The group's words joined (知道 · 认识): the item's label. */
	name: string;
	/** The workspace language. */
	language: string;
	group: SimilarGroup;
	/** The example asked (its index in the group). */
	example: number;
	/** The group's words in the order shown (their `text`). */
	order: string[];
	/** The question: the item and the count it was built for. */
	question: string;
}

/** traditional: whether a workspace reads Chinese in traditional characters. */
const traditional = (language: string): boolean =>
	primaryLanguage(language) === 'zh' && chineseScript(language) === 'Hant';

/** wordIn: a word as the workspace writes it (traditional where it reads traditional and the data has the form). */
export const wordIn = (w: SimilarWord, language: string): string =>
	traditional(language) ? (w.hant ?? w.text) : w.text;

/** groupName: the group's words, as the workspace writes them. */
export const groupName = (g: SimilarGroup, language: string): string =>
	g.words.map((w) => wordIn(w, language)).join(' · ');

/** sentenceOf: an example sentence as the workspace writes it, split at its gap, and what fills the gap. */
export function sentenceOf(
	g: SimilarGroup,
	index: number,
	language: string
): { before: string; after: string; fill: string } {
	const e = g.examples[index];
	const hant = traditional(language);
	const [before, after] = (hant ? (e.hant ?? e.text) : e.text).split(GAP);
	const word = g.words.find((w) => w.text === e.word) as SimilarWord;
	return { before, after, fill: e.fill ?? wordIn(word, language) };
}

/** questionOf: the example and choice order of a group's question after `count` answers. */
export function questionOf(g: SimilarGroup, language: string, count: number): SimilarItemData {
	const seed = `${g.id}#${count}`;
	return {
		name: groupName(g, language),
		language,
		group: g,
		example: count % g.examples.length,
		order: stableOrder(
			g.words.map((w) => w.text),
			seed
		),
		question: seed
	};
}

/** similarItems: one item per group, each at its next question. */
export function similarItems(
	data: SimilarWordsData,
	answers: readonly DrillAnswer[],
	language: string = data.language
): DrillItem<SimilarItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === SIMILAR_WORDS_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	return data.groups.map((g) => ({ key: g.id, data: questionOf(g, language, count.get(g.id) ?? 0) }));
}

/** rightWord: the word (its `text`) that fills the question's gap. */
export const rightWord = (data: SimilarItemData): string => data.group.examples[data.example].word;

/** groupsWith: the groups that have `written` among their words (as written or in its traditional form). */
export function groupsWith(data: SimilarWordsData, written: string): SimilarGroup[] {
	return data.groups.filter((g) => g.words.some((w) => w.text === written || w.hant === written));
}
