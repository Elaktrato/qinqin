import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	invalidateStudyHistory: vi.fn()
}));
vi.mock('../commands/cards', async (importOriginal) => ({
	...(await importOriginal<typeof import('../commands/cards')>()),
	deleteCards: vi.fn(),
	moveCards: vi.fn(),
	restoreCards: vi.fn(),
	dropSiblingCards: vi.fn(),
	skipKind: vi.fn(),
	unskipKind: vi.fn()
}));
vi.mock('#lib/api/entryBases.ts', () => ({ loadEntryBases: vi.fn() }));
vi.mock('../commands/decks', async (importOriginal) => ({
	...(await importOriginal<typeof import('../commands/decks')>()),
	renameDeck: vi.fn(),
	deleteDeck: vi.fn()
}));

import { loadEntryBases } from '#lib/api/entryBases.ts';
import type { EntryBase } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { deleteCards, dropSiblingCards, moveCards, restoreCards, skipKind, unskipKind } from '../commands/cards';
import { deleteDeck, renameDeck } from '../commands/decks';
import { SESSION_CONFIG_KEY } from '../session/session';
import { defaultSetup } from '../setup/setup';
import type { Deck, StudyCard } from '#lib/studycore/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import DeckDetail from './DeckDetail.svelte';
import WordCards from './WordCards.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const verbs: Deck = { id: 'd1', name: 'Verbs', createdAt: '2026-01-01T00:00:00.000Z' };
const nouns: Deck = { id: 'd2', name: 'Nouns', createdAt: '2026-01-02T00:00:00.000Z' };

function vocab(n: number, written: string, extra: Partial<StudyCard> = {}): StudyCard {
	return {
		id: `c-vocab-${n}`,
		kind: 'vocab',
		entryId: n,
		written,
		deckIds: ['d1'],
		createdAt: `2026-01-0${n}T00:00:00.000Z`,
		...extra
	};
}
const reverse1: StudyCard = {
	id: 'c-reverse-1',
	kind: 'reverse',
	entryId: 1,
	written: '好',
	deckIds: ['d1'],
	createdAt: '2026-01-01T00:00:01.000Z'
};

function base(id: number, written: string, value: string, plain: string): EntryBase {
	return {
		id,
		language: 'zh',
		kind: 'word',
		written,
		readings: [{ type: 'pinyin', value, plain, ord: 0 }],
		attrs: {},
		radicalId: null
	};
}
const BASES = new Map([
	[1, base(1, '好', 'hǎo', 'hao3')],
	[2, base(2, '喜欢', 'xǐhuan', 'xi3huan')],
	[3, base(3, '你', 'nǐ', 'ni3')]
]);

// A tiny fake backend: the store mocks change `cards`, the history mock reads it.
let cards: StudyCard[];
let settings: Record<string, unknown>;

function install(): void {
	vi.mocked(loadStudyHistory).mockImplementation(async () => ({
		decks: [verbs, nouns],
		cards: structuredClone(cards),
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		deckSettings: settings as never
	}));
	vi.mocked(loadEntryBases).mockImplementation(
		async (_study, ids) => new Map(ids.filter((id) => BASES.has(id)).map((id) => [id, BASES.get(id)!]))
	);
	vi.mocked(deleteCards).mockImplementation(async (_study, _ws, ids) => {
		const entries = new Set(cards.filter((c) => ids.includes(c.id)).map((c) => c.entryId));
		const removed = cards.filter((c) => entries.has(c.entryId));
		cards = cards.filter((c) => !entries.has(c.entryId));
		return removed;
	});
	vi.mocked(moveCards).mockImplementation(async (_study, _ws, ids, deckId) => {
		const entries = new Set(cards.filter((c) => ids.includes(c.id)).map((c) => c.entryId));
		const before = cards.filter((c) => entries.has(c.entryId));
		cards = cards.map((c) => (entries.has(c.entryId) ? { ...c, deckIds: [deckId] } : c));
		return before;
	});
	vi.mocked(restoreCards).mockImplementation(async (_study, _ws, rows) => {
		const ids = new Set(rows.map((r) => r.id));
		cards = [...cards.filter((c) => !ids.has(c.id)), ...rows];
	});
	vi.mocked(dropSiblingCards).mockImplementation(async (_study, _ws, ids) => {
		const dropped = cards.filter((c) => ids.includes(c.id));
		const prevVocab = cards.filter((c) => c.kind === 'vocab' && dropped.some((d) => d.entryId === c.entryId));
		cards = cards
			.filter((c) => !ids.includes(c.id))
			.map((c) => (prevVocab.some((p) => p.id === c.id) ? { ...c, skipKinds: ['reverse'] } : c));
		return [...prevVocab, ...dropped];
	});
	vi.mocked(unskipKind).mockImplementation(async (_study, entryId) => {
		const prev = cards.filter((c) => c.kind === 'vocab' && c.entryId === entryId);
		cards = cards.map((c) => (c.kind === 'vocab' && c.entryId === entryId ? { ...c, skipKinds: undefined } : c));
		return prev;
	});
	vi.mocked(skipKind).mockResolvedValue([]);
}

beforeEach(() => {
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh' } as never],
		current: { id: 1, language: 'zh', name: 'zh' } as never
	});
	cards = [vocab(1, '好'), reverse1, vocab(2, '喜欢'), vocab(3, '你')];
	settings = { d1: { deckId: 'd1', cardTypes: ['reverse'], extra: {} } };
	install();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function open(deckId = 'd1'): Promise<void> {
	render(DeckDetail, { props: { deckId }, context: ctx.context });
	await screen.findByRole('heading', { level: 1, name: deckId === 'd1' ? 'Verbs' : /./ });
}
const wordRows = () => [...document.querySelectorAll('li[data-entry]')];
const written = () => wordRows().map((li) => li.getAttribute('data-entry'));
const rowOf = (entry: number) => document.querySelector(`li[data-entry="${entry}"]`) as HTMLElement;

async function selectMode(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Select' }));
	await screen.findByRole('toolbar');
}

describe('one deck (#360, DeckMine board)', () => {
	it('the name large with its numbers, the icon actions, and Study this deck as the one primary', async () => {
		await open();
		expect(primaryActions(document.body)).toEqual([screen.getByRole('button', { name: 'Study this deck' })]);
		expect(document.querySelector('.page-head .sub')?.textContent).toBe('3 words · 4 cards · 0 due now');
		expect(screen.getByRole('link', { name: 'Settings' }).getAttribute('href')).toBe(
			'/flashcards/deck/d1/settings'
		);
		expect(screen.getByRole('button', { name: 'Export this deck' })).toBeTruthy();
		expect(screen.getByRole('region', { name: 'Verbs in numbers' }).textContent).toContain('3');
		await fireEvent.click(screen.getByRole('button', { name: 'Study this deck' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/study/session'));
		expect(JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY) as string)).toMatchObject({
			mode: 'decks',
			deckIds: ['d1'],
			from: location.pathname
		});
	});

	it('loads the history and the bases once per view', async () => {
		await open();
		await new Promise((resolve) => setTimeout(resolve, 30));
		expect(loadStudyHistory).toHaveBeenCalledTimes(1);
		expect(loadEntryBases).toHaveBeenCalledTimes(1);
	});

	it("word rows: a stage mark, the reading, its kinds of card and when it is due; each opens the word's cards", async () => {
		await open();
		await waitFor(() => expect(rowOf(1).textContent).toContain('hǎo'));
		const link = within(rowOf(1)).getByRole('link');
		expect(link.getAttribute('href')).toBe('/flashcards/deck/d1/word/1');
		expect(link.querySelector('[data-stage="new"]')).toBeTruthy();
		expect(link.textContent).toContain('2 kinds of card');
		expect(link.textContent).toContain('not started');
	});

	it('search narrows the rows after a short pause, by reading too, and announces the count', async () => {
		await open();
		expect(screen.getByText('3 of 3 words').closest('[aria-live]')?.getAttribute('aria-live')).toBe('polite');
		await fireEvent.input(screen.getByRole('searchbox', { name: 'Search words' }), { target: { value: 'xihuan' } });
		await waitFor(() => expect(written()).toEqual(['2']));
		expect(screen.getByText('1 of 3 words')).toBeTruthy();
	});

	it('the tabs All, Due, New and Suspended; kind and order in the filters sheet', async () => {
		cards = [
			...cards.slice(0, 3),
			vocab(3, '你', { suspended: { at: '2026-01-05T00:00:00Z', reason: 'manual' } } as Partial<StudyCard>)
		];
		install();
		await open();
		await fireEvent.click(screen.getByRole('tab', { name: 'Suspended' }));
		expect(written()).toEqual(['3']);
		await fireEvent.click(screen.getByRole('tab', { name: 'Due' }));
		expect(written()).toEqual([]);
		expect(screen.getByText('No words match.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('tab', { name: 'New' }));
		expect(written()).toEqual(['1', '2', '3']);
		await fireEvent.click(screen.getByRole('tab', { name: 'All' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Filters' }));
		const sheet = await screen.findByRole('dialog', { name: 'Filters' });
		await fireEvent.change(within(sheet).getByLabelText('Kind'), { target: { value: 'reverse' } });
		expect(written()).toEqual(['1']);
	});

	it('renders 100 rows at a time', async () => {
		cards = Array.from({ length: 130 }, (_, i) =>
			vocab(i + 1, `字${i + 1}`, {
				createdAt: `2026-01-01T00:00:${String(i % 60).padStart(2, '0')}.${String(i).padStart(3, '0')}Z`
			})
		);
		render(DeckDetail, { props: { deckId: 'd1' }, context: ctx.context });
		await screen.findByRole('button', { name: 'Show 30 more' });
		expect(wordRows()).toHaveLength(100);
		await fireEvent.click(screen.getByRole('button', { name: 'Show 30 more' }));
		expect(wordRows()).toHaveLength(130);
		expect(screen.queryByRole('button', { name: /Show .* more/ })).toBeNull();
	});

	it('shows where a copied deck came from', async () => {
		vi.mocked(loadStudyHistory).mockImplementation(async () => ({
			decks: [
				{
					id: 'cp',
					name: 'My HSK',
					createdAt: '2026-01-01T00:00:00.000Z',
					source: { type: 'level', packId: 'hsk-words', level: 'HSK 1' }
				},
				verbs,
				nouns
			],
			cards: structuredClone(cards).map((c) => ({ ...c, deckIds: ['cp'] })),
			reviews: [],
			merged: 0,
			grammarRuns: [],
			courseEvents: [],
			deckSettings: settings as never
		}));
		render(DeckDetail, { props: { deckId: 'cp' }, context: ctx.context });
		expect(await screen.findByText('Copied from hsk-words · HSK 1')).toBeTruthy();
	});

	it('says when the deck does not exist', async () => {
		render(DeckDetail, { props: { deckId: 'nope' }, context: ctx.context });
		expect(await screen.findByText('Deck not found.')).toBeTruthy();
	});
});

describe('select mode (#360, DeckSelect board)', () => {
	it('checkboxes named by their word, "n selected" and All n in the head, the action bar at the bottom', async () => {
		await open();
		await selectMode();
		expect(screen.getByRole('checkbox', { name: 'Select 喜欢' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'All 3' }));
		expect(screen.getByRole('heading', { level: 1, name: '3 selected' })).toBeTruthy();
		const bar = screen.getByRole('toolbar', { name: '3 selected' });
		expect([...bar.querySelectorAll('button')].map((b) => b.textContent?.trim())).toEqual([
			'Move',
			'Suspend',
			'Delete'
		]);
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		expect(screen.queryByRole('toolbar')).toBeNull();
	});

	it('moves the selected words to another deck and undoes it', async () => {
		await open();
		await selectMode();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Select 好' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Select 喜欢' }));
		await fireEvent.click(within(screen.getByRole('toolbar')).getByRole('button', { name: 'Move' }));
		const sheet = await screen.findByRole('dialog', { name: 'Confirm move' });
		await fireEvent.click(within(sheet).getByRole('radio', { name: 'Nouns' }));
		expect(within(sheet).getByRole('heading', { name: 'Move 2 words to Nouns?' })).toBeTruthy();
		expect(sheet.textContent).toContain('Moves the word out of every other deck too');
		expect(moveCards).not.toHaveBeenCalled();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Move 2 words' }));
		await waitFor(() => expect(written()).toEqual(['3']));
		expect(moveCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-vocab-1', 'c-vocab-2'], 'd2');
		await fireEvent.click(await screen.findByRole('button', { name: 'Undo' }));
		await waitFor(() => expect(written()).toEqual(['1', '2', '3']));
		expect(vi.mocked(restoreCards).mock.calls[0][3]).toEqual({ onlyLive: true });
	});

	it('a word-less row acts on all its remaining cards when deleted or moved', async () => {
		const stray = (kind: 'reverse' | 'cloze'): StudyCard => ({
			id: `c-${kind}-9`,
			kind,
			entryId: 9,
			written: '走',
			deckIds: ['d1'],
			createdAt: '2026-01-09T00:00:00.000Z'
		});
		cards = [...cards, stray('reverse'), stray('cloze')];
		await open();
		await selectMode();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Select 走' }));
		await fireEvent.click(within(screen.getByRole('toolbar')).getByRole('button', { name: 'Move' }));
		const sheet = await screen.findByRole('dialog');
		await fireEvent.click(within(sheet).getByRole('radio', { name: 'Nouns' }));
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Move 1 word' }));
		await waitFor(() =>
			expect(moveCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-reverse-9', 'c-cloze-9'], 'd2')
		);
		await fireEvent.click(await screen.findByRole('button', { name: 'Undo' }));
		await waitFor(() => expect(document.querySelector('li[data-entry="9"]')).not.toBeNull());
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Select 走' }));
		await fireEvent.click(within(screen.getByRole('toolbar')).getByRole('button', { name: 'Delete' }));
		await fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Delete 1 word' }));
		await waitFor(() =>
			expect(deleteCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-reverse-9', 'c-cloze-9'])
		);
	});

	it('deletes after a confirmation and undoes it', async () => {
		await open();
		await selectMode();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Select 你' }));
		await fireEvent.click(within(screen.getByRole('toolbar')).getByRole('button', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog');
		expect(sheet.textContent).toContain('Delete 1 word from every deck');
		expect(deleteCards).not.toHaveBeenCalled();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete 1 word' }));
		await waitFor(() => expect(written()).toEqual(['1', '2']));
		await fireEvent.click(await screen.findByRole('button', { name: 'Undo' }));
		await waitFor(() => expect(written()).toEqual(['1', '2', '3']));
	});
});

describe('rename and delete the deck (#360, DeckDelete board)', () => {
	it('General can be neither renamed nor deleted', async () => {
		cards = cards.map((c) => ({ ...c, deckIds: ['general'] }));
		install();
		render(DeckDetail, { props: { deckId: 'general' }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'General' });
		expect(screen.queryByRole('button', { name: 'Rename deck' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Delete deck' })).toBeNull();
	});

	it('renames the deck in a sheet', async () => {
		vi.mocked(renameDeck).mockResolvedValue(undefined as never);
		await open();
		await fireEvent.click(screen.getByRole('button', { name: 'Rename deck' }));
		const sheet = await screen.findByRole('dialog', { name: 'Rename deck' });
		const field = within(sheet).getByLabelText('New name for Verbs');
		await fireEvent.input(field, { target: { value: '' } });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Save' }));
		expect(renameDeck).not.toHaveBeenCalled();
		expect(within(sheet).getByRole('alert').textContent).toContain('cannot be empty');
		await fireEvent.input(field, { target: { value: 'Action words' } });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Save' }));
		expect(renameDeck).toHaveBeenCalledWith(expect.anything(), 1, 'd1', 'Action words');
	});

	it('deletes the deck after the confirm sheet and goes back to the list', async () => {
		vi.mocked(deleteDeck).mockResolvedValue(undefined as never);
		await open();
		const del = screen.getByRole('button', { name: 'Delete deck' });
		expect(del.className).toContain('danger');
		await fireEvent.click(del);
		const sheet = await screen.findByRole('dialog', { name: 'Delete “Verbs”?' });
		expect(sheet.textContent).toContain('move to General with their progress');
		expect(deleteDeck).not.toHaveBeenCalled();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete deck' }));
		await waitFor(() => expect(deleteDeck).toHaveBeenCalledWith(expect.anything(), 1, 'd1'));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/flashcards'));
	});
});

describe('DeckDetail daily limits and vacation', () => {
	it('shows what is left today under the numbers', async () => {
		vi.mocked(loadStudyHistory).mockImplementation(async () => ({
			decks: [verbs, nouns],
			cards: structuredClone(cards),
			reviews: [],
			merged: 0,
			grammarRuns: [],
			courseEvents: [],
			deckSettings: settings as never,
			limits: { workspace: { new: 2 }, decks: {} }
		}));
		await open();
		expect(await screen.findByText('2 new · 0 reviews left today')).toBeTruthy();
	});

	it('says "On vacation" instead of what is due', async () => {
		const today = ctx.session.zone.day().today();
		vi.mocked(loadStudyHistory).mockImplementation(async () => ({
			decks: [verbs, nouns],
			cards: structuredClone(cards),
			reviews: [],
			merged: 0,
			grammarRuns: [],
			courseEvents: [],
			deckSettings: settings as never,
			vacations: [
				{
					version: 1,
					id: 'V',
					start: today,
					end: null,
					scope: 'all',
					createdDay: today,
					createdAt: `${today}T00:00:00Z`
				}
			]
		}));
		await open();
		const sub = document.querySelector('.page-head .sub') as HTMLElement;
		expect(sub.textContent).toMatch(/On vacation/);
		expect(sub.textContent).not.toMatch(/ due/);
	});
});

describe('DeckDetail Study and the saved setup (review)', () => {
	it('a deep-linked Study waits for the synced setup before it starts', async () => {
		const synced = { ...defaultSetup(), newLimit: 7, reviewLimit: 33 };
		let loaded = false;
		let release!: () => void;
		const gate = new Promise<void>((r) => (release = r));
		vi.spyOn(ctx.session.setups, 'of').mockImplementation(() => ({
			setup: loaded ? synced : defaultSetup(),
			raw: null,
			loaded,
			known: loaded,
			saveError: null
		}));
		const refresh = vi.spyOn(ctx.session.setups, 'refresh').mockImplementation(async () => {
			await gate;
			loaded = true;
		});
		await open();
		expect(refresh).toHaveBeenCalledWith(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Study this deck' }));
		expect(goto).not.toHaveBeenCalledWith('/study/session');
		release();
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/study/session'));
		expect(JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY) as string)).toMatchObject({
			newLimit: 7,
			reviewLimit: 33
		});
	});
});

describe("a word's cards in a deck (#360, CardEdit board)", () => {
	async function openWord(entryId: number): Promise<HTMLElement> {
		render(WordCards, { props: { deckId: 'd1', entryId }, context: ctx.context });
		await screen.findByRole('heading', { level: 1, name: 'Edit cards' });
		return screen.findByRole('group', { name: 'Make these cards' });
	}

	it('the word large in its deck, its kinds of card as checkboxes; unchecking removes, checking turns back on', async () => {
		const grid = await openWord(1);
		expect(screen.getByText('in Verbs')).toBeTruthy();
		const reverse = within(grid).getByRole('checkbox', { name: 'Reverse' }) as HTMLInputElement;
		expect(reverse.checked).toBe(true);
		await fireEvent.click(reverse);
		await waitFor(() => expect(dropSiblingCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-reverse-1']));
		await waitFor(() =>
			expect((within(grid).getByRole('checkbox', { name: 'Reverse' }) as HTMLInputElement).checked).toBe(false)
		);
		await fireEvent.click(within(grid).getByRole('checkbox', { name: 'Reverse' }));
		await waitFor(() => expect(unskipKind).toHaveBeenCalledWith(expect.anything(), 1, 1, 'reverse'));
	});

	it('a kind the deck makes later is skipped when unchecked before its card exists', async () => {
		const grid = await openWord(2);
		await fireEvent.click(within(grid).getByRole('checkbox', { name: 'Reverse' }));
		await waitFor(() => expect(skipKind).toHaveBeenCalledWith(expect.anything(), 1, 2, 'reverse'));
		expect(within(grid).queryByRole('checkbox', { name: 'Cloze' })).toBeNull();
	});

	it("lists the word's Read the sentence cards (#184) and removes them without the word", async () => {
		cards = [
			...cards,
			{
				id: 'c-read-2',
				kind: 'read',
				entryId: 2,
				sentenceId: 9,
				deckIds: ['d1'],
				createdAt: '2026-01-05T00:00:00.000Z'
			}
		];
		install();
		await openWord(2);
		expect(screen.getByText('1 Read the sentence card')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Read the sentence' }));
		expect(deleteCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-read-2']);
		expect(dropSiblingCards).not.toHaveBeenCalled();
	});

	it("Delete at the bottom removes the word's cards after a confirm sheet and goes back to the deck", async () => {
		await openWord(3);
		expect(screen.getByRole('link', { name: /^Edit reading and meaning/ }).getAttribute('href')).toBe('/entry/3');
		await fireEvent.click(screen.getByRole('button', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog');
		expect(deleteCards).not.toHaveBeenCalled();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete' }));
		await waitFor(() => expect(deleteCards).toHaveBeenCalledWith(expect.anything(), 1, ['c-vocab-3']));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/flashcards/deck/d1'));
	});

	it('says so when the word has no card in the deck', async () => {
		render(WordCards, { props: { deckId: 'd1', entryId: 99 }, context: ctx.context });
		expect(await screen.findByText('This word has no cards in this deck.')).toBeTruthy();
	});
});
