import { describe, expect, it } from 'vitest';
import { BANNER_ORDER, firstBanner, orderBanners, type BannerSource } from './order.ts';

const b = (source: BannerSource, id: string) => ({ source, id });

describe('banners: one at a time, most important first (#365 Banners board)', () => {
	it('orders by source, keeping the order inside a source', () => {
		const list = [
			b('share', 's'),
			b('announcement', 'a1'),
			b('maintenance', 'm'),
			b('announcement', 'a2'),
			b('update', 'u'),
			b('warning', 'w'),
			b('importantAnnouncement', 'i'),
			b('email', 'e'),
			b('nudge', 'n'),
			b('challenge', 'c')
		];
		expect(orderBanners(list).map((x) => x.id)).toEqual(['m', 'w', 'i', 'u', 'e', 'a1', 'a2', 'n', 'c', 's']);
	});
	it('the first one is shown with its place in the queue', () => {
		expect(firstBanner([])).toBeNull();
		expect(firstBanner([b('nudge', 'n'), b('maintenance', 'm')])).toEqual({
			banner: b('maintenance', 'm'),
			index: 1,
			total: 2
		});
	});
	it('names every source once', () => {
		expect(new Set(BANNER_ORDER).size).toBe(BANNER_ORDER.length);
	});
});
