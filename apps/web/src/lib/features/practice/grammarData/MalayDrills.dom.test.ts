// The Malay grammar drills in the Practice area: the verb prefix drill and the counting-word drill listed for a Malay
// workspace with their items from the studied cards, a question of each (the root or noun, the choices, the gap filled
// in after the answer) and the drill.* events through the outbox.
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
import { parseMalayDrills } from './malay';
import ms from './ms.json';
import { msBase } from './testing/msBase';

const NOW = Date.parse('2026-12-23T12:00:00Z');

const BASES: EntryBaseRow[] = [msBase(1, 'membaca'), msBase(2, 'kucing'), msBase(3, 'rumah')];
const data = parseMalayDrills(ms)!;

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
	ctx = testContext({ routes: { 'GET /api/sentences/saved': { sentences: [] } } });
	const ws = { id: 1, language: 'ms', name: 'Melayu', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the Malay grammar drills', () => {
	it('are listed for Malay, with no Russian or Spanish drill', async () => {
		open([1, 2]);
		show('');
		expect((await screen.findByRole('link', { name: /^Verb prefixes/ })).textContent).toContain('meN-');
		expect(screen.getByRole('link', { name: /^Counting words/ }).textContent).toContain('ekor');
		expect(screen.queryByRole('link', { name: /^Case endings/ })).toBeNull();
		expect(screen.queryByRole('link', { name: /^Verb forms/ })).toBeNull();
	});

	it('verb prefixes: a card for membaca asks baca in a sentence; the right form is Good and fills the gap', async () => {
		open([1]);
		show('affixes');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		const f = data.roots.get('baca')!.frames[0];
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('baca');
		const frame = screen.getByTestId('affix-frame');
		expect(frame.getAttribute('lang')).toMatch(/^ms/);
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe(
			f.sentence.replace('___', '___').replace(/\s+/gu, ' ')
		);
		expect([...choices.querySelectorAll('button')].map((b) => b.textContent?.trim()).sort()).toEqual(
			[f.answer, ...f.wrong].sort()
		);
		await fireEvent.click(screen.getByRole('button', { name: f.answer }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.affixes');
		expect(recorded[0].payload).toEqual({ item: '1:0', mode: 'choose', grade: 3, given: f.answer });
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toBe(
			f.sentence.replace('___', f.answer).replace(/\s+/gu, ' ')
		);
		expect(screen.getByTestId('affix-english').textContent).toBe(f.english);
	});

	it('counting words: kucing counted with a number; a wrong pick is Again and shows what ekor counts', async () => {
		open([2]);
		show('classifiers');
		const choices = await screen.findByRole('list', { name: 'Choose the counting word' });
		const frame = screen.getByTestId('classifier-frame');
		expect(frame.textContent?.replace(/\s+/gu, ' ').trim()).toMatch(
			/^(dua|tiga|empat|lima|enam|tujuh|lapan|sembilan) ___ kucing$/
		);
		const words = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '');
		expect(words).toHaveLength(4);
		expect(words).toContain('ekor');
		const wrong = words.find((w) => w !== 'ekor')!;
		await fireEvent.click(screen.getByRole('button', { name: wrong }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.classifiers');
		expect(recorded[0].payload).toEqual({ item: '2', mode: 'choose', grade: 1, given: wrong });
		expect(frame.textContent).toContain('ekor');
		expect(screen.getByTestId('classifier-counts').textContent).toContain('ekor');
	});
});
