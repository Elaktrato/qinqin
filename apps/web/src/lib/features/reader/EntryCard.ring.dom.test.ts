// The popup's mastery ring and deck tag (#362, design §12 "Reader popup"): from the book workspace's study history,
// at the stage of the shared stage module; none for a word without a card; refreshed when the study data changes.
import { cleanup, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';

const card = {
	id: 'v5',
	kind: 'vocab',
	entryId: 5,
	written: '你好',
	deckIds: ['general', 'd1'],
	createdAt: '2026-11-01T00:00:00Z'
};
let history: { cards: unknown[]; reviews: unknown[]; decks: unknown[] } = { cards: [], reviews: [], decks: [] };
const listeners: ((ws: number) => void)[] = [];

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(async () => history),
	getStudyData: vi.fn(async () => ({ decks: [], cards: history.cards })),
	onStudyChange: vi.fn((_study: unknown, listener: (ws: number) => void) => {
		listeners.push(listener);
		return () => listeners.splice(listeners.indexOf(listener), 1);
	})
}));

import EntryCard from './EntryCard.svelte';

const result = {
	entryId: 5,
	kind: 'word',
	term: '你好',
	reading: 'nǐ hǎo',
	forms: [],
	readings: [],
	matched: '你好',
	start: 0,
	end: 2,
	reasons: [],
	tags: [],
	frequencies: [],
	levels: [],
	senses: [{ dictionaryId: 1, dictionaryName: 'CC-CEDICT', pos: [], tags: [], glosses: ['hello'], xrefs: [] }],
	pri: 0
} as unknown as LookupResult;

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	history = { cards: [], reviews: [], decks: [] };
});
afterEach(() => {
	cleanup();
	listeners.length = 0;
});

function mount(r: LookupResult = result) {
	return render(EntryCard, {
		props: {
			result: r,
			lang: 'zh',
			textLang: 'zh-Hans',
			study: { workspaceId: 3, paragraph: null, hold: () => {} }
		},
		context: ctx.context
	});
}

describe('the popup ring (#362)', () => {
	it('a word without a card has no ring and no deck tag', async () => {
		mount();
		await screen.findByRole('toolbar', { name: 'Word actions' });
		expect(screen.queryByRole('link', { name: /mastery/ })).toBeNull();
		expect(screen.queryByText(/In \d+ deck/)).toBeNull();
	});

	it('a word with a card never reviewed: a New ring at 0 that opens the entry, and "In 2 decks"', async () => {
		history = { cards: [card], reviews: [], decks: [] };
		mount();
		const ring = await screen.findByRole('link', { name: '你好: mastery 0 percent, New. Open the entry' });
		expect(ring.getAttribute('href')).toBe('/entry/5');
		expect(within(screen.getByRole('list', { name: 'Tags' })).getByText('In 2 decks')).toBeTruthy();
	});

	it("a single character's ring opens its stats page (#399, as the character map's cells do)", async () => {
		history = { cards: [card], reviews: [], decks: [] };
		mount({ ...result, term: '好', matched: '好', end: 1 } as unknown as LookupResult);
		const ring = await screen.findByRole('link', { name: '好: mastery 0 percent, New. Open its stats' });
		expect(ring.getAttribute('href')).toBe('/entry/5/stats');
	});

	it('appears when the study data changes (the Deck action added the card)', async () => {
		mount();
		await screen.findByRole('toolbar', { name: 'Word actions' });
		history = { cards: [card], reviews: [], decks: [] };
		for (const listener of [...listeners]) listener(3);
		await waitFor(() => expect(screen.getByRole('link', { name: /mastery 0 percent, New/ })).toBeTruthy());
	});

	it('the three actions keep their places: Deck, Sentence (off without a book sentence), Entry', async () => {
		mount();
		const bar = await screen.findByRole('toolbar', { name: 'Word actions' });
		await waitFor(() => expect(bar.querySelectorAll('button:not([disabled]), a').length).toBeGreaterThan(1));
		const names = [...bar.querySelectorAll('button, a')].map((el) => el.getAttribute('aria-label'));
		expect(names).toEqual(['Add to deck: 你好', 'Save this sentence for 你好', 'Open the entry for 你好']);
		expect(
			(within(bar).getByRole('button', { name: 'Save this sentence for 你好' }) as HTMLButtonElement).disabled
		).toBe(true);
		expect(within(bar).getByRole('link', { name: 'Open the entry for 你好' }).getAttribute('href')).toBe(
			'/entry/5'
		);
	});
});
