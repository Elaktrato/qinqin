import { describe, expect, it } from 'vitest';
import rules from '../../../../../docs/contracts/classes/rules.json';
import type { Assignment, AssignmentKind } from '#lib/api/classes.ts';
import {
	KINDS,
	LIMITS,
	assignmentHref,
	displayTitle,
	dueState,
	sortMine,
	today,
	validDueDate,
	validTarget
} from './assignments';

describe('class assignments (contract classes/rules.json)', () => {
	it('has the contract limits and kinds', () => {
		expect(LIMITS).toEqual(rules.limits);
		expect(KINDS).toEqual(rules.kinds);
	});
	it.each(rules.targets)('$kind $target valid=$valid', (c) => {
		expect(validTarget(c.kind, c.target)).toBe(c.valid);
	});
	it.each(rules.dueDates)('due date $value valid=$valid', (c) => {
		expect(validDueDate(c.value)).toBe(c.valid);
	});
	it.each(rules.hrefs)('$kind opens $href', (c) => {
		expect(assignmentHref(c.kind as AssignmentKind, c.target)).toBe(c.href);
	});
	it('orders Assigned to me', () => {
		const input = rules.mineOrder.input as Pick<Assignment, 'id' | 'dueDate' | 'done'>[];
		expect(sortMine(input).map((a) => a.id)).toEqual(rules.mineOrder.expect);
	});
});

describe('display helpers', () => {
	it('picks the unit title in the interface language', () => {
		expect(displayTitle({ title: 'Hello', titles: { en: 'Hello', de: 'Hallo' } }, 'de')).toBe('Hallo');
		expect(displayTitle({ title: 'Hello', titles: { en: 'Hello' } }, 'ja')).toBe('Hello');
		expect(displayTitle({ title: 'Animals', titles: null }, 'de')).toBe('Animals');
	});
	it('marks overdue and due today only while not done', () => {
		expect(dueState({ dueDate: '2026-12-01', done: null }, '2026-12-03')).toBe('overdue');
		expect(dueState({ dueDate: '2026-12-03', done: null }, '2026-12-03')).toBe('today');
		expect(dueState({ dueDate: '2026-12-01', done: 'marked' }, '2026-12-03')).toBeNull();
		expect(dueState({ dueDate: null, done: null }, '2026-12-03')).toBeNull();
		expect(today(new Date(2026, 0, 5, 23, 0))).toBe('2026-01-05');
	});
});

describe('Assigned to me in two sections (#364 part 2, Assigned board)', () => {
	it('splits what is still to do (in Assigned order) from what is done', async () => {
		const { splitDone } = await import('./assignments');
		const a = (id: number, dueDate: string | null, done: 'marked' | 'auto' | null) => ({ id, dueDate, done });
		const out = splitDone([
			a(1, null, 'marked'),
			a(2, '2026-12-09', null),
			a(3, '2026-12-07', null),
			a(4, '2026-12-01', 'auto')
		]);
		expect(out.todo.map((x) => x.id)).toEqual([3, 2]);
		expect(out.done.map((x) => x.id)).toEqual([4, 1]);
	});
});
