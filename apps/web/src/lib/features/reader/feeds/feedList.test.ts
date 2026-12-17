import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/library/feeds.json';
import {
	FEEDS_KEY,
	FEED_LEVELS,
	MAX_FEEDS,
	MAX_FEED_TITLE,
	feedsPatch,
	isHttpUrl,
	parseStored,
	readFeeds,
	withFeed,
	withoutFeed
} from './feedList';

describe('docs/contracts/library/feeds.json settings', () => {
	it('names the key, the caps and the levels', () => {
		expect(fixture.settings.key).toBe(FEEDS_KEY);
		expect(fixture.settings.maxFeeds).toBe(MAX_FEEDS);
		expect(fixture.settings.maxTitle).toBe(MAX_FEED_TITLE);
		expect(fixture.levels).toEqual([...FEED_LEVELS]);
	});

	for (const c of fixture.settings.cases) {
		it(c.name, () => {
			expect(parseStored(c.stored)).toEqual(c.want);
		});
	}
});

describe('the feed list', () => {
	const a = { url: 'https://a.example/rss', title: 'A' };
	const b = { url: 'https://b.example/rss', title: 'B' };

	it('reads the key from the workspace settings and writes it back', () => {
		expect(readFeeds(feedsPatch([a, b]))).toEqual([a, b]);
		expect(readFeeds(null)).toEqual([]);
	});

	it('adds at the end, keeps a repeated address in its place and refuses a full list', () => {
		expect(withFeed([a], b)).toEqual([a, b]);
		expect(withFeed([a, b], { url: a.url, title: 'A2' })).toEqual([{ url: a.url, title: 'A2' }, b]);
		const full = Array.from({ length: MAX_FEEDS }, (_, i) => ({ url: `https://x.example/${i}`, title: '' }));
		expect(withFeed(full, a)).toBeNull();
		expect(readFeeds(feedsPatch([...full, a]))).toHaveLength(MAX_FEEDS);
	});

	it('removes a feed', () => {
		expect(withoutFeed([a, b], a.url)).toEqual([b]);
	});

	it('caps a title', () => {
		const long = 'x'.repeat(MAX_FEED_TITLE + 5);
		expect(withFeed([], { url: a.url, title: long })?.[0].title).toHaveLength(MAX_FEED_TITLE);
	});

	it('accepts only http(s) addresses', () => {
		expect(isHttpUrl('https://a.example/')).toBe(true);
		expect(isHttpUrl('http://a.example/rss')).toBe(true);
		for (const bad of ['javascript:alert(1)', 'ftp://a.example/', 'a.example/rss', ''])
			expect(isHttpUrl(bad)).toBe(false);
	});
});
