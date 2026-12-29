// The conjugation drill in a table language (docs/contracts/conjugation/tables.json): listed for Spanish and Russian
// with one item per studied verb and tense switched on, a recognise question (whose form is this?), a typed produce
// question (Russian without its stress marks is right, the form is shown stressed in the gap), the choices after a
// hint (Hard), and the drill.conjugation events through the outbox.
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
import type { StudyEvent } from '#lib/events/index.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import PracticePage from '../PracticePage.svelte';
import { esBase } from '../grammarData/testing/esBase';

const NOW = Date.parse('2026-12-23T12:00:00Z');
const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const HABLAR = {
	present: tense(['hablo', 'hablas', 'habla', 'hablamos', 'habláis', 'hablan']),
	preterite: tense(['hablé', 'hablaste', 'habló', 'hablamos', 'hablasteis', 'hablaron']),
	imperfect: tense(['hablaba', 'hablabas', 'hablaba', 'hablábamos', 'hablabais', 'hablaban'])
};
const GOVORIT: EntryBaseRow = {
	id: 5,
	language: 'ru',
	kind: 'word',
	written: 'говорить',
	readings: [{ type: 'stress', value: 'говори́ть', plain: 'говорить', ord: 0 }],
	attrs: {
		grammar: JSON.stringify({ pos: 'verb', aspect: 'imperfective' }),
		conjugation: JSON.stringify({
			present: tense(['говорю́', 'говори́шь', 'говори́т', 'говори́м', 'говори́те', 'говоря́т'])
		})
	},
	radicalId: null,
	glosses: ['to speak']
};
const BASES: EntryBaseRow[] = [
	esBase(3, 'hablar', { pos: 'verb' }, { conjugation: HABLAR, glosses: ['to speak'] }),
	esBase(4, 'casa', { pos: 'noun', gender: 'f', plural: ['casas'] }, { glosses: ['house'] }),
	GOVORIT
];

let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

function answer(n: number, item: string, grade: number): StudyEvent {
	return {
		id: `01KB0000000000000000000${String(n).padStart(3, '0')}`,
		workspaceId: 1,
		device: 'web',
		ts: new Date(NOW - (60 - n) * 86_400_000).toISOString(),
		type: 'drill.conjugation',
		payload: { item, mode: 'produce', grade }
	};
}

function history(ids: number[], events: StudyEvent[]) {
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
		drillAnswers: drillAnswersOf(1, events)
	};
}

function open(language: string, ids: number[], settings: Record<string, unknown> = {}, events: StudyEvent[] = []) {
	ctx = testContext({
		routes: { 'GET /api/sentences/saved': { sentences: [] }, 'POST /api/drills/collocations/words': { words: [] } }
	});
	const ws = { id: 1, language, name: language, settings, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadStudyHistory).mockResolvedValue(history(ids, events) as never);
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

describe('the conjugation drill in a table language', () => {
	it('is listed for Spanish with one item per verb and tense switched on (present and preterite)', async () => {
		open('es', [3, 4]);
		show('');
		const link = await screen.findByRole('link', { name: /^Conjugation/ });
		expect(link.textContent).toContain('type the form for a tense and a person');
		expect(screen.getByText('2 new')).toBeTruthy();
	});

	it('recognise: a new item shows the form and asks whose it is; the right pronoun is Good', async () => {
		open('es', [3], { conjugation: { families: { preterite: false } } });
		show('conjugation');
		expect(await screen.findByText('Whose form is this?')).toBeTruthy();
		expect(screen.getByText('to speak')).toBeTruthy();
		expect(screen.getByTestId('conjugation-tense').textContent).toContain('presente');
		expect(document.querySelector('.form')?.textContent?.trim()).toBe('hablo');
		await fireEvent.click(screen.getByRole('button', { name: 'yo' }));
		expect((await screen.findByRole('status')).textContent).toContain('Right.');
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.conjugation');
		expect(recorded[0].payload).toEqual({ item: '3:present', mode: 'recognise', grade: 3 });
	});

	it('produce: the second answer asks tú; a right typed form is Good and fills the gap', async () => {
		open('es', [3], { conjugation: { families: { present: false } } }, [answer(1, '3:preterite', 3)]);
		show('conjugation');
		const field = (await screen.findByLabelText('Your answer')) as HTMLInputElement;
		// The second answer of the item asks its second person: tú.
		expect(screen.getByTestId('conjugation-frame').textContent).toContain('tú');
		await fireEvent.input(field, { target: { value: 'hablaste' } });
		await fireEvent.keyDown(field, { key: 'Enter', keyCode: 13 });
		expect((await screen.findByRole('status')).textContent).toContain('Right.');
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '3:preterite', mode: 'produce', grade: 3 }));
		expect(screen.getByTestId('conjugation-frame').textContent).toContain('hablaste');
	});

	it('produce: Russian typed without stress marks is right; the choices after a hint are Hard', async () => {
		open('ru', [5], {}, [answer(1, '5:present', 3)]);
		show('conjugation');
		const field = (await screen.findByLabelText('Your answer')) as HTMLInputElement;
		expect(screen.getByText('Type the form; stress marks are optional. Enter checks your answer.')).toBeTruthy();
		await fireEvent.input(field, { target: { value: 'говоришь' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect((await screen.findByRole('status')).textContent).toContain('Right.');
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '5:present', mode: 'produce', grade: 3 }));

		cleanup();
		recorded = [];
		open('ru', [5], {}, [answer(1, '5:present', 3)]);
		show('conjugation');
		await fireEvent.click(await screen.findByRole('button', { name: 'Show choices' }));
		await fireEvent.click(screen.getByRole('button', { name: 'говори́шь' }));
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '5:present', mode: 'produce', grade: 2 }));
	});

	it('drills the verbs marked known without a card too', async () => {
		open('es', [], { conjugation: { families: { preterite: false } } });
		vi.mocked(loadStudyHistory).mockResolvedValue({ ...history([], []), known: [3] } as never);
		show('conjugation');
		expect(await screen.findByText('Whose form is this?')).toBeTruthy();
		expect(document.querySelector('.form')?.textContent?.trim()).toBe('hablo');
	});
});
