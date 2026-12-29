// The Spanish grammar drills in the Practice area (#207, Spanish plan S6): the el/la gender drill, the plural drill and
// the verb-form drill listed for a Spanish workspace with their items from the studied cards, a question of each (the
// noun or verb, the choices, the frame filled in after the answer), a feminine noun that takes el never asked, and the
// drill.* events through the outbox.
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
import { esBase } from './testing/esBase';

const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const HABLAR = {
	present: tense(['hablo', 'hablas', 'habla', 'hablamos', 'habláis', 'hablan']),
	preterite: tense(['hablé', 'hablaste', 'habló', 'hablamos', 'hablasteis', 'hablaron']),
	imperfect: tense(['hablaba', 'hablabas', 'hablaba', 'hablábamos', 'hablabais', 'hablaban'])
};

const NOW = Date.parse('2026-12-21T12:00:00Z');

const BASES: EntryBaseRow[] = [
	esBase(1, 'casa', { pos: 'noun', gender: 'f', plural: ['casas'] }, { glosses: ['house'], ipa: '/ˈkasa/' }),
	esBase(2, 'luz', { pos: 'noun', gender: 'f', plural: ['luces'] }, { glosses: ['light'], ipa: '/ˈluθ/' }),
	esBase(3, 'hablar', { pos: 'verb' }, { conjugation: HABLAR, glosses: ['to speak'] }),
	// Feminine, but el ancla: its IPA begins with a stressed a, so the gender drill never asks it.
	esBase(4, 'ancla', { pos: 'noun', gender: 'f', plural: ['anclas'] }, { glosses: ['anchor'], ipa: '/ˈankla/' })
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
	const ws = { id: 1, language: 'es', name: 'Español', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the Spanish grammar drills', () => {
	it('are listed for Spanish, the gender drill asking el or la, and no Russian or German drill', async () => {
		open([1, 2, 3]);
		show('');
		const gender = await screen.findByRole('link', { name: /^Noun gender/ });
		expect(gender.textContent).toContain('The gender of the Spanish nouns you study: el or la?');
		expect(screen.getByRole('link', { name: /^Plurals/ }).textContent).toContain('luz, luces');
		expect(screen.getByRole('link', { name: /^Verb forms/ }).textContent).toContain('vosotros');
		expect(screen.queryByRole('link', { name: /^Case endings/ })).toBeNull();
		expect(screen.queryByRole('link', { name: /^Der, die or das/ })).toBeNull();
	});

	it('gender: el and la as Spanish words; a feminine noun that takes el is not asked', async () => {
		open([4, 1]);
		show('genders');
		const choices = await screen.findByRole('list', { name: 'Choose the gender' });
		expect(screen.getByText('house')).toBeTruthy();
		expect(screen.queryByText('anchor')).toBeNull();
		const buttons = [...choices.querySelectorAll('button')];
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['el', 'la']);
		expect(buttons[0].getAttribute('lang')).toBe('es-ES');
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('casa');
		await fireEvent.click(screen.getByRole('button', { name: 'la' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.genders');
		expect(recorded[0].payload).toEqual({ item: '1', mode: 'choose', grade: 3, given: 'f' });
		expect(document.querySelector('.prompt')?.textContent?.replace(/\s+/gu, ' ').trim()).toBe('la casa, feminine');
	});

	it('plurals: la luz, las ___ and the plurals a learner makes; a wrong pick is Again', async () => {
		open([1, 2]);
		show('plurals');
		const choices = await screen.findByRole('list', { name: 'Choose the plural' });
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('la luz');
		expect(document.querySelector('.prompt')?.getAttribute('lang')).toBe('es-ES');
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('las ___');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['luces', 'luzes', 'luzs']);
		await fireEvent.click(screen.getByRole('button', { name: 'luzes' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.plurals');
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 1, given: 'luzes' });
		expect(screen.getByTestId('plural-frame').textContent?.replace(/\s+/gu, ' ').trim()).toBe('las luces');
	});

	it('verb forms: the tense named as Spain names it, the person with a gap, six forms to choose from', async () => {
		open([3]);
		show('verb-forms');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('verb-frame');
		expect(screen.getByText('Present (presente)')).toBeTruthy();
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('yo ___');
		expect(frame.getAttribute('lang')).toBe('es-ES');
		expect(choices.querySelectorAll('button')).toHaveLength(6);
		await fireEvent.click(screen.getByRole('button', { name: 'hablo' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.verb-forms');
		expect(recorded[0].payload).toEqual({ item: '3:present:1s', mode: 'choose', grade: 3, given: 'hablo' });
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe('yo hablo');
	});
});
