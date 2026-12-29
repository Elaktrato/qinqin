// The Russian grammar drills in the Practice area (#722): the gender drill, the aspect-pair drill and the case-ending
// drill listed for a Russian workspace with their items from the studied cards, a question of each (the noun or verb
// with its stress, the choices, the frame filled in after the answer) and the drill.* events through the outbox.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/entryBases.ts', () => ({ loadEntryBases: vi.fn() }));

import type { EntryBaseRow, StudyEventBody, Workspace } from '#lib/api/types.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import PracticePage from '../PracticePage.svelte';
import { ruBase } from './testing/ruBase';

const NOW = Date.parse('2026-12-21T12:00:00Z');

const BASES: EntryBaseRow[] = [
	ruBase(
		1,
		'кни́га',
		{ pos: 'noun', gender: 'f', animate: false },
		{
			singular: [['кни́га'], ['кни́ги'], ['кни́ге'], ['кни́гу'], ['кни́гой', 'кни́гою'], ['кни́ге']],
			glosses: ['book']
		}
	),
	ruBase(
		2,
		'говори́ть',
		{ pos: 'verb', aspect: 'imperfective', aspectPartners: ['сказа́ть', 'поговори́ть'] },
		{
			glosses: ['to speak']
		}
	)
];

let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

function history(ids: number[]) {
	return {
		decks: [],
		cards: ids.map((id) => ({
			id: `c${id}`,
			kind: 'vocab',
			entryId: id,
			deckIds: ['d'],
			createdAt: '2026-12-01T00:00:00Z'
		})),
		reviews: ids.map((id, i) => ({
			id: `r${id}`,
			workspaceId: 1,
			ts: `2026-12-0${i + 2}T00:00:00Z`,
			type: 'review',
			payload: { cardId: `c${id}`, mode: 'vocab', grade: 3 }
		})),
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: drillAnswersOf(1, [])
	};
}

function open(ids: number[]) {
	ctx = testContext({
		routes: { 'GET /api/sentences/saved': { sentences: [] }, 'POST /api/drills/collocations/words': { words: [] } }
	});
	const ws = { id: 1, language: 'ru', name: 'Русский', settings: {}, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadStudyHistory).mockResolvedValue(history(ids) as never);
	vi.mocked(loadEntryBases).mockImplementation(
		async (_cache, wanted) => new Map(BASES.filter((b) => wanted.includes(b.id)).map((b) => [b.id, b]))
	);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return event;
	});
}

const show = (rest: string) => render(PracticePage, { props: { rest }, context: ctx.context });

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	recorded = [];
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('the Russian grammar drills', () => {
	it('are listed for Russian, each with the items of the studied cards', async () => {
		open([1, 2]);
		show('');
		expect(await screen.findByRole('link', { name: /^Noun gender/ })).toBeTruthy();
		expect(screen.getByRole('link', { name: /^Aspect pairs/ })).toBeTruthy();
		expect(screen.getByRole('link', { name: /^Case endings/ })).toBeTruthy();
		expect(screen.queryByRole('link', { name: /^Der, die or das/ })).toBeNull();
	});

	it('gender: the stressed noun and three genders; a right pick is Good and colours nothing before', async () => {
		open([1]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect(choices.textContent).toContain('Masculine');
		expect(screen.getByText('book')).toBeTruthy();
		expect(document.querySelector('.prompt .stress-mark')?.textContent).toBe('и');
		expect(document.querySelector('.prompt .gender')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Feminine' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.genders');
		expect(recorded[0].payload).toEqual({ item: '1', mode: 'choose', grade: 3, given: 'f' });
		expect(screen.getByRole('button', { name: 'Feminine, right answer' })).toBeTruthy();
	});

	it('aspect pairs: the verb and four perfective verbs; a wrong pick is Again and the partner is marked', async () => {
		open([2]);
		show('aspect-pairs');
		const choices = await screen.findByRole('list', { name: 'Choose the partner' });
		expect(screen.getByText('Which verb is its perfective partner?')).toBeTruthy();
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect(buttons).toHaveLength(4);
		expect(buttons).toContain('сказать');
		expect(buttons).not.toContain('поговорить');
		const wrong = buttons.find((b) => b !== 'сказать')!;
		await fireEvent.click(screen.getByRole('button', { name: wrong }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.aspect-pairs');
		expect(recorded[0].payload).toMatchObject({ item: '2', mode: 'choose', grade: 1 });
		expect(screen.getByRole('button', { name: 'сказать, right answer' })).toBeTruthy();
	});

	it('case endings: the case, the frame with a gap, and the whole sentence after the answer', async () => {
		open([1]);
		show('case-endings');
		await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('case-frame');
		expect(screen.getByText('Genitive')).toBeTruthy();
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('Это для ___.');
		await fireEvent.click(screen.getByRole('button', { name: 'книги' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.case-endings');
		expect(recorded[0].payload).toEqual({ item: '1:genitive', mode: 'choose', grade: 3, given: 'кни́ги' });
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('Это для книги.');
	});
});
