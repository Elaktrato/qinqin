import { describe, expect, it } from 'vitest';
import { localise, meaningLanguage, pick } from './localised';

describe('content text per language (#711)', () => {
	it('picks the text in the language, else the English', () => {
		const text = { en: 'milk', de: 'Milch' };
		expect(pick(text, 'de')).toBe('Milch');
		expect(pick(text, 'de-AT')).toBe('Milch');
		expect(pick(text, 'ja')).toBe('milk');
		expect(pick({ en: 'milk', de: '' }, 'de')).toBe('milk');
	});

	it('reads a plain string as English and refuses text without English', () => {
		expect(localise('hi', 'x')).toEqual({ en: 'hi' });
		expect(localise({ en: 'hi', de: 'hallo' }, 'x')).toEqual({ en: 'hi', de: 'hallo' });
		expect(() => localise({ de: 'hallo' }, 'x')).toThrow(/English/);
	});

	it('glosses in the meaning language of the first dictionary of the study language in the order', () => {
		const dictionaries = [
			{ id: 1, language: 'ja', glossLanguage: 'en' },
			{ id: 2, language: 'ru', glossLanguage: 'en' },
			{ id: 3, language: 'ru', glossLanguage: 'de' }
		];
		expect(meaningLanguage(dictionaries, [1, 3, 2], 'ru', 'en')).toBe('de');
		expect(meaningLanguage(dictionaries, [1, 2, 3], 'ru', 'de')).toBe('en');
		// No order known: the first dictionary of the language.
		expect(meaningLanguage(dictionaries, [], 'ru', 'de')).toBe('en');
		// No dictionary of the language: the interface language.
		expect(meaningLanguage(dictionaries, [1], 'ko', 'de-CH')).toBe('de');
	});
});
