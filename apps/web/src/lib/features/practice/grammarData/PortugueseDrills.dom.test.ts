// The Portuguese grammar drills in the Practice area (#746): the o/a gender drill, the plural drill and the verb-form
// drill listed for a Portuguese workspace with their items from the studied cards, a question of each (the noun or
// verb, the choices, the frame filled in after the answer) and the drill.* events through the outbox.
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
import { ptBase } from './testing/ptBase';

const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const FALAR = {
	present: tense(['falo', 'falas', 'fala', 'falamos', 'falais', 'falam']),
	preterite: tense(['falei', 'falaste', 'falou', 'falámos', 'falastes', 'falaram']),
	imperfect: tense(['falava', 'falavas', 'falava', 'falávamos', 'faláveis', 'falavam'])
};

const NOW = Date.parse('2026-12-21T12:00:00Z');

const BASES: EntryBaseRow[] = [
	ptBase(1, 'casa', { pos: 'noun', gender: 'f', plural: ['casas'] }, { glosses: ['house'] }),
	ptBase(2, 'cão', { pos: 'noun', gender: 'm', plural: ['cães'], feminine: ['cadela'] }, { glosses: ['dog'] }),
	ptBase(3, 'falar', { pos: 'verb' }, { conjugation: FALAR, glosses: ['to speak'] })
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
	const ws = { id: 1, language: 'pt', name: 'Português', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the Portuguese grammar drills', () => {
	it('are listed for Portuguese, the gender drill asking o or a, and no Russian or German drill', async () => {
		open([1, 2, 3]);
		show('');
		const gender = await screen.findByRole('link', { name: /^Noun gender/ });
		expect(gender.textContent).toContain('The gender of the Portuguese nouns you study: o or a?');
		expect(screen.getByRole('link', { name: /^Plurals/ })).toBeTruthy();
		expect(screen.getByRole('link', { name: /^Verb forms/ })).toBeTruthy();
		expect(screen.queryByRole('link', { name: /^Case endings/ })).toBeNull();
		expect(screen.queryByRole('link', { name: /^Der, die or das/ })).toBeNull();
	});

	it('gender: the noun and its meaning, o and a as Portuguese words; a right pick is Good', async () => {
		open([2]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect(screen.getByText('Which article does it take?')).toBeTruthy();
		expect(screen.getByText('dog')).toBeTruthy();
		const buttons = [...choices.querySelectorAll('button')];
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['o', 'a']);
		expect(buttons[0].getAttribute('lang')).toBe('pt-PT');
		expect(document.querySelector('.prompt')?.getAttribute('lang')).toBe('pt-PT');
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('cão');
		await fireEvent.click(screen.getByRole('button', { name: 'o' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.genders');
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 3, given: 'm' });
		expect(screen.getByRole('button', { name: 'o, right answer' })).toBeTruthy();
		// The article before the noun, now in its gender's colour (named for screen readers).
		expect(document.querySelector('.prompt')?.textContent?.replace(/\s+/gu, ' ').trim()).toBe('o cão, masculine');
		expect(document.querySelector('.prompt .gender.der')).not.toBeNull();
	});

	it('plurals: the noun and the plurals of its ending; a wrong pick is Again and the plural is marked', async () => {
		open([1, 2]);
		show('plurals');
		const choices = await screen.findByRole('list', { name: 'Choose the plural' });
		expect(screen.getByText('What is its plural?')).toBeTruthy();
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('o cão');
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('os ___');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['cães', 'cãos', 'cões']);
		await fireEvent.click(screen.getByRole('button', { name: 'cões' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.plurals');
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 1, given: 'cões' });
		expect(screen.getByRole('button', { name: 'cães, right answer' })).toBeTruthy();
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('os cães');
	});

	it('verb forms: the tense, the person with a gap, and the form in it after the answer', async () => {
		open([3]);
		show('verb-forms');
		await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('verb-frame');
		expect(screen.getByText('Present (presente)')).toBeTruthy();
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('eu ___');
		await fireEvent.click(screen.getByRole('button', { name: 'falo' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.verb-forms');
		expect(recorded[0].payload).toEqual({ item: '3:present:1s', mode: 'choose', grade: 3, given: 'falo' });
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('eu falo');
	});
});
