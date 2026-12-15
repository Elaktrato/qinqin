// The Community Activity tab's data (#364 part 2, Community board): "Lately", the milestones the people of the
// person's groups chose to share with them (#335's group feeds, read per group and merged here: no new server answer,
// so every item keeps its group feed's rules), and the live challenge card (the challenge the person is in that ends
// first). Pure: the tab stays thin.
import type { FeedItem } from '#lib/api/activityFeed.ts';
import type { Challenge } from '#lib/api/challenges.ts';
import { stateOn } from '#lib/challenges/view.ts';

/** How many items Lately shows. */
export const LATELY_MAX = 8;

/** One item of Lately with the group it was read from (its clap goes through that group). */
export interface LatelyItem {
	groupId: number;
	item: FeedItem;
}

/**
 * mergeFeeds: the items of several group feeds once each (an item shared with two groups is one milestone: the first
 * group it came from keeps it), without the person's own, newest day first, then by name and item, at most LATELY_MAX.
 */
export function mergeFeeds(
	feeds: readonly { groupId: number; items: readonly FeedItem[] }[],
	me: number | null
): LatelyItem[] {
	const seen = new Set<string>();
	const out: LatelyItem[] = [];
	for (const f of feeds) {
		for (const item of f.items) {
			const key = `${item.userId}:${item.id}`;
			if (item.userId === me || seen.has(key)) continue;
			seen.add(key);
			out.push({ groupId: f.groupId, item });
		}
	}
	out.sort((a, b) => {
		if (a.item.day !== b.item.day) return a.item.day > b.item.day ? -1 : 1;
		const na = a.item.username.toLowerCase();
		const nb = b.item.username.toLowerCase();
		if (na !== nb) return na < nb ? -1 : 1;
		return a.item.id < b.item.id ? -1 : a.item.id > b.item.id ? 1 : 0;
	});
	return out.slice(0, LATELY_MAX);
}

/**
 * liveChallenge: the challenge the Activity card shows on a learner day (YYYY-MM-DD): a running one the person takes
 * part in (their own target), the one ending first; else a running one of their groups, ending first; else null.
 */
export function liveChallenge(list: readonly Challenge[], today: string): Challenge | null {
	const running = list.filter((c) => stateOn(c, today) === 'running');
	const byEnd = (a: Challenge, b: Challenge) => (a.end < b.end ? -1 : a.end > b.end ? 1 : a.id - b.id);
	const mine = running.filter((c) => c.me !== null).sort(byEnd);
	if (mine.length > 0) return mine[0];
	return [...running].sort(byEnd)[0] ?? null;
}
