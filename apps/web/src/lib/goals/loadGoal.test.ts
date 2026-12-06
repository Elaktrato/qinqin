import { StudyDays } from '#lib/time/studyDays.ts';
import type { MockInstance } from 'vitest';
import { studyDay as studyDayOf } from '#lib/time/studyDay.ts';
/** One rule object, as the session's StudyDays caches it. */
const SHARED_DAY = studyDayOf([]);
import { newSession, studyContext, testContext, type TestContext } from '#lib/testing/context.ts';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('../api/stats', () => ({ fetchActivity: vi.fn() }));

import { fetchActivity, type ActivityResponse } from '../api/stats';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { loadGoalStatus } from './loadGoal';
import * as build from '#lib/testing/study.ts';

// The session's StudyDays (record 0009): its methods, faked on the class.
beforeEach(() => {
	vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => SHARED_DAY) as never);
});

let ctx: TestContext = studyContext();
beforeEach(() => {
	ctx = studyContext();
});

const NOW = Date.parse('2026-11-16T12:00:00Z');
const REVIEW = {
	type: 'review',
	feature: 'flashcards',
	unit: 'count' as const
};

function history(extra: Partial<StudyHistory>): StudyHistory {
	return build.history(extra);
}

function activity(cells: ActivityResponse['cells']): ActivityResponse {
	return { from: '', to: '', timeZone: 'UTC', sources: [REVIEW], cells };
}

const goalRow = (showStreak = true) => ({
	version: 1 as const,
	showStreak,
	history: [{ from: '2026-11-01', metric: 'activity:review' as const, target: 5 }]
});

beforeEach(() => {
	vi.mocked(fetchActivity).mockResolvedValue(
		activity([
			{ day: '2026-11-15', workspace: 3, type: 'review', points: 5, raw: 5 },
			{ day: '2026-11-16', workspace: 3, type: 'review', points: 2, raw: 2 },
			{ day: '2026-11-16', workspace: 4, type: 'review', points: 9, raw: 9 }
		])
	);
});
afterEach(() => vi.clearAllMocks());

describe('loadGoalStatus', () => {
	it('shares one load between concurrent calls', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: goalRow() }));
		const [a, b] = await Promise.all([
			loadGoalStatus(ctx.session, 3, { now: NOW }),
			loadGoalStatus(ctx.session, 3, { now: NOW })
		]);
		expect(a).toBe(b);
		expect(loadStudyHistory).toHaveBeenCalledTimes(1);
		expect(fetchActivity).toHaveBeenCalledTimes(1);
		// Settled: the next call loads again.
		await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(loadStudyHistory).toHaveBeenCalledTimes(2);
	});

	it('does not share a load between sessions (users)', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: goalRow() }));
		const first = loadGoalStatus(ctx.session, 3, { now: NOW });
		const other = testContext({ user: { id: 2 } });
		const second = loadGoalStatus(other.session, 3, { now: NOW });
		expect(second).not.toBe(first);
		await Promise.all([first, second]);
		expect(loadStudyHistory).toHaveBeenCalledTimes(2);
	});

	it('asks for a year with the streak, for the workspace, and computes today and the streak', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: goalRow() }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).toHaveBeenCalledWith('2025-11-16', '2026-11-16', 3);
		expect(view.today.status).toBe('open');
		expect(view.today.amount).toBe(2);
		expect(view.streak).toEqual({ current: 1, todayMet: false, capped: false });
		expect(view.sources).toEqual([REVIEW]);
		expect(view.newer).toBe(false);
		expect(view.activityError).toBeNull();
	});

	it("computes today's other goals in the row's order, skipping retired ones (#162)", async () => {
		const reviews = [build.review({ id: 'r1', ts: '2026-11-16T09:00:00Z', cardId: 'c1', workspaceId: 3 })];
		const row = {
			...goalRow(false),
			history: [{ from: '2026-11-01', metric: 'flashcards:new' as const, target: 5 }],
			others: [
				{ id: 'gone', history: [{ from: '2026-11-01', metric: 'flashcards:studyTime', target: 5 }, { from: '2026-11-10', metric: null, target: null }] },
				{ id: 'b', history: [{ from: '2026-11-02', metric: 'activity:review', target: 2 }] },
				{ id: 'c', history: [{ from: '2026-11-16', metric: 'flashcards:studyTime', target: 10 }] }
			]
		};
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: row, reviews }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		// A flashcards primary without a streak needs the activity only for the week's rings and the other goal of today.
		expect(fetchActivity).toHaveBeenCalledWith('2026-11-10', '2026-11-16', 3);
		expect(view.today).toMatchObject({ metric: 'flashcards:new', amount: 1, status: 'open' });
		expect(view.others.map((o) => [o.id, o.day.metric, o.day.status, o.day.amount])).toEqual([
			['b', 'activity:review', 'met', 2],
			['c', 'flashcards:studyTime', 'open', 0]
		]);
	});

	it('does not fetch the activity when no goal of today needs it', async () => {
		const row = {
			...goalRow(false),
			history: [{ from: '2026-11-01', metric: 'flashcards:new' as const, target: 5 }],
			others: [{ id: 'c', history: [{ from: '2026-11-16', metric: 'flashcards:studyTime', target: 10 }] }]
		};
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: row }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).not.toHaveBeenCalled();
		expect(view.others).toHaveLength(1);
	});

	it('asks only for the last seven days without the streak (#363: the week rings)', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: goalRow(false) }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).toHaveBeenCalledWith('2026-11-10', '2026-11-16', 3);
		expect(view.streak).toBeNull();
	});

	it('gives the main goal on each of the last seven days, today last (#363)', async () => {
		const reviews = [
			build.review({ id: 'r1', ts: '2026-11-14T09:00:00Z', cardId: 'c1', workspaceId: 3 }),
			build.review({ id: 'r2', ts: '2026-11-16T09:00:00Z', cardId: 'c2', workspaceId: 3 })
		];
		const row = { ...goalRow(false), history: [{ from: '2026-11-12', metric: 'flashcards:new' as const, target: 1 }] };
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: row, reviews }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(view.week.map((d) => [d.day, d.status])).toEqual([
			['2026-11-10', 'none'],
			['2026-11-11', 'none'],
			['2026-11-12', 'missed'],
			['2026-11-13', 'missed'],
			['2026-11-14', 'met'],
			['2026-11-15', 'missed'],
			['2026-11-16', 'met']
		]);
	});

	it('has no goal and no streak without a row', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({}));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(view.row).toBeNull();
		expect(view.today.status).toBe('none');
		expect(view.streak).toBeNull();
		expect(view.limitsNew).toBe(20);
	});

	it('reports a newer row as no goal', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: 'newer' }));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(view.newer).toBe(true);
		expect(view.row).toBeNull();
		expect(view.today.status).toBe('none');
	});

	it('is vacation on a vacation day of the workspace', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				goals: goalRow(),
				vacations: [
					{
						version: 1,
						id: 'V',
						start: '2026-11-16',
						end: null,
						scope: { workspaces: [3] },
						createdDay: '2026-11-10',
						createdAt: '2026-11-10T00:00:00Z'
					}
				]
			})
		);
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(view.today.status).toBe('vacation');
		expect(view.streak?.todayMet).toBe(true);
	});

	it('reads the effective workspace new-card limit', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ goals: goalRow(), limits: { workspace: { new: 7 }, decks: {} } })
		);
		expect((await loadGoalStatus(ctx.session, 3, { now: NOW })).limitsNew).toBe(7);
	});

	it('passes force to the history; an activity goal reports a failed activity request', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ goals: goalRow() }));
		vi.mocked(fetchActivity).mockRejectedValue(new Error('offline'));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW, force: true });
		expect(loadStudyHistory).toHaveBeenCalledWith(expect.anything(), 3, { force: true });
		expect(view.activityError).toBe('Could not load your activity.');
		expect(view.today.unavailable).toBe(true);
		expect(view.today.status).toBe('none');
	});

	const newCards = (from = '2026-11-01') => ({
		version: 1 as const,
		showStreak: true,
		history: [{ from, metric: 'flashcards:new' as const, target: 2 }]
	});
	const review = (n: number, ts: string, cardId: string) => ({
		id: `01JLOADGOAL${String(n).padStart(15, '0')}`,
		workspaceId: 3,
		device: 'web',
		ts,
		type: 'review' as const,
		payload: { cardId, mode: 'vocab' as const, grade: 3 as const }
	});

	it('a flashcards goal needs no activity request (works offline)', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				goals: newCards(),
				reviews: [
					review(1, '2026-11-15T10:00:00Z', 'a'),
					review(2, '2026-11-15T10:01:00Z', 'b'),
					review(3, '2026-11-16T10:00:00Z', 'c')
				]
			})
		);
		vi.mocked(fetchActivity).mockRejectedValue(new Error('offline'));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).not.toHaveBeenCalled();
		expect(view.activityError).toBeNull();
		expect([view.today.status, view.today.amount]).toEqual(['open', 1]);
		expect(view.streak).toEqual({ current: 1, todayMet: false, capped: false });
	});

	it('asks for activity when an activity goal is in effect inside the window', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				goals: {
					version: 1,
					showStreak: true,
					history: [
						{ from: '2026-11-01', metric: 'activity:review', target: 5 },
						{ from: '2026-11-10', metric: 'flashcards:new', target: 2 }
					]
				}
			})
		);
		vi.mocked(fetchActivity).mockRejectedValue(new Error('offline'));
		const view = await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).toHaveBeenCalledWith('2025-11-16', '2026-11-16', 3);
		// Today's flashcards goal is still computed; the activity request failed.
		expect(view.today.status).toBe('open');
		expect(view.today.unavailable).toBe(false);
		expect(view.activityError).toBe('Could not load your activity.');
	});

	it('skips activity when the activity goal ended before the window', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({
				goals: {
					version: 1,
					showStreak: false,
					history: [
						{ from: '2026-11-01', metric: 'activity:review', target: 5 },
						{ from: '2026-11-10', metric: 'flashcards:new', target: 2 }
					]
				}
			})
		);
		await loadGoalStatus(ctx.session, 3, { now: NOW });
		expect(fetchActivity).not.toHaveBeenCalled();
	});
});
