// Stress in Russian sentences (#719; plan ruling 8.4): the marks of a sentence on the word page and on cards come from
// the server's segmentation (POST /api/segment with readings: each match's stress reading, segment/stress.json), or
// from a stressed spelling the sentence carries itself (a pack's reading that strips to its text). They are code-point
// indices of the text with their marks, drawn by StressedText (lib/components); the text itself is never changed.

import type { SegmentMatch } from '#lib/api/types.ts';
import { segmentWithReadings } from '#lib/api/segment.ts';
import { stressMarks, type StressMark } from './stress';

/** At most this many sentences' marks are kept per session; the oldest goes first. */
export const SENTENCE_STRESS_MAX = 400;

/**
 * stressMarksOf: the marks the matches' stress readings write into `text` (each match whose surface is the text at its
 * offsets): code-point indices and marks (the acute, or a Lithuanian grave or tilde), in order.
 */
export function stressMarksOf(text: string, matches: readonly SegmentMatch[]): StressMark[] {
	const points = [...text];
	const out: StressMark[] = [];
	for (const m of matches) {
		if (m.reading?.type !== 'stress' || points.slice(m.start, m.end).join('') !== m.surface) continue;
		for (const v of stressMarks(m.surface, m.reading.value) ?? [])
			out.push({ index: m.start + v.index, mark: v.mark });
	}
	return out.sort((a, b) => a.index - b.index);
}

/**
 * sentenceMarks: the marks of `text` in `lang`: those of `given` (a stressed spelling of the text) when it has one,
 * else the server's, remembered in `cache` (the session's). A failed request gives none and is not remembered.
 */
export function sentenceMarks(
	cache: Map<string, Promise<StressMark[]>>,
	lang: string,
	text: string,
	given?: string | null
): Promise<StressMark[]> {
	const own = given ? stressMarks(text, given) : null;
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
