import { StudyDays } from '#lib/time/studyDays.ts';
import { studyDay as studyDayOf } from '#lib/time/studyDay.ts';
/** One rule object, as the session's StudyDays caches it. */
const SHARED_DAY = studyDayOf([]);
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { EntryBase } from '#lib/api/types.ts';
import type { LookupHistory, LookupItem, LookupState } from '#lib/lookups/lookups.ts';
import type { PageData } from '#lib/lookups/pageData.ts';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/lookups/pageData.ts', () => ({ loadPage: vi.fn(), addEntries: vi.fn() }));
vi.mock('#lib/lookups/store.ts', () => ({
	removeFromHistory: vi.fn(),
	clearHistory: vi.fn(),
	saveLookupCfg: vi.fn(async () => {}),
	repairAfterClear: vi.fn(async () => false)
}));

import { addEntries, loadPage } from '#lib/lookups/pageData.ts';
import { clearHistory, removeFromHistory, saveLookupCfg } from '#lib/lookups/store.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Page from './+page.svelte';
import source from './+page.svelte?raw';

// The session's StudyDays (record 0009): its methods, faked on the class.
beforeEach(() => {
	vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => SHARED_DAY) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const item = (entryId: number, over: Partial<LookupItem> = {}): LookupItem => ({
	entryId,
	count: 1,
	firstAt: '2026-11-01T09:00:00Z',
	lastAt: `2026-11-${String(Math.max(1, 28 - (entryId % 27))).padStart(2, '0')}T09:00:00Z`,
	sources: { reader: 1 },
	books: [],
	...over
});
const base = (id: number, written: string): EntryBase =>
	({
		id,
		language: 'zh',
		kind: 'word',
		written,
		readings: [{ type: 'pinyin', value: `r${id}`, plain: '' }],
		attrs: {},
		radicalId: null,
		glosses: [`gloss ${id}`]
	}) as unknown as EntryBase;

function data(items: LookupItem[], over: Partial<PageData> = {}, states: Record<number, LookupState> = {}): PageData {
	const history: LookupHistory = { clearedAt: null, items, extra: {} };
	return {
		history,
		record: true,
		bases: new Map(items.map((i) => [i.entryId, base(i.entryId, `词${i.entryId}`)])),
		books: new Map([[17, '三体']]),
		decks: [{ id: 'd1', name: 'HSK', createdAt: '2026-11-01T00:00:00Z' }],
		stateOf: (id) => states[id] ?? 'new',
		...over
	};
}

beforeEach(() => {
	ctx.session.workspaces.set({ list: [], current: { id: 3, language: 'zh', name: 'Chinese' } as never });
	vi.mocked(addEntries).mockResolvedValue({ created: 1, joined: 0, skipped: 0, missing: 0 });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('/lookups page (#72; the Lookups board, #361)', () => {
	const list = () => screen.findByRole('list', { name: 'Looked-up words' });

	it('lists 50 words newest first and shows 50 more', async () => {
		const items = Array.from({ length: 60 }, (_, i) =>
			item(i + 1, { lastAt: new Date(Date.UTC(2026, 10, 15) - i * 60_000).toISOString() })
		);
		vi.mocked(loadPage).mockResolvedValue(data(items));
		render(Page, { context: ctx.context });
		const words = await list();
		expect(within(words).getAllByRole('listitem')).toHaveLength(50);
		expect(within(words).getAllByRole('checkbox')[0].getAttribute('aria-label')).toBe('词1');
		await fireEvent.click(screen.getByRole('button', { name: 'Show 50 more' }));
		expect(within(words).getAllByRole('listitem')).toHaveLength(60);
		expect(screen.queryByRole('button', { name: 'Show 50 more' })).toBeNull();
		expect(loadPage).toHaveBeenCalledWith(expect.anything(), 3);
	});

	it('the head names the page and goes back to the Dictionary', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1)]));
		render(Page, { context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'Lookup history' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to the Dictionary' }).getAttribute('href')).toBe('/search');
	});

	it('a row is one checkbox named by the word, described by its meaning, where, how often, when and state; a link opens the entry', async () => {
		vi.mocked(loadPage).mockResolvedValue(
			data(
				[
					item(1, {
						count: 4,
						lastAt: '2026-11-03T09:00:00Z',
						books: [17],
						sources: { reader: 3, search: 1 }
					}),
					item(2)
				],
				{},
				{ 2: 'learning' }
			)
		);
		const { container } = render(Page, { context: ctx.context });
		const rows = within(await list()).getAllByRole('listitem');
		const box = within(rows[0]).getByRole('checkbox', { name: '词1' });
		const described = (box.getAttribute('aria-describedby') ?? '')
			.split(' ')
			.map((id) => container.querySelector(`[id="${id}"]`)?.textContent);
		expect(described).toEqual(['gloss 1', '《三体》 and search · ×4 · last 3 Nov', 'No card']);
		expect(rows[1].textContent).toContain('In study');
		expect(within(rows[0]).getByRole('link', { name: 'Open 词1' }).getAttribute('href')).toBe('/entry/1');
	});

	it('the when tabs: All first, Today and This week keep the recent words, an empty tab says so', async () => {
		const now = new Date().toISOString();
		vi.mocked(loadPage).mockResolvedValue(
			data([item(1, { lastAt: now }), item(2, { lastAt: '2020-01-01T09:00:00Z' })])
		);
		render(Page, { context: ctx.context });
		await list();
		const tabs = screen.getByRole('tablist', { name: 'When' });
		expect(
			within(tabs)
				.getAllByRole('tab')
				.map((t) => t.textContent)
		).toEqual(['Today', 'This week', 'All']);
		expect(within(tabs).getByRole('tab', { name: 'All' }).getAttribute('aria-selected')).toBe('true');
		expect(within(await list()).getAllByRole('listitem')).toHaveLength(2);
		await fireEvent.click(within(tabs).getByRole('tab', { name: 'Today' }));
		expect(within(await list()).getAllByRole('listitem')).toHaveLength(1);
		await fireEvent.click(within(tabs).getByRole('tab', { name: 'This week' }));
		expect(within(await list()).getAllByRole('listitem')).toHaveLength(1);
	});

	it('a tab with nothing in it says so', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(2, { lastAt: '2020-01-01T09:00:00Z' })]));
		render(Page, { context: ctx.context });
		await list();
		await fireEvent.click(screen.getByRole('tab', { name: 'Today' }));
		expect(await screen.findByText('Nothing looked up today')).toBeTruthy();
	});

	it('selecting words shows Add and Forget; Add asks for the deck in a sheet and adds them there', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1), item(2), item(3)]));
		const { container } = render(Page, { context: ctx.context });
		await list();
		expect(screen.queryByRole('button', { name: /to a deck/ })).toBeNull();
		await fireEvent.click(screen.getByRole('checkbox', { name: '词1' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: '词3' }));
		expect(primaryActions(container)).toHaveLength(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Add 2 to a deck' }));
		const sheet = await screen.findByRole('dialog', { name: 'Add to a deck' });
		await fireEvent.click(within(sheet).getByRole('radio', { name: 'HSK' }));
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Add to HSK' }));
		await waitFor(() =>
			expect(addEntries).toHaveBeenCalledWith(expect.anything(), 3, [1, 3], { id: 'd1', name: 'HSK' })
		);
		expect(await screen.findByText('Added 1 new card to HSK.')).toBeTruthy();
		// Adding clears the selection and reloads the states.
		await waitFor(() => expect(screen.queryByRole('button', { name: /to a deck/ })).toBeNull());
		expect(loadPage).toHaveBeenCalledTimes(2);
	});

	it('Forget them removes the selected words from the history', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1), item(2), item(3)]));
		vi.mocked(removeFromHistory).mockResolvedValue({ clearedAt: null, items: [item(2)], extra: {} });
		render(Page, { context: ctx.context });
		const words = await list();
		await fireEvent.click(screen.getByRole('checkbox', { name: '词1' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: '词3' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Forget them' }));
		await waitFor(() => expect(removeFromHistory).toHaveBeenCalledWith(expect.anything(), 3, [1, 3]));
		await waitFor(() => expect(within(words).getAllByRole('listitem')).toHaveLength(1));
		expect(screen.getByText('Removed 2 words from the history.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Forget them' })).toBeNull();
	});

	it('"Select the words you keep looking up" ticks the new words looked up three times or more', async () => {
		vi.mocked(loadPage).mockResolvedValue(
			data(
				[item(1, { count: 5 }), item(2, { count: 3 }), item(3, { count: 2 }), item(4, { count: 9 })],
				{},
				{ 4: 'learning' }
			)
		);
		render(Page, { context: ctx.context });
		await list();
		await fireEvent.click(screen.getByRole('button', { name: 'Select the 2 you keep looking up' }));
		const checked = screen.getAllByRole('checkbox').filter((b) => (b as HTMLInputElement).checked);
		expect(checked.map((b) => b.getAttribute('aria-label'))).toEqual(['词1', '词2']);
		expect(screen.getByRole('button', { name: 'Add 2 to a deck' })).toBeTruthy();
	});

	it('the "No card yet" toggle keeps the words without a card; the count is announced only when it changes', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1), item(2), item(3)], {}, { 2: 'learning' }));
		vi.mocked(removeFromHistory).mockResolvedValue({ clearedAt: null, items: [item(2), item(3)], extra: {} });
		const { container } = render(Page, { context: ctx.context });
		const words = await list();
		const count = await screen.findByText('3 words');
		expect(count.getAttribute('aria-live')).toBeNull();
		const live = container.querySelector('.filter-live') as HTMLElement;
		expect(live.getAttribute('aria-live')).toBe('polite');
		expect(live.textContent).toBe('');
		const toggle = screen.getByRole('button', { name: 'No card yet' });
		expect(toggle.getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(toggle);
		expect(toggle.getAttribute('aria-pressed')).toBe('true');
		expect(within(words).getAllByRole('listitem')).toHaveLength(2);
		await waitFor(() => expect(live.textContent).toBe('2 of 3 words with no card yet'));
		expect(count.textContent).toBe('2 of 3 words with no card yet');
		// Forget has its own status message: the count updates on screen, silently.
		await fireEvent.click(screen.getByRole('checkbox', { name: '词1' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Forget it' }));
		await waitFor(() => expect(count.textContent).toBe('1 of 2 words with no card yet'));
		expect(live.textContent).toBe('2 of 3 words with no card yet');
	});

	it('Clear asks first in a sheet; Cancel does nothing; Delete clears and shows the empty state', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1)]));
		vi.mocked(clearHistory).mockResolvedValue({
			eventsDeleted: 2,
			history: { clearedAt: '2026-11-16T12:00:00Z', items: [], extra: {} }
		});
		render(Page, { context: ctx.context });
		await list();
		await fireEvent.click(screen.getByRole('button', { name: 'Clear history…' }));
		let sheet = await screen.findByRole('dialog', { name: 'Clear the lookup history' });
		expect(sheet.textContent).toContain(
			'Delete the lookup history of Chinese, including old search records? This cannot be undone.'
		);
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Cancel' }));
		expect(clearHistory).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Clear history…' }));
		sheet = await screen.findByRole('dialog', { name: 'Clear the lookup history' });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete' }));
		await waitFor(() =>
			expect(clearHistory).toHaveBeenCalledWith(expect.anything(), 3, expect.any(Date), {
				invalidateEvents: expect.any(Function),
				onRepaired: expect.any(Function)
			})
		);
		expect(await screen.findByText('No lookups yet')).toBeTruthy();
	});

	it('the switch saves the user-global setting and, when off, offers to clear too', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1)]));
		render(Page, { context: ctx.context });
		const sw = await screen.findByRole('switch', { name: /^Record words I look up/ });
		expect(sw.getAttribute('aria-checked')).toBe('true');
		await fireEvent.click(sw);
		await waitFor(() => expect(saveLookupCfg).toHaveBeenCalledWith(expect.anything(), false));
		await waitFor(() => expect(sw.getAttribute('aria-checked')).toBe('false'));
		await fireEvent.click(await screen.findByRole('button', { name: 'Clear history too' }));
		expect(await screen.findByRole('dialog', { name: 'Clear the lookup history' })).toBeTruthy();
	});

	it('a failed load says so with Try again', async () => {
		vi.mocked(loadPage)
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValueOnce(data([item(1)]));
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
		expect(await list()).toBeTruthy();
	});

	it('a word no longer in the dictionary can be selected and forgotten, not opened', async () => {
		vi.mocked(loadPage).mockResolvedValue(data([item(1)], { bases: new Map() }));
		render(Page, { context: ctx.context });
		const words = await list();
		expect(within(words).getByRole('checkbox', { name: 'Not in the dictionary any more' })).toBeTruthy();
		expect(within(words).queryByRole('link')).toBeNull();
	});

	it('words and titles with markup render as text', async () => {
		const evil = '<img src=x onerror=alert(1)>';
		vi.mocked(loadPage).mockResolvedValue(
			data([item(1, { books: [17] })], {
				bases: new Map([[1, base(1, evil)]]),
				books: new Map([[17, '<b>bold</b>']])
			})
		);
		const { container } = render(Page, { context: ctx.context });
		await list();
		expect(container.querySelector('img')).toBeNull();
		expect(container.querySelector('b')).toBeNull();
		expect(container.textContent).toContain(evil);
		expect(container.textContent).toContain('《<b>bold</b>》');
	});

	it('without a workspace it says so and loads nothing', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/Select a workspace/)).toBeTruthy();
		expect(loadPage).not.toHaveBeenCalled();
	});

	it('uses no raw HTML', () => {
		expect(source).not.toContain('{@html');
	});
});
