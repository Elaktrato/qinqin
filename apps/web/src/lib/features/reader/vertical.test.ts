import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/reader/vertical.json';
import {
	MAX_WRITING_MODES,
	columnDelta,
	parseWritingModes,
	uprightRanges,
	verticalSupported,
	writingModeOf,
	writingModePatch,
	type WritingMode
} from './vertical';

describe('reader/vertical.json', () => {
	it('is the rule this file decodes', () => {
		expect(fixture.rule).toBe('reader/vertical');
		expect(fixture.version).toBe(1);
	});

	describe('mode', () => {
		for (const c of fixture.mode) {
			it(c.name, () => {
				expect(writingModeOf(c.lang, c.declared, c.stored as WritingMode | null)).toBe(c.expect);
			});
		}
	});

	describe('upright', () => {
		for (const c of fixture.upright) {
			it(c.name, () => {
				expect(uprightRanges(c.text).map((r) => [r.start, r.end])).toEqual(c.expect);
			});
		}
	});

	describe('settings', () => {
		it('caps the map at maxEntries', () => expect(MAX_WRITING_MODES).toBe(fixture.settings.maxEntries));
		for (const c of fixture.settings.cases) {
			it(c.name, () => {
				expect(parseWritingModes(c.settings as Record<string, unknown>)).toEqual(c.expect);
			});
		}
	});
});

describe('verticalSupported', () => {
	it('is Japanese only', () => {
		expect(verticalSupported('ja')).toBe(true);
		expect(verticalSupported('JA-jp')).toBe(true);
		expect(verticalSupported('zh')).toBe(false);
		expect(verticalSupported('')).toBe(false);
	});
});

describe('parseWritingModes', () => {
	it('reads no settings and a reader that is not an object as empty', () => {
		expect(parseWritingModes(null)).toEqual({});
		expect(parseWritingModes({ reader: 'x' })).toEqual({});
	});
});

describe('writingModePatch', () => {
	it('patches only the one book', () => {
		expect(
			writingModePatch(12, 'vertical', { reader: { writingModes: { '3': 'horizontal' }, font: 'serif' } })
		).toEqual({
			reader: { writingModes: { '12': 'vertical' } }
		});
	});
	it('removes the smallest ids beyond the cap, never the book being written', () => {
		const stored: Record<string, WritingMode> = {};
		for (let id = 1; id <= MAX_WRITING_MODES; id++) stored[String(id + 10)] = 'vertical';
		expect(writingModePatch(5, 'horizontal', { reader: { writingModes: stored } })).toEqual({
			reader: { writingModes: { '5': 'horizontal', '11': null } }
		});
		expect(writingModePatch(9999, 'vertical', { reader: { writingModes: stored } }).reader.writingModes).toEqual({
			'9999': 'vertical',
			'11': null
		});
		// Rewriting a stored book adds nothing, so nothing is removed.
		expect(writingModePatch(11, 'horizontal', { reader: { writingModes: stored } })).toEqual({
			reader: { writingModes: { '11': 'horizontal' } }
		});
	});
});

describe('columnDelta', () => {
	const bounds = { left: 0, right: 300 };
	it('is 0 for a range inside the column', () => expect(columnDelta({ left: 10, right: 40 }, bounds)).toBe(0));
	it('centres a range left of the column (later lines: negative)', () => {
		expect(columnDelta({ left: -200, right: -180 }, bounds)).toBe(-340);
	});
	it('centres a range right of the column', () => expect(columnDelta({ left: 400, right: 420 }, bounds)).toBe(260));
});
