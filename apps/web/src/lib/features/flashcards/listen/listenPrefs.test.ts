import { describe, expect, it } from 'vitest';
import { memoryStorage } from '#lib/testing/context.ts';
import { DEFAULT_LISTEN_PREFS, loadListenPrefs, saveListenPrefs } from './listenPrefs';

describe('listen prefs', () => {
	it('round-trips the choices', () => {
		const storage = memoryStorage();
		const prefs = { pause: 8, repeatWord: true, sentences: true, length: 10, newWords: 5 };
		saveListenPrefs(storage, prefs);
		expect(loadListenPrefs(storage)).toEqual(prefs);
	});

	it('falls back to the defaults for missing, malformed or unknown values', () => {
		const storage = memoryStorage();
		expect(loadListenPrefs(null)).toEqual(DEFAULT_LISTEN_PREFS);
		storage.setItem('qinqin.listen.prefs', '{not json');
		expect(loadListenPrefs(storage)).toEqual(DEFAULT_LISTEN_PREFS);
		storage.setItem(
			'qinqin.listen.prefs',
			JSON.stringify({ pause: 4, repeatWord: 'yes', length: 1000, newWords: 4 })
		);
		expect(loadListenPrefs(storage)).toEqual(DEFAULT_LISTEN_PREFS);
	});

	it('ignores a storage that throws', () => {
		const broken = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			}
		};
		expect(loadListenPrefs(broken)).toEqual(DEFAULT_LISTEN_PREFS);
		expect(() => saveListenPrefs(broken, DEFAULT_LISTEN_PREFS)).not.toThrow();
	});
});
