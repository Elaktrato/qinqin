import { describe, expect, it } from 'vitest';
import type { DictionaryView } from './dictionaryView';
import { cappedNote, resultsAnnouncement, rowStep } from './searchPageText';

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

describe('cappedNote', () => {
	const view = (mode: DictionaryView['mode'], words: number): DictionaryView =>
		({ mode, words: Array.from({ length: words }), characters: [] }) as unknown as DictionaryView;
	it('says only the checked results when a reading kept fewer rows than came back', () => {
		expect(cappedNote(view('pinyin', 2), 50)).toBe('search.cappedReading');
		expect(cappedNote(view('syllable', 10), 50)).toBe('search.cappedReading');
	});
	it('keeps "the first 50 shown" when every result is a row, or for a written query', () => {
		expect(cappedNote(view('pinyin', 50), 50)).toBe('search.capped');
		expect(cappedNote(view('plain', 3), 50)).toBe('search.capped');
	});
});
