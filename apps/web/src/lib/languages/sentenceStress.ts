// Stress in Russian sentences (#719; plan ruling 8.4): the marks of a sentence on the word page and on cards come from
// the server's segmentation (POST /api/segment with readings: each match's stress reading, segment/stress.json), or
// from a stressed spelling the sentence carries itself (a pack's reading that strips to its text). They are code-point
// indices of the text, drawn by StressedText (lib/components); the text itself is never changed.

import type { SegmentMatch } from '#lib/api/types.ts';
import { segmentWithReadings } from '#lib/api/segment.ts';
import { stressedVowels } from './stress';

/** At most this many sentences' marks are kept per session; the oldest goes first. */
export const SENTENCE_STRESS_MAX = 400;

/**
 * stressMarksOf: the code-point indices of `text` the matches' stress readings mark (each match whose surface is the
 * text at its offsets), in order.
 */
export function stressMarksOf(text: string, matches: readonly SegmentMatch[]): number[] {
	const points = [...text];
	const out: number[] = [];
	for (const m of matches) {
		if (m.reading?.type !== 'stress' || points.slice(m.start, m.end).join('') !== m.surface) continue;
		for (const v of stressedVowels(m.surface, m.reading.value) ?? []) out.push(m.start + v);
	}
	return out.sort((a, b) => a - b);
}

/**
 * sentenceMarks: the marks of `text` in `lang`: those of `given` (a stressed spelling of the text) when it has one,
 * else the server's, remembered in `cache` (the session's). A failed request gives none and is not remembered.
 */
export function sentenceMarks(
	cache: Map<string, Promise<number[]>>,
	lang: string,
	text: string,
	given?: string | null
): Promise<number[]> {
	const own = given ? stressedVowels(text, given) : null;
	if (own !== null && own.length > 0) return Promise.resolve(own);
	const key = `${lang}\u0000${text}`;
	const held = cache.get(key);
	if (held) return held;
	const load = segmentWithReadings(lang, text).then(
		(matches) => stressMarksOf(text, matches),
		() => {
			cache.delete(key);
			return [];
		}
	);
	cache.set(key, load);
	while (cache.size > SENTENCE_STRESS_MAX) cache.delete(cache.keys().next().value as string);
	return load;
}
