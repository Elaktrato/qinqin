import { describe, expect, it } from 'vitest';
import rules from '../../../../../docs/contracts/classes/rules.json';
import type { Assignment, AssignmentKind } from '#lib/api/classes.ts';
import { KINDS, LIMITS, assignmentHref, displayTitle, dueState, sortMine, today, validDueDate, validTarget } from './assignments';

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
