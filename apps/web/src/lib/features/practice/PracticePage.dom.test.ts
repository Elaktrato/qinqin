// The Practice area end to end in the DOM, with the sample drill behind the developer flag: the list, a round whose
// answers go through the session's outbox as drill.sample events, the result, and the weakest round from the
// answers in the history (docs/contracts/drills/).
import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

vi.mock('./translation/api', async (importOriginal) => ({
	...(await importOriginal<typeof import('./translation/api')>()),
	listExercises: vi.fn(async () => []),
	listPrompts: vi.fn(async () => []),
	listDrafts: vi.fn(async () => [])
}));

import type { StudyEventBody } from '#lib/api/types.ts';
import { listExercises } from './translation/api';
import type { Exercise } from './translation/exercise';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { DEV_DRILLS_KEY } from './applies';
import PracticePage from './PracticePage.svelte';

// A fixed clock: the answers are dated before it, the picks run at it.
const NOW = Date.parse('2026-11-28T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

function answer(n: number, item: string, grade: number, minutesAgo: number): StudyEvent {
	return {
		id: `01KB0000000000000000000${String(n).padStart(3, '0')}`,
		workspaceId: 1,
		device: 'web',
		ts: new Date(NOW - minutesAgo * 60_000).toISOString(),
		type: 'drill.sample',
		payload: { item, mode: 'self', grade }
	};
}

function history(events: StudyEvent[] = []) {
	return {
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: drillAnswersOf(1, events)
	};
}

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	// A language no registered drill applies to (Japanese has the counter drills of #179 and the look-alike kana sets
	// of #228): the sample drill alone.
	ctx = testContext();
	recorded = [];
	localStorage.setItem(DEV_DRILLS_KEY, 'sample');
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'nl', name: 'nl' } as never });
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(listExercises).mockReset().mockResolvedValue([]);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return event;
	});
});

afterEach(() => {
	cleanup();
	localStorage.removeItem(DEV_DRILLS_KEY);
	vi.restoreAllMocks();
	vi.useRealTimers();
});

const show = (rest: string) => render(PracticePage, { props: { rest }, context: ctx.context });

describe('the Practice list', () => {
	it('by address with the AI switch off, the translation pages land on the list (the drill is not there)', async () => {
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		show('translation/new');
		await waitFor(() =>
			expect(document.querySelector('[data-testid="practice-list"], .practice-list, ul')).toBeTruthy()
		);
		expect(screen.queryByRole('button', { name: /Translate|Send/ })).toBeNull();
		expect(screen.queryByText('Translation')).toBeNull();
	});

	const pastExercise: Exercise = {
		id: '01KB0000000000000000000001',
		promptKey: 'tatoeba:1',
		prompt: { source: 'tatoeba', text: 'I like tea.', language: 'en' },
		answer: '我喜欢茶。',
		annotations: [],
		summary: '',
		translations: ['我喜欢茶。'],
		model: 'm',
		provider: 'p',
		createdAt: '2026-11-20T10:00:00Z'
	};

	function noKey(): void {
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
		ctx.session.features.set({ list: [{ id: 'ai', enabled: true }], status: 'ready' });
		setAi(ctx.session, false);
	}

	it('without an AI key offers the translation exercises made before as a plain row, not the drill', async () => {
		vi.mocked(listExercises).mockResolvedValue([pastExercise]);
		noKey();
		show('');
		const row = await screen.findByRole('link', { name: /^Translation/ });
		expect(row.getAttribute('href')).toBe('/practice/translation/new');
		expect(row.textContent).toContain('Your exercises');
		expect(listExercises).toHaveBeenCalledWith(1);
	});

	it('without an AI key and no exercises made before there is no translation row', async () => {
		noKey();
		show('');
		await waitFor(() => expect(listExercises).toHaveBeenCalled());
		await waitFor(() => expect(document.querySelector('ul')).toBeTruthy());
		expect(screen.queryByRole('link', { name: /^Translation/ })).toBeNull();
	});

	it('without an AI key the translation page shows the exercises made before with no start controls', async () => {
		vi.mocked(listExercises).mockResolvedValue([pastExercise]);
		noKey();
		show('translation/new');
		const past = await screen.findByRole('link', { name: /I like tea/ });
		expect(past.getAttribute('href')).toBe('/practice/translation/01KB0000000000000000000001');
		expect(screen.queryByRole('button', { name: 'Check my translation' })).toBeNull();
		expect(screen.queryByRole('radiogroup')).toBeNull();
		expect(screen.queryByRole('link', { name: /Sentences to try again/ })).toBeNull();
	});

	it("without an AI key the translation drill's round is not there: its address lands on the list", async () => {
		vi.mocked(listExercises).mockResolvedValue([pastExercise]);
		noKey();
		show('translation');
		expect(await screen.findByRole('link', { name: /^Translation/ })).toBeTruthy();
		expect(screen.queryByRole('heading', { level: 1, name: 'Translation' })).toBeNull();
	});

	it('lists the sample drill with its counts; nothing is weak before an answer', async () => {
		show('');
		const row = await screen.findByRole('link', { name: /^Sample drill/ });
		expect(row.getAttribute('href')).toBe('/practice/sample');
		expect(row.textContent).toContain('5 new');
		expect(screen.getByText(/Answer a few questions first/)).toBeTruthy();
		expect(screen.queryByRole('link', { name: /Practise my weakest/ })).toBeNull();
	});

	it('says so when no drill applies (no developer flag, no registered drill of the language)', async () => {
		localStorage.removeItem(DEV_DRILLS_KEY);
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'nl', name: 'nl' } as never });
		show('');
		expect(await screen.findByText('No drills for this language yet.')).toBeTruthy();
	});

	it('offers the weakest round once an item has an answer', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history([answer(1, 'sample-2', 1, 30), answer(2, 'sample-1', 3, 1)])
		);
		show('');
		const weakest = await screen.findByRole('link', { name: 'Practise my weakest · 2' });
		expect(weakest.getAttribute('href')).toBe('/practice/weakest');
		expect(weakest.classList.contains('primary')).toBe(true);
		expect(screen.getByRole('link', { name: /^Sample drill/ }).textContent).toMatch(/\d+ (due|new)/);
	});

	it('with the AI switch on waits for the AI status, then loads once (no second load when the key shows)', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(() => new Promise<Response>(() => {}))
		);
		try {
			ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
			ctx.session.features.set({ list: [{ id: 'ai', enabled: true }], status: 'ready' });
			show('');
			await Promise.resolve();
			expect(ctx.session.ai.settled).toBe(false);
			expect(loadStudyHistory).not.toHaveBeenCalled();
			setAi(ctx.session, true);
			await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
			await new Promise((resolve) => setTimeout(resolve, 0));
			expect(loadStudyHistory).toHaveBeenCalledTimes(1);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('shows the load error', async () => {
		vi.mocked(loadStudyHistory).mockRejectedValue(new Error('offline'));
		show('');
		expect((await screen.findByRole('alert')).textContent).toContain('Could not load your practice');
	});
});

describe('a round', () => {
	it('asks each item, records each answer as a drill event, and ends with the result', async () => {
		show('sample');
		expect(await screen.findByText('Question 1 of 5')).toBeTruthy();
		expect(screen.getByText('sample-1')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'I knew it' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.sample',
			payload: { item: 'sample-1', mode: 'self', grade: 3 }
		});
		const next = screen.getByRole('button', { name: 'Next' });
		// The answer buttons went away: the focus goes to Next.
		await waitFor(() => expect(document.activeElement).toBe(next));
		// The session look (#359): close back to the drills, the progress line, the drill as the accent tag (the
		// heading) and one wide docked Next.
		expect(screen.getByRole('link', { name: 'Back to the drills' }).getAttribute('href')).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Question 1 of 5' })).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1 }).querySelector('[data-tag="accent"]')).not.toBeNull();
		expect(next.closest('.dock')).not.toBeNull();
		expect(next.classList.contains('primary')).toBe(true);

		for (const [i, choice] of ['I did not', 'I knew it', 'I knew it', 'I knew it'].entries()) {
			await fireEvent.click(screen.getByRole('button', { name: /Next|See results/ }));
			expect(screen.getByText(`Question ${i + 2} of 5`)).toBeTruthy();
			await fireEvent.click(screen.getByRole('button', { name: choice }));
		}
		await waitFor(() => expect(recorded).toHaveLength(5));
		expect(recorded.map((e) => (e.payload as { item: string }).item)).toEqual([
			'sample-1',
			'sample-2',
			'sample-3',
			'sample-4',
			'sample-5'
		]);
		expect(recorded[1].payload).toMatchObject({ grade: 1 });

		await fireEvent.click(screen.getByRole('button', { name: 'See results' }));
		expect(screen.getByRole('heading', { level: 1, name: 'Round done' })).toBeTruthy();
		expect(screen.getByText('Sample drill · 4 of 5 right')).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Round done' }).getAttribute('aria-valuetext')).toBe(
			'4 of 5 right'
		);
		expect(screen.getByRole('listitem').textContent?.trim()).toBe('sample-2');
		expect(screen.getAllByRole('link', { name: 'Back to the drills' }).map((a) => a.getAttribute('href'))).toEqual([
			'/practice',
			'/practice'
		]);

		// Practise again: a fresh round from the history as it is now.
		vi.mocked(loadStudyHistory).mockResolvedValue(history(recorded as StudyEvent[]));
		await fireEvent.click(screen.getByRole('button', { name: 'Practise again' }));
		expect(await screen.findByText('Question 1 of 5')).toBeTruthy();
		// sample-2 was wrong: it is due a minute later, so it is not first yet; the round still has every item.
		expect(screen.getByText(/^sample-/)).toBeTruthy();
	});

	it('the weakest round asks the weakest item first', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history([answer(1, 'sample-4', 4, 60), answer(2, 'sample-3', 1, 60)])
		);
		show('weakest');
		expect(await screen.findByText('Question 1 of 2')).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1, name: 'Weakest items' })).toBeTruthy();
		expect(screen.getByText('sample-3')).toBeTruthy();
	});

	it("a drill's own weakest round asks only its answered items, weakest first", async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history([answer(1, 'sample-4', 4, 60), answer(2, 'sample-3', 1, 60)])
		);
		show('sample/weakest');
		expect(await screen.findByText('Question 1 of 2')).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1, name: 'Sample drill: weakest' })).toBeTruthy();
		expect(screen.getByText('sample-3')).toBeTruthy();
	});

	it('says when an answer was not saved', async () => {
		vi.mocked(ctx.session.outbox.recordEvent).mockResolvedValue(null);
		show('sample');
		await fireEvent.click(await screen.findByRole('button', { name: 'I knew it' }));
		expect((await screen.findByRole('alert')).textContent).toContain('Some answers were not saved');
	});

	it('a drill that does not apply is the list', async () => {
		show('tone-pairs');
		expect(await screen.findByRole('link', { name: /^Sample drill/ })).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1, name: 'Practice' })).toBeTruthy();
	});
});
