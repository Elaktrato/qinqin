// Signing out with reviews (and, #455, card changes) that were never sent: ask
// instead of silently keeping or dropping them. Pure decision plus the wording; the dialog and
// signOut.ts call it (the open dialog's count is the app context's
// `logoutPrompt`).

import { t } from '#lib/i18n/index.ts';
import { NO_QUEUED, totalQueued, type QueuedCounts } from '#lib/studycore/outbox.ts';
import { onlyReviews, queuedItemsText } from '#lib/studycore/queuedText.ts';

export interface LogoutDecision {
	decision: 'signout' | 'ask';
	/** Items (reviews and card writes) still unsent after the flush. */
	count: number;
	/** The same by kind (#455): the dialog names them. */
	kinds: QueuedCounts;
}

/**
 * decideLogout tries one flush when something is queued; if reviews remain
 * (offline, server down, a failing flush) the user is asked.
 */
export async function decideLogout(deps: {
	pending: () => number;
	flush: () => Promise<void>;
	/** What waits by kind; absent: every item counts as a review. */
	kinds?: () => QueuedCounts;
	/** How long the flush may take before the user is asked anyway (default 8 s). */
	timeoutMs?: number;
}): Promise<LogoutDecision> {
	if (deps.pending() === 0) return { decision: 'signout', count: 0, kinds: NO_QUEUED };
	let timer: ReturnType<typeof setTimeout> | undefined;
	try {
		await Promise.race([
			deps.flush(),
			new Promise<void>((resolve) => {
				timer = setTimeout(resolve, deps.timeoutMs ?? 8000);
			})
		]);
	} catch {
		// Falls through: the count decides.
	} finally {
		clearTimeout(timer);
	}
	const count = deps.pending();
	if (count === 0) return { decision: 'signout', count: 0, kinds: NO_QUEUED };
	const kinds = deps.kinds?.() ?? { ...NO_QUEUED, reviews: count };
	return { decision: 'ask', count: totalQueued(kinds) > 0 ? totalQueued(kinds) : count, kinds };
}

/** The dialog's title: about reviews while only reviews wait, about changes once card writes wait too (#455). */
export function logoutTitle(kinds?: QueuedCounts | null): string {
	return kinds == null || onlyReviews(kinds) ? t('account.logout.title') : t('account.logout.titleItems');
}

/** The dialog's text: the count of reviews, or the list of what waits once card writes wait too (#455). */
export function unsentText(count: number, kinds?: QueuedCounts | null): string {
	if (kinds == null || onlyReviews(kinds)) return t('account.logout.unsent', { count });
	return t('account.logout.unsentItems', { items: queuedItemsText(kinds) });
}
