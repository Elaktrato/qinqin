// The conjugation drill in Korean (docs/contracts/conjugation/tables.json `korean`): listed for Korean with one item
// per studied verb and family switched on, a recognise question (which form is this?) and a typed produce question
// (Hangul typed as separate letters counts), with the drill.conjugation events through the outbox.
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

const NOW = Date.parse('2026-12-24T12:00:00Z');
const word = (id: number, written: string, gloss: string): EntryBaseRow => ({
	id,
	language: 'ko',
	kind: 'word',
	written,
	readings: [],
	attrs: {},
	radicalId: null,
	glosses: [gloss]
});
// 먹다 is in the drill data (regular), 운동하다 is a -하다 word, 사과 is a noun and never asked.
const BASES: EntryBaseRow[] = [word(1, '먹다', 'to eat'), word(2, '운동하다', 'to exercise'), word(3, '사과', 'apple')];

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

function open(ids: number[], settings: Record<string, unknown> = {}, events: StudyEvent[] = []) {
	ctx = testContext({
		routes: { 'GET /api/sentences/saved': { sentences: [] }, 'POST /api/drills/collocations/words': { words: [] } }
	});
	const ws = { id: 1, language: 'ko', name: 'ko', settings, updatedAt: 't' } as Workspace;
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

describe('the conjugation drill in Korean', () => {
	it('is listed with one item per verb and family switched on (polite and formal), nouns left out', async () => {
		open([1, 2, 3]);
		show('');
		const link = await screen.findByRole('link', { name: /^Conjugation/ });
		expect(link.textContent).toContain('for a speech level and a tense');
		expect(screen.getByText('4 new')).toBeTruthy();
	});

	it('recognise: a new item shows the form and asks which it is; the right tense is Good', async () => {
		open([1], { conjugation: { families: { formal: false } } });
		show('conjugation');
		expect(await screen.findByText('Which form is this?')).toBeTruthy();
		expect(screen.getByTestId('conjugation-tense').textContent).toContain('해요체');
		expect(document.querySelector('.form')?.textContent?.trim()).toBe('먹어요');
		await fireEvent.click(screen.getByRole('button', { name: 'present' }));
		expect((await screen.findByRole('status')).textContent).toContain('Right.');
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '1:polite', mode: 'recognise', grade: 3 }));
	});

	it('produce: the second answer asks the past; separate letters typed are right', async () => {
		open([1], { conjugation: { families: { polite: false } } }, [answer(1, '1:formal', 3)]);
		show('conjugation');
		const field = (await screen.findByLabelText('Your answer')) as HTMLInputElement;
		expect(screen.getByTestId('conjugation-frame').textContent).toContain('past');
		await fireEvent.input(field, { target: { value: 'ㅁㅓㄱㅇㅓㅆㅅㅡㅂㄴㅣㄷㅏ' } });
		await fireEvent.keyDown(field, { key: 'Enter', keyCode: 13 });
		expect((await screen.findByRole('status')).textContent).toContain('Right.');
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '1:formal', mode: 'produce', grade: 3 }));
		expect(screen.getByTestId('conjugation-frame').textContent).toContain('먹었습니다');
	});

	it('produce: an uncontracted standard spelling (운동하였습니다) is plainly right', async () => {
		open([2], { conjugation: { families: { polite: false } } }, [answer(1, '2:formal', 3)]);
		show('conjugation');
		const field = (await screen.findByLabelText('Your answer')) as HTMLInputElement;
		await fireEvent.input(field, { target: { value: '운동하였습니다' } });
		await fireEvent.keyDown(field, { key: 'Enter', keyCode: 13 });
		const status = await screen.findByRole('status');
		expect(status.textContent?.trim()).toBe('Right.');
		await waitFor(() => expect(recorded[0]?.payload).toEqual({ item: '2:formal', mode: 'produce', grade: 3 }));
	});
});
