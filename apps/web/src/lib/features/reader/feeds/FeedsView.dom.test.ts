import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/library.ts', () => ({
	listSources: vi.fn(() => Promise.resolve([{ id: 'graded', name: 'Graded readers', languages: ['ja', 'zh'] }])),
	suggestedFeeds: vi.fn(),
	readFeed: vi.fn(),
	importFeedItem: vi.fn(),
	listBooks: vi.fn()
}));

import { goto } from '$app/navigation';
import { ApiError } from '#lib/api/client.ts';
import { importFeedItem, listBooks, readFeed, suggestedFeeds } from '#lib/api/library.ts';
import type { Book, FeedAnswer, SuggestedFeed } from '#lib/api/types.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import FeedsView from './FeedsView.svelte';
import { feedHref } from './feeds';

const SUGGESTED: SuggestedFeed[] = [
	{
		id: 'easy',
		name: 'Easy news',
		url: 'https://easy.example/feed',
		siteUrl: '',
		language: 'zh',
		level: 'beginner',
		levelHint: 'HSK 2–4'
	},
	{
		id: 'hard',
		name: '难的新闻',
		url: 'https://hard.example/rss',
		siteUrl: '',
		language: 'zh',
		level: 'advanced',
		levelHint: 'HSK 6+'
	}
];

const FEED: FeedAnswer = {
	url: 'https://hard.example/rss',
	title: '难的新闻',
	siteUrl: 'https://hard.example/',
	fetchedAt: '2026-12-17T06:00:00Z',
	items: [
		{
			key: 'k1',
			title: '下雪了',
			link: 'https://hard.example/1',
			published: '2026-12-16T14:00:36Z',
			summary: '今天北京下雪了。',
			full: true
		},
		{ key: 'k2', title: '上学', link: 'https://hard.example/2', published: '', summary: '', full: false }
	]
};

let ctx: TestContext;
let settings: Record<string, unknown> = {};

beforeEach(() => {
	settings = {};
	ctx = testContext({
		routes: {
			'PUT /api/workspaces/1': (body: unknown) => {
				const patch = (body as { settings: Record<string, unknown> }).settings;
				settings = { ...settings, ...patch };
				return { id: 1, language: 'zh', name: 'Chinese', settings };
			}
		}
	});
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese', settings } as never],
		current: { id: 1, language: 'zh', name: 'Chinese', settings } as never
	});
	setUrl('/reader/feeds');
	vi.mocked(suggestedFeeds).mockResolvedValue(SUGGESTED);
	vi.mocked(readFeed).mockResolvedValue(FEED);
	vi.mocked(listBooks).mockResolvedValue([]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('News and feeds', () => {
	it('lists the suggested feeds with their levels and filters them by level', async () => {
		render(FeedsView, { context: ctx.context });
		const list = await screen.findByTestId('suggested-feeds');
		expect(within(list).getByRole('link', { name: 'Easy news' }).getAttribute('href')).toBe(
			feedHref(SUGGESTED[0].url)
		);
		expect(within(list).getByText('Beginner')).toBeTruthy();
		expect(within(list).getByText('HSK 6+')).toBeTruthy();
		expect(suggestedFeeds).toHaveBeenCalledWith('zh');
		await fireEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
		expect(within(list).queryByRole('link', { name: 'Easy news' })).toBeNull();
		expect(within(list).getByRole('link', { name: '难的新闻' })).toBeTruthy();
	});

	it('adds a suggested feed to Your feeds and removes it again', async () => {
		render(FeedsView, { context: ctx.context });
		const list = await screen.findByTestId('suggested-feeds');
		await fireEvent.click(within(list).getAllByRole('button', { name: 'Add' })[0]);
		const yours = await screen.findByTestId('your-feeds');
		expect(within(yours).getByRole('link', { name: 'Easy news' })).toBeTruthy();
		expect(settings.readerFeeds).toEqual({ feeds: [{ url: SUGGESTED[0].url, title: 'Easy news' }] });
		expect(within(list).getByText('In your feeds')).toBeTruthy();
		await fireEvent.click(within(yours).getByRole('button', { name: 'Remove Easy news' }));
		await waitFor(() => expect(settings.readerFeeds).toEqual({ feeds: [] }));
	});

	it('checks an address by reading it and keeps the address the feed was read from', async () => {
		render(FeedsView, { context: ctx.context });
		const field = await screen.findByLabelText('Feed or site address');
		await fireEvent.input(field, { target: { value: 'ftp://nope' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Add feed' }));
		expect(await screen.findByText('Enter an address that starts with https:// or http://.')).toBeTruthy();
		expect(readFeed).not.toHaveBeenCalled();

		await fireEvent.input(field, { target: { value: 'https://hard.example/' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Add feed' }));
		await waitFor(() => expect(settings.readerFeeds).toEqual({ feeds: [{ url: FEED.url, title: FEED.title }] }));
		expect(readFeed).toHaveBeenCalledWith('https://hard.example/');
	});

	it('says why an address is no feed', async () => {
		vi.mocked(readFeed).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'feed_unreadable', message: 'x' }))
		);
		render(FeedsView, { context: ctx.context });
		const field = await screen.findByLabelText('Feed or site address');
		await fireEvent.input(field, { target: { value: 'https://plain.example/' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Add feed' }));
		expect(
			await screen.findByText('This address is not a news feed, and the page does not link to one.')
		).toBeTruthy();
		expect(settings.readerFeeds).toBeUndefined();
	});

	it('shows why it is off without the upload permission', async () => {
		ctx.session.permissions.set({ uploadTexts: { allowed: false, reason: 'group' } } as never);
		render(FeedsView, { context: ctx.context });
		expect(await screen.findByText(/don't allow uploading/)).toBeTruthy();
		expect(suggestedFeeds).not.toHaveBeenCalled();
	});
});

describe("A feed's articles", () => {
	beforeEach(() => setUrl(feedHref(FEED.url)));

	it('lists the articles with their date and full-text mark', async () => {
		render(FeedsView, { context: ctx.context });
		const items = await screen.findByTestId('feed-items');
		expect(within(items).getByText('下雪了')).toBeTruthy();
		expect(within(items).getByText('Full text')).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1, name: '难的新闻' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Visit the site' }).getAttribute('rel')).toBe('noopener noreferrer');
		expect(readFeed).toHaveBeenCalledWith(FEED.url, false);
	});

	it('Read adds the article to the library and opens it; one read before shows Open', async () => {
		vi.mocked(listBooks).mockResolvedValue([{ id: 7, source: 'feed', sourceId: 'k2' } as Book]);
		vi.mocked(importFeedItem).mockResolvedValue({ id: 42, source: 'feed', sourceId: 'k1' } as Book);
		render(FeedsView, { context: ctx.context });
		const items = await screen.findByTestId('feed-items');
		await waitFor(() =>
			expect(within(items).getByRole('link', { name: 'Open it' }).getAttribute('href')).toBe('/reader/book/7/0')
		);
		await fireEvent.click(within(items).getByRole('button', { name: 'Read' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/reader/book/42/0'));
		expect(importFeedItem).toHaveBeenCalledWith(1, FEED.url, 'k1');
	});

	it('says when an article left the feed', async () => {
		vi.mocked(importFeedItem).mockRejectedValue(
			new ApiError(404, JSON.stringify({ error: 'not_found', message: 'x' }))
		);
		render(FeedsView, { context: ctx.context });
		const items = await screen.findByTestId('feed-items');
		await fireEvent.click(within(items).getAllByRole('button', { name: 'Read' })[0]);
		expect(await screen.findByText(/no longer in the feed/)).toBeTruthy();
	});

	it('Refresh asks the server to fetch again; Add keeps the feed', async () => {
		render(FeedsView, { context: ctx.context });
		await screen.findByTestId('feed-items');
		await fireEvent.click(screen.getByRole('button', { name: 'Refresh' }));
		await waitFor(() => expect(readFeed).toHaveBeenLastCalledWith(FEED.url, true));
		await fireEvent.click(screen.getByRole('button', { name: 'Add to your feeds' }));
		await waitFor(() => expect(settings.readerFeeds).toEqual({ feeds: [{ url: FEED.url, title: FEED.title }] }));
	});
});

describe("A feed's articles after saving the feed", () => {
	beforeEach(() => setUrl(feedHref(FEED.url)));

	it('reads the feed once: Add does not load it again', async () => {
		render(FeedsView, { context: ctx.context });
		await screen.findByTestId('feed-items');
		await fireEvent.click(screen.getByRole('button', { name: 'Add to your feeds' }));
		await waitFor(() => expect(settings.readerFeeds).toBeDefined());
		await screen.findByTestId('feed-items');
		expect(readFeed).toHaveBeenCalledTimes(1);
		expect(listBooks).toHaveBeenCalledTimes(1);
	});
});
