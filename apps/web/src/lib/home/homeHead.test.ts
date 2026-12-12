// Home's head (#358, Main board): the streak numbers, the 28-day strip, today's minutes and the stage summary.
import { describe, expect, it } from 'vitest';
import { studyDay } from '#lib/time/studyDay.ts';
import * as build from '#lib/testing/study.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import {
	FULL_DAY_ITEMS,
	minutesByDay,
	stageTotals,
	streakStats,
	stripDays,
	studyAreas,
	studyDayCounts
} from './homeHead';

const UTC = studyDay([]);
const now = Date.parse('2026-01-28T12:00:00Z');

function rev(n: number, ts: string, durationMs?: number) {
	return build.review({
		id: build.eventId(n),
		cardId: `c${n}`,
		ts,
		grade: 3,
		meta: durationMs === undefined ? undefined : { durationMs }
	});
}

function drill(n: number, ts: string): DrillAnswer {
	return {
		id: `d${n}`,
		workspaceId: 1,
		ts,
		at: Date.parse(ts),
		drill: 'tone-pairs',
		item: `i${n}`,
		mode: 'listen',
		grade: 3
	};
}

function run(n: number, ts: string): GrammarRun {
	return {
		id: `g${n}`,
		workspaceId: 1,
		ts,
		at: Date.parse(ts),
		point: 'p',
		packId: 'p',
		lessonId: 'l',
		mode: 'lesson',
		score: 5,
		total: 5
	};
}

describe('studyDayCounts', () => {
	it('counts valid reviews, drill answers, lesson runs, course steps and practice per learner day', () => {
		const counts = studyDayCounts(
			{
				reviews: [rev(1, '2026-01-27T10:00:00Z'), rev(2, '2026-01-28T10:00:00Z'), { ...rev(3, 'not a time') }],
				drillAnswers: [drill(1, '2026-01-28T11:00:00Z')],
				grammarRuns: [run(1, '2026-01-26T09:00:00Z')],
				courseSteps: [{ at: Date.parse('2026-01-26T10:00:00Z') }],
				practice: []
			},
			UTC.dayOf
		);
		expect(Object.fromEntries(counts)).toEqual({ '2026-01-26': 2, '2026-01-27': 1, '2026-01-28': 2 });
	});
});

describe('streakStats', () => {
	it('is the shared streak (current and best) with the last studied day', () => {
		const items = {
			reviews: [
				rev(1, '2026-01-20T10:00:00Z'),
				rev(2, '2026-01-21T10:00:00Z'),
				rev(3, '2026-01-22T10:00:00Z'),
				rev(4, '2026-01-27T10:00:00Z')
			],
			drillAnswers: [drill(1, '2026-01-28T08:00:00Z')]
		};
		expect(streakStats(items, now, UTC, [])).toEqual({
			current: 2,
			best: 3,
			lastStudied: '2026-01-28',
			todayDone: true
		});
	});

	it('nothing studied: no last day', () => {
		expect(streakStats({ reviews: [] }, now, UTC, [])).toEqual({
			current: 0,
			best: 0,
			lastStudied: null,
			todayDone: false
		});
	});

	it('ignores days after today (a clock set ahead)', () => {
		const s = streakStats(
			{ reviews: [rev(1, '2026-01-27T10:00:00Z'), rev(2, '2026-02-03T10:00:00Z')] },
			now,
			UTC,
			[]
		);
		expect(s.lastStudied).toBe('2026-01-27');
	});
});

describe('stripDays', () => {
	it('the last 28 learner days, oldest first, today last; strength by the day’s items; vacation marked', () => {
		const counts = new Map([
			['2026-01-01', 3],
			['2026-01-27', FULL_DAY_ITEMS * 2],
			['2026-01-26', FULL_DAY_ITEMS / 2]
		]);
		const days = stripDays(counts, '2026-01-28', [{ start: '2026-01-10', end: '2026-01-11' }]);
		expect(days).toHaveLength(28);
		expect(days[0].day).toBe('2026-01-01');
		expect(days[0].strength).toBeCloseTo(3 / FULL_DAY_ITEMS);
		expect(days[27]).toMatchObject({ day: '2026-01-28', today: true, strength: 0, count: 0 });
		expect(days[26]).toMatchObject({ day: '2026-01-27', strength: 1 });
		expect(days[25].strength).toBeCloseTo(0.5);
		expect(days.filter((d) => d.vacation).map((d) => d.day)).toEqual(['2026-01-10', '2026-01-11']);
		expect(days.filter((d) => d.today)).toHaveLength(1);
	});

	it('a studied day has some strength however little it held', () => {
		const days = stripDays(new Map([['2026-01-27', 1]]), '2026-01-28', []);
		expect(days[26].strength).toBeGreaterThan(0);
	});
});

describe('minutesByDay', () => {
	it('the flashcard answer time of each strip day (each answer capped at a minute, goals/amounts), in whole minutes', () => {
		const reviews = [
			rev(1, '2026-01-28T10:00:00Z', 60_000),
			rev(2, '2026-01-28T10:05:00Z', 90_000),
			rev(3, '2026-01-27T10:00:00Z', 600_000)
		];
		const minutes = minutesByDay(reviews, UTC.dayOf, ['2026-01-26', '2026-01-27', '2026-01-28']);
		expect(minutes).toEqual({ '2026-01-26': 0, '2026-01-27': 1, '2026-01-28': 2 });
		expect(minutesByDay([], UTC.dayOf, ['2026-01-28'])).toEqual({ '2026-01-28': 0 });
	});

	it('survives being kept on the device as JSON (#485)', () => {
		const minutes = minutesByDay([rev(1, '2026-01-28T10:00:00Z', 120_000)], UTC.dayOf, [
			'2026-01-27',
			'2026-01-28'
		]);
		expect(JSON.parse(JSON.stringify(minutes))).toEqual(minutes);
	});
});

describe('studyAreas', () => {
	const NEW = null;
	const LEARNING = { state: 1, stability: 1 };
	const YOUNG = { state: 2, stability: 5 };
	const MATURE = { state: 2, stability: 30 };
	const MASTERED = { state: 2, stability: 200 };

	it('groups cards into Flashcards and Listening, drill items and grammar points, by the shared stage rule', () => {
		const cards = [
			build.card({ id: 'a', kind: 'vocab' }),
			build.card({ id: 'b', kind: 'sentence' }),
			build.card({ id: 'c', kind: 'listening' }),
			build.card({ id: 'd', kind: 'dictation' })
		];
		const schedules: Record<string, { state: number; stability: number } | null> = {
			a: MATURE,
			b: NEW,
			c: YOUNG,
			d: MASTERED
		};
		const areas = studyAreas({
			cards,
			schedule: (card) => schedules[card.id] ?? null,
			drills: [LEARNING, LEARNING, MATURE],
			grammar: [YOUNG]
		});
		expect(areas.map((a) => a.area)).toEqual(['flashcards', 'drills', 'grammar', 'listening']);
		expect(areas[0].counts).toEqual({ new: 1, learning: 0, young: 0, mature: 1, mastered: 0 });
		expect(areas[0].total).toBe(2);
		expect(areas[1].counts).toEqual({ new: 0, learning: 2, young: 0, mature: 1, mastered: 0 });
		expect(areas[3].counts).toEqual({ new: 0, learning: 0, young: 1, mature: 0, mastered: 1 });
		expect(stageTotals(areas)).toEqual({ new: 1, learning: 2, young: 2, mature: 2, mastered: 1 });
	});

	it('leaves out an area with nothing in it', () => {
		const areas = studyAreas({
			cards: [build.card({ id: 'a', kind: 'vocab' })],
			schedule: () => null,
			drills: [],
			grammar: []
		});
		expect(areas.map((a) => a.area)).toEqual(['flashcards']);
		expect(stageTotals([])).toEqual({ new: 0, learning: 0, young: 0, mature: 0, mastered: 0 });
	});
});
