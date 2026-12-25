import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';
import { keepClips, phraseClipStore } from './offlineAudio';

const clip = (s: string) => new Blob([s], { type: 'audio/wav' });

describe('phraseClipStore', () => {
	it('keeps, finds and removes clips by language and text', async () => {
		const store = phraseClipStore(new IDBFactory());
		expect(await store.put('ja', 'はい', clip('a'))).toBe(true);
		expect(await store.put('zh', 'はい', clip('b'))).toBe(true);
		const found = await store.getMany('ja', ['はい', 'いいえ']);
		expect([...found.keys()]).toEqual(['はい']);
		expect(await found.get('はい')!.text()).toBe('a');
		expect(found.get('はい')!.type).toBe('audio/wav');
		await store.remove('ja', ['はい']);
		expect((await store.getMany('ja', ['はい'])).size).toBe(0);
		expect((await store.getMany('zh', ['はい'])).size).toBe(1);
	});

	it('keeps nothing and finds nothing without IndexedDB', async () => {
		const store = phraseClipStore(null);
		expect(await store.put('ja', 'はい', clip('a'))).toBe(false);
		expect((await store.getMany('ja', ['はい'])).size).toBe(0);
		await expect(store.remove('ja', ['はい'])).resolves.toBeUndefined();
	});
});

describe('keepClips', () => {
	it('asks the voice once for each text not kept yet, and counts what is kept', async () => {
		const store = phraseClipStore(new IDBFactory());
		await store.put('es', 'Hola.', clip('x'));
		const asked: string[] = [];
		const seen: number[] = [];
		const result = await keepClips(
			store,
			'es',
			['Hola.', 'Gracias.', 'Adiós.', 'Gracias.'],
			async (text) => {
				asked.push(text);
				return clip(text);
			},
			(n) => seen.push(n)
		);
		expect(result).toEqual({ end: 'done', kept: 3 });
		expect(asked).toEqual(['Gracias.', 'Adiós.']);
		expect(seen).toEqual([1, 2, 3]);
		expect((await store.getMany('es', ['Gracias.', 'Adiós.'])).size).toBe(2);
	});

	it('stops at the first text the voice cannot speak', async () => {
		const store = phraseClipStore(new IDBFactory());
		const result = await keepClips(store, 'es', ['a', 'b', 'c'], async (t) => (t === 'b' ? null : clip(t)));
		expect(result).toEqual({ end: 'stopped', kept: 1 });
	});

	it('stops when cancelled', async () => {
		const store = phraseClipStore(new IDBFactory());
		let n = 0;
		const result = await keepClips(
			store,
			'es',
			['a', 'b', 'c'],
			async (t) => clip(t),
			() => undefined,
			() => ++n > 1
		);
		expect(result).toEqual({ end: 'cancelled', kept: 1 });
	});
});
