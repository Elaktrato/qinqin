// News and feeds (docs/contracts/library/feeds.json): the page's logic. Suggested feeds by level, the address of a
// feed's page, the books already read from feeds, and a feed's name when it has no title.
import type { Book, SuggestedFeed } from '#lib/api/types.ts';
import { FEEDS_HREF } from '../route';
import { FEED_LEVELS, isFeedLevel, isHttpUrl, type FeedLevel } from './feedList';

/** The source of a book read from a feed (POST /api/library/feeds/import). */
export const FEED_SOURCE = 'feed';

/** feedHref: the page of one feed's articles. */
export function feedHref(url: string): string {
	return `${FEEDS_HREF}?${new URLSearchParams({ feed: url })}`;
}

/** feedParam reads the ?feed= of the page: an http(s) address, else null (the list of feeds). */
export function feedParam(value: string | null): string | null {
	return value !== null && isHttpUrl(value) ? value : null;
}

/** levelsOf: the levels the suggestions have, easiest first. */
export function levelsOf(list: readonly SuggestedFeed[]): FeedLevel[] {
	return FEED_LEVELS.filter((level) => list.some((s) => s.level === level));
}

/** suggestionsAt: the suggestions at a level ('all': every one), in the server's order (easiest first). */
export function suggestionsAt(list: readonly SuggestedFeed[], level: string): SuggestedFeed[] {
	if (level === 'all' || !isFeedLevel(level)) return [...list];
	return list.filter((s) => s.level === level);
}

/** feedBooks maps the item key of every book read from a feed to the book. */
export function feedBooks(books: readonly Book[]): Record<string, Book> {
	const out: Record<string, Book> = {};
	for (const b of books) if (b.source === FEED_SOURCE && b.sourceId) out[b.sourceId] = b;
	return out;
}

/** feedName: a feed's title, else its host. */
export function feedName(title: string, url: string): string {
	if (title.trim()) return title.trim();
	try {
		return new URL(url).host;
	} catch {
		return url;
	}
}
