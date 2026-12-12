import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	onStudyChange: vi.fn(() => () => {})
}));
vi.mock('#lib/goals/loadGoal.ts', () => ({ loadGoalStatus: vi.fn() }));
vi.mock('#lib/api/stats.ts', () => ({ fetchActivity: vi.fn() }));
vi.mock('#lib/studyplan/load.ts', () => ({ loadStudyPlan: vi.fn() }));
vi.mock('#lib/studycore/commands/keyed.ts', () => ({ saveGoals: vi.fn() }));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn(() => () => {})
}));

import { fetchActivity } from '#lib/api/stats.ts';
import { loadGoalStatus, type GoalView } from '#lib/goals/loadGoal.ts';
import type { GoalDay } from '#lib/goals/progress.ts';
import { saveGoals } from '#lib/studycore/commands/keyed.ts';
import { loadStudyPlan } from '#lib/studyplan/load.ts';
import { addDays } from '#lib/time/studyDay.ts';
import GoalsPage from './+page.svelte';

beforeEach(() => {
	vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const TODAY = '2026-11-16';
const REVIEW = { type: 'review', feature: 'flashcards', unit: 'count' as const };
const ROW = {
	version: 1 as const,
	showStreak: true,
	history: [{ from: '2026-11-01', metric: 'activity:review' as const, target: 50 }],
	others: [{ id: 'b', history: [{ from: '2026-11-01', metric: 'flashcards:studyTime', target: 20 }] }]
};

const day = (d: string, status: GoalDay['status'], fraction: number, extra: Partial<GoalDay> = {}): GoalDay => ({
	day: d,
	status,
	metric: status === 'none' ? null : 'activity:review',
	target: status === 'none' ? null : 50,
	amount: Math.round(fraction * 50),
	fraction,
	unavailable: false,
	...extra
});

function view(extra: Partial<GoalView> = {}): GoalView {
	const shares = [1, 1, 0.6, 1, 0, 1, 0.68];
	return {
		row: ROW,
		newer: false,
		today: day(TODAY, 'open', 0.68),
		streak: { current: 12, todayMet: false, capped: false },
		week: shares.map((s, i) =>
			day(
				addDays(TODAY, i - 6),
				i === 6 ? 'open' : s >= 1 ? 'met' : i === 4 ? 'vacation' : 'missed',
				i === 4 ? 0 : s
			)
		),
		sources: [REVIEW],
		limitsNew: 20,
		others: [
			{ id: 'b', day: { ...day(TODAY, 'open', 0.6), metric: 'flashcards:studyTime', target: 20, amount: 12 } }
		],
		activityError: null,
		...extra
	};
}

beforeEach(() => {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1' } as never });
	ctx.session.features.set({
		list: [
			{ id: 'flashcards', enabled: true },
			{ id: 'stats', enabled: true }
		],
		status: 'ready'
	});
	vi.mocked(loadGoalStatus).mockResolvedValue(view());
	vi.mocked(fetchActivity).mockResolvedValue({
		from: TODAY,
		to: TODAY,
		timeZone: 'UTC',
		sources: [REVIEW],
		cells: []
	});
	vi.mocked(loadStudyPlan).mockResolvedValue({ kind: 'none' });
	vi.mocked(saveGoals).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
	ctx.session.features.set({ list: [], status: 'idle' });
});

async function ready(): Promise<void> {
	render(GoalsPage, { context: ctx.context });
	await screen.findByRole('heading', { name: 'Main goal' });
}

describe('Progress → Goals (#363)', () => {
	it('the main goal: its ring in words, the goal a day and what is left', async () => {
		await ready();
		expect(screen.getByRole('img', { name: '34 of 50 flashcard reviews today' })).toBeTruthy();
		expect(screen.getByText('50 flashcard reviews a day')).toBeTruthy();
		expect(screen.getByText('34 done · 16 to go')).toBeTruthy();
	});

	it('the last seven days as named rings, the met line with the streak and Plan a break', async () => {
		await ready();
		const week = screen.getByRole('list', { name: 'The last seven days' });
		const names = within(week)
			.getAllByRole('img')
			.map((img) => img.getAttribute('aria-label'));
		expect(names).toHaveLength(7);
		expect(names[4]).toMatch(/: on a break$/);
		expect(names[6]).toBe('Today: 68% of the main goal');
		expect(screen.getByText(/Met on 4 of 6 days/).textContent).toContain('Goal streak: 12 days');
		expect(screen.getByRole('link', { name: 'Plan a break' }).getAttribute('href')).toBe('/settings?tab=timeoff');
	});

	it('also today lists the other goals; a target row leads to the plan', async () => {
		await ready();
		expect(screen.getByRole('button', { name: /20 minutes of flashcard study\s*12 of 20/ })).toBeTruthy();
		expect(screen.getByText('1 of 4 more')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Set an exam target' }).getAttribute('href')).toBe('/plan');
	});

	it('the sheet changes the main goal and writes the row', async () => {
		await ready();
		await fireEvent.click(screen.getByRole('button', { name: 'Change the main goal' }));
		const sheet = await screen.findByRole('dialog', { name: 'Main goal' });
		const step = within(sheet).getByRole('group', { name: 'How many a day' });
		await fireEvent.click(within(step).getByRole('button', { name: 'More: How many a day' }));
		expect(within(step).getByRole('status').textContent).toBe('60');
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		const written = vi.mocked(saveGoals).mock.calls[0][2];
		expect(written.history.at(-1)).toMatchObject({ metric: 'activity:review', target: 60 });
		await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Main goal' })).toBeNull());
	});

	it('another goal can become the main goal from its sheet', async () => {
		await ready();
		await fireEvent.click(screen.getByRole('button', { name: /20 minutes of flashcard study/ }));
		const sheet = await screen.findByRole('dialog', { name: 'Goal' });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Make main goal' }));
		await waitFor(() => expect(saveGoals).toHaveBeenCalledTimes(1));
		expect(vi.mocked(saveGoals).mock.calls[0][2].history.at(-1)).toMatchObject({
			metric: 'flashcards:studyTime',
			target: 20
		});
	});

	it('without a goal: the empty state sets one', async () => {
		vi.mocked(loadGoalStatus).mockResolvedValue(
			view({ row: null, today: day(TODAY, 'none', 0), others: [], streak: null, week: [] })
		);
		render(GoalsPage, { context: ctx.context });
		await screen.findByRole('heading', { name: 'No daily goal yet' });
		await fireEvent.click(screen.getByRole('button', { name: 'Set a daily goal' }));
		expect(await screen.findByRole('dialog', { name: 'Main goal' })).toBeTruthy();
	});
});
