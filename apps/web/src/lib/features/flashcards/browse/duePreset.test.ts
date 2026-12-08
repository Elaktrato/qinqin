// The due choice of the card filters (#360 CardFilters board): Any, Overdue, Today, This week as day ranges of the
// query's `due` (whole learner days from today), and any other range as Custom.
import { describe, expect, it } from 'vitest';
import { DUE_PRESETS, dueOfPreset, duePreset } from './query';

describe('due presets', () => {
	it('each preset is a range from no limit to a day; Any is no range', () => {
		expect(DUE_PRESETS).toEqual(['any', 'overdue', 'today', 'week', 'custom']);
		expect(dueOfPreset('any')).toBeNull();
		expect(dueOfPreset('overdue')).toEqual({ from: null, to: -1 });
		expect(dueOfPreset('today')).toEqual({ from: null, to: 0 });
		expect(dueOfPreset('week')).toEqual({ from: null, to: 7 });
	});

	it('reads a range back as its preset, anything else as custom', () => {
		for (const p of ['any', 'overdue', 'today', 'week'] as const) expect(duePreset(dueOfPreset(p))).toBe(p);
		expect(duePreset({ from: 0, to: 7 })).toBe('custom');
		expect(duePreset({ from: -3, to: null })).toBe('custom');
	});
});
