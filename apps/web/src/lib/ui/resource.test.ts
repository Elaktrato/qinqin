// The async-resource helper (#403): one value a screen loads and the state it is in (design §5 "States": loading,
// ready, empty, error, switched off, no workspace, not found), with retry, a refresh that keeps the value, and
// abort of a load that is no longer wanted.
import { describe, expect, it, vi } from 'vitest';
import { Resource } from './resource.svelte';

/** A load the test answers by hand. */
function deferred<T>() {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => ((resolve = res), (reject = rej)));
	return { promise, resolve, reject };
}

const httpError = (status: number, code?: string) => Object.assign(new Error(`HTTP ${status}`), { status, code });

describe('Resource', () => {
	it('starts loading, then is ready with the value', async () => {
		const r = new Resource(async () => ['a', 'b']);
		expect(r.phase).toBe('loading');
		await r.load();
		expect(r.phase).toBe('ready');
		expect(r.value).toEqual(['a', 'b']);
	});

	it('is empty for an empty list by default, or by the caller’s rule', async () => {
		const list = new Resource(async () => [] as string[]);
		await list.load();
		expect(list.phase).toBe('empty');
		expect(list.value).toEqual([]);
		const count = new Resource(async () => ({ total: 0 }), { empty: (v) => v.total === 0 });
		await count.load();
		expect(count.phase).toBe('empty');
		const object = new Resource(async () => ({ total: 0 }));
		await object.load();
		expect(object.phase).toBe('ready');
	});

	it('an error keeps the error, and retry starts over', async () => {
		const loader = vi.fn().mockRejectedValueOnce(httpError(500)).mockResolvedValueOnce([1]);
		const r = new Resource<number[]>(loader);
		await r.load();
		expect(r.phase).toBe('error');
		expect((r.error as { status: number }).status).toBe(500);
		const again = r.retry();
		expect(r.phase).toBe('loading');
		await again;
		expect(r.phase).toBe('ready');
		expect(r.error).toBeUndefined();
		expect(loader).toHaveBeenCalledTimes(2);
	});

	it('a 404 is not found; the workspace-gone 404 is no workspace; the caller may say otherwise', async () => {
		const gone = new Resource(async () => Promise.reject(httpError(404)));
		await gone.load();
		expect(gone.phase).toBe('not-found');
		const noWorkspace = new Resource(async () => Promise.reject(httpError(404, 'workspace_not_found')));
		await noWorkspace.load();
		expect(noWorkspace.phase).toBe('no-workspace');
		const custom = new Resource(async () => Promise.reject(httpError(410)), {
			notFound: (e) => (e as { status: number }).status === 410
		});
		await custom.load();
		expect(custom.phase).toBe('not-found');
		const plain = new Resource(async () => Promise.reject(httpError(404)), { notFound: () => false });
		await plain.load();
		expect(plain.phase).toBe('error');
	});

	it('the gate decides before any request: switched off or no workspace', async () => {
		const loader = vi.fn(async () => [1]);
		let gate: 'off' | 'no-workspace' | null = 'off';
		const r = new Resource(loader, { gate: () => gate });
		await r.load();
		expect(r.phase).toBe('off');
		gate = 'no-workspace';
		await r.load();
		expect(r.phase).toBe('no-workspace');
		expect(loader).not.toHaveBeenCalled();
		gate = null;
		await r.load();
		expect(r.phase).toBe('ready');
	});

	it('a new load aborts the one before, and the old answer is dropped', async () => {
		const first = deferred<string>();
		const second = deferred<string>();
		const signals: AbortSignal[] = [];
		const answers = [first, second];
		const r = new Resource((signal) => (signals.push(signal), answers[signals.length - 1].promise));
		const a = r.load();
		const b = r.load();
		expect(signals[0].aborted).toBe(true);
		expect(signals[1].aborted).toBe(false);
		second.resolve('new');
		first.resolve('old');
		await Promise.all([a, b]);
		expect(r.value).toBe('new');
		expect(r.phase).toBe('ready');
	});

	it('an aborted load changes nothing, even when it fails', async () => {
		const d = deferred<string>();
		const r = new Resource((signal) => {
			signal.addEventListener('abort', () => d.reject(new DOMException('aborted', 'AbortError')));
			return d.promise;
		});
		const p = r.load();
		r.abort();
		await p;
		expect(r.phase).toBe('loading');
		expect(r.error).toBeUndefined();
	});

	it('reload keeps the value while it refreshes; a failed refresh keeps it and says so', async () => {
		const loader = vi
			.fn()
			.mockResolvedValueOnce(['a'])
			.mockRejectedValueOnce(httpError(503))
			.mockResolvedValueOnce(['b']);
		const r = new Resource<string[]>(loader);
		await r.load();
		const p = r.reload();
		expect(r.phase).toBe('ready');
		expect(r.refreshing).toBe(true);
		await p;
		expect(r.phase).toBe('ready');
		expect(r.value).toEqual(['a']);
		expect(r.refreshing).toBe(false);
		expect((r.refreshError as { status: number }).status).toBe(503);
		await r.reload();
		expect(r.value).toEqual(['b']);
		expect(r.refreshError).toBeUndefined();
	});

	it('reload from an error or before anything loaded is a full load', async () => {
		const loader = vi.fn().mockRejectedValueOnce(httpError(500)).mockResolvedValueOnce([1]);
		const r = new Resource<number[]>(loader);
		await r.load();
		const p = r.reload();
		expect(r.phase).toBe('loading');
		await p;
		expect(r.phase).toBe('ready');
	});

	it('set and update are the screen’s own edits after an action; empty follows the value', async () => {
		const r = new Resource(async () => ['a', 'b']);
		await r.load();
		r.update((list) => list.filter((x) => x !== 'a'));
		expect(r.value).toEqual(['b']);
		r.set([]);
		expect(r.phase).toBe('empty');
		r.set(['c']);
		expect(r.phase).toBe('ready');
	});

	it('update before a value is there does nothing', () => {
		const r = new Resource(async () => ['a']);
		r.update((list) => [...list, 'b']);
		expect(r.value).toBeUndefined();
		expect(r.phase).toBe('loading');
	});
});
