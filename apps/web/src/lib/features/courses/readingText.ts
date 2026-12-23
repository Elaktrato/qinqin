// The reading lesson's text (#222, Ruling 23): the unit's text cut into plain runs and the words the segmenter found,
// each word with its reading when the learner has not reached it (not met in a lesson, not marked known), and the
// list of those words for their glosses. A function word (`function`, #348) never gets a reading. A set phrase the
// learner has reached (a course word of several words, as Portuguese bom dia or faz favor) counts as reached where it
// stands in the text whole, although the segmenter reads it a word at a time. Offsets are code points, as the
// segmenter counts them. Pure.

import type { Course } from '#lib/api/courses.ts';
import type { SegmentMatch } from '#lib/api/types.ts';
import { markIndex, shiftMarks, type MarkAt } from '#lib/languages/stress.ts';

export interface ReadingPart {
	text: string;
	/** The word's entry; null for a plain run. */
	entryId: number | null;
	/** The reading shown over an unreached word; null otherwise. */
	reading: { type: string; value: string } | null;
}

/** Reached: what the learner has reached: entry ids, and the set phrases (course words of several words, bom dia). */
export interface Reached {
	ids: ReadonlySet<number>;
	phrases: readonly string[];
}

/**
 * Cuts a reading lesson's text into plain runs and found words, each word with its reading until the learner reached
 * it.
 */
export function readingParts(text: string, matches: readonly SegmentMatch[], reached: Reached): ReadingPart[] {
	const chars = [...text];
	const inPhrase = phraseSpans(chars, reached.phrases);
	const out: ReadingPart[] = [];
	let at = 0;
	const plain = (to: number) => {
		if (to > at) out.push({ text: chars.slice(at, to).join(''), entryId: null, reading: null });
	};
	for (const match of [...matches].sort((a, b) => a.start - b.start)) {
		const entry = match.entries[0];
		if (entry === undefined || match.start < at || match.end > chars.length || match.end <= match.start) continue;
		plain(match.start);
		// A function word (a particle, the copula) is never unreached (docs/contracts/segment/).
		const reading =
			!match.function && !reached.ids.has(entry.id) && !inPhrase(match.start, match.end) && match.reading
				? { type: match.reading.type, value: match.reading.value }
				: null;
		out.push({ text: chars.slice(match.start, match.end).join(''), entryId: entry.id, reading });
		at = match.end;
	}
	plain(chars.length);
	return out;
}

/**
 * phraseSpans: where the phrases stand in the text as whole words (case aside); the returned test says whether
 * [start, end) lies inside one of them.
 */
function phraseSpans(chars: readonly string[], phrases: readonly string[]): (start: number, end: number) => boolean {
	const lower = chars.map((c) => c.toLowerCase());
	const letter = (i: number) => i >= 0 && i < lower.length && /\p{L}|\p{M}/u.test(lower[i] ?? '');
	const spans: [number, number][] = [];
	for (const phrase of phrases) {
		const want = [...phrase].map((c) => c.toLowerCase());
		if (want.length === 0) continue;
		for (let i = 0; i + want.length <= lower.length; i++) {
			if (letter(i - 1) || letter(i + want.length)) continue;
			if (want.every((c, k) => lower[i + k] === c)) spans.push([i, i + want.length]);
		}
	}
	return (start, end) => spans.some(([s, e]) => start >= s && end <= e);
}

/** unreachedEntries: the words shown with a reading, each entry once, in text order. */
export function unreachedEntries(
	parts: readonly ReadingPart[]
): { entryId: number; text: string; reading: { type: string; value: string } }[] {
	const seen = new Set<number>();
	const out: { entryId: number; text: string; reading: { type: string; value: string } }[] = [];
	for (const p of parts) {
		if (p.entryId === null || p.reading === null || seen.has(p.entryId)) continue;
		seen.add(p.entryId);
		out.push({ entryId: p.entryId, text: p.text, reading: p.reading });
	}
	return out;
}

/**
 * reachedWords: what the learner has reached: the course words met in a lesson and the entries marked known, and
 * among them the set phrases (forms of several words, bom dia).
 */
export function reachedWords(
	course: Course | null | undefined,
	met: Iterable<string> | undefined,
	known: readonly number[] | undefined
): Reached {
	if (!course || !met) return { ids: new Set<number>(), phrases: [] };
	const keys = new Set(met);
	const known_ = new Set(known ?? []);
	const ids = new Set(known_);
	const phrases = new Set<string>();
	for (const s of course.sections)
		for (const u of s.units)
			for (const w of u.words) {
				if (!keys.has(w.key) && !known_.has(w.entryId)) continue;
				ids.add(w.entryId);
				if (/\s/u.test(w.form.trim())) phrases.add(w.form.trim());
			}
	return { ids, phrases: [...phrases] };
}

/**
 * partMarks: the stress marks of a text (code-point indices of the whole text, #725) cut to its parts: for each part,
 * the marks that fall in it, counted from the part's start.
 */
export function partMarks(parts: readonly ReadingPart[], marks: readonly MarkAt[]): MarkAt[][] {
	let at = 0;
	return parts.map((p) => {
		const len = [...p.text].length;
		const own = shiftMarks(
			marks.filter((m) => markIndex(m) >= at && markIndex(m) < at + len),
			-at
		);
		at += len;
		return own;
	});
}
