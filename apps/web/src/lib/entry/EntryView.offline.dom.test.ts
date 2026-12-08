import 'fake-indexeddb/auto';
import { EventLog } from '#lib/events/index.ts';
import type { MockInstance } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/entries.ts', () => ({
	getEntry: vi.fn(),
	getCharsUnderRadical: vi.fn(async () => []),
	getSharedEntry: vi.fn(),
	removeSentence: vi.fn(async () => {}),
	addSentence: vi.fn(),
	putSentenceTranslation: vi.fn(),
	translateSentenceWithAI: vi.fn()
}));
vi.mock('#lib/api/audio.ts', () => ({ getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null })) }));
vi.mock('#lib/api/frequency.ts', () => ({
	getEntryRanks: vi.fn(async () => ({ pack: null, ranks: [] }))
}));
vi.mock('#lib/entry/StrokePlayer.svelte', () => ({ default: () => ({}) }));
vi.mock('#lib/features/flashcards/commands/cards.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/flashcards/commands/cards.ts')>()),
	addCard: vi.fn(async () => ({})),
	deleteCards: vi.fn(async () => [])
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn(async () => ({ decks: [], cards: [], known: [] })),
	hasCard: vi.fn(() => false)
}));
vi.mock('#lib/studycore/commands/keyed.ts', async (orig) => ({
	...(await orig<typeof import('#lib/studycore/commands/keyed.ts')>()),
	setKnownMark: vi.fn(async () => {})
}));
vi.mock('#lib/api/components.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/components.ts')>()),
	fetchComponents: vi.fn(async () => ({ chars: {} }))
}));
vi.mock('#lib/api/characters.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/characters.ts')>()),
	fetchCharacters: vi.fn(async () => ({ chars: [] }))
}));
vi.mock('#lib/api/search.ts', () => ({ search: vi.fn(async () => []) }));
vi.mock('#lib/api/examples.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/examples.ts')>()),
	getExamples: vi.fn(async () => ({ drafts: [], defaultLevel: 'beginner', lastRequest: null })),
	deleteAiSentence: vi.fn(async () => {})
}));
vi.mock('#lib/api/ai.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ai.ts')>()),
	getAiStatus: vi.fn(async () => ({ available: true })),
	getAiProviders: vi.fn(async () => ({ providers: [], canManageCustom: false, privateAllowed: false }))
}));
vi.mock('#lib/entry/EntryEditForm.svelte', () => import('./testing/SaveEditor.svelte'));
vi.mock('#lib/notes/store.ts', async (orig) => ({
	...(await orig<typeof import('#lib/notes/store.ts')>()),
	loadNote: vi.fn(async () => null)
}));

import { IDBFactory } from 'fake-indexeddb';
import fixture from '../../../../../docs/contracts/offline/search.json';
import { ApiError } from '#lib/api/client.ts';
import { getEntry } from '#lib/api/entries.ts';
import { browserOfflineDeps, OfflineDictionaries } from '#lib/offline/offline.svelte.ts';
import { offlineDbWith } from '#lib/testing/offlineDb.ts';
import EntryView from './EntryView.svelte';

// The entry page when the server cannot be reached (#455): the kept dictionaries answer, and the page says it is
// an offline copy and what it lacks.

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
});

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('EntryView offline (#455)', () => {
	it('shows the kept copy with the Offline copy note when the server cannot be reached', async () => {
		vi.mocked(getEntry).mockRejectedValue(new TypeError('Failed to fetch'));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		expect(await screen.findByRole('heading', { level: 1, name: '好' })).toBeTruthy();
		const note = screen.getAllByRole('status').find((n) => n.textContent?.includes('Offline copy'))!;
		expect(note.textContent).toContain('Offline copy');
		expect(note.textContent).toContain('Example sentences, levels, notes and recordings need a connection.');
		expect(screen.getByText('good')).toBeTruthy();
	});

	it('shows the server\'s entry without the note when it answers', async () => {
		vi.mocked(getEntry).mockResolvedValue({
			id: 5, language: 'zh', kind: 'word', written: '好', readings: [], attrs: {}, radicalId: null,
			badges: [], variants: [], sentences: [], senses: [], forms: [], characters: []
		} as Entry);
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		expect(await screen.findByRole('heading', { level: 1, name: '好' })).toBeTruthy();
		expect(screen.queryByText('Offline copy')).toBeNull();
	});

	it('keeps the server\'s not-found and the error for an entry the device does not keep', async () => {
		vi.mocked(getEntry).mockRejectedValue(new ApiError(404, '{"error":"not_found","message":"x"}'));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		await waitFor(() => expect(screen.getByText('Entry not found')).toBeTruthy());
		cleanup();
		vi.mocked(getEntry).mockRejectedValue(new TypeError('Failed to fetch'));
		render(EntryView, { props: { entryId: 9999 }, context: ctx.context });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy());
		expect(screen.queryByText('Offline copy')).toBeNull();
	});
});
