// The learner's own news feeds (docs/contracts/library/feeds.json `settings`): the workspace-settings key
// `readerFeeds: {feeds: [{url, title}]}`, at most MAX_FEEDS per workspace, in the order they were added.

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const FEEDS_KEY = 'readerFeeds';
/** MAX_FEEDS caps a workspace's feeds (feeds.json `settings.maxFeeds`). */
export const MAX_FEEDS = 20;
/** MAX_FEED_TITLE caps a stored title (feeds.json `settings.maxTitle`). */
export const MAX_FEED_TITLE = 300;
/** The levels of a suggested feed, easiest first (feeds.json `levels`). */
export const FEED_LEVELS = ['beginner', 'intermediate', 'advanced'] as const;
export type FeedLevel = (typeof FEED_LEVELS)[number];

export interface FeedEntry {
	url: string;
	title: string;
}

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** isHttpUrl: an absolute http(s) address. */
export function isHttpUrl(value: string): boolean {
	try {
		const u = new URL(value);
		return (u.protocol === 'http:' || u.protocol === 'https:') && u.host !== '';
	} catch {
		return false;
	}
}

function cleanTitle(value: unknown): string {
	return typeof value === 'string' ? Array.from(value.trim()).slice(0, MAX_FEED_TITLE).join('') : '';
}

/** readFeeds reads `settings.readerFeeds`: entries without an http(s) url are dropped, a repeated url kept once. */
export function readFeeds(settings: Record<string, unknown> | null | undefined): FeedEntry[] {
	return parseStored(settings?.[FEEDS_KEY]);
}

/** parseStored reads the stored value of the key (feeds.json `settings.cases`). */
export function parseStored(stored: unknown): FeedEntry[] {
	if (!isObject(stored) || !Array.isArray(stored.feeds)) return [];
	const out: FeedEntry[] = [];
	for (const raw of stored.feeds) {
		if (!isObject(raw) || typeof raw.url !== 'string' || !isHttpUrl(raw.url)) continue;
		if (out.some((f) => f.url === raw.url)) continue;
		out.push({ url: raw.url, title: cleanTitle(raw.title) });
		if (out.length === MAX_FEEDS) break;
	}
	return out;
}

/** feedsPatch: the merge patch that stores a list (`PUT /api/workspaces/{id}` `{settings: patch}`). */
export function feedsPatch(feeds: FeedEntry[]): Record<string, unknown> {
	return { [FEEDS_KEY]: { feeds: feeds.map((f) => ({ url: f.url, title: cleanTitle(f.title) })) } };
}

/** withFeed adds a feed at the end; null when the list is full. A feed already there keeps its place, retitled. */
export function withFeed(feeds: FeedEntry[], entry: FeedEntry): FeedEntry[] | null {
	if (feeds.some((f) => f.url === entry.url)) {
		return feeds.map((f) => (f.url === entry.url ? { url: f.url, title: cleanTitle(entry.title) } : f));
	}
	if (feeds.length >= MAX_FEEDS) return null;
	return [...feeds, { url: entry.url, title: cleanTitle(entry.title) }];
}

/** withoutFeed removes a feed. */
export function withoutFeed(feeds: FeedEntry[], url: string): FeedEntry[] {
	return feeds.filter((f) => f.url !== url);
}

/** isFeedLevel narrows a level string. */
export function isFeedLevel(value: string): value is FeedLevel {
	return (FEED_LEVELS as readonly string[]).includes(value);
}
