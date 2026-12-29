// The Italian grammar drills in the Practice area (Italian plan I6): the gender drill asking il or la, lo or la, un or
// un' by the noun's first sound, the plural drill with the article of the plural (gli amici) and the verb-form drill
// with the futuro, each from the studied cards, and the drill.* events through the outbox.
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
import { itBase } from './testing/itBase';

const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const PARLARE = {
	present: tense(['parlo', 'parli', 'parla', 'parliamo', 'parlate', 'parlano']),
	imperfect: tense(['parlavo', 'parlavi', 'parlava', 'parlavamo', 'parlavate', 'parlavano']),
	future: tense(['parlerò', 'parlerai', 'parlerà', 'parleremo', 'parlerete', 'parleranno'])
};

const NOW = Date.parse('2026-12-25T12:00:00Z');

const BASES: EntryBaseRow[] = [
	itBase(1, 'studente', { pos: 'noun', gender: 'm', plural: ['studenti'] }, { glosses: ['student'] }),
	itBase(2, 'amico', { pos: 'noun', gender: 'm', plural: ['amici'] }, { glosses: ['friend'] }),
	itBase(3, 'parlare', { pos: 'verb' }, { conjugation: PARLARE, glosses: ['to speak'] }),
	// A loanword: the article rule does not settle it, so the gender drill never asks it.
	itBase(4, 'hotel', { pos: 'noun', gender: 'm' }, { glosses: ['hotel'] })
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
	const ws = { id: 1, language: 'it', name: 'Italiano', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the Italian grammar drills', () => {
	it('are listed for Italian, the gender drill asking il or la', async () => {
		open([1, 2, 3]);
		show('');
		const gender = await screen.findByRole('link', { name: /^Noun gender/ });
		expect(gender.textContent).toContain('The gender of the Italian nouns you study: il or la');
		expect(screen.getByRole('link', { name: /^Plurals/ }).textContent).toContain('amico, amici');
		expect(screen.getByRole('link', { name: /^Verb forms/ }).textContent).toContain('futuro semplice');
		expect(screen.queryByRole('link', { name: /^Case endings/ })).toBeNull();
	});

	it('gender: lo or la before s + consonant; a loanword is not asked', async () => {
		open([4, 1]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect(screen.getByText('student')).toBeTruthy();
		expect(screen.queryByText('hotel')).toBeNull();
		const buttons = [...choices.querySelectorAll('button')];
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['lo', 'la']);
		await fireEvent.click(screen.getByRole('button', { name: 'lo' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.genders');
		expect(recorded[0].payload).toEqual({ item: '1', mode: 'choose', grade: 3, given: 'm' });
		expect(document.querySelector('.prompt')?.textContent?.replace(/\s+/gu, ' ').trim()).toBe(
			'lo studente, masculine'
		);
	});

	it('plurals: l’amico joined, gli ___, and the plurals a learner makes', async () => {
		open([2]);
		show('plurals');
		const choices = await screen.findByRole('list', { name: 'Choose the plural' });
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe("l'amico");
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('gli ___');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['amichi', 'amici', 'amico']);
		await fireEvent.click(screen.getByRole('button', { name: 'amichi' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 1, given: 'amichi' });
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('gli amici');
	});

	it('verb forms: the tense named as Italy names it, io ___ and six forms', async () => {
		open([3]);
		show('verb-forms');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('verb-frame');
		expect(frame.getAttribute('lang')).toMatch(/^it/u);
		expect(choices.querySelectorAll('button')).toHaveLength(6);
		const label = ['Present (presente)', 'Imperfect (imperfetto)', 'Future (futuro semplice)'].find((n) =>
			screen.queryByText(n)
		);
		expect(label).toBeTruthy();
	});
});
