// The study plan's one read (#226): what loadStudyPlan gathers for progress.ts and pace.ts, and when it gives up.

import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/schemes.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/schemes.ts')>()),
	getSchemes: vi.fn(),
	getSchemeEntries: vi.fn()
}));
vi.mock('#lib/api/courses.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/courses.ts')>()),
	courses: vi.fn(),
	course: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import { course, courses } from '#lib/api/courses.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import { testCourse } from '#lib/features/courses/testing/course.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { loadStudyPlan } from './load';
import { parseStudyPlanRow, type StudyPlanRow } from './row';

const NOW = Date.parse('2026-12-10T12:00:00Z');
const WS = { id: 1, language: 'zh' };
const ON = [{ id: 'courses', enabled: true }];
const OFF = [
	{ id: 'courses', enabled: false },
	{ id: 'flashcards', enabled: false }
];
const info = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	language: 'zh',
	license: 'CC-BY-4.0',
	attribution: 'tests',
	notice: '',
	title: { en: 'Test course' },
	kind: 'base' as const,
	about: {},
	mark: ''
};

const scheme: Scheme = {
	id: 7,
	name: 'Test levels',
	unit: 'word',
	language: 'zh',
	packId: 'lv',
	levels: [
		{ id: 72, name: 'Level 2', ord: 2 },
		{ id: 71, name: 'Level 1', ord: 1 }
	] as Scheme['levels']
};
const members: Record<string, number[]> = { 'Level 1': [101, 102], 'Level 2': [104] };

function target(over: Record<string, unknown> = {}): StudyPlanRow {
	return parseStudyPlanRow({
		version: 1,
		scheme: 'lv',
		level: 1,
		date: '2027-01-31',
		setOn: '2026-12-01',
		...over
	}) as StudyPlanRow;
}

function courseEvent(n: number, ts: string, payload: Record<string, unknown>): StudyEvent {
	return {
		id: build.eventId(n),
		workspaceId: 1,
		device: 'web',
		ts,
		type: 'course',
		payload: { course: 'zh-test', ...payload }
	} as StudyEvent;
}

let ctx: TestContext;
beforeEach(() => {
	vi.clearAllMocks();
	ctx = testContext();
	vi.mocked(getSchemes).mockResolvedValue([scheme]);
	vi.mocked(getSchemeEntries).mockImplementation(async (_id, level) =>
		(members[level ?? ''] ?? []).map((id) => ({ id, kind: 'word' }) as EntryBase)
	);
	vi.mocked(courses).mockResolvedValue([info]);
	vi.mocked(course).mockResolvedValue(testCourse());
});

describe('loadStudyPlan', () => {
	it('answers none without a target and newer for a newer row, reading nothing else', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history());
		expect(await loadStudyPlan(ctx.session, WS, ON, NOW)).toEqual({ kind: 'none' });
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: 'newer' }));
		expect(await loadStudyPlan(ctx.session, WS, ON, NOW)).toEqual({ kind: 'newer' });
		expect(getSchemes).not.toHaveBeenCalled();
	});

	it('answers unavailable for a list that is not installed for the language, or a level it lacks', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: target({ scheme: 'other' }) }));
		expect((await loadStudyPlan(ctx.session, WS, ON, NOW)).kind).toBe('unavailable');
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: target({ level: 9 }) }));
		expect((await loadStudyPlan(ctx.session, WS, ON, NOW)).kind).toBe('unavailable');
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: target() }));
		expect((await loadStudyPlan(ctx.session, { id: 1, language: 'ja' }, ON, NOW)).kind).toBe('unavailable');
	});

	it('counts the words up to the level, the course units and grammar, the goal and the limit', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				studyPlan: target(),
				cards: [build.card({ id: 'c101', entryId: 101 }), build.card({ id: 'c104', entryId: 104 })],
				reviews: [
					build.review({ cardId: 'c101', ts: '2026-12-09T08:00:00Z' }),
					build.review({ cardId: 'c104', ts: '2026-12-09T09:00:00Z' }),
					build.review({ cardId: 'c101', ts: '2026-12-09T10:00:00Z', workspaceId: 2 })
				],
				courseEvents: [
					courseEvent(1, '2026-12-09T08:00:00Z', {
						kind: 'lesson-finished',
						unit: 'sounds',
						lesson: 'listening',
						score: 1,
						total: 1,
						words: []
					}),
					courseEvent(2, '2026-12-10T08:00:00Z', {
						kind: 'unit-test',
						unit: 'study',
						score: 5,
						total: 5,
						passed: true,
						early: false
					})
				],
				goals: {
					version: 1,
					showStreak: true,
					history: [{ from: '2026-12-01', metric: 'activity:review', target: 50 }]
				},
				limits: { workspace: { new: 5 }, decks: {} }
			})
		);
		const view = await loadStudyPlan(ctx.session, WS, ON, NOW);
		if (view.kind !== 'ready') throw new Error(view.kind);
		expect(view.target.levelName).toBe('Level 1');
		// Only Level 1 was read: the target is Level 1.
		expect(vi.mocked(getSchemeEntries).mock.calls).toEqual([[7, 'Level 1', 'word']]);
		expect(view.progress).toEqual({
			position: 1,
			words: { total: 2, remaining: 1, byDay: { '2026-12-09': 1 } },
			grammar: { total: 1, remaining: 1, byDay: {} },
			// hello and study: the start unit has only a listening lesson and no words, so it is not counted (#488).
			units: { total: 2, remaining: 1, byDay: { '2026-12-10': 1 } },
			reviews: { byDay: { '2026-12-09': 2 } }
		});
		expect(view.pace.daysLeft).toBe(53);
		expect(view.course?.id).toBe('zh-test');
		expect(view.goal).toEqual({ metric: 'activity:review', target: 50 });
		expect(view.limitNew).toBe(5);
		expect(view.flashcards).toBe(true);
	});

	it('leaves the course out while Courses is off', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ studyPlan: target({ level: 2 }) }));
		const view = await loadStudyPlan(ctx.session, WS, OFF, NOW);
		if (view.kind !== 'ready') throw new Error(view.kind);
		expect(view.progress.grammar).toBeNull();
		expect(view.progress.units).toBeNull();
		expect(view.progress.words.total).toBe(3);
		expect(view.course).toBeNull();
		expect(view.flashcards).toBe(false);
		expect(courses).not.toHaveBeenCalled();
	});
});
