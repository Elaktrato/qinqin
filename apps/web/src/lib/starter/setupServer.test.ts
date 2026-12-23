import { describe, expect, it } from 'vitest';
import { byLabel, defaultServerLanguages, meaningsFor, seedSize } from './setupServer';

const offer = {
	languages: [
		{ code: 'de', packs: 3, bytes: 30 },
		{ code: 'ja', packs: 10, bytes: 100 },
		{ code: 'zh', packs: 5, bytes: 50 }
	],
	meanings: [
		{ code: 'de', languages: ['ja', 'zh'], packs: 2, bytes: 20 },
		{ code: 'es', languages: ['ja'], packs: 1, bytes: 8 },
		{ code: 'hr', languages: ['de'], packs: 1, bytes: 4 }
	]
};

describe('defaultServerLanguages', () => {
	it('picks Chinese and Japanese, and the meanings in the app language', () => {
		expect(defaultServerLanguages(offer, 'de-AT')).toEqual({ languages: ['zh', 'ja'], meanings: ['de'] });
		expect(defaultServerLanguages(offer, 'en')).toEqual({ languages: ['zh', 'ja'], meanings: [] });
	});
	it('picks the first language when neither is offered', () => {
		const other = { languages: [{ code: 'de', packs: 1, bytes: 1 }], meanings: offer.meanings };
		expect(defaultServerLanguages(other, 'hr')).toEqual({ languages: ['de'], meanings: ['hr'] });
		expect(defaultServerLanguages({ languages: [], meanings: [] }, 'en')).toEqual({ languages: [], meanings: [] });
	});
});

describe('meaningsFor', () => {
	it('keeps the meaning languages of the languages picked', () => {
		expect(meaningsFor(offer, ['zh']).map((m) => m.code)).toEqual(['de']);
		expect(meaningsFor(offer, ['ja', 'de']).map((m) => m.code)).toEqual(['de', 'es', 'hr']);
		expect(meaningsFor(offer, [])).toEqual([]);
	});
});

describe('seedSize', () => {
	it('adds the languages and their share of each meaning language', () => {
		expect(seedSize(offer, ['zh'], [])).toBe(50);
		expect(seedSize(offer, ['zh'], ['de'])).toBe(60);
		expect(seedSize(offer, ['zh', 'ja'], ['de', 'es'])).toBe(178);
		expect(seedSize(offer, [], ['de'])).toBe(0);
	});
});

describe('byLabel', () => {
	it('lists the languages by name, not by code', () => {
		const names: Record<string, string> = {
			de: 'German',
			ja: 'Japanese',
			pt: 'Portuguese',
			ru: 'Russian',
			zh: 'Chinese'
		};
		const sorted = byLabel(['de', 'ja', 'pt', 'ru', 'zh'], (c) => names[c] ?? c, 'en');
		expect(sorted).toEqual(['zh', 'de', 'ja', 'pt', 'ru']);
	});
});
