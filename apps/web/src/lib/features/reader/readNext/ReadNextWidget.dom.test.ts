// Home's optional "Read next" widget (#183): the two texts nearest the target, the link to the full list, the empty
// state; not in the default layout.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('./load', async (orig) => ({
	...(await orig<typeof import('./load')>()),
	loadReadNext: vi.fn(),
	addGraded: vi.fn()
}));

import { DEFAULT_LAYOUT } from '#lib/widgets/layout.ts';
import { readerDef } from '../manifest';
import type { ReadNextCandidate } from './api';
import { loadReadNext } from './load';
import ReadNextWidget from './ReadNextWidget.svelte';

let ctx: TestContext = testContext();

const book = (id: number, known: number): ReadNextCandidate => ({
	key: `book:${id}:0`,
	kind: 'book',
	language: 'zh',
	title: `Book ${id}`,
	tokens: 100,
	known,
	percent: known,
	newWords: 3,
	sampled: false,
	book: { id, chapter: 0, chapters: 2, chapterTitle: '' }
});

beforeEach(() => {
	ctx = testContext();
	const ws = { id: 1, language: 'zh', name: '', settings: {}, updatedAt: 't' };
	ctx.session.workspaces.set({ list: [ws as never], current: ws as never });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ReadNextWidget', () => {
	it('shows the two nearest texts and links to the full list', async () => {
		vi.mocked(loadReadNext).mockResolvedValue({
			candidates: [book(1, 97), book(2, 95), book(3, 96)],
			pending: 0,
			retryAfter: 0
		});
		render(ReadNextWidget, { context: ctx.context });
		const rows = await screen.findByTestId('read-next-rows');
		expect([...rows.querySelectorAll('a')].map((a) => a.textContent)).toEqual(['Book 2', 'Book 3']);
		expect(screen.getByRole('link', { name: 'All suggestions' }).getAttribute('href')).toBe('/reader#read-next');
	});

	it('says when there is nothing to suggest', async () => {
		vi.mocked(loadReadNext).mockResolvedValue({ candidates: [], pending: 0, retryAfter: 0 });
		render(ReadNextWidget, { context: ctx.context });
		await screen.findByText('Nothing to suggest yet.');
	});

	it('is an optional Home widget of the reader, for languages with word counts', () => {
		const def = readerDef.widgets?.find((w) => w.id === 'read-next');
		expect(def?.surfaces).toEqual(['home']);
		expect(def?.appliesTo?.('ja')).toBe(true);
		expect(def?.appliesTo?.('es')).toBe(false);
		expect(DEFAULT_LAYOUT).not.toContain('read-next');
	});
});
