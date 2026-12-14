import { describe, expect, it } from 'vitest';
import { ROMANISATION_DEFAULTS } from '#lib/languages/romanisation.ts';
import { readingChoiceOf, readingChoicePatch } from './choices';

describe('the reading-notation choice', () => {
	it('reads the two Chinese switches', () => {
		expect(readingChoiceOf(ROMANISATION_DEFAULTS)).toBe('both');
		expect(readingChoiceOf({ ...ROMANISATION_DEFAULTS, bopomofo: 'never' })).toBe('pinyin');
		expect(readingChoiceOf({ ...ROMANISATION_DEFAULTS, pinyin: 'never' })).toBe('bopomofo');
		expect(readingChoiceOf({ ...ROMANISATION_DEFAULTS, pinyin: 'never', bopomofo: 'never' })).toBeNull();
	});

	it('sets both switches', () => {
		expect(readingChoicePatch('pinyin')).toEqual({ romanisation: { pinyin: 'always', bopomofo: 'never' } });
		expect(readingChoicePatch('bopomofo')).toEqual({ romanisation: { pinyin: 'never', bopomofo: 'always' } });
		expect(readingChoicePatch('both')).toEqual({ romanisation: { pinyin: 'always', bopomofo: 'always' } });
	});
});
