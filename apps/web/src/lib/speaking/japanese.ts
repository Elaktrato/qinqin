// Stage 2 of #213 for Japanese: where the take's downstep (the fall from high to low) falls, against the word's
// pitch-accent pattern. #182 brings the pattern data (contract 128, docs/contracts/pitch/; `accentPatterns` in
// lib/pitch/answer.ts makes this shape from a reading's pitch): the mora after which the pitch falls.

import type { Contour } from './contour';
import type { StrictThresholds } from './strictness';
import { splitMorae } from '#lib/pitch/pitch.ts';

export interface PitchAccentPattern {
	/** The word's length in morae. */
	morae: number;
	/** The downstep: 0 none (heiban), n after the n-th mora (1 atamadaka, n = morae odaka). */
	downstep: number;
}

export type AccentKind = 'heiban' | 'atamadaka' | 'nakadaka' | 'odaka';
export type MoraPitch = 'H' | 'L';

/** accentKind: the name of a pattern. */
export function accentKind(p: PitchAccentPattern): AccentKind {
	if (p.downstep === 0) return 'heiban';
	if (p.downstep === 1) return 'atamadaka';
	return p.downstep >= p.morae ? 'odaka' : 'nakadaka';
}

/**
 * patternPitches: high or low for each mora and for a particle after the word (standard Tokyo pattern): the first
 * mora is low unless the downstep follows it; the morae up to the downstep are high, the rest low; the particle is
 * high only after a heiban word.
 */
export function patternPitches(p: PitchAccentPattern): { morae: MoraPitch[]; particle: MoraPitch } {
	const morae = Array.from({ length: p.morae }, (_, i): MoraPitch => {
		const n = i + 1;
		if (p.downstep === 1) return n === 1 ? 'H' : 'L';
		if (n === 1) return 'L';
		return p.downstep === 0 || n <= p.downstep ? 'H' : 'L';
	});
	return { morae, particle: p.downstep === 0 ? 'H' : 'L' };
}

/**
 * countMorae: the number of morae in a kana reading, by the mora rule of contract 128 (docs/contracts/pitch/morae.json:
 * small ゃ, ゅ, ょ, ぁ… join the mora before them; っ, ん and ー are morae of their own); 0 for a text that is not kana.
 */
export function countMorae(kana: string): number {
	return splitMorae(kana)?.length ?? 0;
}

export interface AccentFeedback {
	expected: PitchAccentPattern;
	/** The downstep heard (0 none), or null when the take has no voice. */
	heard: number | null;
	/** Right or wrong; null when not judged (unsure, or odaka against a take without a particle). */
	match: boolean | null;
	sure: boolean;
	/** The largest fall: where (seconds into the take) and how far (semitones); null when there is none. */
	fall: { at: number; size: number } | null;
}

/** A fall of at least this many semitones is a downstep; below NO_FALL there is none; between, unsure. */
const DOWNSTEP = 3;
const NO_FALL = 2;
/** #213's tuned values (How strict's Strict). */
export const TUNED_ACCENT = { downstep: DOWNSTEP, noFall: NO_FALL } as const;
/** The fall is measured from the highest point before to the lowest after, each within this many frames. */
const REACH = 8;
const MIN_VOICED = 10;

/** The contour with unvoiced frames bridged by straight lines (Japanese devoices many vowels and consonants). */
function bridged(contour: Contour): number[] {
	const st = contour.points.map((p) => p.st);
	const out = new Array<number>(st.length);
	let last = -1;
	for (let i = 0; i < st.length; i++) {
		const v = st[i];
		if (v === null) continue;
		if (last < 0) for (let k = 0; k < i; k++) out[k] = v;
		else
			for (let k = last + 1; k < i; k++)
				out[k] = (st[last] as number) + ((v - (st[last] as number)) * (k - last)) / (i - last);
		out[i] = v;
		last = i;
	}
	return out;
}

/**
 * judgeAccent: the take's largest fall, placed on the mora grid (the voiced span cut into equal morae). A fall in
 * the last half mora is the voice trailing off and is ignored, so an odaka word, whose fall comes only on a following
 * particle, cannot be told from heiban: it gets no verdict.
 */
export function judgeAccent(
	contour: Contour,
	pattern: PitchAccentPattern,
	thresholds: Pick<StrictThresholds, 'accentWrongFall' | 'accentWrongFlat'> = {
		accentWrongFall: DOWNSTEP,
		accentWrongFlat: NO_FALL
	}
): AccentFeedback {
	const voiced = contour.points.filter((p) => p.st !== null).length;
	if (voiced < MIN_VOICED || pattern.morae < 1)
		return { expected: pattern, heard: null, match: null, sure: false, fall: null };
	const st = bridged(contour);
	const times = contour.points.map((p) => p.time);
	const span = Math.max(1e-6, contour.end - contour.start);
	const lastAt = contour.end - span / pattern.morae / 2;

	let best = 0;
	let from = -1;
	let to = -1;
	for (let i = 0; i < st.length && times[i] <= lastAt; i++) {
		let before = -Infinity;
		let after = Infinity;
		for (let k = Math.max(0, i - REACH); k <= i; k++) before = Math.max(before, st[k]);
		for (let k = i; k <= Math.min(st.length - 1, i + REACH); k++) after = Math.min(after, st[k]);
		const fall = before - after;
		if (fall > best + 1e-9) {
			best = fall;
			from = i;
			to = i;
		} else if (Math.abs(fall - best) <= 1e-9 && to === i - 1) to = i;
	}

	const sure = best >= DOWNSTEP || best < NO_FALL;
	let heard = 0;
	let fall: AccentFeedback['fall'] = null;
	if (best >= DOWNSTEP) {
		const at = (times[from] + times[to]) / 2;
		fall = { at, size: best };
		heard = Math.min(pattern.morae, Math.max(1, Math.round(((at - contour.start) / span) * pattern.morae)));
	}
	const odakaUnheard = pattern.downstep >= pattern.morae && pattern.downstep > 0 && heard === 0;
	// A mistake is named only when it is as clear as the level asks (How strict): a downstep the word does not have
	// by a fall of at least accentWrongFall, a missing one by a fall under accentWrongFlat.
	const right = heard === pattern.downstep;
	const named = right || (heard > 0 ? best >= thresholds.accentWrongFall : best < thresholds.accentWrongFlat);
	const judged = sure && !odakaUnheard && named;
	return {
		expected: pattern,
		heard,
		match: judged ? right : null,
		sure: judged,
		fall
	};
}
