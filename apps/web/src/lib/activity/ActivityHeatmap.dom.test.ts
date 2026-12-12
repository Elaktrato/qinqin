import { StudyDays } from '#lib/time/studyDays.ts';
import type { MockInstance } from 'vitest';
import { studyDay as studyDayOf } from '#lib/time/studyDay.ts';
/** One rule object, as the session's StudyDays caches it. */
const SHARED_DAY = studyDayOf([]);
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/stats.ts', () => ({ fetchActivity: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	getStudyData: vi.fn(),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/activity/viewPrefs.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/activity/viewPrefs.ts')>()),
	loadActivityView: vi.fn(() => Promise.resolve({ scope: 'workspace', hidden: [] })),
	saveActivityView: vi.fn(() => Promise.resolve())
}));

import { fetchActivity } from '#lib/api/stats.ts';
import { loadActivityView, saveActivityView } from '#lib/activity/viewPrefs.ts';
import { loadStudyHistory, getStudyData } from '#lib/studycore/data.ts';
import { HEATMAP_DAYS } from '#lib/activity/activity.ts';
import { addDays, studyDay } from '#lib/time/studyDay.ts';
import ActivityHeatmap from './ActivityHeatmap.svelte';

// The session's StudyDays (record 0009): its methods, faked on the class.
let currentStudyDay!: MockInstance<StudyDays['day']>;
let onStudyDayChange!: MockInstance<StudyDays['onChange']>;
beforeEach(() => {
	currentStudyDay = vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => SHARED_DAY) as never);
	onStudyDayChange = vi.spyOn(StudyDays.prototype, 'onChange').mockImplementation((() => () => {}) as never);
});

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const TOKYO = studyDay([{ zone: 'Asia/Tokyo', from: null }]);
const BERLIN = studyDay([{ zone: 'Europe/Berlin', from: null }]);
const empty = { from: '', to: '', timeZone: 'UTC', sources: [], cells: [] };

beforeEach(() => {
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [] });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: []
	});
	vi.mocked(currentStudyDay).mockReturnValue(studyDay([]));
	vi.mocked(onStudyDayChange).mockReturnValue(() => {});
});
afterEach(() => {
	cleanup();
	vi.useRealTimers();
	vi.clearAllMocks();
});

describe('ActivityHeatmap accessibility', () => {
	it('exposes each active day to assistive tech as a list item', async () => {
		const today = studyDay([]).today();
		ctx.session.workspaces.set({ list: [], current: { id: 3, language: 'zh', name: 'zh' } as never });
		vi.mocked(fetchActivity).mockResolvedValue({
			from: today,
			to: today,
			timeZone: 'UTC',
			sources: [
				{
					type: 'review',
					feature: 'flashcards',
					unit: 'count'
				}
			],
			cells: [{ day: today, workspace: 3, type: 'review', points: 5, raw: 5 }]
		});
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(1));
		expect(within(list).getByRole('listitem').textContent).toContain(`${today}: 5 points`);
		// The coloured cells are decorative for assistive tech now.
		expect(document.querySelector('.grid')?.getAttribute('aria-hidden')).toBe('true');
	});
});

describe('ActivityHeatmap learner days', () => {
	it("requests the 364 learner days ending today in the user's zone", async () => {
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date('2026-11-15T15:30:00Z')); // the 16th in Tokyo
		vi.mocked(currentStudyDay).mockReturnValue(TOKYO);
		vi.mocked(fetchActivity).mockResolvedValue(empty);
		ctx.session.workspaces.set({ list: [], current: { id: 3, language: 'zh', name: 'zh' } as never });
		render(ActivityHeatmap, { context: ctx.context });
		await waitFor(() => expect(fetchActivity).toHaveBeenCalled());
		expect(vi.mocked(fetchActivity).mock.calls[0]).toEqual([
			addDays('2026-11-16', -(HEATMAP_DAYS - 1)),
			'2026-11-16'
		]);
	});

	it('re-requests the window when the zone changes', async () => {
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date('2026-11-15T15:30:00Z'));
		let listener: ((d: typeof TOKYO) => void) | undefined;
		vi.mocked(onStudyDayChange).mockImplementation((l) => {
			listener = l;
			return () => {};
		});
		vi.mocked(currentStudyDay).mockReturnValue(BERLIN);
		vi.mocked(fetchActivity).mockResolvedValue(empty);
		ctx.session.workspaces.set({ list: [], current: { id: 3, language: 'zh', name: 'zh' } as never });
		render(ActivityHeatmap, { context: ctx.context });
		await waitFor(() => expect(fetchActivity).toHaveBeenCalledTimes(1));
		expect(vi.mocked(fetchActivity).mock.calls[0][1]).toBe('2026-11-15');
		listener!(TOKYO);
		await waitFor(() => expect(fetchActivity).toHaveBeenCalledTimes(2));
		expect(vi.mocked(fetchActivity).mock.calls[1]).toEqual([
			addDays('2026-11-16', -(HEATMAP_DAYS - 1)),
			'2026-11-16'
		]);
	});
});

describe('ActivityHeatmap vacation marks', () => {
	it('hatches vacation days, says so in the tooltip and lists them for assistive tech', async () => {
		const today = studyDay([]).today();
		ctx.session.workspaces.set({
			list: [{ id: 3, language: 'zh', name: 'zh' } as never],
			current: { id: 3, language: 'zh', name: 'zh' } as never
		});
		vi.mocked(getStudyData).mockResolvedValue({
			decks: [],
			cards: [],
			vacations: [
				{
					version: 1,
					id: 'A',
					start: today,
					end: today,
					scope: 'all',
					createdDay: today,
					createdAt: `${today}T00:00:00Z`
				}
			]
		});
		vi.mocked(fetchActivity).mockResolvedValue({ from: today, to: today, timeZone: 'UTC', sources: [], cells: [] });
		render(ActivityHeatmap, { context: ctx.context });
		await waitFor(() => expect(document.querySelectorAll('.cell.vacation')).toHaveLength(1));
		// Today is named in its text, not only ringed (#100).
		expect(document.querySelector('.cell.vacation')?.getAttribute('title')).toBe(
			`${today}: no activity · On vacation · today`
		);
		const list = screen.getByRole('list', { name: 'Daily activity' });
		expect(within(list).getAllByRole('listitem')).toHaveLength(1);
	});
});

const REVIEWS = {
	type: 'review',
	feature: 'flashcards',
	unit: 'count' as const
};
const WS = { id: 3, language: 'zh', name: 'zh' } as never;

/** A goal of 50 reviews a day from 60 days ago and 21 reviews today (stage: bud). */
function withGoal(): string {
	const today = studyDay([]).today();
	ctx.session.workspaces.set({ list: [WS], current: WS });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		goals: {
			version: 1,
			showStreak: true,
			history: [{ from: addDays(today, -60), metric: 'activity:review', target: 50 }]
		}
	});
	vi.mocked(fetchActivity).mockResolvedValue({
		from: addDays(today, -90),
		to: today,
		timeZone: 'UTC',
		sources: [REVIEWS],
		cells: [
			{ day: today, workspace: 3, type: 'review', points: 21, raw: 21 },
			{ day: addDays(today, -1), workspace: 3, type: 'review', points: 60, raw: 60 },
			{ day: addDays(today, -2), workspace: 4, type: 'review', points: 5, raw: 5 }
		]
	});
	return today;
}

describe('ActivityHeatmap garden and flower stages', () => {
	it('renders 364 decorative tiles and one list item per day with activity or a stage', async () => {
		const today = studyDay([]).today();
		ctx.session.workspaces.set({ list: [WS], current: WS });
		vi.mocked(fetchActivity).mockResolvedValue({
			from: today,
			to: today,
			timeZone: 'UTC',
			sources: [REVIEWS],
			cells: [
				{ day: today, workspace: 3, type: 'review', points: 2, raw: 2 },
				{ day: addDays(today, -3), workspace: 3, type: 'review', points: 9, raw: 9 }
			]
		});
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(2));
		expect(document.querySelectorAll('.grid .cell')).toHaveLength(HEATMAP_DAYS);
		expect(document.querySelector('.grid .level-4')).not.toBeNull();
	});

	it("with a goal in the workspace scope, a day's list text and tooltip name its stage and progress", async () => {
		const today = withGoal();
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		// 61 goal days (60 back and today), each with a stage.
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(61));
		const items = within(list)
			.getAllByRole('listitem')
			.map((li) => li.textContent ?? '');
		expect(items.find((text) => text.startsWith(`${today}:`))).toContain('21 of 50 — Bud');
		expect(items.find((text) => text.startsWith(`${addDays(today, -1)}:`))).toContain('60 of 50 — In bloom');
		expect(items.find((text) => text.startsWith(`${addDays(today, -2)}:`))).toContain('0 of 50 — Nothing yet');
		const tile = document.querySelector(`.grid .cell[data-day="${today}"]`);
		expect(tile?.getAttribute('title')).toContain('21 of 50 — Bud');
	});

	it('in the all-workspaces scope no stage text appears', async () => {
		vi.mocked(loadActivityView).mockResolvedValueOnce({ scope: 'all', hidden: [] });
		withGoal();
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(3));
		expect(list.textContent).not.toMatch(/ of 50 — /);
	});

	it("today's tile carries the today marker and its text says today", async () => {
		const today = withGoal();
		render(ActivityHeatmap, { context: ctx.context });
		await waitFor(() => expect(document.querySelector('.grid .cell.today')).not.toBeNull());
		const tile = document.querySelector('.grid .cell.today');
		expect(tile?.getAttribute('data-day')).toBe(today);
		expect(tile?.getAttribute('title')).toMatch(/ · today$/);
		expect(document.querySelectorAll('.grid .cell.today')).toHaveLength(1);
	});

	it('stages come back after a workspace switch (#100 review)', async () => {
		const today = withGoal();
		const WS4 = { id: 4, language: 'ja', name: 'ja' } as never;
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(61));
		ctx.session.workspaces.set({ list: [WS, WS4], current: WS4 });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenLastCalledWith(expect.anything(), 4));
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(61));
		const items = within(list)
			.getAllByRole('listitem')
			.map((li) => li.textContent ?? '');
		expect(items.find((text) => text.startsWith(`${addDays(today, -2)}:`))).toContain('5 of 50 — ');
	});

	it('a failed goal load leaves the heatmap working without stages', async () => {
		const today = withGoal();
		vi.mocked(loadStudyHistory).mockRejectedValue(new Error('offline'));
		render(ActivityHeatmap, { context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Daily activity' });
		await waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(2));
		expect(within(list).getAllByRole('listitem')[1].textContent).toContain(`${today}: 21 points`);
		expect(list.textContent).not.toMatch(/ — Bud/);
	});
});

describe('ActivityHeatmap controls', () => {
	it('uses a switch for the workspace scope and remembers both states', async () => {
		const today = studyDay([]).today();
		ctx.session.workspaces.set({ list: [WS], current: WS });
		vi.mocked(fetchActivity).mockResolvedValue({
			from: today,
			to: today,
			timeZone: 'UTC',
			sources: [REVIEWS],
			cells: []
		});
		render(ActivityHeatmap, { context: ctx.context });
		const scope = (await screen.findByRole('switch', { name: 'All workspaces' })) as HTMLInputElement;
		expect(scope.checked).toBe(false);
		expect(screen.getByText('This workspace')).toBeTruthy();
		expect(screen.getByText('All workspaces')).toBeTruthy();
		await fireEvent.click(scope);
		await waitFor(() => expect(saveActivityView).toHaveBeenCalledWith({ scope: 'all', hidden: [] }));
		await waitFor(() => expect(scope.checked).toBe(true));
	});

	it('turns the switch on and disables it when no workspace exists', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		vi.mocked(fetchActivity).mockResolvedValue({ ...empty });
		render(ActivityHeatmap, { context: ctx.context });
		const scope = (await screen.findByRole('switch', { name: 'All workspaces' })) as HTMLInputElement;
		expect(scope.checked).toBe(true);
		expect(scope.disabled).toBe(true);
	});

	it('keeps the activity types as pressed toggle tabs', async () => {
		const today = studyDay([]).today();
		ctx.session.workspaces.set({ list: [WS], current: WS });
		vi.mocked(fetchActivity).mockResolvedValue({
			from: today,
			to: today,
			timeZone: 'UTC',
			sources: [REVIEWS],
			cells: [{ day: today, workspace: 3, type: 'review', points: 2, raw: 2 }]
		});
		render(ActivityHeatmap, { context: ctx.context });
		const tab = await screen.findByRole('button', { name: 'Flashcard reviews, 2 points' });
		expect(tab.getAttribute('aria-pressed')).toBe('true');
		// The library's toggle tabs (#487): one row that scrolls sideways, one tab stop.
		const bar = screen.getByRole('toolbar', { name: 'Activity types' });
		expect(bar.contains(tab)).toBe(true);
		expect(bar.classList.contains('scroll')).toBe(true);
		expect(tab.getAttribute('tabindex')).toBe('0');
		await fireEvent.click(tab);
		await waitFor(() => expect(saveActivityView).toHaveBeenCalledWith({ scope: 'workspace', hidden: ['review'] }));
		await waitFor(() => expect(tab.getAttribute('aria-pressed')).toBe('false'));
	});
});

/** Waits on real macrotasks while setInterval is faked (waitFor polls with setInterval). */
async function until(check: () => boolean): Promise<void> {
	for (let i = 0; i < 200 && !check(); i++) await new Promise((r) => setTimeout(r, 5));
	expect(check()).toBe(true);
}

describe('ActivityHeatmap across midnight (#100 review)', () => {
	it('moves today, the today marker and the window when the learner day turns while the tab is open', async () => {
		vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] });
		vi.setSystemTime(new Date('2026-11-15T14:58:30Z')); // 23:58:30 in Tokyo, the 15th
		vi.mocked(currentStudyDay).mockReturnValue(TOKYO);
		vi.mocked(fetchActivity).mockImplementation(async (from, to) => ({ ...empty, from, to }));
		ctx.session.workspaces.set({ list: [WS], current: WS });
		render(ActivityHeatmap, { context: ctx.context });
		await until(() => document.querySelector('.grid .cell.today') !== null);
		expect(document.querySelector('.grid .cell.today')?.getAttribute('data-day')).toBe('2026-11-15');
		expect(vi.mocked(fetchActivity).mock.calls[0]).toEqual([
			addDays('2026-11-15', -(HEATMAP_DAYS - 1)),
			'2026-11-15'
		]);
		// Two minutes later it is the 16th in Tokyo (the learner day turns at local midnight).
		vi.advanceTimersByTime(120_000);
		await until(() => document.querySelector('.grid .cell.today')?.getAttribute('data-day') === '2026-11-16');
		expect(vi.mocked(fetchActivity).mock.calls.at(-1)).toEqual([
			addDays('2026-11-16', -(HEATMAP_DAYS - 1)),
			'2026-11-16'
		]);
		expect(document.querySelectorAll('.grid .cell.today')).toHaveLength(1);
		expect(document.querySelector('.grid .cell[data-day="2026-11-15"]')?.getAttribute('title')).not.toMatch(
			/today$/
		);
	});

	it('the week layout follows the new day too', async () => {
		vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] });
		vi.setSystemTime(new Date('2026-11-15T23:59:00Z')); // Sunday the 15th, UTC
		vi.mocked(fetchActivity).mockImplementation(async (from, to) => ({ ...empty, from, to }));
		ctx.session.workspaces.set({ list: [WS], current: WS });
		render(ActivityHeatmap, { props: { layout: 'week' }, context: ctx.context });
		await until(() => document.querySelector('.week-days .today') !== null);
		expect(document.querySelector('.week-days .today')?.getAttribute('data-day')).toBe('2026-11-15');
		vi.advanceTimersByTime(60_000);
		// Monday the 16th starts a new week.
		await until(() => document.querySelector('.week-days .today')?.getAttribute('data-day') === '2026-11-16');
	});
});
