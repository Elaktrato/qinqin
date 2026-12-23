import { describe, expect, it } from 'vitest';
import { FakeCacheStorage } from '../../testing/fakeCaches';
import {
	SHELL_LANGUAGES_CACHE,
	SHELL_LANGUAGES_URL,
	SHELL_LANGUAGE_TTL_MS,
	deviceLanguage,
	precacheList,
	readShellLanguages,
	recordShellLanguages
} from './shellLanguages';

const DAY = 24 * 3_600_000;
const T0 = 1_800_000_000_000;

describe('recording and reading the languages in use', () => {
	it('reads null when nothing is recorded', async () => {
		expect(await readShellLanguages(new FakeCacheStorage(), T0)).toBeNull();
	});

	it('keeps every language seen within the TTL, the newest time for each', async () => {
		const caches = new FakeCacheStorage();
		await recordShellLanguages(caches, ['de', 'en'], T0);
		await recordShellLanguages(caches, ['ja'], T0 + DAY);
		expect(await readShellLanguages(caches, T0 + 2 * DAY)).toEqual(new Set(['de', 'en', 'ja']));
	});

	it('drops a language not seen for longer than the TTL', async () => {
		const caches = new FakeCacheStorage();
		await recordShellLanguages(caches, ['de'], T0);
		await recordShellLanguages(caches, ['ja'], T0 + SHELL_LANGUAGE_TTL_MS + DAY);
		expect(await readShellLanguages(caches, T0 + SHELL_LANGUAGE_TTL_MS + DAY)).toEqual(new Set(['ja']));
		// Everything expired reads as no record: the worker then precaches every catalogue.
		expect(await readShellLanguages(caches, T0 + 3 * SHELL_LANGUAGE_TTL_MS)).toBeNull();
	});

	it('ignores junk in the record and never throws', async () => {
		const caches = new FakeCacheStorage();
		const cache = await caches.open(SHELL_LANGUAGES_CACHE);
		await cache.put(SHELL_LANGUAGES_URL, new Response('not json'));
		expect(await readShellLanguages(caches, T0)).toBeNull();
		await cache.put(SHELL_LANGUAGES_URL, new Response(JSON.stringify({ '../x': T0, de: 'soon', ja: T0 })));
		expect(await readShellLanguages(caches, T0)).toEqual(new Set(['ja']));
		// A broken record is replaced by the next start's.
		await cache.put(SHELL_LANGUAGES_URL, new Response('[1,2]'));
		await recordShellLanguages(caches, ['de', 'not a language'], T0);
		expect(await readShellLanguages(caches, T0)).toEqual(new Set(['de']));
	});
});

describe('deviceLanguage', () => {
	it('is the first device language with a catalogue, by its primary subtag', () => {
		const catalogues = { de: '/de.js', en: '/en.js', ja: '/ja.js' };
		expect(deviceLanguage(['fr-FR', 'ja-JP', 'de'], catalogues)).toBe('ja');
		expect(deviceLanguage(['fr'], catalogues)).toBeNull();
		expect(deviceLanguage([], catalogues)).toBeNull();
	});
	it('reads a Chinese device language by its script (#146)', () => {
		const catalogues = { en: '/en.js', ja: '/ja.js', 'zh-Hans': '/zh.js' };
		expect(deviceLanguage(['zh-CN'], catalogues)).toBe('zh-Hans');
		expect(deviceLanguage(['zh'], catalogues)).toBe('zh-Hans');
		expect(deviceLanguage(['zh-Hans-HK'], catalogues)).toBe('zh-Hans');
		expect(deviceLanguage(['zh-TW', 'ja'], catalogues)).toBe('ja');
	});
});

describe('precacheList', () => {
	const shell = ['/_app/immutable/a.js', '/_app/immutable/de.js', '/_app/immutable/en.js', '/_app/immutable/ja.js'];
	const catalogues = { de: '/_app/immutable/de.js', en: '/_app/immutable/en.js', ja: '/_app/immutable/ja.js' };

	it('leaves out the catalogues of languages not in use', () => {
		expect(precacheList(shell, catalogues, new Set(['de']))).toEqual([
			'/_app/immutable/a.js',
			'/_app/immutable/de.js'
		]);
		expect(precacheList(shell, catalogues, new Set(['ja', 'en']))).toEqual([
			'/_app/immutable/a.js',
			'/_app/immutable/en.js',
			'/_app/immutable/ja.js'
		]);
	});

	it('keeps English when a used language lacks keys in this build', () => {
		expect(precacheList(shell, catalogues, new Set(['de']), ['de'])).toEqual([
			'/_app/immutable/a.js',
			'/_app/immutable/de.js',
			'/_app/immutable/en.js'
		]);
		expect(precacheList(shell, catalogues, new Set(['de']), ['ja'])).not.toContain('/_app/immutable/en.js');
	});

	it('keeps every file without a record or without the catalogue list', () => {
		expect(precacheList(shell, catalogues, null)).toEqual(shell);
		expect(precacheList(shell, {}, new Set(['de']))).toEqual(shell);
	});
});
