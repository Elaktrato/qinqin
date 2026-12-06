// The order of a permission screen's answers (#369, #446): every order the server can answer in, forced with
// promises the test settles.
import { describe, expect, it } from 'vitest';
import { PermissionsForm } from './permissionsForm.svelte.ts';

function deferred<T>(): { promise: Promise<T>; resolve: (v: T) => void; reject: (e: unknown) => void } {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => ((resolve = res), (reject = rej)));
	return { promise, resolve, reject };
}
const settle = () => new Promise((r) => setTimeout(r, 0));

describe('PermissionsForm', () => {
	it('a load that answers after a save is dropped; the save answer and "Saved." stay', async () => {
		const form = new PermissionsForm<string, boolean>();
		const load = deferred<string>();
		form.load(() => load.promise);
		await form.save(() => Promise.resolve('saved'), { key: 'k', value: false });
		load.resolve('stale');
		await settle();
		expect(form.data).toBe('saved');
		expect(form.notice).toBe('Saved.');
	});
	it('a load that fails after a save says nothing', async () => {
		const form = new PermissionsForm<string>();
		const load = deferred<string>();
		form.load(() => load.promise);
		await form.save(() => Promise.resolve('saved'));
		load.reject(new Error('offline'));
		await settle();
		expect(form.error).toBe('');
	});
	it('the control shows the value being saved, then what the server stored', async () => {
		const form = new PermissionsForm<string, boolean>();
		const save = deferred<string>();
		const out = form.save(() => save.promise, { key: 'k', value: false });
		expect(form.busy).toBe(true);
		expect(form.shown('k', true)).toBe(false);
		expect(form.shown('other', true)).toBe(true);
		save.reject(new Error('refused'));
		await out;
		expect(form.shown('k', true)).toBe(true);
		expect(form.busy).toBe(false);
		expect(form.notice).toBe('');
		expect(form.error).toContain('could not be saved');
	});
	it('a save while one is out is ignored', async () => {
		const form = new PermissionsForm<string>();
		const first = deferred<string>();
		let calls = 0;
		const out = form.save(() => (calls++, first.promise));
		await form.save(() => (calls++, Promise.resolve('second')));
		first.resolve('first');
		await out;
		expect(calls).toBe(1);
		expect(form.data).toBe('first');
	});
	it('after a group change, the old group\'s late load, save and refusal are all dropped', async () => {
		const form = new PermissionsForm<string, boolean>();
		const oldLoad = deferred<string>();
		const oldSave = deferred<string>();
		const oldRefused = deferred<string>();
		form.load(() => oldLoad.promise);
		const saving = form.save(() => oldSave.promise, { key: 'k', value: false });
		form.load(() => Promise.resolve('group 4'));
		await settle();
		oldSave.resolve('group 3 saved');
		oldLoad.resolve('group 3');
		await saving;
		await settle();
		expect(form.data).toBe('group 4');
		expect(form.notice).toBe('');
		expect(form.shown('k', true)).toBe(true);
		// A refused save of the old group does not speak for the new one either.
		const refusing = form.save(() => oldRefused.promise);
		form.load(() => Promise.resolve('group 5'));
		oldRefused.reject(new Error('refused'));
		await refusing;
		await settle();
		expect(form.error).toBe('');
		expect(form.data).toBe('group 5');
	});
});
