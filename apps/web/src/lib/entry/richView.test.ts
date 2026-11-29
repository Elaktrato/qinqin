import { describe, expect, it } from 'vitest';
import { infoLabel, tagTitle } from './richView';

describe('rich view helpers', () => {
	it('labels the info lines', () => {
		expect(infoLabel({ key: 'onyomi', value: 'ビョウ' })).toBe('On reading');
		expect(infoLabel({ key: 'kunyomi', value: 'ねこ' })).toBe('Kun reading');
		expect(infoLabel({ key: 'freq', value: '1300' })).toBe('Frequency');
		expect(infoLabel({ key: 'stat', name: 'strokes', label: 'Stroke count', value: '11' })).toBe('Stroke count');
		expect(infoLabel({ key: 'stat', name: 'grade', value: '8' })).toBe('grade');
	});

	it('titles the tags with their notes', () => {
		expect(tagTitle(['n', 'x'], { n: 'noun (common)' })).toBe('n: noun (common)');
		expect(tagTitle(['x'], {})).toBeUndefined();
	});
});
