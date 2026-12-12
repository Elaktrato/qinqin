import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/announcements/visibility.json';
import { bannerOrder, inBanner, isActive, pickText } from './rules';

const now = Date.parse(fx.now);

describe('visibility.json: active and banner from the listed item', () => {
	for (const c of fx.cases.filter((c) => c.listed)) {
		it(c.name, () => {
			const item = { ...c.announcement, active: c.active, dismissed: c.dismissed };
			expect(isActive(item, now)).toBe(c.active);
			expect(inBanner(item, now)).toBe(c.banner);
		});
	}
	it('a banner leaves once its end passes while the page is open', () => {
		const item = {
			startsAt: '2026-12-02T09:00:00Z',
			endsAt: '2026-12-02T10:30:00Z',
			active: true,
			dismissed: false
		};
		expect(inBanner(item, now)).toBe(true);
		expect(inBanner(item, Date.parse('2026-12-02T10:30:00Z'))).toBe(false);
	});
});

describe('bannerOrder', () => {
	it('important first, then the newest', () => {
		const a = { id: 1, severity: 'info' as const, startsAt: '2026-12-02T09:00:00Z', endsAt: null };
		const b = { id: 2, severity: 'important' as const, startsAt: '2026-12-01T09:00:00Z', endsAt: null };
		const c = { id: 3, severity: 'info' as const, startsAt: '2026-12-02T09:30:00Z', endsAt: null };
		expect(bannerOrder([a, b, c]).map((x) => x.id)).toEqual([2, 3, 1]);
	});
});

describe('pickText', () => {
	const a = {
		lang: 'en',
		title: 'Hello',
		body: 'b',
		translations: [
			{ lang: 'de', title: 'Hallo', body: 'b' },
			{ lang: 'zh-Hant', title: '你好', body: 'b' }
		]
	};
	const cases: [string, string][] = [
		['', 'Hello'],
		['en', 'Hello'],
		['de', 'Hallo'],
		['de-AT', 'Hallo'],
		['fr', 'Hello'],
		['zh-Hant-TW', '你好'],
		['zh', 'Hello'],
		['ja', 'Hello']
	];
	for (const [lang, want] of cases)
		it(`${lang || '(none)'} → ${want}`, () => expect(pickText(a, lang).title).toBe(want));
	it('a German main text with an English translation stays German for French', () => {
		expect(
			pickText(
				{ lang: 'de', title: 'Hallo', body: 'b', translations: [{ lang: 'en', title: 'Hello', body: 'b' }] },
				'fr'
			).title
		).toBe('Hallo');
	});
});
