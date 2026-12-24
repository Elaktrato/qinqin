import { readFileSync } from 'node:fs';
import { join } from 'node:path';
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

import { fireEvent, within } from '@testing-library/svelte';
import { ApiError } from '#lib/api/client.ts';
import { getEntry, putSentenceTranslation, removeSentence } from '#lib/api/entries.ts';
import { addCard, deleteCards } from '#lib/features/flashcards/commands/cards.ts';
import { getEntryRanks } from '#lib/api/frequency.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import EntryView from './EntryView.svelte';
import { setKnownMark } from '#lib/studycore/commands/keyed.ts';
import { fetchComponents } from '#lib/api/components.ts';
import { fetchCharacters } from '#lib/api/characters.ts';
import { search } from '#lib/api/search.ts';
import { deleteAiSentence } from '#lib/api/examples.ts';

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

const getEntryMock = vi.mocked(getEntry);

function entry(over: Partial<Entry> = {}): Entry {
	return {
		id: 5,
		language: 'zh',
		kind: 'word',
		written: '勤奋',
		readings: [{ type: 'pinyin', value: 'qínfèn', plain: 'qin2fen4', ord: 0 }],
		attrs: {},
		radicalId: null,
		badges: [],
		variants: [],
		sentences: [],
		senses: [],
		forms: [],
		characters: [],
		...over
	};
}

function deferred<T>() {
	let resolve!: (v: T) => void;
	const promise = new Promise<T>((res) => {
		resolve = res;
	});
	return { promise, resolve };
}

beforeEach(() => {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
	setUrl('/');
});

describe('EntryView', () => {
	it('renders the word as the heading level it is given and records one view', async () => {
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, headingLevel: 2, recordView: true }, context: ctx.context });
		const heading = await screen.findByRole('heading', { level: 2, name: '勤奋' });
		expect(heading.tagName).toBe('H2');
		await waitFor(() => expect(record).toHaveBeenCalledWith('view', 1, { entryId: 5 }));
	});

	it('records no view for a preview (recordView false)', async () => {
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, headingLevel: 2, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { level: 2, name: '勤奋' });
		expect(record).not.toHaveBeenCalled();
	});

	it('a newer entryId wins over a slow earlier load', async () => {
		const slow = deferred<Entry>();
		getEntryMock.mockImplementation((id: number) =>
			id === 5 ? slow.promise : Promise.resolve(entry({ id: 6, written: '勤劳' }))
		);
		const view = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await view.rerender({ entryId: 6, recordView: false });
		await screen.findByRole('heading', { level: 1, name: '勤劳' });
		slow.resolve(entry({ id: 5, written: '勤奋' }));
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: '勤奋' })).toBeNull();
		expect(screen.getByRole('heading', { name: '勤劳' })).toBeTruthy();
	});
});

describe('EntryView after an edit', () => {
	it('names the new written form through ontitle', async () => {
		setUrl('/entry/5?edit=1');
		getEntryMock.mockResolvedValue(entry());
		const titles: string[] = [];
		render(EntryView, {
			props: { entryId: 5, recordView: false, ontitle: (w: string) => titles.push(w) },
			context: ctx.context
		});
		await fireEvent.click(await screen.findByRole('button', { name: 'Save entry' }));
		expect(titles).toContain('勤勉');
	});
});

describe('the entry header and main column (#104)', () => {
	it('shows the word large, its variant with a label, readings, chips and the actions', async () => {
		getEntryMock.mockResolvedValue(
			entry({
				written: '发',
				forms: [
					{ text: '发', flags: [] },
					{ text: '發', flags: ['trad'] }
				],
				variants: [
					{
						id: 7,
						language: 'zh',
						kind: 'character',
						written: '發',
						readings: [],
						attrs: {},
						radicalId: null
					}
				],
				readings: [{ type: 'pinyin', value: 'fā', plain: 'fa', ord: 0 }],
				badges: [{ schemeId: 1, schemeName: 'HSK', levelName: '5', derived: false }]
			})
		);
		const { container } = render(EntryView, {
			props: { entryId: 5, headingLevel: 1, recordView: false },
			context: ctx.context
		});
		await screen.findByRole('heading', { level: 1, name: '发' });
		const header = container.querySelector('header')!;
		const variant = within(header).getByRole('link', { name: /發.*traditional/ });
		expect(variant.getAttribute('href')).toBe('/entry/7');
		expect(within(header).getByText('fā')).toBeTruthy();
		expect(within(header).queryByRole('heading', { name: 'Readings' })).toBeNull();
		expect(within(header).queryByRole('heading', { name: 'Badges' })).toBeNull();
		expect(within(header).getByText(/HSK/)).toBeTruthy();
		expect(within(header).getByText('Word')).toBeTruthy();
		expect(within(header).getByRole('button', { name: 'Add to deck' })).toBeTruthy();
	});

	it('puts meanings before examples before related', async () => {
		getEntryMock.mockResolvedValue(
			entry({
				senses: [
					{
						dictionaryId: 1,
						dictionaryName: 'CEDICT',
						packId: 'c',
						license: '',
						attribution: '',
						gloss: 'diligent'
					}
				],
				senseGroups: [
					{
						dictionaryId: 1,
						dictionaryName: 'CEDICT',
						packId: 'c',
						license: '',
						attribution: '',
						pos: ['adj'],
						tags: [],
						glosses: ['diligent'],
						xrefs: ['勤劳']
					}
				],
				sentences: [
					{ id: 1, entryId: 5, sourcePack: 'p', userId: null, hanzi: '他勤奋。', pinyin: '', translation: '' }
				]
			})
		);
		render(EntryView, { props: { entryId: 5, headingLevel: 1, recordView: false }, context: ctx.context });
		const meanings = await screen.findByRole('heading', { name: 'Meanings · CEDICT' });
		const examples = screen.getByRole('heading', { name: 'Examples' });
		const related = screen.getByRole('heading', { name: 'Related' });
		expect(meanings.compareDocumentPosition(examples) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(examples.compareDocumentPosition(related) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});
});

describe('the grammar lessons of a word', () => {
	const grammar = [
		{ point: 'zh-grammar:hsk1-ba', pack: 'zh-grammar', lesson: 'hsk1-ba', title: '把: doing to', level: 'hsk-1' }
	];

	it('links each lesson that names the word while Grammar is on', async () => {
		ctx.session.features.set({ list: [{ id: 'grammar', enabled: true }], status: 'ready' });
		getEntryMock.mockResolvedValue(entry({ grammar }));
		render(EntryView, { props: { entryId: 5, headingLevel: 1, recordView: false }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Grammar' })).toBeTruthy();
		expect(screen.getByRole('link', { name: '把: doing to' }).getAttribute('href')).toBe(
			'/grammar/zh-grammar/hsk1-ba'
		);
	});

	it('has no Grammar section when the feature is off', async () => {
		ctx.session.features.set({ list: [{ id: 'grammar', enabled: false }], status: 'ready' });
		getEntryMock.mockResolvedValue(entry({ grammar }));
		render(EntryView, { props: { entryId: 5, headingLevel: 1, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { level: 1 });
		expect(screen.queryByRole('heading', { name: 'Grammar' })).toBeNull();
	});
});

describe('a word stroke picker (#104)', () => {
	it('names each picker button after the character it shows', async () => {
		getEntryMock.mockResolvedValue(
			entry({
				characters: [
					{ id: 6, written: '勤', reading: null, gloss: '', radical: null, strokes: 13, levels: [] },
					{ id: 7, written: '奋', reading: null, gloss: '', radical: null, strokes: 8, levels: [] }
				]
			})
		);
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		expect(await screen.findByRole('button', { name: 'Show the strokes of 勤' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Show the strokes of 奋' })).toBeTruthy();
	});
});

describe("a word's characters (#104)", () => {
	it('shows the reading in its reading lang, the gloss in the gloss lang and only the known meta parts', async () => {
		getEntryMock.mockResolvedValue(
			entry({
				characters: [
					{
						id: 6,
						written: '勤',
						reading: { type: 'pinyin', value: 'qín' },
						gloss: 'diligent',
						radical: { id: 9, written: '力' },
						strokes: 13,
						levels: [{ scheme: 'HSK', level: '5' }]
					},
					{
						id: 7,
						written: '奋',
						reading: null,
						gloss: '',
						radical: { id: 10, written: '大' },
						strokes: 0,
						levels: []
					}
				]
			})
		);
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { name: '勤奋' });
		const rows = [...container.querySelectorAll('.char')];
		const first = rows[0];
		expect(first.querySelector('.reading')?.getAttribute('lang')).toBe('zh-Latn-pinyin');
		expect(first.querySelector('.gloss')?.getAttribute('lang')).toBe('en');
		expect(first.querySelector('small')?.textContent).toBe('Radical 力 · 13 strokes · HSK 5');
		const second = rows[1];
		expect(second.querySelector('small')?.textContent).toBe('Radical 大');
		expect(second.textContent).not.toContain('0 strokes');
	});
});

describe('entry extras and the not-found state (#104)', () => {
	it('refreshes the In N decks chip after an add', async () => {
		let cards: unknown[] = [];
		vi.mocked(getStudyData).mockImplementation((async () => ({ decks: [], cards, known: [] })) as never);
		getEntryMock.mockResolvedValue(entry());
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { name: '勤奋' });
		await waitFor(() => expect(screen.getByRole('button', { name: 'Add to deck' })).toBeTruthy());
		cards = [{ id: 'c1', kind: 'vocab', entryId: 5, deckIds: ['deck-1'], written: '勤奋' }];
		await fireEvent.click(screen.getByRole('button', { name: 'Add to deck' }));
		await waitFor(() => expect(screen.getByText('In 1 deck')).toBeTruthy());
		expect(container.textContent).toContain('In 1 deck');
	});

	it('names the look-alikes of a character, each a link to its search (#228)', async () => {
		getEntryMock.mockResolvedValue(
			entry({
				kind: 'character',
				written: '未',
				readings: [{ type: 'pinyin', value: 'wèi', plain: 'wei4', ord: 0 }]
			})
		);
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		const heading = await screen.findByRole('heading', { name: 'Easily confused with' });
		const link = within(heading.closest('section')!).getByRole('link', { name: '末' });
		expect(link.getAttribute('href')).toBe(`/search?q=${encodeURIComponent('末')}`);
		expect(link.getAttribute('lang')).toBe('zh-Hans');
	});

	it('names no look-alikes for a word without one (#228)', async () => {
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		await screen.findByRole('heading', { name: '勤奋' });
		expect(screen.queryByRole('heading', { name: 'Easily confused with' })).toBeNull();
	});

	it('renders the not-found state at the given heading level and links back to the search URL', async () => {
		getEntryMock.mockRejectedValue(new ApiError(404, 'not found'));
		render(EntryView, {
			props: {
				entryId: 999,
				headingLevel: 2,
				recordView: false,
				backHref: '/search?q=qin&kind=word'
			},
			context: ctx.context
		});
		const heading = await screen.findByRole('heading', { level: 2, name: 'Entry not found' });
		expect(heading.tagName).toBe('H2');
		expect(screen.getByRole('link', { name: 'Back to search' }).getAttribute('href')).toBe(
			'/search?q=qin&kind=word'
		);
	});
});

describe('entry a11y names (#104)', () => {
	it('names the Choose a deck icon button and gives it a tooltip', async () => {
		vi.mocked(getStudyData).mockResolvedValueOnce({
			decks: [{ id: 'deck-1', name: 'History', createdAt: '2026-01-01T00:00:00Z' }],
			cards: [],
			known: []
		} as never);
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const choose = await screen.findByRole('button', { name: 'Choose a deck' });
		expect(choose.getAttribute('aria-label')).toBe('Choose a deck');
		expect(choose.parentElement?.querySelector('[role="tooltip"]')?.textContent).toBe('Choose a deck');
	});
});

// #186 fix wave: deleting or reporting a kept AI example moves the focus to the
// next one's first button, else to the AI examples heading.
describe('kept AI examples on the entry', () => {
	afterEach(cleanup);

	it('keeps the focus in the examples after a delete', async () => {
		const ai = { provider: 'anthropic', model: 'm' };
		const sentence = (id: number, hanzi: string) => ({
			id,
			entryId: 5,
			sourcePack: '',
			userId: 1,
			hanzi,
			pinyin: '',
			translation: 't',
			ai
		});
		getEntryMock.mockResolvedValue(entry({ sentences: [sentence(1, '勤奋一。'), sentence(2, '勤奋二。')] }));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		const first = (await screen.findAllByRole('button', { name: 'Delete' }))[0];
		first.focus();
		await fireEvent.click(first);
		await waitFor(() => expect(deleteAiSentence).toHaveBeenCalledWith(5, 1, undefined));
		// The entry is fetched again, so the offline copy of its answer follows.
		await waitFor(() => expect(getEntryMock).toHaveBeenCalledTimes(2));
		await waitFor(() => expect(document.activeElement?.getAttribute('aria-describedby')).toBe('sentence-2'));
		await fireEvent.click(document.activeElement as HTMLElement);
		await waitFor(() => expect(document.activeElement?.id).toBe('ai-examples-heading'));
	});
});

describe('hidden romanisation on the entry page (#284)', () => {
	const hide = (settings: Record<string, unknown>) =>
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh', settings } as never });

	it('shows no pinyin anywhere on the page while pinyin is hidden, and keeps bopomofo', async () => {
		hide({ romanisation: { pinyin: 'never' } });
		getEntryMock.mockResolvedValue(
			entry({
				readings: [
					{ type: 'pinyin', value: 'qínfèn', plain: 'qin2fen4', ord: 0 },
					{ type: 'bopomofo', value: 'ㄑㄧㄣˊ ㄈㄣˋ', plain: 'ㄑㄧㄣˊ ㄈㄣˋ', ord: 1 }
				],
				characters: [
					{
						id: 6,
						written: '勤',
						reading: { type: 'pinyin', value: 'qín' },
						gloss: 'diligent',
						radical: null,
						strokes: 13,
						levels: []
					}
				],
				sentences: [
					{ id: 3, hanzi: '他很勤奋。', pinyin: 'tā hěn qínfèn.', translation: 'He is diligent.' } as never
				]
			})
		);
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { name: '勤奋' });
		await waitFor(() => expect(container.textContent).toContain('ㄑㄧㄣˊ ㄈㄣˋ'));
		expect(container.textContent).not.toMatch(/qín|qínfèn|tā hěn/);
		expect(container.querySelector('[data-type="pinyin"]')).toBeNull();
		expect(container.textContent).toContain('He is diligent.');
	});

	it('shows the pinyin again once the switch is back to Always', async () => {
		hide({ romanisation: { pinyin: 'always' } });
		getEntryMock.mockResolvedValue(entry());
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { name: '勤奋' });
		expect(container.textContent).toContain('qínfèn');
	});
});

// #279: the learner's own sentences (saved from the reader) can be removed;
// their Word Salad cards go too, in each workspace of the entry's language.
describe('removing a saved sentence', () => {
	const own = { id: 3, entryId: 5, sourcePack: '', userId: 1, hanzi: '他很勤奋。', pinyin: '', translation: '' };
	const pack = {
		id: 2,
		entryId: 5,
		sourcePack: 'sample',
		userId: null,
		hanzi: '勤奋好。',
		pinyin: '',
		translation: ''
	};
	beforeEach(() => {
		const zh = { id: 1, language: 'zh', name: 'zh' };
		ctx.session.workspaces.set({
			list: [zh, { id: 2, language: 'ja', name: 'ja' }] as never,
			current: zh as never
		});
		vi.mocked(getStudyData).mockImplementation((async () => ({
			decks: [],
			known: [],
			cards: [
				// The word's rotating card stays; a card pinned to sentence 3 (made before the cards rotated) goes.
				{
					id: 'rotating',
					kind: 'sentence',
					entryId: 5,
					sentenceId: 3,
					deckIds: ['general'],
					createdAt: '2026-10-01T00:00:00Z'
				},
				{
					id: 's3',
					kind: 'sentence',
					entryId: 5,
					sentenceId: 3,
					deckIds: ['general'],
					createdAt: '2026-11-01T00:00:00Z'
				}
			]
		})) as never);
	});

	it('offers Remove on own sentences only and removes the sentence and its card', async () => {
		getEntryMock.mockResolvedValue(entry({ sentences: [pack, own] }));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		const remove = await screen.findAllByRole('button', { name: 'Remove' });
		expect(remove).toHaveLength(1);
		expect(remove[0].getAttribute('aria-describedby')).toBe('sentence-3');
		await fireEvent.click(remove[0]);
		await waitFor(() => expect(removeSentence).toHaveBeenCalledWith(5, 3));
		await waitFor(() => expect(deleteCards).toHaveBeenCalledWith(expect.anything(), 1, ['s3']));
		expect(deleteCards).toHaveBeenCalledOnce();
		await waitFor(() => expect(document.getElementById('sentence-3')).toBeNull());
		expect(document.getElementById('sentence-2')?.textContent).toBe('勤奋好。');
	});

	it('Reading card (#184) makes a Read the sentence card of an own sentence in the current workspace', async () => {
		getEntryMock.mockResolvedValue(entry({ sentences: [pack, own] }));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		const buttons = await screen.findAllByRole('button', { name: 'Reading card' });
		expect(buttons).toHaveLength(1);
		await fireEvent.click(buttons[0]);
		await screen.findByText('Added a Read the sentence card.');
		expect(addCard).toHaveBeenCalledWith(expect.anything(), 1, 5, {
			kind: 'read',
			sentenceId: 3,
			deckIds: ['general']
		});
	});

	it('the translation of an own sentence is typed on the page (#184); a pack sentence keeps plain text', async () => {
		getEntryMock.mockResolvedValue(entry({ sentences: [{ ...pack, translation: 'Diligence is good.' }, own] }));
		vi.mocked(putSentenceTranslation).mockResolvedValue({ ...own, translation: 'He is diligent.' } as never);
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		expect(await screen.findByText('Diligence is good.')).toBeTruthy();
		await fireEvent.click(await screen.findByRole('button', { name: 'Add a translation' }));
		await fireEvent.input(screen.getByLabelText('Translation'), { target: { value: 'He is diligent.' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await screen.findByText('He is diligent.');
		expect(putSentenceTranslation).toHaveBeenCalledWith(5, 3, 'He is diligent.');
		expect(screen.getAllByRole('button', { name: /Add a translation|Edit translation/ })).toHaveLength(1);
	});

	it('a failed remove keeps the sentence and says so', async () => {
		vi.mocked(removeSentence).mockRejectedValueOnce(new Error('offline'));
		getEntryMock.mockResolvedValue(entry({ sentences: [own] }));
		render(EntryView, { props: { entryId: 5 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
		await screen.findByText('Could not remove this sentence.');
		expect(document.getElementById('sentence-3')?.textContent).toBe('他很勤奋。');
		expect(deleteCards).not.toHaveBeenCalled();
	});
});

describe('the Entry and Character boards (#361)', () => {
	it('tags the entry in the library order: level, frequency, kind, then your decks', async () => {
		vi.mocked(getEntryRanks).mockResolvedValue({ pack: null, ranks: [{ id: 5, rank: 812 }] } as never);
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], known: [] } as never);
		getEntryMock.mockResolvedValue(
			entry({ badges: [{ schemeId: 1, schemeName: 'HSK', levelName: '5', derived: false }] })
		);
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: '勤奋' });
		const header = container.querySelector('header')!;
		await waitFor(() =>
			expect(
				within(within(header).getByRole('list', { name: 'Tags' }))
					.getAllByRole('listitem')
					.map((li) => li.textContent?.trim())
			).toEqual(['HSK 5', '812 in frequency', 'Word'])
		);
	});

	it('a word has a mastery ring (not studied) that is not a link', async () => {
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const ring = await screen.findByRole('img', { name: /Mastery 0 percent/ });
		expect(ring.closest('a')).toBeNull();
	});

	it('the ring has a column of its own beside the word and readings, so a long readings line wraps before it', async () => {
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const ring = await screen.findByRole('img', { name: /Mastery 0 percent/ });
		const head = ring.closest('header.head')!;
		expect(head.classList.contains('with-ring')).toBe(true);
		const title = head.querySelector(':scope > .title')!;
		expect(title.querySelector('.written')).not.toBeNull();
		expect(title.querySelector('.reads')).not.toBeNull();
		expect(ring.closest('.ring')?.parentElement).toBe(head);
		const css = readFileSync(join(__dirname, 'EntryView.svelte'), 'utf8').split('<style>')[1];
		expect(css).toMatch(/\.head\.with-ring\s*\{[^}]*grid-template-columns:\s*minmax\(0, 1fr\) auto/);
		expect(css).not.toMatch(/\.ring\s*\{[^}]*position:\s*absolute/);
	});

	it('a word marked known but never studied says Known under its ring, not Not studied', async () => {
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], known: [5] } as never);
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const ring = await screen.findByRole('img', { name: /Mastery 0 percent, Known/ });
		expect(ring.closest('.ring')?.textContent).toContain('Known');
		expect(ring.closest('.ring')?.textContent).not.toContain('Not studied');
	});

	it('a character ring opens its stats page', async () => {
		getEntryMock.mockResolvedValue(entry({ kind: 'character', written: '故' }));
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const ring = await screen.findByRole('link', { name: /Mastery 0 percent/ });
		expect(ring.getAttribute('href')).toBe('/entry/5/stats');
	});

	it('I know this marks the entry known in the workspace, and again unmarks it', async () => {
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], known: [] } as never);
		getEntryMock.mockResolvedValue(entry());
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const button = await screen.findByRole('button', { name: 'I know this' });
		expect(button.getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(button);
		expect(vi.mocked(setKnownMark)).toHaveBeenCalledWith(expect.anything(), 1, 5, true);
		await waitFor(() => expect(button.getAttribute('aria-pressed')).toBe('true'));
		await fireEvent.click(button);
		expect(vi.mocked(setKnownMark)).toHaveBeenLastCalledWith(expect.anything(), 1, 5, false);
	});

	it('the action row is icons with names: add, I know this, edit, share (owner request 2026-12-09)', async () => {
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], known: [] } as never);
		getEntryMock.mockResolvedValue(entry());
		const { container } = render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		await screen.findByRole('button', { name: 'I know this' });
		const row = container.querySelector('.actions') as HTMLElement;
		expect(within(row).getByRole('link', { name: 'Edit' }).getAttribute('href')).toBe('/entry/5?edit=1');
		for (const control of row.querySelectorAll('button, a')) {
			expect(control.textContent?.trim()).toBe('');
			expect(control.getAttribute('aria-label')).toBeTruthy();
			expect(control.querySelector('svg')).toBeTruthy();
		}
	});

	it('a character shows its parts tree and the words that start with it', async () => {
		vi.mocked(fetchComponents).mockResolvedValue({ chars: { 故: ['古', '攵'], 古: ['十', '口'] } } as never);
		vi.mocked(fetchCharacters).mockResolvedValue({ chars: [{ i: 2, c: '古', r: 'gǔ', m: 'old' }] } as never);
		vi.mocked(search).mockResolvedValue([
			{ id: 9, written: '故乡', kind: 'word', language: 'zh', source: 'written', readings: [], senses: [] }
		] as never);
		getEntryMock.mockResolvedValue(entry({ kind: 'character', written: '故' }));
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const tree = await screen.findByRole('group', { name: 'Parts of 故' });
		expect(within(tree).getByRole('link', { name: '古, old' }).getAttribute('href')).toBe('/entry/2');
		const words = await screen.findByRole('list', { name: 'Words starting with 故' });
		expect(within(words).getByRole('link', { name: /^故乡/ }).getAttribute('href')).toBe('/entry/9');
		expect(vi.mocked(search)).toHaveBeenCalledWith('zh', '故', expect.objectContaining({ kind: 'word' }));
	});
	it('a Korean Hanja lists the words written with it, found by their origin (#209 K9)', async () => {
		vi.mocked(fetchComponents).mockResolvedValue({ chars: {} } as never);
		vi.mocked(fetchCharacters).mockResolvedValue({ chars: [] } as never);
		vi.mocked(search).mockResolvedValue([
			{ id: 11, written: '학교', kind: 'word', language: 'ko', source: 'origin', readings: [], senses: [] },
			{ id: 12, written: '학생', kind: 'word', language: 'ko', source: 'origin', readings: [], senses: [] }
		] as never);
		getEntryMock.mockResolvedValue(entry({ kind: 'character', written: '學', language: 'ko' }));
		render(EntryView, { props: { entryId: 5, recordView: false }, context: ctx.context });
		const words = await screen.findByRole('list', { name: 'Words written with 學 in Hanja' });
		expect(within(words).getByRole('link', { name: /^학교/ }).getAttribute('href')).toBe('/entry/11');
		expect(within(words).getByRole('link', { name: /^학생/ }).getAttribute('href')).toBe('/entry/12');
		expect(vi.mocked(search)).toHaveBeenCalledWith('ko', '學', expect.objectContaining({ kind: 'word' }));
	});
});
