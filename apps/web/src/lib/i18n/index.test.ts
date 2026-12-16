import { existsSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	catalogueLanguage,
	getFormatLocale,
	getLanguage,
	installCatalogue,
	labelRecord,
	loadCatalogue,
	loadedCatalogueLanguages,
	needsEnglish,
	resetCatalogue,
	t,
	tParts,
	type MessageKey
} from './index';
import { MessageError } from './message';
import { SUPPORTED_LANGUAGES } from './negotiate';

afterEach(() => {
	resetCatalogue();
	vi.restoreAllMocks();
});

const k = (s: string) => s as MessageKey;

describe('t', () => {
	it('reads the English catalogue', () => {
		expect(t('app.name')).toBe('qinqin');
		expect(getLanguage()).toBe('en');
	});

	it('formats arguments and plurals with the active format locale', () => {
		installCatalogue(
			'xx',
			{ 'test.due': '{n, plural, one {# card} other {# cards}}', 'test.hi': 'Hi {name}' },
			'de'
		);
		expect(t(k('test.due'), { n: 1234 })).toBe('1.234 cards');
		expect(t(k('test.hi'), { name: 'Li' })).toBe('Hi Li');
		expect(getLanguage()).toBe('xx');
		expect(getFormatLocale()).toBe('de');
	});

	it('falls back to en per key and warns in dev and tests', () => {
		const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
		installCatalogue('xx', {});
		expect(t('app.name')).toBe('qinqin');
		expect(warn).toHaveBeenCalledWith(expect.stringContaining('app.name'));
	});

	it('throws in dev and tests on a missing argument and on an unknown key', () => {
		installCatalogue('xx', { 'test.hi': 'Hi {name}' });
		expect(() => t(k('test.hi'))).toThrow(MessageError);
		expect(() => t(k('no.such.key'))).toThrow(/no\.such\.key/);
	});

	it('tParts returns rich-text parts', () => {
		installCatalogue('xx', { 'test.link': 'Read <link>{what}</link> now' });
		expect(tParts(k('test.link'), { what: 'this' })).toEqual([
			{ text: 'Read ' },
			{ tag: 'link', text: 'this' },
			{ text: ' now' }
		]);
	});
});

describe('loadCatalogue', () => {
	it('en installs the English catalogue and sets the format locale from the device languages', async () => {
		await loadCatalogue('en', ['en-GB', 'de']);
		expect(getLanguage()).toBe('en');
		expect(getFormatLocale()).toBe('en-GB');
		expect(t('app.name')).toBe('qinqin');
	});

	it('a language without a catalogue resolves to en', async () => {
		await loadCatalogue('zz', ['zz-ZZ']);
		expect(getLanguage()).toBe('en');
		expect(getFormatLocale()).toBe('en-GB');
	});

	it('names the loaded catalogues for the service worker: the language, and English when it is loaded too', async () => {
		await loadCatalogue('en', ['en-GB']);
		expect(loadedCatalogueLanguages()).toEqual(['en']);
		// Outside a build English is always there (the eager import), so German comes with it.
		await loadCatalogue('de', ['de-DE']);
		expect(loadedCatalogueLanguages()).toEqual(['de', 'en']);
	});

	it('the default before any catalogue is loaded formats like en-GB', () => {
		expect(getFormatLocale()).toBe('en-GB');
	});
});

describe('needsEnglish', () => {
	it('loads English only for a catalogue that lacks keys, or whose count is unknown, and only once', () => {
		expect(needsEnglish(0, false)).toBe(false);
		expect(needsEnglish(3, false)).toBe(true);
		expect(needsEnglish(undefined, false)).toBe(true);
		expect(needsEnglish(3, true)).toBe(false);
		expect(needsEnglish(undefined, true)).toBe(false);
	});
});

describe('catalogueLanguage', () => {
	it('every supported language has a catalogue folder (else its start would load en and never match)', () => {
		for (const lang of SUPPORTED_LANGUAGES) {
			expect(existsSync(resolve(__dirname, 'messages', lang, 'index.ts')), lang).toBe(true);
			expect(catalogueLanguage(lang)).toBe(lang);
		}
	});

	it('is the catalogue loadCatalogue installs: a language without one is en', async () => {
		expect(catalogueLanguage('zz')).toBe('en');
		await loadCatalogue('zz', []);
		expect(getLanguage()).toBe(catalogueLanguage('zz'));
	});
});

describe('labelRecord', () => {
	it('reads each label from the active catalogue when it is read, not when the record is made', () => {
		const labels = labelRecord({ a: k('test.a'), b: k('test.b') });
		installCatalogue('xx', { 'test.a': 'Eins', 'test.b': 'Zwei' });
		expect(labels.a).toBe('Eins');
		expect({ ...labels }).toEqual({ a: 'Eins', b: 'Zwei' });
		expect(Object.keys(labels)).toEqual(['a', 'b']);
		installCatalogue('yy', { 'test.a': 'Un', 'test.b': 'Deux' });
		expect(labels.b).toBe('Deux');
	});
});
