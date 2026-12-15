import { describe, expect, it, vi } from 'vitest';
import { ShortcutStore } from './store.svelte';

const press = (key: string, extra: Partial<KeyboardEventInit> = {}) => new KeyboardEvent('keydown', { key, ...extra });

describe('ShortcutStore', () => {
	it('uses the defaults until a row is loaded, then the learner’s keys', async () => {
		const store = new ShortcutStore({
			loadRow: async () => ({ version: 1, keys: { 'study.grade.1': 'J' } }),
			saveRow: async () => {}
		});
		expect(store.matches('study.grade.1', press('1'))).toBe(true);
		await store.setUser(7);
		expect(store.matches('study.grade.1', press('1'))).toBe(false);
		expect(store.matches('study.grade.1', press('j'))).toBe(true);
		expect(store.keysOf('study.grade.1')).toEqual(['J']);
		await store.setUser(null);
		expect(store.keysOf('study.grade.1')).toEqual(['1']);
	});

	it('keeps the defaults when the row can’t be read', async () => {
		const store = new ShortcutStore({
			loadRow: async () => Promise.reject(new Error('offline')),
			saveRow: async () => {}
		});
		await store.setUser(7);
		expect(store.keysOf('reader.bookmark')).toEqual(['B']);
	});

	it('a remap merges into a fresh read of the row and saves it', async () => {
		let stored: unknown = { version: 1, keys: { 'reader.bookmark': 'M' } };
		const saveRow = vi.fn(async (v: unknown) => void (stored = v));
		const store = new ShortcutStore({ loadRow: async () => stored, saveRow });
		await store.setUser(7);
		// another device changed the row meanwhile
		stored = { version: 1, keys: { 'reader.bookmark': 'M', 'study.play': 'K' } };
		const result = await store.remap('study.grade.1', 'J');
		expect(result.ok).toBe(true);
		expect(stored).toEqual({
			version: 1,
			keys: { 'reader.bookmark': 'M', 'study.play': 'K', 'study.grade.1': 'J' }
		});
		expect(store.keysOf('study.play')).toEqual(['K']);
	});

	it('a clash is refused with the other shortcut and saves nothing', async () => {
		const saveRow = vi.fn(async () => {});
		const store = new ShortcutStore({ loadRow: async () => null, saveRow });
		await store.setUser(7);
		expect(await store.remap('study.grade.1', 'Z')).toEqual({ ok: false, reason: 'clash', other: 'study.back' });
		expect(saveRow).not.toHaveBeenCalled();
	});

	it('a failed write rejects and keeps the keys', async () => {
		const store = new ShortcutStore({
			loadRow: async () => null,
			saveRow: async () => Promise.reject(new Error('500'))
		});
		await store.setUser(7);
		await expect(store.remap('study.grade.1', 'J')).rejects.toThrow();
		expect(store.keysOf('study.grade.1')).toEqual(['1']);
	});

	it('reset takes one shortcut or all back to the defaults', async () => {
		let stored: unknown = { version: 1, keys: { 'study.grade.1': 'J', 'reader.bookmark': 'M' } };
		const store = new ShortcutStore({ loadRow: async () => stored, saveRow: async (v) => void (stored = v) });
		await store.setUser(7);
		await store.reset('study.grade.1');
		expect(store.keysOf('study.grade.1')).toEqual(['1']);
		expect(store.keysOf('reader.bookmark')).toEqual(['M']);
		await store.reset(null);
		expect(store.keysOf('reader.bookmark')).toEqual(['B']);
	});

	it('scopes entered by mounted screens, in registry order, until they leave', () => {
		const store = new ShortcutStore({ loadRow: async () => null, saveRow: async () => {} });
		const leaveReader = store.enter('reader');
		const leaveStudy = store.enter('study');
		const leaveStudyAgain = store.enter('study');
		expect(store.activeScopes).toEqual(['study', 'reader']);
		leaveStudy();
		leaveStudy();
		expect(store.activeScopes).toEqual(['study', 'reader']);
		leaveStudyAgain();
		leaveReader();
		expect(store.activeScopes).toEqual([]);
	});

	it('a key outside a text field marks a hardware keyboard', () => {
		const store = new ShortcutStore({ loadRow: async () => null, saveRow: async () => {} });
		const input = document.createElement('input');
		document.body.append(input);
		input.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', bubbles: true }));
		store.noteKey({ key: 'a', target: input });
		expect(store.keyboardSeen).toBe(false);
		store.noteKey({ key: 'a', target: document.body });
		expect(store.keyboardSeen).toBe(true);
		input.remove();
	});
});
