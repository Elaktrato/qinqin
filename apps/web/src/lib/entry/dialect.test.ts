import { describe, expect, it } from 'vitest';
import { dialectLabel, dialectLabels } from './dialect';

// The dialect of a sense (#1041): the JMdict import keeps <dial> as `dial:<code>`; the page shows a label.
describe('dialectLabel', () => {
	it('names a known dialect in the interface language', () => {
		expect(dialectLabel('dial:ksb')).toBe('Kansai dialect');
		expect(dialectLabel('dial:osb')).toBe('Osaka dialect');
	});

	it('keeps the code of an unknown dialect and is null for other tags', () => {
		expect(dialectLabel('dial:xyz')).toBe('xyz');
		expect(dialectLabel('dial:')).toBeNull();
		expect(dialectLabel('col')).toBeNull();
		expect(dialectLabel('reading:ほんま')).toBeNull();
	});
});

describe('dialectLabels', () => {
	it('lists each dialect once, in tag order', () => {
		expect(dialectLabels(['col', 'dial:ksb', 'dial:kyb', 'dial:ksb'])).toEqual(['Kansai dialect', 'Kyoto dialect']);
		expect(dialectLabels(undefined)).toEqual([]);
	});
});
