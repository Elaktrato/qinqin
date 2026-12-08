import 'fake-indexeddb/auto';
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

import { IDBFactory } from 'fake-indexeddb';
import fixture from '../../../../../docs/contracts/offline/search.json';
import { ApiError } from '#lib/api/client.ts';
import { getEntry } from '#lib/api/entries.ts';
import { search } from '#lib/api/search.ts';
import { browserOfflineDeps, OfflineDictionaries } from '#lib/offline/offline.svelte.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { offlineDbWith } from '#lib/testing/offlineDb.ts';
import Page from './+page.svelte';

// Search when the server cannot be reached (#455): the kept dictionaries answer, and the page says so. A shared or
// pasted text ("Look up in qinqin", lib/native/incoming.ts) opens this page with the text as its query, so it answers
// offline the same way.

beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'load').mockImplementation(((async () => [])) as never);
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	vi.spyOn(EventLog.prototype, 'record').mockImplementation(((async () => {})) as never);
});

let ctx: TestContext = testContext();
beforeEach(async () => {
	ctx = testContext();
	const factory = new IDBFactory();
	await (await offlineDbWith(fixture.dictionaries, factory)).close();
	const offline = new OfflineDictionaries(browserOfflineDeps(factory));
	Object.defineProperty(ctx.session, 'offlineDictionaries', { get: () => offline, configurable: true });
	vi.mocked(getEntry).mockRejectedValue(new TypeError('Failed to fetch'));
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
});

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const offlineNote = () => screen.queryAllByRole('status').find((n) => n.textContent?.includes('Offline results')) ?? null;

describe('search page offline (#455)', () => {
	it('answers from the kept dictionaries with the Offline results note when the server cannot be reached', async () => {
		vi.mocked(search).mockRejectedValue(new TypeError('Failed to fetch'));
		setUrl('/search?q=shu');
		render(Page, { context: ctx.context });
		expect((await screen.findAllByText('书店')).length).toBeGreaterThan(0);
		expect(screen.getAllByText('书').length).toBeGreaterThan(0);
		expect(offlineNote()?.textContent).toContain('meanings match only from the start of a word');
		expect(screen.queryByText('Search failed.')).toBeNull();
	});

	it('shows no note when the server answers', async () => {
		vi.mocked(search).mockResolvedValue([{ id: 8, written: '书', readings: [], source: 'written' } as unknown as SearchHit]);
		setUrl('/search?q=shu');
		render(Page, { context: ctx.context });
		expect((await screen.findAllByText('书')).length).toBeGreaterThan(0);
		expect(offlineNote()).toBeNull();
	});

	it('keeps the error for an answer that is not about reaching the server', async () => {
		vi.mocked(search).mockRejectedValue(new ApiError(400, '{"error":"bad_request","message":"x"}'));
		setUrl('/search?q=shu');
		render(Page, { context: ctx.context });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy());
		expect(offlineNote()).toBeNull();
	});
});
