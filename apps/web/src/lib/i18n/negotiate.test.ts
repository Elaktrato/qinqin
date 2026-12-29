import { describe, expect, it } from 'vitest';
import { SUPPORTED_LANGUAGES, catalogueLanguages, formatLocale, isLanguageSetting, negotiate } from './negotiate';

// Unit cases beside negotiate.json and language-tags.json (contract.test.ts).

describe('negotiate', () => {
	it('walks candidates in order and returns the supported spelling', () => {
		expect(negotiate(['xx', 'DE-at', 'fr'], ['en', 'fr', 'de'])).toBe('de');
	});
	it('inserts the zh script before truncating', () => {
		expect(negotiate(['zh-HK'], ['zh-Hant', 'zh-Hans'])).toBe('zh-Hant');
		expect(negotiate(['zh-Hans-HK'], ['zh-Hant', 'zh-Hans'])).toBe('zh-Hans');
	});
	it('falls back to en, also for junk input', () => {
		expect(negotiate([], ['en'])).toBe('en');
		expect(negotiate(['', '*', '---'], ['en', 'de'])).toBe('en');
	});
	it('the catalogues are en, de, es, fr, hr, it, ja, ko, lt, ms, pt, ru, zh-Hans and zh-Hant (#143, #144, #145, #146, #206, #209, #210): a German, Spanish, French, Croatian, Italian, Japanese, Korean, Lithuanian, Malay, Portuguese, Russian, mainland or Taiwan Chinese browser gets its language, anything else en', () => {
		expect(SUPPORTED_LANGUAGES).toEqual([
			'en',
			'de',
			'es',
			'fr',
			'hr',
			'it',
			'ja',
			'ko',
			'lt',
			'ms',
			'pt',
			'ru',
			'zh-Hans',
			'zh-Hant'
		]);
		expect(negotiate(['fr-CA', 'en'], SUPPORTED_LANGUAGES)).toBe('fr');
		expect(negotiate(['it-IT', 'en'], SUPPORTED_LANGUAGES)).toBe('it');
		expect(negotiate(['pt-BR', 'en'], SUPPORTED_LANGUAGES)).toBe('pt');
		expect(negotiate(['ru-RU', 'en'], SUPPORTED_LANGUAGES)).toBe('ru');
		expect(negotiate(['lt-LT', 'en'], SUPPORTED_LANGUAGES)).toBe('lt');
		expect(negotiate(['ko-KR', 'en'], SUPPORTED_LANGUAGES)).toBe('ko');
		expect(negotiate(['ms-MY', 'en'], SUPPORTED_LANGUAGES)).toBe('ms');
		expect(negotiate(['id-ID', 'en'], SUPPORTED_LANGUAGES)).toBe('en');
		expect(negotiate(['hr-HR', 'de'], SUPPORTED_LANGUAGES)).toBe('hr');
		expect(negotiate(['es-MX', 'en'], SUPPORTED_LANGUAGES)).toBe('es');
		expect(negotiate(['zh-CN', 'en'], SUPPORTED_LANGUAGES)).toBe('zh-Hans');
		expect(negotiate(['zh', 'en'], SUPPORTED_LANGUAGES)).toBe('zh-Hans');
		expect(negotiate(['de-AT', 'en'], SUPPORTED_LANGUAGES)).toBe('de');
		expect(negotiate(['ja-JP', 'en'], SUPPORTED_LANGUAGES)).toBe('ja');
		expect(negotiate(['zh-TW', 'fr'], SUPPORTED_LANGUAGES)).toBe('zh-Hant');
		expect(negotiate(['zh-HK', 'en'], SUPPORTED_LANGUAGES)).toBe('zh-Hant');
	});
});

describe('catalogueLanguages: the list is the catalogue folders (#297, #477)', () => {
	it('is every messages/<tag>/index.ts, en first, the rest sorted; notes/ and other names are not languages', () => {
		const files = [
			'./messages/notes/index.ts',
			'./messages/ja/index.ts',
			'./messages/en/index.ts',
			'./messages/de/index.ts',
			'./messages/zh-Hant/index.ts'
		];
		expect(catalogueLanguages(files)).toEqual(['en', 'de', 'ja', 'zh-Hant']);
		expect(
			catalogueLanguages([
				'./messages/README/index.ts',
				'./messages/EN/index.ts',
				'./messages/de_DE/index.ts',
				'./messages/fr.json',
				'./messages/fr/admin.json',
				'./other/fr/index.ts'
			])
		).toEqual(['en']);
	});

	it('always has en (the source catalogue), even when handed no files', () => {
		expect(catalogueLanguages([])).toEqual(['en']);
	});

	it('a second catalogue folder makes it negotiable with no other change', () => {
		const supported = catalogueLanguages(['./messages/en/index.ts', './messages/xx/index.ts']);
		expect(negotiate(['xx-YY'], supported)).toBe('xx');
	});
});

describe('formatLocale', () => {
	it('adds the device region to the interface language', () => {
		expect(formatLocale('en', ['en-GB'])).toBe('en-GB');
		expect(formatLocale('en', ['en-US'])).toBe('en-US');
	});
	it('formats English without a device region as en-GB (day before month, as the interface always wrote dates)', () => {
		expect(formatLocale('en', ['fr-FR'])).toBe('en-GB');
		expect(formatLocale('en', [])).toBe('en-GB');
	});
	it('falls back to en-GB when Intl cannot resolve the result', () => {
		expect(formatLocale('not a tag', [])).toBe('en-GB');
		expect(formatLocale('en', ['en-!!'])).toBe('en-GB');
	});
	it('ignores device entries that are not strings', () => {
		expect(formatLocale('en', [undefined as unknown as string, 'en-NZ'])).toBe('en-NZ');
	});
});

describe('isLanguageSetting', () => {
	it('accepts the empty string and canonical tags only', () => {
		expect(isLanguageSetting('')).toBe(true);
		expect(isLanguageSetting('zh-Hant-TW')).toBe(true);
		expect(isLanguageSetting('zh-hant')).toBe(false);
	});
});
