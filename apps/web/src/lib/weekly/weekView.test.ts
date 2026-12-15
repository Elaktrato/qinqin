import { describe, expect, it } from 'vitest';
import type { CountRow, WeekSummary } from './summary';
import { timeChange, totalTime } from './weekView';

const row = (
	key: CountRow['key'],
	value: number | null,
	previous: number | null,
	unit: CountRow['unit'] = 'seconds'
): CountRow => ({ key, value, previous, unit });
const summary = (
	rows: CountRow[],
	extra: Partial<WeekSummary> = {}
): Pick<WeekSummary, 'rows' | 'inProgress' | 'nothingToCompare'> => ({
	rows,
	inProgress: true,
	nothingToCompare: false,
	...extra
});

describe('totalTime', () => {
	it('adds flashcard study time and reading', () => {
		expect(
			totalTime(summary([row('reviews', 4, 2, 'count'), row('studyTime', 600, 300), row('reading', 1200, 0)]))
		).toEqual({ value: 1800, previous: 300 });
	});
	it('is the flashcard time alone without a reading row', () => {
		expect(totalTime(summary([row('studyTime', 600, 300)]))).toEqual({ value: 600, previous: 300 });
	});
	it('is unknown while the reading time is (offline)', () => {
		expect(totalTime(summary([row('studyTime', 600, 300), row('reading', null, null)]))).toEqual({
			value: null,
			previous: null
		});
	});
});

describe('timeChange', () => {
	it('says the difference in whole minutes and its direction', () => {
		const s = summary([row('studyTime', 3 * 3600 + 52 * 60, 0), row('reading', 0, 3 * 3600 + 14 * 60)]);
		expect(timeChange(s)).toMatchObject({ direction: 'up' });
		expect(timeChange(s)?.text).toContain('38');
	});
	it('is null with nothing to compare or offline', () => {
		expect(timeChange(summary([row('studyTime', 60, 0)], { nothingToCompare: true }))).toBeNull();
		expect(timeChange(summary([row('studyTime', null, null)]))).toBeNull();
	});
	it('same and down', () => {
		expect(timeChange(summary([row('studyTime', 600, 630)]))?.direction).toBe('same');
		expect(timeChange(summary([row('studyTime', 600, 1200)]))?.direction).toBe('down');
	});
});
