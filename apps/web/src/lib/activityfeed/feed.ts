// The group activity feed's rules (#335, docs/contracts/activity-feed/): which items the preview shows for a set of
// switches, the title of a course part in the interface language, and the sentence each item reads as.
import type { FeedItem, FeedKind, FeedKinds, TitleMap } from '#lib/api/activityFeed.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

/** The kinds in display order (api.json kinds). */
export const FEED_KINDS: readonly FeedKind[] = ['streak', 'unit', 'section', 'level', 'deck'];

/** Everything off: the default until the learner switches a kind on. */
export function noKinds(): FeedKinds {
	return { streak: false, unit: false, section: false, level: false, deck: false };
}

/** visibleItems: the items of the switched-on kinds, in their order (api.json visible). */
export function visibleItems(items: readonly FeedItem[], kinds: FeedKinds): FeedItem[] {
	return items.filter((it) => kinds[it.kind] === true);
}

/** titleIn: a course title in the interface language, else English, else the first one; '' for none. */
export function titleIn(map: TitleMap | null, language: string): string {
	if (map === null) return '';
	return map[language] ?? map.en ?? Object.values(map)[0] ?? '';
}

/** itemMessage: the catalogue key and arguments an item reads as. */
export function itemMessage(
	item: FeedItem,
	language: string
): { key: MessageKey; args: Record<string, string | number> } {
	const name = item.username;
	const course = titleIn(item.course, language);
	switch (item.kind) {
		case 'streak':
			return { key: 'groups.feed.item.streak', args: { name, n: item.streak ?? 0 } };
		case 'unit':
			return { key: 'groups.feed.item.unit', args: { name, part: titleIn(item.part, language), course } };
		case 'section':
			if (item.part === null) return { key: 'groups.feed.item.graduated', args: { name, course } };
			return { key: 'groups.feed.item.section', args: { name, part: titleIn(item.part, language), course } };
		case 'level':
			return {
				key: 'groups.feed.item.level',
				args: { name, level: item.level ?? '', scheme: item.scheme ?? '' }
			};
		case 'deck':
			return { key: 'groups.feed.item.deck', args: { name, deck: item.deck?.name ?? '' } };
	}
}
