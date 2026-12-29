// The mistake notebook (#227) in the DOM: the groups from the history's wrong answers, the marks (Remove, Clear)
// written through the session's outbox, the due cards' flashcards session, and the round of its drill items (the
// sample drill behind the developer flag).
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
// The tone-pair drill (Chinese) reads the level lists and the entry bases; none here.
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(async () => []), getSchemeEntries: vi.fn(async () => []) }));
vi.mock('#lib/api/entryBases.ts', () => ({ loadEntryBases: vi.fn(async () => new Map()) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));

import { goto } from '$app/navigation';
import type { StudyEventBody } from '#lib/api/types.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { DEV_DRILLS_KEY } from '#lib/features/practice/applies.ts';
import { SESSION_CONFIG_KEY } from '#lib/features/flashcards/session/session.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { historyOf } from '#lib/studycore/readModel.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import NotebookPage from './NotebookPage.svelte';

const NOW = Date.parse('2026-11-28T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

const card: StudyCard = {
	id: 'c-vocab-1',
	kind: 'vocab',
	entryId: 1,
	written: '学习',
	deckIds: ['general'],
	createdAt: '2026-11-01T00:00:00Z'
};

function ev(n: number, type: string, payload: unknown, daysAgo: number): StudyEvent {
	return {
		id: `01KB0000000000000000000${String(n).padStart(3, '0')}`,
		workspaceId: 1,
		device: 'web',
		ts: new Date(NOW - daysAgo * 86_400_000).toISOString(),
		type,
		payload
	};
}

const wrongCard = ev(1, 'review', { cardId: 'c-vocab-1', mode: 'vocab', grade: 1 }, 3);
const wrongDrill = ev(2, 'drill.sample', { item: 'sample-2', mode: 'self', grade: 1 }, 2);

function useHistory(events: StudyEvent[]): void {
	vi.mocked(loadStudyHistory).mockResolvedValue(historyOf(1, { decks: [], cards: [card] }, events));
}

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext({
		routes: {
			'GET /api/drills/counters': { counters: [] },
			'POST /api/drills/measure-words/words': { words: [], pools: {} },
			'POST /api/drills/collocations/words': { words: [] }
		}
	});
	recorded = [];
	localStorage.setItem(DEV_DRILLS_KEY, 'sample');
	sessionStorage.clear();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'ko', name: 'ko' } as never });
	useHistory([wrongCard, wrongDrill]);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return event;
	});
});

afterEach(() => {
	cleanup();
	localStorage.removeItem(DEV_DRILLS_KEY);
	vi.restoreAllMocks();
	vi.mocked(goto).mockClear();
	vi.useRealTimers();
});

const show = (rest = '') => render(NotebookPage, { props: { rest }, context: ctx.context });

describe('the mistake notebook', () => {
	it('lists the wrong answers under the kind tabs, newest first, each row opening its item (#360 Notebook board)', async () => {
		show();
		expect(screen.getByRole('heading', { level: 1, name: 'Mistake notebook' })).toBeTruthy();
		const list = await screen.findByRole('list');
		const items = within(list).getAllByRole('listitem');
		// The drill item (two days ago) before the card (three days ago).
		expect(items[0].textContent).toContain('sample-2');
		// One mistake per row is the point of the page: no row repeats "Answered wrong".
		expect(items[0].textContent).not.toContain('Answered');
		expect(items[1].textContent).toContain('学习');
		expect(items[1].textContent).toContain('Card: Recognise');
		expect(
			within(items[1])
				.getByRole('link', { name: /^学习 Card: Recognise/ })
				.getAttribute('href')
		).toBe('/entry/1');
		expect(
			within(items[0])
				.getByRole('link', { name: /^sample-2/ })
				.getAttribute('href')
		).toBe('/practice/sample');
	});

	it('with the AI switch off, does not ask for the AI status', async () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		const settled = vi.spyOn(ctx.session.ai, 'whenSettled');
		const status = vi.spyOn(ctx.session.ai, 'refresh');
		show();
		expect(await screen.findByRole('list')).toBeTruthy();
		expect(settled).not.toHaveBeenCalled();
		expect(status).not.toHaveBeenCalled();
	});

	it('says so when there is nothing to go over', async () => {
		useHistory([]);
		show();
		expect(await screen.findByText(/No mistakes to go over/)).toBeTruthy();
		expect(screen.getByRole('heading', { level: 2, name: 'No mistakes' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Clear the notebook' })).toBeNull();
	});

	it('Remove writes a removal mark through the outbox and loads the notebook again', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove 学习 from the notebook' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'notebook',
			payload: { action: 'remove', item: 'card:c-vocab-1' }
		});
		expect(JSON.stringify(recorded[0].payload)).toBe('{"action":"remove","item":"card:c-vocab-1"}');
		expect(await screen.findByText('Removed 学习 from the notebook.')).toBeTruthy();
		await waitFor(() => expect(vi.mocked(loadStudyHistory).mock.calls.length).toBeGreaterThan(1));
	});

	it('Clear asks first, then writes a clear mark', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Clear the notebook' }));
		const dialog = await screen.findByRole('dialog', { name: /Clear the mistake notebook\?/ });
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Clear' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(JSON.stringify(recorded[0].payload)).toBe('{"action":"clear"}');
	});

	it('offers the round of its drill items and a session of its due cards, limited to them', async () => {
		show();
		const primary = await screen.findByRole('link', { name: 'Practise my mistakes · 1' });
		expect(primary.getAttribute('href')).toBe('/notebook/practise');
		expect(primary.classList.contains('primary')).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Review the due cards · 1' }));
		const saved = JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY) ?? 'null');
		expect(saved).toMatchObject({
			mode: 'decks',
			deckIds: ['general'],
			cardIds: ['c-vocab-1'],
			studyAll: true,
			from: '/notebook'
		});
		expect(goto).toHaveBeenCalledWith('/study/session');
	});

	it("the round asks the drill items and records each answer as the drill's event", async () => {
		show('practise');
		expect(screen.getByRole('heading', { level: 1, name: 'Practise my mistakes' })).toBeTruthy();
		expect(await screen.findByText('sample-2')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'I knew it' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({ type: 'drill.sample', payload: { item: 'sample-2', grade: 3 } });
	});

	it('Practise again asks the reloaded notebook, not the round before', async () => {
		show('practise');
		expect(await screen.findByText('sample-2')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'I knew it' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'See results' }));
		// sample-2 has left the notebook meanwhile; sample-3 was answered wrong.
		useHistory([wrongCard, ev(3, 'drill.sample', { item: 'sample-3', mode: 'self', grade: 1 }, 1)]);
		await fireEvent.click(await screen.findByRole('button', { name: 'Practise again' }));
		expect(await screen.findByText('sample-3')).toBeTruthy();
		expect(screen.queryByText('sample-2')).toBeNull();
	});

	it('a look-alike answer keeps the character asked and the one given', async () => {
		vi.spyOn(Math, 'random').mockReturnValue(0);
		vi.spyOn(globalThis, 'fetch').mockImplementation(async () => new Response('', { status: 404 }));
		ctx.session.workspaces.set({
			list: [],
			current: { id: 1, language: 'zh', name: 'zh', settings: {}, updatedAt: 't' } as never
		});
		const word: StudyCard = {
			id: 'c-zh-1',
			kind: 'vocab',
			entryId: 2,
			written: '未来',
			deckIds: ['general'],
			createdAt: '2026-11-01T00:00:00Z'
		};
		vi.mocked(loadStudyHistory).mockResolvedValue(
			historyOf(1, { decks: [], cards: [word] }, [
				ev(4, 'review', { cardId: 'c-zh-1', mode: 'vocab', grade: 3 }, 5),
				ev(5, 'drill.look-alikes', { item: '未末', mode: 'recognise', grade: 1, asked: '未', given: '末' }, 1)
			])
		);
		show('practise');
		const choices = await screen.findByRole('group', { name: /Choose/ });
		await fireEvent.click(within(choices).getAllByRole('button')[0]);
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.look-alikes');
		expect(Object.keys(recorded[0].payload as object)).toEqual(['item', 'mode', 'grade', 'asked', 'given']);
		expect(recorded[0].payload).toMatchObject({ item: '未末', asked: '未' });
	});
});
