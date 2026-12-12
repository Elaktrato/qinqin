import { describe, expect, it } from 'vitest';
import { resultsAnnouncement, rowStep } from './searchPageText';

describe('the Dictionary page', () => {
	it('moves through the rows with Home, End and the arrows, stopping at the ends', () => {
		expect(rowStep('Home', 3, 5)).toBe(0);
		expect(rowStep('End', 1, 5)).toBe(4);
		expect(rowStep('ArrowDown', 4, 5)).toBe(4);
		expect(rowStep('ArrowDown', 2, 5)).toBe(3);
		expect(rowStep('ArrowUp', 0, 5)).toBe(0);
		expect(rowStep('ArrowUp', 2, 5)).toBe(1);
		expect(rowStep('Enter', 2, 5)).toBeNull();
	});

	it('announces nothing while loading, after an error, before a search or in Notes', () => {
		const done = { loading: false, error: '', searched: true, tab: 'all' as const, count: 2, query: '水' };
		expect(resultsAnnouncement(done)).not.toBe('');
		expect(resultsAnnouncement({ ...done, loading: true })).toBe('');
		expect(resultsAnnouncement({ ...done, error: 'x' })).toBe('');
		expect(resultsAnnouncement({ ...done, searched: false })).toBe('');
		expect(resultsAnnouncement({ ...done, tab: 'notes' })).toBe('');
	});
});
