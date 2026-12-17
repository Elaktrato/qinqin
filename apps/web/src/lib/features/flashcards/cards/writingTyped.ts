// Typed writing (docs/contracts/cards/writing-typed.json): a writing card answered on the keyboard instead of the pad,
// for a learner who cannot draw (keyboard only, a screen reader, low dexterity; accessibility check item 8). The
// learner types the card's written form with a keyboard or an input method (pinyin, kana); each character to write
// is checked against it. The workspace setting picks drawing or typing for every writing card; a card can switch
// before anything is drawn or typed.

import { profileOf } from '#lib/languages/profiles.ts';
import type { ReviewGrade, ReviewMeta } from '#lib/studycore/types.ts';
import type { CharOutcome } from '#lib/exercises/writing.ts';
import { markChars, normaliseDictation, type MarkedChar } from './dictation';

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const WRITING_SETTINGS_KEY = 'writing';

export type WritingAnswer = 'draw' | 'type';

export interface WritingSettings {
	/** How a writing card is answered: drawn stroke by stroke on the pad, or typed. */
	answer: WritingAnswer;
}

export const WRITING_DEFAULTS: Readonly<WritingSettings> = { answer: 'draw' };

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** readWritingSettings reads `settings.writing` member by member; anything invalid is that member's default. */
export function readWritingSettings(settings: Record<string, unknown> | null | undefined): WritingSettings {
	const stored = settings?.[WRITING_SETTINGS_KEY];
	const root = isObject(stored) ? stored : {};
	return { answer: root.answer === 'type' ? 'type' : 'draw' };
}

/** hasWritingCards: the language has writing cards (its profile), so Settings shows the choice. */
export function hasWritingCards(language: string): boolean {
	return profileOf(language).cardKinds.includes('writing');
}

/** writingPatch: the merge patch that changes how writing cards are answered (`PUT /api/workspaces/{id}`). */
export function writingPatch(answer: WritingAnswer): Record<string, unknown> {
	return { [WRITING_SETTINGS_KEY]: { answer } };
}

/** isTypedEmpty: nothing to check once normalised (white space, or only punctuation at the ends): Show answer. */
export function isTypedEmpty(typed: string): boolean {
	return normaliseDictation(typed) === '';
}

export interface TypedWritingCheck {
	/** right: the typed text is the written form; wrong: it is not; empty: nothing typed (the answer is shown). */
	verdict: 'right' | 'wrong' | 'empty';
	typedMarks: MarkedChar[];
	answerMarks: MarkedChar[];
	/** One per character to write, in order: a mistake when it is missing from the typed text, revealed when empty. */
	outcomes: CharOutcome[];
}

/**
 * checkTypedWriting: the typed text against the card's written form, both normalised like a dictation answer (NFKC,
 * lower case, no white space, no punctuation at either end). Only that written form is right, not a variant: the
 * card asks for the form it shows. The marks are dictation's (a longest common subsequence over code points); a
 * character to write is a mistake when any of its places in the written form is marked missing.
 */
export function checkTypedWriting(written: string, chars: readonly string[], typed: string): TypedWritingCheck {
	const answer = normaliseDictation(written);
	const text = normaliseDictation(typed);
	if (isTypedEmpty(typed)) {
		return {
			verdict: 'empty',
			typedMarks: [],
			answerMarks: [...answer].map((char) => ({ char, mark: 'missing' })),
			outcomes: chars.map((char) => ({ char, mistakes: 0, strokes: 1, revealed: true }))
		};
	}
	const { typedMarks, answerMarks } = markChars(text, answer);
	const outcomes = chars.map((char) => {
		const key = normaliseDictation(char);
		const missed = answerMarks.some((m) => m.char === key && m.mark === 'missing');
		return { char, mistakes: missed ? 1 : 0, strokes: 1, revealed: false };
	});
	return { verdict: text === answer ? 'right' : 'wrong', typedMarks, answerMarks, outcomes };
}

/**
 * typedWritingResult: right is Good (3), wrong is Again (1) with a mistake per missed character, nothing typed is
 * Again with a hint per character (the pad's Show strokes on each one).
 */
export function typedWritingResult(check: TypedWritingCheck): { suggested: ReviewGrade; meta: ReviewMeta } {
	if (check.verdict === 'empty') return { suggested: 1, meta: { mistakes: 0, hints: check.outcomes.length } };
	const mistakes = check.outcomes.reduce((sum, o) => sum + o.mistakes, 0);
	if (check.verdict === 'right') return { suggested: 3, meta: { mistakes: 0, hints: 0 } };
	return { suggested: 1, meta: { mistakes: Math.max(1, mistakes), hints: 0 } };
}
