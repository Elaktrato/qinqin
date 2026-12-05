import { StudyDays } from '#lib/time/studyDays.ts';
import type { MockInstance } from 'vitest';
import { studyDay as studyDayOf } from '#lib/time/studyDay.ts';
/** One rule object, as the session's StudyDays caches it. */
const SHARED_DAY = studyDayOf([]);
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn()
}));
vi.mock('#lib/studycore/commands/keyed.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/keyed.ts')>()),
	saveGoals: vi.fn(() => Promise.resolve())
}));
vi.mock('#lib/api/stats.ts', () => ({ fetchActivity: vi.fn() }));

import { fetchActivity, type ActivitySource } from '#lib/api/stats.ts';
import { saveGoals } from '#lib/studycore/commands/keyed.ts';
import { getStudyData } from '#lib/studycore/data.ts';
import type { StudyData } from '#lib/studycore/types.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import GoalSettings from './GoalSettings.svelte';

// The session's StudyDays (record 0009): its methods, faked on the class.
let currentStudyDay!: MockInstance<StudyDays['day']>;
beforeEach(() => {
	currentStudyDay = vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => SHARED_DAY) as never);
	vi.spyOn(StudyDays.prototype, 'effectiveHistory').mockImplementation((() => []) as never);
	vi.spyOn(StudyDays.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const day = studyDay([]);
const today = day.today();

const SOURCES: ActivitySource[] = [
	{ type: 'read', feature: 'reader', unit: 'seconds' },
	{ type: 'review', feature: 'flashcards', unit: 'count' }
];

function select(id: number): void {
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh' } as never, { id: 2, language: 'ja', name: 'ja' } as never],
		current: { id, language: 'zh', name: 'zh' } as never
	});
}

function setup(data: Partial<StudyData> = {}) {
	vi.mocked(currentStudyDay).mockReturnValue(day);
	select(1);
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], ...data });
	vi.mocked(fetchActivity).mockResolvedValue({ from: today, to: today, timeZone: 'UTC', sources: SOURCES, cells: [] });
	return render(GoalSettings, { context: ctx.context });
}

const goal = (metric: string, target: number, showStreak = true) => ({
	version: 1 as const,
	showStreak,
	history: [{ from: '2026-01-01', metric: metric as 'activity:review', target }]
});

beforeEach(() => vi.clearAllMocks());
afterEach(() => cleanup());

async function form() {
	await screen.findByRole('heading', { name: 'Daily goals' });
	await waitFor(() => expect((screen.getByLabelText('Count') as HTMLSelectElement).disabled).toBe(false));
	return {
		metric: screen.getByLabelText('Count') as HTMLSelectElement,
		// The target field appears once something is chosen.
		get target() {
			return screen.getByLabelText('Target') as HTMLInputElement;
		},
		streak: screen.getByLabelText('Show goal streak') as HTMLInputElement
	};
}

describe('GoalSettings', () => {
	it('has one primary action; the metric is a Select and the target a number Field', async () => {
		setup({ goals: goal('activity:review', 50) });
		await form();
		expect(primaryActions(document.body)).toHaveLength(1);
		expect(screen.getByRole('button', { name: 'Save goal' }).className).toContain('primary');
		expect(screen.getByLabelText('Count').closest('.field')).toBeTruthy();
		expect(screen.getByLabelText('Target').closest('.field')).toBeTruthy();
		expect((screen.getByLabelText('Target') as HTMLInputElement).type).toBe('number');
	});

	it('lists the metrics from the activity sources (one request for today)', async () => {
		setup();
		const { metric } = await form();
		expect([...metric.options].map((o) => o.textContent?.trim())).toEqual([
			'No daily goal',
			'Flashcard reviews',
			'New cards',
			'Flashcard study time',
			'Reading'
		]);
		expect(fetchActivity).toHaveBeenCalledTimes(1);
		expect(vi.mocked(fetchActivity).mock.calls[0].slice(0, 2)).toEqual([today, today]);
	});

	it('saves the planned row', async () => {
		setup();
		const f = await form();
		expect(screen.queryByLabelText('Target')).toBeNull();
		await fireEvent.change(f.metric, { target: { value: 'activity:review' } });
		await fireEvent.input(f.target, { target: { value: '50' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		expect(vi.mocked(saveGoals).mock.calls[0][2]).toEqual({
			version: 1,
			showStreak: true,
			history: [{ from: today, metric: 'activity:review', target: 50 }]
		});
		expect(vi.mocked(saveGoals).mock.calls[0][1]).toBe(1);
		expect(await screen.findByText('Saved.')).toBeTruthy();
	});

	it('writes nothing without a change', async () => {
		setup({ goals: goal('activity:review', 50) });
		const { metric, target } = await form();
		expect(metric.value).toBe('activity:review');
		expect(target.value).toBe('50');
		await fireEvent.click(screen.getByRole('button', { name: 'Save goal' }));
		expect(await screen.findByText('No changes')).toBeTruthy();
		expect(saveGoals).not.toHaveBeenCalled();
	});

	it('shows the range error per unit', async () => {
		setup();
		const f = await form();
		await fireEvent.change(f.metric, { target: { value: 'activity:read' } });
		await fireEvent.input(f.target, { target: { value: '2000' } });
		expect(screen.getByText('minutes')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Save goal' }));
		expect((await screen.findByRole('alert')).textContent).toContain('Enter a whole number of minutes from 1 to 1440');
		expect(saveGoals).not.toHaveBeenCalled();
	});

	it('Remove goal appends a null entry', async () => {
		setup({ goals: goal('activity:review', 50) });
		await form();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		expect(vi.mocked(saveGoals).mock.calls[0][2].history).toEqual([
			{ from: '2026-01-01', metric: 'activity:review', target: 50 },
			{ from: today, metric: null, target: null }
		]);
	});

	it('the streak checkbox changes only showStreak', async () => {
		setup({ goals: goal('activity:review', 50) });
		const { streak } = await form();
		expect(streak.checked).toBe(true);
		await fireEvent.click(streak);
		await fireEvent.click(screen.getByRole('button', { name: 'Save goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		expect(vi.mocked(saveGoals).mock.calls[0][2]).toEqual(goal('activity:review', 50, false));
	});

	it('hints at the new-card limit', async () => {
		setup({ limits: { workspace: { new: 20 }, decks: {} } });
		const f = await form();
		await fireEvent.change(f.metric, { target: { value: 'flashcards:new' } });
		await fireEvent.input(f.target, { target: { value: '30' } });
		expect(screen.getByText('Your daily new-card limit is 20; raise it to reach this goal')).toBeTruthy();
	});

	it('a newer row disables the form with a note', async () => {
		setup({ goals: 'newer' });
		await screen.findByText(/set by a newer version of qinqin/);
		expect((screen.getByLabelText('Count') as HTMLSelectElement).disabled).toBe(true);
		expect((screen.getByRole('button', { name: 'Save goal' }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('re-reads the form after a workspace switch', async () => {
		setup({ goals: goal('activity:review', 50) });
		const { target } = await form();
		expect(target.value).toBe('50');
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], goals: goal('flashcards:new', 7) });
		select(2);
		await waitFor(() => expect((screen.getByLabelText('Target') as HTMLInputElement).value).toBe('7'));
		expect(vi.mocked(getStudyData).mock.calls.map((c) => c[1])).toContain(2);
		expect((screen.getByLabelText('Count') as HTMLSelectElement).value).toBe('flashcards:new');
	});

	it('writes to the workspace the form was loaded for, never a newer one', async () => {
		setup({ goals: goal('activity:review', 50) });
		await form();
		// Workspace 2 is still loading: the form is disabled, nothing is written.
		vi.mocked(getStudyData).mockReturnValue(new Promise(() => {}));
		select(2);
		await waitFor(() =>
			expect((screen.getByRole('button', { name: 'Save goal' }) as HTMLButtonElement).disabled).toBe(true)
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Remove goal' }));
		expect(saveGoals).not.toHaveBeenCalled();
	});

	it('works offline with the built-in choices and offers Try again', async () => {
		setup({ goals: goal('flashcards:new', 5) });
		vi.mocked(fetchActivity).mockRejectedValue(new Error('offline'));
		cleanup();
		render(GoalSettings, { context: ctx.context });
		const { metric, target } = await form();
		expect(target.value).toBe('5');
		expect([...metric.options].map((o) => o.textContent?.trim())).toEqual([
			'No daily goal',
			'Flashcard reviews',
			'New cards',
			'Flashcard study time',
			'Conjugation drill',
			'Counter readings',
			'Counters',
			'Course lessons',
			// Review ahead and cram answers (#303).
			'Flashcard practice',
			'Grammar lessons',
			'Journal entries',
			'Look-alike characters',
			'Measure words',
			'Reading',
			'Script practice',
			// The registered drills (#180).
			'Tone pairs',
			// Translation exercises (#307).
			'Translation'
		]);
		expect(screen.getByText(/Could not load the activity list/)).toBeTruthy();
		vi.mocked(fetchActivity).mockResolvedValue({ from: today, to: today, timeZone: 'UTC', sources: SOURCES, cells: [] });
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect(screen.queryByText(/Could not load the activity list/)).toBeNull());
		expect([...metric.options].map((o) => o.textContent?.trim())).not.toContain('Journal entries');
	});

	it('shows a load error with Try again when the goal row cannot be read', async () => {
		setup();
		vi.mocked(getStudyData).mockRejectedValueOnce(new Error('offline'));
		cleanup();
		render(GoalSettings, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toContain('Could not load your daily goal.');
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], goals: goal('activity:review', 9) });
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect((screen.getByLabelText('Target') as HTMLInputElement).value).toBe('9'));
	});
});

describe('GoalSettings: the other goals (#162)', () => {
	const multi = (others: { id: string; metric: string; target: number }[]) => ({
		...goal('activity:review', 50),
		others: others.map(({ id, metric, target }) => ({ id, history: [{ from: '2026-01-01', metric, target }] }))
	});

	async function ready() {
		await screen.findByRole('heading', { name: 'More goals' });
		await waitFor(() => expect((screen.getAllByLabelText('Count')[0] as HTMLSelectElement).disabled).toBe(false));
	}

	it('offers Add a goal once there is a main goal, and adds one from its own form', async () => {
		setup({ goals: goal('activity:review', 50) });
		await ready();
		expect(screen.getByRole('heading', { name: 'Main goal' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Add a goal' }));
		const added = screen.getByRole('form', { name: 'New goal' });
		const metric = within(added).getByLabelText('Count') as HTMLSelectElement;
		await waitFor(() => expect(document.activeElement).toBe(metric));
		// The main goal's metric is not offered again.
		expect([...metric.options].map((o) => o.value)).toEqual(['', 'flashcards:new', 'flashcards:studyTime', 'activity:read']);
		await fireEvent.change(metric, { target: { value: 'activity:read' } });
		await fireEvent.input(within(added).getByLabelText('Target'), { target: { value: '20' } });
		await fireEvent.click(within(added).getByRole('button', { name: 'Save goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		const row = vi.mocked(saveGoals).mock.calls[0][2];
		expect(row.history).toEqual(goal('activity:review', 50).history);
		expect(row.others).toEqual([
			{ id: expect.stringMatching(/^[0-9a-z]{8}$/), history: [{ from: today, metric: 'activity:read', target: 20 }] }
		]);
	});

	it('Cancel closes the new form and gives the focus back to Add a goal', async () => {
		setup({ goals: goal('activity:review', 50) });
		await ready();
		await fireEvent.click(screen.getByRole('button', { name: 'Add a goal' }));
		await fireEvent.click(within(screen.getByRole('form', { name: 'New goal' })).getByRole('button', { name: 'Cancel' }));
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Add a goal' })));
		expect(screen.queryByRole('form', { name: 'New goal' })).toBeNull();
	});

	it('edits, removes and promotes one other goal without touching the rest', async () => {
		setup({ goals: multi([{ id: 'b', metric: 'flashcards:new', target: 10 }]) });
		await ready();
		const other = screen.getByRole('form', { name: 'Goal: 10 new cards' });
		await fireEvent.click(within(other).getByRole('button', { name: 'Make main goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		const swapped = vi.mocked(saveGoals).mock.calls[0][2];
		expect(swapped.history.at(-1)).toEqual({ from: today, metric: 'flashcards:new', target: 10 });
		expect((swapped.others as { history: unknown[] }[])[0].history.at(-1)).toEqual({ from: today, metric: 'activity:review', target: 50 });

		await fireEvent.click(within(screen.getByRole('form', { name: 'Goal: 10 new cards' })).getByRole('button', { name: 'Remove goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(2));
		const removed = vi.mocked(saveGoals).mock.calls[1][2];
		expect(removed.history).toEqual(goal('activity:review', 50).history);
		expect((removed.others as { history: unknown[] }[])[0].history.at(-1)).toEqual({ from: today, metric: null, target: null });
	});

	it('removing the main goal promotes the first other goal and says so', async () => {
		setup({ goals: multi([{ id: 'b', metric: 'flashcards:new', target: 10 }]) });
		await ready();
		await fireEvent.click(within(screen.getByRole('form', { name: 'Main goal of this workspace' })).getByRole('button', { name: 'Remove goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		expect(await screen.findByText('Main goal removed. New main goal: 10 new cards.')).toBeTruthy();
	});

	it('follows the goals row when a later round brings it, not a change of another workspace', async () => {
		// A row written in the second of the load arrives only with the next pull round (docs/contracts/sync), or
		// another tab or device writes it later: the open section must show it then.
		setup();
		const { metric } = await form();
		expect(metric.value).toBe('');
		expect(screen.queryByRole('heading', { name: 'More goals' })).toBeNull();
		const calls = vi.mocked(getStudyData).mock.calls.length;
		vi.mocked(getStudyData).mockResolvedValue({
			decks: [],
			cards: [],
			goals: multi([{ id: 'b', metric: 'flashcards:new', target: 10 }])
		});
		ctx.session.study.cache.markStale(2);
		await tick();
		expect(vi.mocked(getStudyData).mock.calls.length).toBe(calls);
		ctx.session.study.cache.markStale(1);
		expect(await screen.findByRole('form', { name: 'Goal: 10 new cards' })).toBeTruthy();
		await waitFor(() => expect((screen.getAllByLabelText('Count')[0] as HTMLSelectElement).value).toBe('activity:review'));
	});

	it('keeps what is typed in the main form when the row arrives', async () => {
		setup({ goals: goal('activity:review', 50) });
		const { target } = await form();
		await fireEvent.input(target, { target: { value: '70' } });
		vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], goals: multi([{ id: 'b', metric: 'flashcards:new', target: 10 }]) });
		ctx.session.study.cache.markStale(1);
		expect(await screen.findByRole('form', { name: 'Goal: 10 new cards' })).toBeTruthy();
		expect((screen.getAllByLabelText('Target')[0] as HTMLInputElement).value).toBe('70');
	});

	it('at five goals Add a goal gives way to the limit', async () => {
		setup({
			goals: multi([
				{ id: 'b', metric: 'flashcards:new', target: 10 },
				{ id: 'c', metric: 'flashcards:studyTime', target: 10 },
				{ id: 'd', metric: 'activity:read', target: 10 },
				{ id: 'e', metric: 'activity:journal', target: 1 }
			])
		});
		await ready();
		expect(screen.getAllByRole('form')).toHaveLength(5);
		expect(screen.getByText('You have 5 goals, the most a workspace can have.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Add a goal' })).toBeNull();
		// Still one primary action on the section.
		expect(primaryActions(document.body)).toHaveLength(1);
	});
});
