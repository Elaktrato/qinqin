import { describe, expect, it } from 'vitest';
import type { Book, SuggestedFeed } from '#lib/api/types.ts';
import { feedBooks, feedHref, feedName, feedParam, levelsOf, suggestionsAt } from './feeds';

const s = (id: string, level: string): SuggestedFeed => ({
	id,
	name: id,
	url: `https://${id}.example/rss`,
	siteUrl: '',
	language: 'zh',
	level,
	levelHint: ''
});

describe('news and feeds', () => {
	it('links a feed by its address and reads only an http(s) address back', () => {
		const href = feedHref('https://a.example/rss?x=1&y=2');
		expect(href).toBe('/reader/feeds?feed=https%3A%2F%2Fa.example%2Frss%3Fx%3D1%26y%3D2');
		expect(feedParam(new URL(href, 'https://app.example').searchParams.get('feed'))).toBe(
			'https://a.example/rss?x=1&y=2'
		);
		expect(feedParam('javascript:alert(1)')).toBeNull();
		expect(feedParam(null)).toBeNull();
	});

	it('filters suggestions by level and lists the levels present, easiest first', () => {
		const list = [s('a', 'beginner'), s('b', 'advanced'), s('c', 'advanced')];
		expect(levelsOf(list)).toEqual(['beginner', 'advanced']);
		expect(suggestionsAt(list, 'advanced').map((x) => x.id)).toEqual(['b', 'c']);
		expect(suggestionsAt(list, 'all')).toHaveLength(3);
		expect(suggestionsAt(list, 'nonsense')).toHaveLength(3);
	});

	it('maps the books read from feeds by item key', () => {
		const book = (id: number, source: string, sourceId: string) => ({ id, source, sourceId }) as Book;
		const map = feedBooks([book(1, 'feed', 'k1'), book(2, 'web', 'k2'), book(3, 'feed', '')]);
		expect(Object.keys(map)).toEqual(['k1']);
		expect(map.k1.id).toBe(1);
	});

	it('names a feed by its title, else its host', () => {
		expect(feedName(' 新闻 ', 'https://a.example/rss')).toBe('新闻');
		expect(feedName('', 'https://a.example/rss')).toBe('a.example');
	});
});
