import { describe, expect, it } from 'vitest';
import { loadWeekShape, saveWeekShape, type ShapeStorage } from './weekShape.ts';

function memory(): ShapeStorage & { data: Map<string, string> } {
	const data = new Map<string, string>();
	return { data, getItem: (k) => data.get(k) ?? null, setItem: (k, v) => void data.set(k, v) };
}

describe('weekShape', () => {
	it('is a bar until the pie is chosen, and remembers the choice', () => {
		const storage = memory();
		expect(loadWeekShape(storage)).toBe('bar');
		saveWeekShape(storage, 'pie');
		expect(loadWeekShape(storage)).toBe('pie');
		saveWeekShape(storage, 'bar');
		expect(loadWeekShape(storage)).toBe('bar');
	});

	it('falls back to the bar on an unknown value, no storage or a storage that throws', () => {
		const storage = memory();
		storage.data.set('qinqin.stats.weekShape', 'donut');
		expect(loadWeekShape(storage)).toBe('bar');
		expect(loadWeekShape(null)).toBe('bar');
		const broken: ShapeStorage = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			}
		};
		expect(loadWeekShape(broken)).toBe('bar');
		expect(() => saveWeekShape(broken, 'pie')).not.toThrow();
	});
});
