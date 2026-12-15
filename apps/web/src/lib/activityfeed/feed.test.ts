import fx from '../../../../../docs/contracts/activity-feed/api.json';
import { describe, expect, it } from 'vitest';
import type { FeedItem, FeedKinds } from '#lib/api/activityFeed.ts';
import { FEED_KINDS, itemMessage, titleIn, visibleItems } from './feed';

// docs/contracts/activity-feed/api.json (compared with a live server by contract_activity_test.go).
const items = fx.feed.answer.items as FeedItem[];

describe('activity feed rules (#335)', () => {
	it('names the contract kinds in order', () => {
		expect(FEED_KINDS).toEqual(fx.kinds);
	});

	it('shows the items of the switched-on kinds (the preview rule)', () => {
		for (const c of fx.visible.cases) {
			const list = c.items.map((kind, i) => ({ ...items[0], id: String(i), kind }) as FeedItem);
			expect(visibleItems(list, c.kinds as FeedKinds).map((it) => it.kind)).toEqual(c.expect);
		}
	});

	it('picks a title in the interface language, else English, else any', () => {
		expect(titleIn({ en: 'Path', de: 'Pfad' }, 'de')).toBe('Pfad');
		expect(titleIn({ en: 'Path' }, 'ja')).toBe('Path');
		expect(titleIn({ fr: 'Chemin' }, 'ja')).toBe('Chemin');
		expect(titleIn(null, 'en')).toBe('');
	});

	it('words every fixture item', () => {
		expect(itemMessage(items[0], 'en')).toEqual({ key: 'groups.feed.item.streak', args: { name: 'tom', n: 30 } });
		expect(itemMessage(items[1], 'en')).toEqual({
			key: 'groups.feed.item.unit',
			args: { name: 'tom', part: 'Greetings', course: 'Japanese path' }
		});
		expect(itemMessage(items[2], 'en')).toEqual({
			key: 'groups.feed.item.level',
			args: { name: 'ana', level: 'N5', scheme: 'JLPT kanji' }
		});
		expect(itemMessage(items[3], 'en')).toEqual({
			key: 'groups.feed.item.deck',
			args: { name: 'ana', deck: 'Kitchen words' }
		});
		const section = fx.preview.answer.items[1] as FeedItem;
		expect(itemMessage(section, 'en')).toEqual({
			key: 'groups.feed.item.section',
			args: { name: 'tom', part: 'First steps', course: 'Japanese path' }
		});
		expect(itemMessage({ ...section, part: null }, 'en')).toEqual({
			key: 'groups.feed.item.graduated',
			args: { name: 'tom', course: 'Japanese path' }
		});
	});
});
