import { describe, expect, it } from 'vitest';
import { parseGoalsRow, type GoalsRow } from '#lib/goals/goals.ts';
import type { MetricOption } from '#lib/goals/goalText.ts';
import {
	formFrom,
	limitHint,
	newGoalId,
	optionsFor,
	planForm,
	planOther,
	planOtherAction,
	validateForm
} from './goalEdit';

const OPTIONS: MetricOption[] = [
	{ metric: 'activity:review', label: 'Flashcard reviews', unit: 'count' },
	{ metric: 'flashcards:new', label: 'New cards', unit: 'count' },
	{ metric: 'flashcards:studyTime', label: 'Study time (cards and course lessons)', unit: 'minutes' },
	{ metric: 'activity:read', label: 'Reading', unit: 'minutes' }
];

const ROW: GoalsRow = {
	version: 1,
	showStreak: false,
	history: [
		{ from: '2026-11-01', metric: 'activity:review', target: 50 },
		{ from: '2026-11-20', metric: null, target: null }
	]
};

describe('formFrom', () => {
	it('reads the goal in effect today and the streak switch', () => {
		expect(formFrom(ROW, '2026-11-16')).toEqual({ metric: 'activity:review', target: '50', showStreak: false });
		expect(formFrom(ROW, '2026-11-21')).toEqual({ metric: '', target: '', showStreak: false });
		expect(formFrom(null, '2026-11-16')).toEqual({ metric: '', target: '', showStreak: true });
	});
});

describe('validateForm', () => {
	it('an empty metric is no goal', () => {
		expect(validateForm({ metric: '', target: 'x', showStreak: true }, OPTIONS)).toEqual({ edit: null });
	});

	it('accepts whole numbers in range', () => {
		expect(validateForm({ metric: 'activity:review', target: ' 9999 ', showStreak: true }, OPTIONS)).toEqual({
			edit: { metric: 'activity:review', target: 9999 }
		});
		expect(validateForm({ metric: 'activity:read', target: '1440', showStreak: true }, OPTIONS)).toEqual({
			edit: { metric: 'activity:read', target: 1440 }
		});
	});

	it('words the range error per unit', () => {
		for (const target of ['0', '1441', '1.5', '', 'ten', '-3']) {
			expect(validateForm({ metric: 'flashcards:studyTime', target, showStreak: true }, OPTIONS)).toEqual({
				error: 'Enter a whole number of minutes from 1 to 1440'
			});
		}
		for (const target of ['0', '10000', '2.5', '']) {
			expect(validateForm({ metric: 'flashcards:new', target, showStreak: true }, OPTIONS)).toEqual({
				error: 'Enter a whole number from 1 to 9999'
			});
		}
		expect(validateForm({ metric: 'activity:read', target: '1441', showStreak: true }, OPTIONS)).toEqual({
			error: 'Enter a whole number of minutes from 1 to 1440'
		});
	});

	it('refuses a metric that is not offered', () => {
		expect(validateForm({ metric: 'activity:quiz', target: '5', showStreak: true }, OPTIONS)).toEqual({
			error: 'Choose what to count'
		});
	});
});

describe('limitHint', () => {
	it('warns only for new cards above a finite limit', () => {
		const s = (metric: '' | 'flashcards:new' | 'activity:review', target: string) => ({
			metric,
			target,
			showStreak: true
		});
		expect(limitHint(s('flashcards:new', '30'), 20)).toBe(
			'Your daily new-card limit is 20; raise it to reach this goal'
		);
		expect(limitHint(s('flashcards:new', '20'), 20)).toBeNull();
		expect(limitHint(s('flashcards:new', '30'), null)).toBeNull();
		expect(limitHint(s('activity:review', '300'), 20)).toBeNull();
		expect(limitHint(s('flashcards:new', 'x'), 20)).toBeNull();
		expect(limitHint(s('', ''), 20)).toBeNull();
	});
});

describe('planForm', () => {
	const today = '2026-11-16';
	it('writes nothing without a change', () => {
		expect(planForm(ROW, formFrom(ROW, today), OPTIONS, today)).toEqual({ row: null });
		expect(planForm(null, formFrom(null, today), OPTIONS, today)).toEqual({ row: null });
	});

	it('the streak switch alone changes only showStreak', () => {
		expect(planForm(ROW, { ...formFrom(ROW, today), showStreak: true }, OPTIONS, today)).toEqual({
			row: { ...ROW, showStreak: true }
		});
	});

	it('a new target and the switch are one write', () => {
		expect(planForm(ROW, { metric: 'activity:review', target: '60', showStreak: true }, OPTIONS, today)).toEqual({
			row: {
				version: 1,
				showStreak: true,
				history: [
					{ from: '2026-11-01', metric: 'activity:review', target: 50 },
					{ from: today, metric: 'activity:review', target: 60 },
					{ from: '2026-11-20', metric: null, target: null }
				]
			}
		});
	});

	it('keeps entries it does not understand, once, through a goal and streak change', () => {
		const row = parseGoalsRow({
			version: 1,
			showStreak: true,
			history: [
				{ from: '2026-11-01', metric: 'activity:review', target: 50 },
				{ from: '2026-11-02', metric: 'weekly:x', target: 1 }
			]
		}) as GoalsRow;
		const plan = planForm(row, { metric: 'activity:review', target: '60', showStreak: false }, OPTIONS, today);
		expect(plan).toEqual({
			row: {
				version: 1,
				showStreak: false,
				history: [
					{ from: '2026-11-01', metric: 'activity:review', target: 50 },
					{ from: today, metric: 'activity:review', target: 60 },
					{ from: '2026-11-02', metric: 'weekly:x', target: 1 }
				]
			}
		});
	});

	it('passes the validation error on', () => {
		expect(planForm(null, { metric: 'flashcards:new', target: '0', showStreak: true }, OPTIONS, today)).toEqual({
			error: 'Enter a whole number from 1 to 9999'
		});
	});
});

describe('the other goals (#162)', () => {
	const today = '2026-11-30';
	const MULTI: GoalsRow = {
		version: 1,
		showStreak: true,
		history: [{ from: '2026-11-01', metric: 'activity:review', target: 50 }],
		others: [{ id: 'b', history: [{ from: '2026-11-20', metric: 'flashcards:new', target: 10 }] }]
	};

	it('removing the main goal promotes the first other goal and says which', () => {
		const plan = planForm(MULTI, { metric: '', target: '', showStreak: true }, OPTIONS, today);
		expect(plan).toMatchObject({ promoted: { metric: 'flashcards:new', target: 10 } });
		expect((plan as { row: GoalsRow }).row.history.at(-1)).toEqual({
			from: today,
			metric: 'flashcards:new',
			target: 10
		});
	});

	it('refuses a main goal another goal already counts', () => {
		expect(planForm(MULTI, { metric: 'flashcards:new', target: '5', showStreak: true }, OPTIONS, today)).toEqual({
			error: 'Another goal already counts this; choose something else.'
		});
	});

	it('offers each form only the metrics no other goal of today counts, its own included', () => {
		const metrics = (own: string | null, metric: '' | 'flashcards:new' | 'activity:review') =>
			optionsFor(OPTIONS, MULTI, today, own, metric).map((o) => o.metric);
		expect(metrics('primary', 'activity:review')).toEqual([
			'activity:review',
			'flashcards:studyTime',
			'activity:read'
		]);
		expect(metrics('b', 'flashcards:new')).toEqual(['flashcards:new', 'flashcards:studyTime', 'activity:read']);
		expect(metrics(null, '')).toEqual(['flashcards:studyTime', 'activity:read']);
	});

	it('keeps a metric that is no longer a source selectable, in words', () => {
		const list = optionsFor(OPTIONS, MULTI, today, 'x', 'activity:pomodoro');
		expect(list.at(-1)).toEqual({
			metric: 'activity:pomodoro',
			label: 'pomodoro (no longer counted)',
			unit: 'count'
		});
	});

	it('adds, edits, removes and promotes another goal', () => {
		const added = planOther(MULTI, { metric: 'activity:read', target: '20' }, OPTIONS, today, null, 'c');
		expect((added as { row: GoalsRow }).row.others).toEqual([
			...(MULTI.others as unknown[]),
			{ id: 'c', history: [{ from: today, metric: 'activity:read', target: 20 }] }
		]);
		expect(planOther(MULTI, { metric: '', target: '' }, OPTIONS, today, null, 'c')).toEqual({
			error: 'Choose what to count'
		});
		expect(planOther(MULTI, { metric: 'flashcards:new', target: '10' }, OPTIONS, today, 'b', 'x')).toEqual({
			row: null
		});
		expect(planOther(MULTI, { metric: 'flashcards:new', target: '10' }, OPTIONS, today, 'gone', 'x')).toEqual({
			error: 'This goal was changed elsewhere; check your goals again.'
		});
		expect(planOtherAction(MULTI, { remove: 'b' }, today)).toHaveProperty('row.others.0.history.1', {
			from: today,
			metric: null,
			target: null
		});
		expect(planOtherAction(MULTI, { makePrimary: 'b' }, today)).toHaveProperty('row.history.1', {
			from: today,
			metric: 'flashcards:new',
			target: 10
		});
	});

	it('refuses a sixth goal', () => {
		const full: GoalsRow = {
			...MULTI,
			others: ['b', 'c', 'd', 'e'].map((id, i) => ({
				id,
				history: [
					{
						from: '2026-11-20',
						metric: ['flashcards:new', 'flashcards:studyTime', 'activity:read', 'activity:journal'][i],
						target: 1
					}
				]
			}))
		};
		expect(
			planOther(
				full,
				{ metric: 'activity:quiz', target: '1' },
				[...OPTIONS, { metric: 'activity:quiz', label: 'Quiz', unit: 'count' }],
				today,
				null,
				'f'
			)
		).toEqual({
			error: 'You have 5 goals, the most a workspace can have.'
		});
	});

	it('makes random slot ids', () => {
		const a = newGoalId();
		expect(a).toMatch(/^[0-9a-z]{8}$/);
		expect(newGoalId()).not.toBe(a);
	});
});
