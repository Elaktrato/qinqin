import { EventLog } from '#lib/events/index.ts';
import type { MockInstance } from 'vitest';
import { testContext, type TestContext, workspacesState } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Entry, SearchHit } from '#lib/api/types.ts';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/search.ts', () => ({ search: vi.fn() }));
// The own-content section (#308) has its own tests (lib/search/own); here it finds nothing.
vi.mock('#lib/api/ownSearch.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/ownSearch.ts')>()),
	searchOwn: vi.fn(async () => ({
		query: '',
		expanded: [],
		counts: { journal: 0, book: 0, note: 0, sentence: 0 },
		total: 0,
		results: []
	}))
}));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(() => Promise.resolve([])) }));
vi.mock('#lib/api/entries.ts', () => ({
	getEntry: vi.fn(),
	getCharsUnderRadical: vi.fn(async () => []),
	getSharedEntry: vi.fn()
}));
vi.mock('#lib/api/components.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/components.ts')>()),
	fetchComponents: vi.fn(async () => ({ chars: {} }))
}));
vi.mock('#lib/api/characters.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/characters.ts')>()),
	fetchCharacters: vi.fn(async () => ({ chars: [] }))
}));
vi.mock('#lib/lookups/sink.ts', () => ({ recordLookup: vi.fn() }));
vi.mock('#lib/entry/AddToStudy.svelte', () => ({ default: () => ({}) }));
vi.mock('#lib/entry/StrokePlayer.svelte', () => ({ default: () => ({}) }));
vi.mock('#lib/notes/store.ts', async (orig) => ({
	...(await orig<typeof import('#lib/notes/store.ts')>()),
	loadNote: vi.fn(async () => null)
}));
vi.mock('#lib/api/audio.ts', () => ({ getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null })) }));
vi.mock('#lib/api/frequency.ts', () => ({
	getEntryRanks: vi.fn(async () => ({ pack: null, ranks: [] }))
}));

import { goto } from '$app/navigation';
import { getEntry } from '#lib/api/entries.ts';
import { recordLookup } from '#lib/lookups/sink.ts';
import { search } from '#lib/api/search.ts';
import { getSchemes } from '#lib/api/schemes.ts';
import { PHONE_MEDIA_QUERY, FRAME_PHONE_BREAKPOINT } from '#lib/frame/breakpoint.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { fetchComponents } from '#lib/api/components.ts';
import { fetchCharacters } from '#lib/api/characters.ts';
import Page from './+page.svelte';

// The session's event log (record 0009): its methods, faked on the class.
let record!: MockInstance<EventLog['record']>;
beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'load').mockImplementation((async () => []) as never);
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	record = vi.spyOn(EventLog.prototype, 'record').mockImplementation((async () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const searchMock = vi.mocked(search);
const getEntryMock = vi.mocked(getEntry);

function hit(id: number, written: string): SearchHit {
	return { id, written, readings: [], source: 'written' } as unknown as SearchHit;
}

function entry(id: number, written: string): Entry {
	return {
		id,
		language: 'zh',
		kind: 'word',
		written,
		readings: [{ type: 'pinyin', value: 'fu4', plain: 'fu', ord: 0 }],
		attrs: {},
		radicalId: null,
		badges: [],
		variants: [],
		sentences: [],
		senses: [],
		forms: [],
		characters: []
	};
}

/** setViewport mimics the frame's one switch: the phone by default. */
function setViewport(phone: boolean): void {
	const media = phone ? PHONE_MEDIA_QUERY : `(min-width: ${FRAME_PHONE_BREAKPOINT}px)`;
	vi.stubGlobal(
		'matchMedia',
		vi.fn((q: string) => ({
			matches: q === media,
			media: q,
			onchange: null,
			addEventListener: vi.fn(),
			removeEventListener: vi.fn(),
			addListener: vi.fn(),
			removeListener: vi.fn(),
			dispatchEvent: vi.fn()
		}))
	);
}

function deferred<T>() {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

beforeEach(() => {
	setUrl('/search');
	setViewport(true);
	getEntryMock.mockRejectedValue(new Error('no entry stubbed'));
	ctx.session.workspaces.set({
		list: [],
		current: { id: 1, language: 'zh', name: 'zh' } as never
	});
});

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	vi.unstubAllGlobals();
});

describe('search page', () => {
	it('mirrors the URL query into the input and searches it', async () => {
		searchMock.mockResolvedValue([hit(1, '你好')]);
		setUrl('/search?q=nihao');
		render(Page, { context: ctx.context });
		const input = screen.getByLabelText('Search entries') as HTMLInputElement;
		await waitFor(() => expect(input.value).toBe('nihao'));
		expect(searchMock).toHaveBeenCalledWith('zh', 'nihao', expect.anything());
		expect(await screen.findByText('你好')).toBeTruthy();
	});

	it('submitting navigates to the trimmed query', async () => {
		render(Page, { context: ctx.context });
		const input = screen.getByLabelText('Search entries');
		await fireEvent.input(input, { target: { value: '  ni  ' } });
		await fireEvent.submit(input.closest('form')!);
		expect(vi.mocked(goto).mock.calls[0][0]).toBe('/search?q=ni');
	});

	it('with e the split marks the selection and links back to the list', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		setUrl('/search?q=qin&e=7');
		render(Page, { context: ctx.context });
		await screen.findByText('勤奋');
		expect(document.querySelector('.split')?.classList.contains('has-selection')).toBe(true);
		const back = screen.getByRole('link', { name: 'Back to results' });
		expect(back.getAttribute('href')).toBe('/search?q=qin');
	});

	it('shows the URL entry even when it is not among the hits, and records that entry', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		getEntryMock.mockImplementation(async (id: number) => (id === 9 ? entry(9, '覆') : entry(7, '勤奋')));
		setUrl('/search?q=cover&e=9');
		render(Page, { context: ctx.context });
		const heading = await screen.findByRole('heading', { level: 2, name: '覆' });
		expect(heading.textContent).toBe('覆');
		await waitFor(() => expect(record).toHaveBeenCalledWith('view', 1, { entryId: 9 }));
		expect(record).not.toHaveBeenCalledWith('view', 1, { entryId: 7 });
		expect(document.title).toBe('覆 · Search · qinqin');
	});

	it('with e and no q shows the entry, its Back link and no search', async () => {
		getEntryMock.mockResolvedValue(entry(9, '覆'));
		setUrl('/search?e=9');
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { level: 2, name: '覆' })).toBeTruthy();
		expect(searchMock).not.toHaveBeenCalled();
		expect(screen.getByRole('link', { name: 'Back to results' }).getAttribute('href')).toBe('/search');
		expect(document.querySelector('.split')?.classList.contains('has-selection')).toBe(true);
	});

	it('keeps the URL entry when a filter change returns no hits (phone: Back stays)', async () => {
		searchMock.mockResolvedValue([]);
		getEntryMock.mockResolvedValue(entry(9, '覆'));
		setUrl('/search?q=cover&kind=character&e=9');
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { level: 2, name: '覆' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to results' }).getAttribute('href')).toBe(
			'/search?q=cover&kind=character'
		);
	});

	it('with e and a failed search still shows the entry and the Back link', async () => {
		searchMock.mockRejectedValue(new Error('search down'));
		getEntryMock.mockResolvedValue(entry(9, '覆'));
		setUrl('/search?q=cover&e=9');
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { level: 2, name: '覆' })).toBeTruthy();
		expect(screen.getByRole('alert')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to results' })).toBeTruthy();
	});

	it('without e previews the first result on a wide screen, records no view and marks no row', async () => {
		setViewport(false);
		searchMock.mockResolvedValue([hit(7, '勤奋'), hit(8, '勤劳')]);
		getEntryMock.mockResolvedValue(entry(7, '勤奋'));
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { level: 2, name: '勤奋' })).toBeTruthy();
		expect(screen.queryByRole('link', { name: 'Back to results' })).toBeNull();
		expect(document.querySelector('[aria-current="true"]')).toBeNull();
		expect(record).not.toHaveBeenCalled();
		expect(document.title).toBe('Search · qinqin');
	});

	it('clicking a result selects it in the URL and records one lookup', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		const link = await screen.findByRole('link', { name: /^勤奋/ });
		await fireEvent.click(link);
		expect(vi.mocked(goto).mock.calls[0][0]).toBe('/search?q=qin&e=7');
		expect(recordLookup).toHaveBeenCalledTimes(1);
	});

	it('on a phone a click pushes the URL, scrolls to the top and focuses the entry heading', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		getEntryMock.mockResolvedValue(entry(7, '勤奋'));
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		const link = await screen.findByRole('link', { name: /^勤奋/ });
		await fireEvent.click(link);
		expect(vi.mocked(goto).mock.calls[0][1]).toEqual({
			replace: false,
			reset: true
		});
		// The goto itself is mocked: follow its URL as the browser would.
		setUrl('/search?q=qin&e=7');
		await tick();
		const heading = await screen.findByRole('heading', { level: 2, name: '勤奋' });
		await waitFor(() => expect(document.activeElement).toBe(heading));
	});

	it('on a wide screen a click replaces the URL and keeps focus on the row', async () => {
		setViewport(false);
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		const link = await screen.findByRole('link', { name: /^勤奋/ });
		link.focus();
		await fireEvent.click(link);
		expect(vi.mocked(goto).mock.calls[0][1]).toEqual({
			replace: true,
			reset: false
		});
		expect(document.activeElement).toBe(link);
	});

	it('Arrow keys, Home and End move between rows; one row is the tab stop', async () => {
		searchMock.mockResolvedValue([hit(1, 'a'), hit(2, 'b'), hit(3, 'c')]);
		setUrl('/search?q=x');
		render(Page, { context: ctx.context });
		const rows = await screen.findAllByRole('link', { name: /^[abc]\b/ });
		expect(rows.map((r) => r.getAttribute('tabindex'))).toEqual(['0', '-1', '-1']);
		rows[0].focus();
		await fireEvent.keyDown(rows[0], { key: 'ArrowDown' });
		expect(document.activeElement).toBe(rows[1]);
		await fireEvent.keyDown(rows[1], { key: 'ArrowUp' });
		expect(document.activeElement).toBe(rows[0]);
		await fireEvent.keyDown(rows[0], { key: 'End' });
		expect(document.activeElement).toBe(rows[2]);
		expect(rows[2].getAttribute('tabindex')).toBe('0');
		await fireEvent.keyDown(rows[2], { key: 'Home' });
		expect(document.activeElement).toBe(rows[0]);
		expect(rows[0].getAttribute('tabindex')).toBe('0');
	});

	it('Back to results returns focus to the row that was selected', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋'), hit(8, '勤劳')]);
		getEntryMock.mockResolvedValue(entry(8, '勤劳'));
		setUrl('/search?q=qin&e=8');
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: '勤劳' });
		expect(screen.getByRole('link', { name: 'Back to results' }).getAttribute('href')).toBe('/search?q=qin');
		// Follow the link as the browser would.
		setUrl('/search?q=qin');
		await tick();
		const row = await screen.findByRole('link', { name: /^勤劳/ });
		await waitFor(() => expect(document.activeElement).toBe(row));
	});

	it('keeps the announced count after a selection', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋'), hit(8, '勤劳')]);
		getEntryMock.mockResolvedValue(entry(7, '勤奋'));
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		const status = await screen.findByRole('status');
		await waitFor(() => expect(status.textContent).toBe('2 results for “qin”.'));
		await fireEvent.click(await screen.findByRole('link', { name: /^勤奋/ }));
		expect(status.textContent).toBe('2 results for “qin”.');
	});

	it('ignores a stale response that resolves after a newer search', async () => {
		const first = deferred<SearchHit[]>();
		const second = deferred<SearchHit[]>();
		searchMock.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
		setUrl('/search?q=a');
		render(Page, { context: ctx.context });
		await tick();
		setUrl('/search?q=b');
		await tick();
		second.resolve([hit(2, 'NEW')]);
		await screen.findByText('NEW');
		first.resolve([hit(1, 'OLD')]);
		await tick();
		await Promise.resolve();
		expect(screen.queryByText('OLD')).toBeNull();
		expect(screen.getByText('NEW')).toBeTruthy();
	});

	it('announces the result count in a polite live region', async () => {
		searchMock.mockResolvedValue([hit(1, 'a'), hit(2, 'b')]);
		setUrl('/search?q=x');
		render(Page, { context: ctx.context });
		const status = await screen.findByRole('status');
		await waitFor(() => expect(status.textContent).toBe('2 results for “x”.'));
		expect(status.getAttribute('aria-live')).toBe('polite');
	});

	it('announces an empty result and a single result', async () => {
		searchMock.mockResolvedValueOnce([hit(1, 'a')]);
		setUrl('/search?q=x');
		render(Page, { context: ctx.context });
		const status = await screen.findByRole('status');
		await waitFor(() => expect(status.textContent).toBe('1 result for “x”.'));
		searchMock.mockResolvedValueOnce([]);
		setUrl('/search?q=y');
		await waitFor(() => expect(status.textContent).toBe('No results for “y”.'));
	});

	it('submitting the same query again searches again (a refresh)', async () => {
		searchMock.mockResolvedValue([hit(1, 'a')]);
		setUrl('/search?q=ni');
		render(Page, { context: ctx.context });
		await screen.findByText('a');
		expect(searchMock).toHaveBeenCalledTimes(1);
		const input = screen.getByLabelText('Search entries');
		await fireEvent.submit(input.closest('form')!);
		await waitFor(() => expect(searchMock).toHaveBeenCalledTimes(2));
		expect(goto).not.toHaveBeenCalled();
	});

	it('submitting the same text drops e and navigates to the URL without it', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		getEntryMock.mockResolvedValue(entry(7, '勤奋'));
		setUrl('/search?q=qin&e=7');
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: '勤奋' });
		const input = screen.getByLabelText('Search entries');
		await fireEvent.submit(input.closest('form')!);
		expect(vi.mocked(goto).mock.calls[0][0]).toBe('/search?q=qin');
	});

	it('puts the trimmed query back into the input on submit', async () => {
		searchMock.mockResolvedValue([]);
		setUrl('/search?q=ni');
		render(Page, { context: ctx.context });
		const input = screen.getByLabelText('Search entries') as HTMLInputElement;
		await waitFor(() => expect(input.value).toBe('ni'));
		await fireEvent.input(input, { target: { value: '  ni  ' } });
		await fireEvent.submit(input.closest('form')!);
		await waitFor(() => expect(input.value).toBe('ni'));
	});

	describe('search as you type', () => {
		beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }));
		afterEach(() => vi.useRealTimers());

		it('searches after a pause in typing: one navigation for the whole word, keeping focus', async () => {
			render(Page, { context: ctx.context });
			const input = screen.getByLabelText('Search entries');
			for (const text of ['h', 'ha', 'hau']) {
				await fireEvent.input(input, { target: { value: text } });
				vi.advanceTimersByTime(200);
			}
			expect(goto).not.toHaveBeenCalled();
			vi.advanceTimersByTime(200);
			expect(vi.mocked(goto).mock.calls).toEqual([['/search?q=hau', { replace: false, reset: false }]]);
		});

		it('replaces the history entry once a search is shown, and skips the search already shown', async () => {
			searchMock.mockResolvedValue([hit(1, 'a')]);
			setUrl('/search?q=hau');
			render(Page, { context: ctx.context });
			const input = screen.getByLabelText('Search entries');
			await fireEvent.input(input, { target: { value: 'hau ' } });
			vi.advanceTimersByTime(400);
			expect(goto).not.toHaveBeenCalled();
			await fireEvent.input(input, { target: { value: 'haus' } });
			vi.advanceTimersByTime(400);
			expect(vi.mocked(goto).mock.calls[0]).toEqual(['/search?q=haus', { replace: true, reset: false }]);
		});

		it('waits for the end of an input-method composition (pinyin, kana)', async () => {
			render(Page, { context: ctx.context });
			const input = screen.getByLabelText('Search entries');
			await fireEvent.compositionStart(input);
			await fireEvent.input(input, { target: { value: 'ni' } });
			vi.advanceTimersByTime(1000);
			expect(goto).not.toHaveBeenCalled();
			await fireEvent.input(input, { target: { value: '你' } });
			await fireEvent.compositionEnd(input);
			vi.advanceTimersByTime(400);
			expect(vi.mocked(goto).mock.calls[0][0]).toBe('/search?q=%E4%BD%A0');
		});

		it('keeps letters typed while the URL catches up, and the old rows while the next search loads', async () => {
			const next = deferred<SearchHit[]>();
			searchMock.mockResolvedValueOnce([hit(1, 'Haus')]).mockReturnValueOnce(next.promise);
			setUrl('/search?q=hau');
			render(Page, { context: ctx.context });
			await screen.findByText('Haus');
			const input = screen.getByLabelText('Search entries') as HTMLInputElement;
			await fireEvent.input(input, { target: { value: 'haus' } });
			vi.advanceTimersByTime(400);
			await fireEvent.input(input, { target: { value: 'hausa' } });
			setUrl('/search?q=haus');
			await tick();
			expect(input.value).toBe('hausa');
			expect(screen.getByText('Haus')).toBeTruthy();
			expect(screen.queryByText('Searching…')).toBeNull();
			next.resolve([hit(2, 'Hausaufgabe')]);
			expect(await screen.findByText('Hausaufgabe')).toBeTruthy();
		});
	});

	it('handles a rejected navigation on submit (no unhandled rejection)', async () => {
		const rejected = Promise.reject(new Error('superseded'));
		const handled = vi.spyOn(rejected, 'catch');
		vi.mocked(goto).mockReturnValueOnce(rejected as never);
		render(Page, { context: ctx.context });
		const input = screen.getByLabelText('Search entries');
		await fireEvent.input(input, { target: { value: 'ni' } });
		await fireEvent.submit(input.closest('form')!);
		expect(handled).toHaveBeenCalled();
	});

	it('says when the result list is capped at 50', async () => {
		searchMock.mockResolvedValue(Array.from({ length: 50 }, (_, i) => hit(i + 1, `w${i}`)));
		setUrl('/search?q=x');
		render(Page, { context: ctx.context });
		expect(await screen.findByText(/Showing the first 50 results/)).toBeTruthy();
	});

	it('says workspaces are loading, not that none is selected, while they load', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), false);
		render(Page, { context: ctx.context });
		expect((screen.getByLabelText('Search entries') as HTMLInputElement).placeholder).toBe('Loading workspaces…');
	});

	it('disables the search input and says why when there is no workspace', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), true);
		render(Page, { context: ctx.context });
		expect((screen.getByLabelText('Search entries') as HTMLInputElement).placeholder).toBe(
			'Select a workspace to search'
		);
		expect((screen.getByLabelText('Search entries') as HTMLInputElement).disabled).toBe(true);
	});

	it('links the radical and part lookup in ja and zh workspaces only', async () => {
		render(Page, { context: ctx.context });
		const link = await screen.findByRole('link', { name: 'Radicals and parts' });
		expect(link.getAttribute('href')).toBe('/search/parts');
		cleanup();
		ctx.session.workspaces.set({ list: [], current: { id: 2, language: 'es', name: 'es' } as never });
		render(Page, { context: ctx.context });
		await tick();
		expect(screen.queryByRole('link', { name: 'Radicals and parts' })).toBeNull();
	});

	it('records no lookup event for a query (#72)', async () => {
		searchMock.mockResolvedValue([hit(1, '你好')]);
		setUrl('/search?q=nihao');
		render(Page, { context: ctx.context });
		await screen.findByText('你好');
		expect(record).not.toHaveBeenCalled();
		expect(recordLookup).not.toHaveBeenCalled();
	});

	it('opening a result records it once in the lookup history, source search', async () => {
		searchMock.mockResolvedValue([hit(7, '你好'), hit(8, '世界')]);
		setUrl('/search?q=ni');
		render(Page, { context: ctx.context });
		const link = await screen.findByText('你好');
		link.addEventListener('click', (e) => e.preventDefault());
		await fireEvent.click(link);
		expect(recordLookup).toHaveBeenCalledExactlyOnceWith(expect.anything(), 1, { entryId: 7, source: 'search' });
	});

	it('links the lookup history', async () => {
		render(Page, { context: ctx.context });
		const nav = screen.getByRole('navigation', { name: 'More ways to search' });
		expect(within(nav).getByRole('link', { name: 'Lookup history' }).getAttribute('href')).toBe('/lookups');
	});

	it('a middle-click open records too; a right-button auxclick does not', async () => {
		searchMock.mockResolvedValue([hit(7, '你好')]);
		setUrl('/search?q=ni');
		render(Page, { context: ctx.context });
		const link = await screen.findByText('你好');
		await fireEvent(link, new MouseEvent('auxclick', { bubbles: true, button: 2 }));
		expect(recordLookup).not.toHaveBeenCalled();
		await fireEvent(link, new MouseEvent('auxclick', { bubbles: true, button: 1 }));
		expect(recordLookup).toHaveBeenCalledExactlyOnceWith(expect.anything(), 1, { entryId: 7, source: 'search' });
	});

	it('a middle-click records the lookup and leaves the browser to open its tab', async () => {
		searchMock.mockResolvedValue([hit(7, '你好')]);
		setUrl('/search?q=ni');
		render(Page, { context: ctx.context });
		const link = await screen.findByText('你好');
		const event = new MouseEvent('auxclick', { bubbles: true, cancelable: true, button: 1 });
		expect(link.dispatchEvent(event)).toBe(true);
		expect(recordLookup).toHaveBeenCalledExactlyOnceWith(expect.anything(), 1, { entryId: 7, source: 'search' });
		expect(goto).not.toHaveBeenCalled();
	});
});

describe('the search field and filters (#104)', () => {
	const schemes = [
		{
			id: 1,
			name: 'HSK',
			unit: 'character',
			language: 'zh',
			packId: 'hsk',
			levels: [
				{ id: 1, ord: 0, name: '1' },
				{ id: 2, ord: 1, name: '3' }
			]
		}
	];

	it('is the library search field with a named Draw icon link (Han languages)', async () => {
		render(Page, { context: ctx.context });
		const form = screen.getByRole('search');
		const input = screen.getByRole('searchbox', { name: 'Search entries' });
		expect(form.contains(input)).toBe(true);
		expect((input as HTMLInputElement).name).toBe('q');
		const draw = await screen.findByRole('link', { name: 'Draw a character' });
		expect(draw.getAttribute('href')).toBe('/search/draw');
		expect(form.contains(draw)).toBe(true);
	});

	it('All, Words, Characters and My notes are underline tabs (links); the current one is aria-current', async () => {
		searchMock.mockResolvedValue([]);
		setUrl('/search?q=x&kind=word');
		render(Page, { context: ctx.context });
		const nav = await screen.findByRole('navigation', { name: 'Show' });
		const links = within(nav).getAllByRole('link');
		expect(links.map((l) => l.textContent?.trim())).toEqual(['All', 'Words', 'Characters', 'My notes']);
		expect(links[1].getAttribute('aria-current')).toBe('page');
		expect(links[0].getAttribute('href')).toBe('/search?q=x');
		expect(links[2].getAttribute('href')).toBe('/search?q=x&kind=character');
		expect(links[3].getAttribute('href')).toBe('/search?q=x&kind=notes');
		// The server narrows Words to words.
		expect(searchMock).toHaveBeenCalledWith('zh', 'x', expect.objectContaining({ kind: 'word' }));
	});

	it('Level: any opens a Menu with Any level and the schemes levels; a pick sets both and keeps e', async () => {
		vi.mocked(getSchemes).mockResolvedValue(schemes as never);
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		getEntryMock.mockResolvedValue(entry(7, '勤奋'));
		setUrl('/search?q=x&e=7');
		render(Page, { context: ctx.context });
		const trigger = await screen.findByRole('button', { name: /Level: any/ });
		await fireEvent.click(trigger);
		expect(screen.getByRole('menuitemradio', { name: 'Any level' })).toBeTruthy();
		await fireEvent.click(await screen.findByRole('menuitemradio', { name: 'HSK 1' }));
		expect(vi.mocked(goto).mock.calls.at(-1)?.[0]).toBe('/search?q=x&scheme=hsk&level=1&e=7');
	});

	it('Escape in the level Menu returns focus to its button', async () => {
		vi.mocked(getSchemes).mockResolvedValue(schemes as never);
		render(Page, { context: ctx.context });
		const trigger = await screen.findByRole('button', { name: /Level: any/ });
		await fireEvent.click(trigger);
		await fireEvent.keyDown(await screen.findByRole('menu'), { key: 'Escape' });
		expect(document.activeElement).toBe(trigger);
	});

	it('shows Clear filters only when a level is set (the tabs are not filters)', async () => {
		vi.mocked(getSchemes).mockResolvedValue(schemes as never);
		setUrl('/search?q=x&kind=word');
		render(Page, { context: ctx.context });
		await screen.findByRole('button', { name: /Level: any/ });
		expect(screen.queryByRole('button', { name: 'Clear filters' })).toBeNull();
		cleanup();
		setUrl('/search?q=x&scheme=hsk&level=1');
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('button', { name: 'Clear filters' })).toBeTruthy();
	});
});

describe('the search layout switch (#104)', () => {
	it('uses the frame 720px switch in the CSS and the script', async () => {
		const source = (await import('./+page.svelte?raw')).default as string;
		expect(source).toContain('max-width: 719.98px');
		expect(source).toContain('min-width: 720px');
		expect(source).toContain('PHONE_MEDIA_QUERY');
		expect(source).not.toContain('45rem');
	});

	it('does not fetch the preview that the phone hides', async () => {
		searchMock.mockResolvedValue([hit(7, '勤奋')]);
		setUrl('/search?q=qin');
		render(Page, { context: ctx.context });
		await screen.findByRole('link', { name: /^勤奋/ });
		await new Promise((r) => setTimeout(r, 0));
		expect(getEntryMock).not.toHaveBeenCalled();
	});
});

it('links the detail not-found state back to the current search URL (#104)', async () => {
	searchMock.mockResolvedValue([hit(7, '勤奋')]);
	getEntryMock.mockRejectedValue(new (await import('#lib/api/client.ts')).ApiError(404, 'not found'));
	setUrl('/search?q=qin&kind=word&e=999');
	render(Page, { context: ctx.context });
	expect(await screen.findByRole('heading', { level: 2, name: 'Entry not found' })).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Back to search' }).getAttribute('href')).toBe('/search?q=qin&kind=word');
});

describe('search page a11y names (#104)', () => {
	it('names every icon-only button and gives it a tooltip', async () => {
		render(Page, { context: ctx.context });
		const iconButtons = [...screen.queryAllByRole('button'), ...screen.getAllByRole('link')].filter(
			(b) => (b.textContent ?? '').trim() === ''
		);
		expect(iconButtons.length).toBeGreaterThan(0);
		for (const button of iconButtons) {
			expect(button.getAttribute('aria-label')).toBeTruthy();
			expect(button.parentElement?.querySelector('[role="tooltip"]')?.textContent).toBe(
				button.getAttribute('aria-label')
			);
		}
	});
});

/** zhHit: a Chinese hit with a numbered pinyin reading. */
function zhHit(id: number, written: string, kind: 'word' | 'character', pinyin: string): SearchHit {
	return {
		id,
		written,
		kind,
		language: 'zh',
		source: 'written',
		readings: [{ type: 'pinyin', value: pinyin, plain: pinyin.replace(/[0-9 ]/g, ''), ord: 0 }],
		senses: [{ glosses: [{ text: 'x' }] }]
	} as unknown as SearchHit;
}

describe('the Dictionary views (#361)', () => {
	it('a syllable (gu) chooses a tone and shows the character strip of its first syllable only', async () => {
		searchMock.mockResolvedValue([
			zhHit(1, '故', 'character', 'gu4'),
			zhHit(2, '古', 'character', 'gu3'),
			zhHit(3, '故乡', 'word', 'gu4 xiang1'),
			zhHit(4, '咕', 'character', 'gu1'),
			zhHit(5, '辜负', 'word', 'gu1 fu4'),
			zhHit(6, '安顾', 'word', 'an1 gu4')
		]);
		setUrl('/search?q=gu');
		render(Page, { context: ctx.context });
		const choice = await screen.findByRole('radiogroup', { name: 'Tone' });
		expect(
			within(choice)
				.getAllByRole('radio')
				.map((r) => r.textContent?.trim())
		).toEqual(['All', 'gū', 'gǔ', 'gù']);
		const strip = screen.getByRole('heading', { name: /Characters · 3/ }).closest('section')!;
		expect(
			within(strip)
				.getAllByRole('link')
				.map((a) => a.getAttribute('href'))
		).toEqual(['/entry/1', '/entry/2', '/entry/4']);
		const words = screen.getByRole('list', { name: 'Words' });
		// 安顾 does not start with gu.
		expect(within(words).queryByRole('link', { name: /^安顾/ })).toBeNull();
		expect(within(words).getByRole('link', { name: /^故乡/ })).toBeTruthy();
	});

	it('a syllable with a tone (gu4) keeps that tone; the URL tone 0 shows all', async () => {
		searchMock.mockResolvedValue([zhHit(1, '故', 'character', 'gu4'), zhHit(2, '古', 'character', 'gu3')]);
		setUrl('/search?q=gu4');
		render(Page, { context: ctx.context });
		const strip = (await screen.findByRole('heading', { name: /Characters · 1/ })).closest('section')!;
		expect(within(strip).getAllByRole('link')).toHaveLength(1);
		// Asked without its tone, so every tone of gu comes back to pick from.
		expect(searchMock).toHaveBeenCalledWith('zh', 'gu', expect.anything());
		cleanup();
		setUrl('/search?q=gu4&tone=0');
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { name: /Characters · 2/ });
	});

	it('a pinyin word (guxiang) shows words only', async () => {
		searchMock.mockResolvedValue([zhHit(3, '故乡', 'word', 'gu4 xiang1'), zhHit(1, '故', 'character', 'gu4')]);
		setUrl('/search?q=guxiang');
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { name: /Words · 1/ });
		expect(screen.queryByRole('heading', { name: /Characters/ })).toBeNull();
		expect(screen.queryByRole('radiogroup')).toBeNull();
	});

	it('a toned pinyin word over capped results says only those were checked, not "the first 50 shown"', async () => {
		searchMock.mockResolvedValue([
			zhHit(1, '事实', 'word', 'shi4 shi2'),
			zhHit(2, '逝世', 'word', 'shi4 shi4'),
			...Array.from({ length: 48 }, (_, i) => zhHit(100 + i, `s${i}`, 'word', 'shi2 shi4'))
		]);
		setUrl('/search?q=shi4shi2');
		render(Page, { context: ctx.context });
		await screen.findByRole('heading', { name: /Words · 1/ });
		expect(screen.getByText(/Only the first 50 dictionary results were checked/)).toBeTruthy();
		expect(screen.queryByText(/Showing the first 50 results/)).toBeNull();
	});

	it('the My notes tab shows your own results, not the dictionary list', async () => {
		searchMock.mockResolvedValue([zhHit(3, '故乡', 'word', 'gu4 xiang1')]);
		setUrl('/search?q=gu&kind=notes');
		render(Page, { context: ctx.context });
		const nav = await screen.findByRole('navigation', { name: 'Show' });
		expect(within(nav).getByRole('link', { name: 'My notes' }).getAttribute('aria-current')).toBe('page');
		await tick();
		expect(screen.queryByRole('list', { name: 'Words' })).toBeNull();
	});

	it('one character that is a part adds the characters built with it, linking to find by parts', async () => {
		vi.mocked(fetchComponents).mockResolvedValue({
			chars: { 故: ['古', '攵'], 姑: ['女', '古'], 古: ['十', '口'] }
		} as never);
		vi.mocked(fetchCharacters).mockResolvedValue({
			chars: [
				{ i: 1, c: '故', r: 'gù', m: '' },
				{ i: 2, c: '古', r: 'gǔ', m: '' },
				{ i: 7, c: '姑', r: 'gū', m: '' }
			]
		} as never);
		searchMock.mockResolvedValue([zhHit(2, '古', 'character', 'gu3')]);
		setUrl('/search?q=古');
		render(Page, { context: ctx.context });
		await screen.findByText('Built with 古');
		expect(screen.getByRole('heading', { name: /Characters · 3/ })).toBeTruthy();
		const marks = screen.getByText('Built with 古').nextElementSibling!;
		expect([...marks.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual(['/entry/1', '/entry/7']);
	});
});
