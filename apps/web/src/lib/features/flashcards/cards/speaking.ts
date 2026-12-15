// Speaking cards (#136, docs/contracts/cards/speaking.json): the learner says the word, records it on the device and
// compares it with the model. What a take is compared with and judged on, and the one line of advice the card shows
// above the grades. The advice is never a grade (#213: no score is shown).

import { cleanReadings, eligibleForTone, pinyinReadings } from '#lib/exercises/tones.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import type { ListeningSound } from './listening';

/** What the take is drawn against: the model's pitch line (a clip), or the learner's own line alone. */
export type SpeakingCompare = 'model' | 'self';
/** What is judged: Mandarin tones, the Japanese downstep, or nothing. */
export type SpeakingJudge = 'tones' | 'accent' | null;

export interface SpeakingFeedback {
	compare: SpeakingCompare;
	judge: SpeakingJudge;
}

type Reading = { type: string; value: string };

/** How many tone marks a pinyin text carries (a syllable has at most one; the neutral tone none). */
function toneMarks(value: string): number {
	return (value.normalize('NFD').match(/[\u0300\u0301\u0304\u030C]/g) ?? []).length;
}

/**
 * speakingPinyin: the first pinyin reading that parses as clean toned pinyin (the tone card's rule) and is cut into
 * its syllables (more tone marks than syllables is run-together pinyin, "gùxiāng": its syllables cannot be told
 * apart, so its tones are not judged), or null.
 */
export function speakingPinyin(readings: readonly Reading[]): string | null {
	for (const value of pinyinReadings(readings)) {
		const clean = cleanReadings([value]);
		if (clean.length > 0 && toneMarks(value) <= clean[0].length) return value;
	}
	return null;
}

/**
 * speakingFeedback: a clip's pitch can be tracked, so it is compared with; so is a voice whose audio can be had (the
 * AI voice's clip, the server's natural voice, or the device voice spoken into a file in the Android app, #519). The page's speech synthesis
 * cannot be captured, so with only that voice (or no model) the learner's line stands alone. Tones are judged in a
 * tonal language with a clean toned pinyin reading, the downstep in a kana language with pitch-accent data.
 */
export function speakingFeedback(input: {
	language: string;
	model: ListeningSound;
	readings: readonly Reading[];
	/** How many pitch-accent patterns the entry has (#182). */
	accents: number;
	/** The voice's speech can be had as audio (#519): the AI voice, the natural voice, or the device voice in the Android app. */
	voiceAudio?: boolean;
}): SpeakingFeedback {
	const compare: SpeakingCompare =
		input.model === 'clip' || (input.model === 'voice' && input.voiceAudio === true) ? 'model' : 'self';
	const profile = profileOf(input.language);
	let judge: SpeakingJudge = null;
	if (eligibleForTone(input.language, pinyinReadings(input.readings)) && speakingPinyin(input.readings) !== null)
		judge = 'tones';
	else if (profile.kana && input.accents > 0) judge = 'accent';
	return { compare, judge };
}

/** One syllable's tone verdict as the advice reads it (lib/speaking/mandarin.ts SyllableVerdict). */
export interface SyllableOutcome {
	text: string;
	expected: number;
	heard: number | null;
	match: boolean | null;
}

/** What the analysis of a take found, as the advice reads it. */
export interface TakeOutcome {
	/** The take could not be decoded or analysed. */
	failed: boolean;
	/** Stage 1, when there was a model clip. */
	comparison?: { sure: boolean };
	/** Stage 2, Mandarin. */
	tones?: { sure: boolean; syllables: readonly SyllableOutcome[] };
	/** Stage 2, Japanese. */
	accent?: { match: boolean | null };
}

export type SpeakingAdvice =
	| { id: 'before' | 'unsure' | 'tonesRight' | 'accent' | 'accentRight' | 'compare' | 'self' }
	| { id: 'tone'; syllable: string; heard: number; expected: number };

/** speakingAdvice: the line above the grades (`advice` cases): kind, specific when the analysis is, never a grade. */
export function speakingAdvice(take: TakeOutcome | null): SpeakingAdvice {
	if (take === null) return { id: 'before' };
	if (take.failed) return { id: 'unsure' };
	if (take.tones) {
		const wrong = take.tones.syllables.find((s) => s.match === false && s.heard !== null);
		if (wrong) return { id: 'tone', syllable: wrong.text, heard: wrong.heard as number, expected: wrong.expected };
		const judged = take.tones.syllables.filter((s) => s.match !== null);
		if (take.tones.sure && judged.length > 0 && judged.every((s) => s.match === true)) return { id: 'tonesRight' };
		return { id: 'unsure' };
	}
	if (take.accent && take.accent.match !== null) return { id: take.accent.match ? 'accentRight' : 'accent' };
	if (take.comparison) return { id: take.comparison.sure ? 'compare' : 'unsure' };
	return { id: 'self' };
}
