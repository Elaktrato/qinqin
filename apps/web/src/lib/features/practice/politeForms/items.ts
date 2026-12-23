// The items of the polite-form drill (drill id `polite-forms`, Korean plan K19; docs/contracts/drills/README.md,
// "Grammar drills"): every verb and adjective of the Korean drill data in the polite present and the polite past
// (해요체), in two passes (the first verb's present, the second's past … then the other tense of each). A question
// shows the dictionary form and the tense and asks the form among up to four: the right one, the two most telling
// mistakes of its class (conjugate.ts: 덥어요 and 더와요 for 더워요) and the other tense's form, in an order fixed by the
// item. A mistake that is a real form of another common verb (the data's `otherVerbs`: 나요 and 났어요 of 나다 for 낫다,
// 져요 of 지다 for 짓다, 달아요 of 달다 for 닫다) is never offered. The item is `<dictionary form>:<tense>`.

import { stableOrder } from '../grammarData/drillData';
import type { KoreanDrillData } from '../grammarData/korean';
import type { DrillItem } from '../types';
import { mistakes, type PoliteTense } from './conjugate';

export const POLITE_FORMS_DRILL = 'polite-forms';

/** The mistakes offered besides the other tense. */
const MISTAKES = 2;

export interface PoliteFormItemData {
	verb: string;
	kind: 'verb' | 'adjective';
	tense: PoliteTense;
	answer: string;
	/** The choices, in the order shown. */
	choices: string[];
}

/** politeChoices: the right form, two mistakes and the other tense's form (distinct; no other verb's real form). */
export function politeChoices(
	verb: KoreanDrillData['verbs'][number],
	tense: PoliteTense,
	otherVerbForms: readonly string[] = []
): string[] {
	const answer = tense === 'present' ? verb.present : verb.past;
	const other = tense === 'present' ? verb.past : verb.present;
	const wrong = [...new Set(mistakes(verb.verb, verb.class, tense))].filter(
		(m) => m !== answer && m !== other && !otherVerbForms.includes(m)
	);
	return [answer, ...wrong.slice(0, MISTAKES), other];
}

/** politeFormItems: each verb in both tenses, in two passes of alternating tenses. */
export function politeFormItems(
	data: Pick<KoreanDrillData, 'verbs'> & Partial<Pick<KoreanDrillData, 'otherVerbForms'>>
): DrillItem<PoliteFormItemData>[] {
	const out: DrillItem<PoliteFormItemData>[] = [];
	for (const pass of [0, 1]) {
		data.verbs.forEach((verb, i) => {
			const tense: PoliteTense = (i + pass) % 2 === 0 ? 'present' : 'past';
			const key = `${verb.verb}:${tense}`;
			out.push({
				key,
				data: {
					verb: verb.verb,
					kind: verb.kind,
					tense,
					answer: tense === 'present' ? verb.present : verb.past,
					choices: stableOrder(politeChoices(verb, tense, data.otherVerbForms), key)
				}
			});
		});
	}
	return out;
}

/** isRight: the pick is the verb's form in the tense. */
export const isRight = (data: PoliteFormItemData, picked: string): boolean => picked === data.answer;
