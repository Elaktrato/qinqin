// Ratings and comments on shared decks (#336, docs/contracts/shared-decks/ratings.json): the limits, the listing's
// sorts and the text rule the server applies, so the page refuses what the server would.
import type { SharedDeckSort } from '#lib/api/sharedDecks.ts';
import { formatNumber } from '#lib/i18n/format.ts';

export const STARS = [1, 2, 3, 4, 5] as const;
export const COMMENT_MAX = 1000;
export const SORTS: readonly SharedDeckSort[] = ['newest', 'rating', 'imports'];

// C0 and C1 controls (Go's unicode.IsControl); a line break is allowed.
const CONTROL = /[\u0000-\u0009\u000b-\u001f\u007f-\u009f]/u;

/** cleanComment: the text the server stores (line breaks as \n, trimmed), or null when it would refuse it. */
export function cleanComment(text: string): string | null {
	const s = text.replace(/\r\n?/g, '\n').trim();
	if (s === '' || Array.from(s).length > COMMENT_MAX || CONTROL.test(s)) return null;
	return s;
}

/** formatRating: a rating average in the format locale with at most one decimal ("4,5" in German, #376). */
export function formatRating(average: number): string {
	return formatNumber(average, { maximumFractionDigits: 1 });
}
