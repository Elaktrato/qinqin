// The items of the sound-pair drill (drill id `sound-pairs`; docs/contracts/drills/README.md, "Sound pairs"): one per
// contrast of the language's data, in the file's order. A question plays one word of one of the contrast's sets with
// no text and shows the set's words to choose from. The set is the contrast's answers so far modulo its sets (every
// set in turn), the word played and the order of the choices are fixed by the item and that count, so they look the
// same when the page is opened again but change from one question to the next. A contrast of some regions only (Spain's
// s · z) is left out for a workspace language of another region (es-419).

import { stableOrder } from '../grammarData/drillData';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { DrillItem } from '../types';
import { askedIn, spoken, type SoundPairData, type SoundWord } from './data';

export const SOUND_PAIRS_DRILL = 'sound-pairs';

/** The drill's one mode: hear the word, choose it among its set. */
export const HEAR_MODE = 'hear';

export interface SoundPairItemData {
	/** The contrast's name (the item's label). */
	name: string;
	/** The workspace language (its region picks the voice: es-419 speaks with a Latin American voice). */
	language: string;
	/** The word played. */
	target: SoundWord;
	/** The set's words, in the order shown. */
	choices: SoundWord[];
	/** The question: the item and the count it was built for (a new question plays by itself again). */
	question: string;
}

/** questionOf: the set, word and order of a contrast's question after `count` answers. */
export function questionOf(
	key: string,
	name: string,
	language: string,
	sets: readonly SoundWord[][],
	count: number
): SoundPairItemData {
	const set = sets[count % sets.length];
	const seed = `${key}#${count}`;
	const bySpoken = new Map(set.map((w) => [spoken(w), w]));
	const order = stableOrder([...bySpoken.keys()], seed).map((s) => bySpoken.get(s) as SoundWord);
	const target = bySpoken.get(stableOrder([...bySpoken.keys()], `${seed}#play`)[0]) as SoundWord;
	return { name, language, target, choices: order, question: seed };
}

/** soundPairItems: one item per contrast, each at its next question. */
export function soundPairItems(
	data: SoundPairData,
	answers: readonly DrillAnswer[],
	language: string = data.language
): DrillItem<SoundPairItemData>[] {
	const count = new Map<string, number>();
	for (const a of answers) if (a.drill === SOUND_PAIRS_DRILL) count.set(a.item, (count.get(a.item) ?? 0) + 1);
	return data.contrasts
		.filter((c) => askedIn(c, language))
		.map((c) => ({ key: c.id, data: questionOf(c.id, c.name, language, c.sets, count.get(c.id) ?? 0) }));
}

/** isRight: the word picked is the word played (by what is said: a set never has two words that sound alike). */
export const isRight = (data: SoundPairItemData, picked: SoundWord): boolean => spoken(picked) === spoken(data.target);
