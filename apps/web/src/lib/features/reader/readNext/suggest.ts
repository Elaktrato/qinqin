// The suggestion rule (#183; docs/contracts/readnext/suggest.json, a client rule): which counted texts are at the
// right difficulty for the learner's target, in which order, and what a list shows. Pure.

/** What the rule reads of a candidate. */
export interface Scored {
	key: string;
	tokens: number;
	known: number;
	percent: number;
	newWords: number;
}

/** right: at the target to three points above, with something new; hard: below; easy: above, or nothing new. */
export type Band = 'right' | 'hard' | 'easy';

export interface Ranked<C extends Scored> {
	candidate: C;
	band: Band;
}

/** How far above the target the right band reaches. */
export const BAND_WIDTH = 3;
/** How many a list shows when nothing is right. */
export const FALLBACK_COUNT = 3;

/**
 * Whether a text is hard (below the target), right (up to BAND_WIDTH above it with a new word) or easy for the
 * learner.
 */
export function bandOf(c: Scored, target: number): Band {
	if (c.percent < target) return 'hard';
	if (c.percent <= Math.min(target + BAND_WIDTH, 100) && c.newWords >= 1) return 'right';
	return 'easy';
}

/** |100·known/tokens − target| as an exact fraction (numerator over tokens), compared without rounding. */
function distance(c: Scored, target: number): { n: number; d: number } {
	return { n: Math.abs(100 * c.known - target * c.tokens), d: c.tokens };
}

/** rankCandidates: right first, then the others; each by distance to the target, new words, tokens, key. */
export function rankCandidates<C extends Scored>(candidates: readonly C[], target: number): Ranked<C>[] {
	const ranked = candidates.map((candidate) => ({ candidate, band: bandOf(candidate, target) }));
	return ranked.sort((x, y) => {
		const a = x.candidate;
		const b = y.candidate;
		const bands = Number(x.band !== 'right') - Number(y.band !== 'right');
		if (bands !== 0) return bands;
		const da = distance(a, target);
		const db = distance(b, target);
		const byDistance = da.n * db.d - db.n * da.d;
		if (byDistance !== 0) return byDistance;
		return a.newWords - b.newWords || a.tokens - b.tokens || (a.key < b.key ? -1 : a.key > b.key ? 1 : 0);
	});
}

/** shownCandidates: the right ones (at most limit); when none is right, the nearest few, as a fallback. */
export function shownCandidates<C extends Scored>(
	ranked: readonly Ranked<C>[],
	limit: number
): { items: Ranked<C>[]; fallback: boolean } {
	const right = ranked.filter((r) => r.band === 'right');
	if (right.length > 0) return { items: right.slice(0, limit), fallback: false };
	const items = ranked.slice(0, Math.min(FALLBACK_COUNT, limit));
	return { items, fallback: items.length > 0 };
}
