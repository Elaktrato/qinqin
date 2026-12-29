// The French grammar drills in the Practice area: the gender drill asking le or la, or un or une where l' hides the
// gender, the plural drill with les (les chevaux) and the verb-form drill with j' before a vowel, each from the studied
// cards, and the drill.* events through the outbox.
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
import { frBase } from './testing/frBase';

const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const AIMER = {
	present: tense(['aime', 'aimes', 'aime', 'aimons', 'aimez', 'aiment']),
	imperfect: tense(['aimais', 'aimais', 'aimait', 'aimions', 'aimiez', 'aimaient']),
	future: tense(['aimerai', 'aimeras', 'aimera', 'aimerons', 'aimerez', 'aimeront'])
};

const NOW = Date.parse('2026-12-25T12:00:00Z');

const BASES: EntryBaseRow[] = [
	frBase(1, 'eau', { pos: 'noun', gender: 'f', plural: ['eaux'] }, { glosses: ['water'] }),
	frBase(2, 'cheval', { pos: 'noun', gender: 'm', plural: ['chevaux'] }, { glosses: ['horse'] }),
	frBase(3, 'aimer', { pos: 'verb' }, { conjugation: AIMER, glosses: ['to love'] }),
	// A plural form listed as a noun: the skip list leaves it out of the gender drill.
	frBase(4, 'lunettes', { pos: 'noun', gender: 'f' }, { glosses: ['glasses'] }),
	frBase(5, 'chat', { pos: 'noun', gender: 'm', plural: ['chats'] }, { glosses: ['cat'] })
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
	const ws = { id: 1, language: 'fr', name: 'Français', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the French grammar drills', () => {
	it('are listed for French, the gender drill asking le or la', async () => {
		open([1, 2, 3]);
		show('');
		const gender = await screen.findByRole('link', { name: /^Noun gender/ });
		expect(gender.textContent).toContain('The gender of the French nouns you study: le or la');
		expect(screen.getByRole('link', { name: /^Plurals/ }).textContent).toContain('cheval, chevaux');
		expect(screen.getByRole('link', { name: /^Verb forms/ }).textContent).toContain('futur simple');
	});

	it('gender: un or une where l’ hides the gender; a plural form is not asked', async () => {
		open([4, 1]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect(screen.getByText('water')).toBeTruthy();
		expect(screen.queryByText('glasses')).toBeNull();
		const buttons = [...choices.querySelectorAll('button')];
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['un', 'une']);
		await fireEvent.click(screen.getByRole('button', { name: 'une' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.genders');
		expect(recorded[0].payload).toEqual({ item: '1', mode: 'choose', grade: 3, given: 'f' });
		expect(document.querySelector('.prompt')?.textContent?.replace(/\s+/gu, ' ').trim()).toBe('une eau, feminine');
	});

	it('gender: le or la for a noun that begins with a consonant', async () => {
		open([5]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect([...choices.querySelectorAll('button')].map((b) => b.textContent?.trim())).toEqual(['le', 'la']);
	});

	it('plurals: le cheval, les ___, and -aux, -s or the singular', async () => {
		open([2, 5]);
		show('plurals');
		const choices = await screen.findByRole('list', { name: 'Choose the plural' });
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('le cheval');
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('les ___');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['cheval', 'chevals', 'chevaux']);
		await fireEvent.click(screen.getByRole('button', { name: 'chevaux' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 3, given: 'chevaux' });
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('les chevaux');
	});

	it('verb forms: the tense named as France names it, j’ before a vowel and six forms', async () => {
		open([3]);
		show('verb-forms');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('verb-frame');
		expect(frame.getAttribute('lang')).toMatch(/^fr/u);
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe("j'___");
		expect(choices.querySelectorAll('button').length).toBeGreaterThanOrEqual(5);
		expect(screen.getByText('Present (présent)')).toBeTruthy();
	});
});
