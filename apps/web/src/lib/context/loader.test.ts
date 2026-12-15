import { describe, expect, it } from 'vitest';
import { Loader } from './loader';

function deferred<T>() {
	let resolve!: (value: T) => void;
	let reject!: (error: unknown) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

describe('Loader', () => {
	it('keeps a loaded answer and shares one request between concurrent callers', async () => {
		const loader = new Loader<string, number>();
		const d = deferred<number>();
		let calls = 0;
		const fetch = () => {
			calls++;
			return d.promise;
		};
		const a = loader.load('zh', fetch);
		const b = loader.load('zh', fetch);
		expect(loader.peek('zh')).toBeUndefined();
		d.resolve(7);
		expect(await a).toBe(7);
		expect(await b).toBe(7);
		expect(await loader.load('zh', fetch)).toBe(7);
		expect(loader.peek('zh')).toBe(7);
		expect(calls).toBe(1);
	});

	it('keeps keys apart, and keeps a falsy answer', async () => {
		const loader = new Loader<string, number>();
		expect(await loader.load('a', async () => 0)).toBe(0);
		expect(await loader.load('b', async () => 2)).toBe(2);
		expect(await loader.load('a', async () => 9)).toBe(0);
	});

	it('does not keep an error: the next call asks again', async () => {
		const loader = new Loader<string, number>();
		await expect(loader.load('zh', () => Promise.reject(new Error('down')))).rejects.toThrow('down');
		expect(await loader.load('zh', async () => 3)).toBe(3);
	});

	it('does not keep an answer that arrives after clear, and a later load asks on its own', async () => {
		const loader = new Loader<string, number>();
		const d = deferred<number>();
		const d2 = deferred<number>();
		const before = loader.load('zh', () => d.promise);
		loader.clear();
		let asked = false;
		const after = loader.load('zh', () => {
			asked = true;
			return d2.promise;
		});
		expect(asked).toBe(true);
		d.resolve(1);
		expect(await before).toBe(1);
		expect(loader.peek('zh')).toBeUndefined();
		d2.resolve(2);
		expect(await after).toBe(2);
		expect(loader.peek('zh')).toBe(2);
	});

	it('forget drops a key, loaded or under way', async () => {
		const loader = new Loader<string, number>();
		expect(await loader.load('a', async () => 1)).toBe(1);
		loader.forget('a');
		expect(loader.peek('a')).toBeUndefined();
		const d = deferred<number>();
		const pending = loader.load('a', () => d.promise);
		loader.forget('a');
		d.resolve(5);
		expect(await pending).toBe(5);
		expect(loader.peek('a')).toBeUndefined();
		expect(await loader.load('a', async () => 6)).toBe(6);
	});
});
