// One hear-the-pitch answer (contract 195): the learner heard a word and chose a downstep among the patterns of its
// mora count (0 heiban, 1 atamadaka, ..., n odaka; docs/contracts/pitch/patterns.json). A downstep the pitch pack gives
// the reading is right. Heiban and odaka differ only on a following particle, which a word said alone does not have,
// so either is right for the other (and the answer says so); anything else is Again.

import { pattern, type PitchKind } from '#lib/pitch/pitch.ts';
import type { ReviewGrade } from '#lib/studycore/types.ts';
import type { PitchWord } from './words';

/** The drill's one mode: hear the word, choose its pattern. */
export const HEAR_MODE = 'hear';

/** One choice of a word of `morae` morae: its downstep, kind and H/L letters (a letter per mora and the particle). */
export interface PitchChoice {
	downstep: number;
	kind: PitchKind;
	pattern: string;
}

/** choicesOf: the patterns a word of `morae` morae can have, downstep 0 to `morae`. */
export function choicesOf(morae: number): PitchChoice[] {
	const out: PitchChoice[] = [];
	for (let d = 0; d <= morae; d++) {
		const p = pattern(morae, d);
		if (p !== null) out.push({ downstep: d, kind: p.kind, pattern: p.pattern });
	}
	return out;
}

export interface PitchCheck {
	chosen: number;
	correct: boolean;
	/** Right only because heiban and odaka sound the same alone. */
	alike: boolean;
	grade: ReviewGrade;
}

/** checkPitch: the verdict of a chosen downstep for a word. */
export function checkPitch(chosen: number, word: Pick<PitchWord, 'downsteps' | 'morae'>): PitchCheck {
	const n = word.morae.length;
	const exact = word.downsteps.includes(chosen);
	const alike =
		!exact && ((chosen === 0 && word.downsteps.includes(n)) || (chosen === n && word.downsteps.includes(0)));
	const correct = exact || alike;
	return { chosen, correct, alike, grade: correct ? 3 : 1 };
}
