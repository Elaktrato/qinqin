import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(async () => []), getSchemeEntries: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	invalidateStudyHistory: vi.fn()
}));
vi.mock('../commands/decks', async (importOriginal) => ({
	...(await importOriginal<typeof import('../commands/decks')>()),
	createDeck: vi.fn(),
	renameDeck: vi.fn(),
	deleteDeck: vi.fn()
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { createDeck } from '../commands/decks';
import type { Deck, ReviewEvent, StudyCard, StudyHistory } from '#lib/studycore/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import DeckList from './DeckList.svelte';
import * as build from '#lib/testing/study.ts';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const verbs: Deck = { id: 'd1', name: 'Verbs', createdAt: '2026-01-01T00:00:00.000Z' };

function card(n: number, deckIds: string[]): StudyCard {
	return build.card({
		id: `c-vocab-${n}`,
		entryId: n,
		written: `w${n}`,
		deckIds,
		createdAt: `2026-01-0${n}T00:00:00.000Z`
	});
}
function review(cardId: string): ReviewEvent {
	return build.review({ cardId, id: `r-${cardId}`, device: 'd', ts: '2026-01-01T09:00:00.000Z' });
}
function history(over: Partial<StudyHistory> = {}): StudyHistory {
	return build.history({
		decks: [verbs],
		cards: [card(1, ['general']), card(2, ['d1']), card(3, ['d1'])],
		reviews: [review('c-vocab-1')],
		...over
	});
}

beforeEach(() => {
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh' } as never],
		current: { id: 1, language: 'zh', name: 'zh' } as never
	});
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const deckLink = (name: string) => screen.findByRole('link', { name: new RegExp(`^${name} `) });

async function openNewDeck(): Promise<HTMLElement> {
	await fireEvent.click(screen.getByRole('button', { name: 'New deck' }));
	return screen.findByRole('dialog', { name: 'New deck' });
}

describe('the deck list (#360, Decks board)', () => {
	it('has no primary: a search over every card, deck rows with what is due and a stage bar, then the ways to more cards', async () => {
		render(DeckList, { context: ctx.context });
		const verbs = await deckLink('Verbs');
		expect(primaryActions(document.body)).toHaveLength(0);
		expect(screen.getByRole('heading', { level: 1, name: 'Decks' })).toBeTruthy();
		// One door to the Anki import (its row below), none in the bar.
		expect(screen.queryByRole('link', { name: 'Import' })).toBeNull();
		expect(verbs.getAttribute('href')).toBe('/flashcards/deck/d1');
		expect(verbs.textContent).toContain('2 words');
		expect(verbs.textContent).not.toContain('2 cards');
		expect(within(verbs).getByText('Nothing due')).toBeTruthy();
		expect(within(verbs).getByRole('img').getAttribute('aria-label')).toBe('Verbs: New: 2');
		const general = await deckLink('General');
		expect(general.getAttribute('href')).toBe('/flashcards/deck/general');
		expect(within(general).getByText('1 due')).toBeTruthy();
		for (const [name, href] of [
			['Words you looked up', '/lookups'],
			['Ready-made decks', '/flashcards/ready'],
			['Find a shared deck', '/flashcards/shared'],
			['Bring cards from Anki', '/flashcards/anki']
		])
			expect(screen.getByRole('link', { name: new RegExp(`^${name}`) }).getAttribute('href')).toBe(href);
	});

	it('the search opens the card browser with the words typed', async () => {
		render(DeckList, { context: ctx.context });
		await deckLink('Verbs');
		const box = screen.getByRole('searchbox', { name: 'Search all cards' });
		expect(box.getAttribute('placeholder')).toBe('Search all 3 cards');
		await fireEvent.input(box, { target: { value: '学' } });
		await fireEvent.keyDown(box, { key: 'Enter' });
		expect(goto).toHaveBeenCalledWith('/flashcards/cards?q=%E5%AD%A6');
	});

	it('shows loading, then the rows; loads the history once', async () => {
		render(DeckList, { context: ctx.context });
		expect(document.querySelector('.skeleton')).toBeTruthy();
		await deckLink('Verbs');
		await new Promise((resolve) => setTimeout(resolve, 30));
		expect(loadStudyHistory).toHaveBeenCalledTimes(1);
	});

	it('lists General only when it holds cards', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ cards: [card(2, ['d1'])] }));
		render(DeckList, { context: ctx.context });
		await deckLink('Verbs');
		expect(screen.queryByRole('link', { name: /^General / })).toBeNull();
	});

	it('with no deck and no card: the empty state, ready-made decks as the one primary', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ decks: [], cards: [], reviews: [] }));
		render(DeckList, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'No cards yet' })).toBeTruthy();
		const ready = screen.getByRole('link', { name: 'See the ready-made decks' });
		expect(ready.getAttribute('href')).toBe('/flashcards/ready');
		expect(primaryActions(document.body)).toEqual([ready]);
		expect(screen.getByRole('link', { name: 'Find a shared deck' }).getAttribute('href')).toBe(
			'/flashcards/shared'
		);
		expect(screen.getByRole('link', { name: 'Bring cards from Anki' }).getAttribute('href')).toBe(
			'/flashcards/anki'
		);
		expect(screen.queryByRole('searchbox')).toBeNull();
	});

	it('says "On vacation" where what is due would be', async () => {
		const today = ctx.session.zone.day().today();
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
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
			})
		);
		render(DeckList, { context: ctx.context });
		const verbs = await deckLink('Verbs');
		expect(within(verbs).getByText('On vacation')).toBeTruthy();
	});

	it('shows a load error with Try again', async () => {
		vi.mocked(loadStudyHistory).mockRejectedValueOnce(new Error('offline'));
		render(DeckList, { context: ctx.context });
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toContain('Could not load your decks.');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await deckLink('Verbs');
	});

	it('asks for a workspace when none is selected', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		render(DeckList, { context: ctx.context });
		await waitFor(() => expect(document.body.textContent).toContain('workspace'));
	});
});

describe('New deck (#360, DeckNew board)', () => {
	it('a sheet with the name and Create makes the deck and lists it', async () => {
		vi.mocked(createDeck).mockResolvedValue({ id: 'd2', name: 'Nouns', createdAt: '2026-02-01T00:00:00.000Z' });
		render(DeckList, { context: ctx.context });
		await deckLink('Verbs');
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ decks: [verbs, { id: 'd2', name: 'Nouns', createdAt: '2026-02-01T00:00:00.000Z' }] })
		);
		const sheet = await openNewDeck();
		await fireEvent.input(within(sheet).getByLabelText('New deck name'), { target: { value: 'Nouns' } });
		const create = within(sheet).getByRole('button', { name: 'Create deck' });
		expect(create.className).toContain('primary');
		await fireEvent.click(create);
		expect(createDeck).toHaveBeenCalledWith(expect.anything(), 1, 'Nouns');
		await deckLink('Nouns');
		await waitFor(() => expect(screen.queryByRole('dialog', { name: 'New deck' })).toBeNull());
	});

	it('refuses an empty deck name', async () => {
		render(DeckList, { context: ctx.context });
		await deckLink('Verbs');
		const sheet = await openNewDeck();
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Create deck' }));
		expect(createDeck).not.toHaveBeenCalled();
		expect((await within(sheet).findByRole('alert')).textContent).toContain('name');
	});

	it('after a workspace switch, the created deck does not reload the old workspace into the view (#174)', async () => {
		let finish: (d: unknown) => void = () => undefined;
		vi.mocked(createDeck).mockImplementation(() => new Promise((r) => (finish = r)) as never);
		render(DeckList, { context: ctx.context });
		await deckLink('Verbs');
		const sheet = await openNewDeck();
		await fireEvent.input(within(sheet).getByLabelText('New deck name'), { target: { value: 'Nouns' } });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Create deck' }));
		expect(createDeck).toHaveBeenCalledWith(expect.anything(), 1, 'Nouns');
		ctx.session.workspaces.set({ list: [], current: { id: 2, language: 'zh', name: 'zh2' } as never });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledWith(expect.anything(), 2, expect.anything()));
		vi.mocked(loadStudyHistory).mockClear();
		finish({ id: 'd2', name: 'Nouns', createdAt: '2026-02-01T00:00:00.000Z' });
		await new Promise((r) => setTimeout(r, 0));
		expect(vi.mocked(loadStudyHistory).mock.calls.filter(([, ws]) => ws === 1)).toEqual([]);
	});
});
