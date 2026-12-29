import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import ShortcutSettings from './ShortcutSettings.svelte';

let ctx: TestContext;
let stored: unknown;
let saveRow: ReturnType<typeof vi.fn<(v: unknown) => Promise<void>>>;
let store: ShortcutStore;

async function setup(row: unknown = null, save: (v: unknown) => Promise<void> = async (v) => void (stored = v)) {
	stored = row;
	saveRow = vi.fn(save);
	store = new ShortcutStore({ loadRow: async () => stored, saveRow });
	await store.setUser(1);
	ctx = testContext({ user: { id: 1 } });
	Object.defineProperty(ctx.app, 'shortcuts', { value: store });
	render(ShortcutSettings, { context: ctx.context });
}

const row = (id: string) => document.querySelector<HTMLElement>(`[data-shortcut="${id}"]`)!;
const changeButton = (id: string) => within(row(id)).getByTestId('shortcut-change');

beforeEach(() => {
	stored = null;
});
afterEach(cleanup);

describe('Settings → Keyboard (#306)', () => {
	it('lists every scope with its shortcuts and keys; fixed ones can’t be changed', async () => {
		await setup();
		for (const scope of [
			'global',
			'study',
			'study.flip',
			'study.grade',
			'study.tone',
			'study.tiles',
			'choice',
			'reader'
		]) {
			expect(document.querySelector(`[data-scope="${scope}"]`), scope).not.toBeNull();
		}
		expect(within(row('study.reveal')).getAllByText(/Space|Enter/).length).toBeGreaterThanOrEqual(2);
		expect(within(row('study.leave')).getByText('Can’t be changed')).toBeTruthy();
		expect(within(row('study.leave')).queryByTestId('shortcut-change')).toBeNull();
		expect(screen.getByTestId('shortcut-reset-all')).toHaveProperty('disabled', true);
	});

	it('starts short: a card session’s keys are open, the other places fold', async () => {
		await setup();
		const scope = (id: string) => document.querySelector(`[data-scope="${id}"]`) as HTMLDetailsElement;
		for (const id of ['global', 'study', 'study.flip', 'study.grade']) expect(scope(id).open, id).toBe(true);
		for (const id of ['study.tone', 'study.tiles', 'choice', 'reader', 'video'])
			expect(scope(id).open, id).toBe(false);
	});

	it('the text-field note sits on its own line, outside the keys (so it doesn’t widen them)', async () => {
		await setup();
		const hint = row('study.hint');
		const note = within(hint).getByText('Alt+H in a text field');
		expect(note.classList.contains('field')).toBe(true);
		expect(note.closest('.keys')).toBeNull();
		expect(hint.querySelector('.keys')!.textContent).not.toContain('text field');
	});

	it('Change listens for the next key and saves it to the row', async () => {
		await setup({ version: 1, keys: { 'reader.bookmark': 'M' } });
		const button = changeButton('study.grade.1');
		await fireEvent.click(button);
		expect(button.textContent).toContain('Press a key…');
		expect(button.getAttribute('aria-pressed')).toBe('true');
		// A modifier alone is no key yet.
		await fireEvent.keyDown(button, { key: 'Alt', code: 'AltLeft', altKey: true });
		expect(saveRow).not.toHaveBeenCalled();
		await fireEvent.keyDown(button, { key: 'j', code: 'KeyJ' });
		await waitFor(() => expect(saveRow).toHaveBeenCalledTimes(1));
		expect(stored).toEqual({ version: 1, keys: { 'reader.bookmark': 'M', 'study.grade.1': 'J' } });
		await waitFor(() => expect(screen.getByRole('status').textContent).toContain('now uses J'));
		expect(within(row('study.grade.1')).getByText('J')).toBeTruthy();
		expect(within(row('study.grade.1')).getByText('Default: 1')).toBeTruthy();
		expect(button.textContent).toContain('Change');
	});

	it('a clash is refused with the other shortcut’s name; nothing is saved', async () => {
		await setup();
		const button = changeButton('study.grade.1');
		await fireEvent.click(button);
		await fireEvent.keyDown(button, { key: 'z', code: 'KeyZ' });
		await waitFor(() =>
			expect(screen.getByRole('alert').textContent).toBe('Z is already used by “Go back a card”.')
		);
		expect(saveRow).not.toHaveBeenCalled();
		// still listening: the next key may be a free one
		expect(button.getAttribute('aria-pressed')).toBe('true');
	});

	it('a reserved key or a Ctrl press is refused', async () => {
		await setup();
		const button = changeButton('reader.bookmark');
		await fireEvent.click(button);
		await fireEvent.keyDown(button, { key: 'F5', code: 'F5' });
		await waitFor(() =>
			expect(screen.getByRole('alert').textContent).toContain('F5 is kept for the browser or the system')
		);
		await fireEvent.keyDown(button, { key: 's', code: 'KeyS', ctrlKey: true });
		await waitFor(() => expect(screen.getByRole('alert').textContent).toContain('Ctrl+S is kept'));
		expect(saveRow).not.toHaveBeenCalled();
	});

	it('Escape cancels listening', async () => {
		await setup();
		const button = changeButton('reader.bookmark');
		await fireEvent.click(button);
		await fireEvent.keyDown(button, { key: 'Escape', code: 'Escape' });
		expect(button.getAttribute('aria-pressed')).toBe('false');
		expect(saveRow).not.toHaveBeenCalled();
	});

	it('Reset and Reset all put the defaults back', async () => {
		await setup({ version: 1, keys: { 'study.grade.1': 'J', 'reader.bookmark': 'M' } });
		await fireEvent.click(within(row('study.grade.1')).getByTestId('shortcut-reset'));
		await waitFor(() => expect(stored).toEqual({ version: 1, keys: { 'reader.bookmark': 'M' } }));
		expect(screen.getByRole('status').textContent).toContain('uses its default again');
		await fireEvent.click(screen.getByTestId('shortcut-reset-all'));
		await waitFor(() => expect(stored).toEqual({ version: 1, keys: {} }));
		expect(within(row('reader.bookmark')).getByText('B')).toBeTruthy();
	});

	it('a failed save says so and keeps the keys', async () => {
		await setup(null, async () => Promise.reject(new Error('500')));
		const button = changeButton('study.grade.1');
		await fireEvent.click(button);
		await fireEvent.keyDown(button, { key: 'j', code: 'KeyJ' });
		await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Could not save your keys. Try again.'));
		expect(store.keysOf('study.grade.1')).toEqual(['1']);
	});
});
