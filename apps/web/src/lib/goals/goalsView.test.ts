import { describe, expect, it } from 'vitest';
import { defaultTarget, goalStep, stepped, weekMet } from './goalsView';
import type { GoalDay } from './progress';

const day = (status: GoalDay['status'], extra: Partial<GoalDay> = {}): GoalDay => ({
	day: '2026-11-16',
	status,
	metric: status === 'none' ? null : 'flashcards:new',
	target: status === 'none' ? null : 10,
	amount: 0,
	fraction: 0,
	unavailable: false,
	...extra
});

describe('goalStep', () => {
	it('steps reviews by 10, new cards and minutes by 5, any other count by 1', () => {
		expect(goalStep('activity:review', 'count')).toBe(10);
		expect(goalStep('flashcards:new', 'count')).toBe(5);
		expect(goalStep('flashcards:studyTime', 'minutes')).toBe(5);
		expect(goalStep('activity:read', 'minutes')).toBe(5);
		expect(goalStep('activity:journal', 'count')).toBe(1);
		expect(goalStep('activity:course', 'count')).toBe(1);
	});
});

describe('stepped', () => {
	it('moves to the next multiple of the step, within 1 and max', () => {
		expect(stepped(50, 10, 1, 9999)).toBe(60);
		expect(stepped(53, 10, 1, 9999)).toBe(60);
		expect(stepped(53, 10, -1, 9999)).toBe(50);
		expect(stepped(50, 10, -1, 9999)).toBe(40);
		expect(stepped(10, 10, -1, 9999)).toBe(1);
		expect(stepped(1, 10, -1, 9999)).toBe(1);
		expect(stepped(1, 10, 1, 9999)).toBe(10);
		expect(stepped(1438, 5, 1, 1440)).toBe(1440);
	});
});

describe('weekMet', () => {
	it('counts met days of the days with a goal, vacation and unavailable days left out', () => {
		const week = [
			day('none'),
			day('met'),
			day('missed'),
			day('vacation'),
			day('met'),
			day('missed', { unavailable: true }),
			day('open')
		];
		expect(weekMet(week)).toEqual({ met: 2, of: 4 });
	});

	it('is null without a goal on any day', () => {
		expect(weekMet([day('none'), day('vacation')])).toBeNull();
	});
});

describe('defaultTarget', () => {
	it('starts reviews at 50, new cards at 10, minutes at 20 and any other count at 1', () => {
		expect(defaultTarget('activity:review', 'count')).toBe(50);
		expect(defaultTarget('flashcards:new', 'count')).toBe(10);
		expect(defaultTarget('flashcards:studyTime', 'minutes')).toBe(20);
		expect(defaultTarget('activity:read', 'minutes')).toBe(20);
		expect(defaultTarget('activity:journal', 'count')).toBe(1);
		expect(defaultTarget('', 'count')).toBe(1);
	});
});
