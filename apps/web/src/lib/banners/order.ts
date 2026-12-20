// The notice banners (#365, Banners board): one at a time under the top bar, most important first; each one also in
// the bell where it has an item. This is the order and the queue rule; lib/banners/NoticeBanners.svelte shows them.
// Pure.

/** Where a banner comes from, most important first. */
export const BANNER_ORDER = [
	'maintenance',
	'warning',
	'importantAnnouncement',
	'update',
	'appUpdate',
	'email',
	'announcement',
	'nudge',
	'challenge',
	'share'
] as const;

export type BannerSource = (typeof BANNER_ORDER)[number];

/** orderBanners: by source (BANNER_ORDER), keeping the order of each source's own list. */
export function orderBanners<T extends { source: BannerSource }>(list: readonly T[]): T[] {
	const rank = (s: BannerSource) => BANNER_ORDER.indexOf(s);
	return list
		.map((b, i) => ({ b, i }))
		.sort((x, y) => rank(x.b.source) - rank(y.b.source) || x.i - y.i)
		.map((x) => x.b);
}

/** firstBanner: the one banner shown and its place in the queue ("1 of 3"), or null when there is none. */
export function firstBanner<T extends { source: BannerSource }>(
	list: readonly T[]
): { banner: T; index: number; total: number } | null {
	const ordered = orderBanners(list);
	return ordered.length === 0 ? null : { banner: ordered[0], index: 1, total: ordered.length };
}
