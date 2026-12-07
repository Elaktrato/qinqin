// The words for what waits in the outbox (#455): "3 reviews and 2 new cards", for the status line, Settings → App
// and the sign-out prompt. Zero counts are left out; the parts are joined the locale's way (formatList).

import { formatList } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import type { QueuedCounts } from './outbox';

/** queuedItemsText: the non-zero counts as one list ("3 reviews, 2 new cards and 1 card change"); '' for none. */
export function queuedItemsText(counts: QueuedCounts): string {
	const parts: string[] = [];
	if (counts.reviews > 0) parts.push(t('study.outbox.items.reviews', { count: counts.reviews }));
	if (counts.newCards > 0) parts.push(t('study.outbox.items.newCards', { count: counts.newCards }));
	if (counts.changes > 0) parts.push(t('study.outbox.items.changes', { count: counts.changes }));
	return parts.length === 0 ? '' : formatList(parts);
}

/** onlyReviews: nothing but reviews waits (the wording of before #455 applies). */
export function onlyReviews(counts: QueuedCounts): boolean {
	return counts.newCards === 0 && counts.changes === 0;
}
