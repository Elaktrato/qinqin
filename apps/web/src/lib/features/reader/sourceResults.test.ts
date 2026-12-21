import { describe, expect, it } from 'vitest';
import { resultCountText, sourceListNote, sourceNote } from './sourceResults';

describe('resultCountText', () => {
	it('counts the results when the server returned fewer than the limit', () => {
		expect(resultCountText(0, 0, 100)).toBe('0 results');
		expect(resultCountText(1, 1, 100)).toBe('1 result');
		expect(resultCountText(42, 99, 100)).toBe('42 results');
	});

	it('says the list is cut off when the server returned the limit', () => {
		expect(resultCountText(100, 100, 100)).toBe('Showing the first 100 results — refine your search');
		// Language-filtered: the shown count, still marked as cut off.
		expect(resultCountText(37, 100, 100)).toBe('Showing the first 37 results — refine your search');
	});
});

describe('sourceNote', () => {
	it("marks Project Gutenberg's Portuguese works as written in an older spelling (#735)", () => {
		expect(sourceNote('gutenberg', 'pt')).toBe('Older spelling');
		expect(sourceNote('gutenberg', 'pt-PT')).toBe('Older spelling');
		expect(sourceNote('gutenberg', 'de')).toBe('');
		expect(sourceNote('aozora', 'pt')).toBe('');
		expect(sourceNote('gutenberg', undefined)).toBe('');
	});

	it('says once above the list that the books use older spellings and some are Brazilian', () => {
		expect(sourceListNote('gutenberg', 'pt')).toBe(
			'Most of these books use the spelling from before the 1911, 1945 and 1990 reforms, and some are in Brazilian Portuguese.'
		);
		expect(sourceListNote('gutenberg', 'de')).toBe('');
	});
});
