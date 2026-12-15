import { cleanup, render, screen, within } from '@testing-library/svelte';
import { flushSync } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { ShortcutStore } from './store.svelte';
import ShortcutsOverlay from './ShortcutsOverlay.svelte';

afterEach(cleanup);

async function open(row: unknown, scopes: Parameters<ShortcutStore['enter']>[0][]) {
	const store = new ShortcutStore({ loadRow: async () => row, saveRow: async () => {} });
	await store.setUser(1);
	for (const scope of scopes) store.enter(scope);
	render(ShortcutsOverlay, { props: { store } });
	store.overlayOpen = true;
	flushSync();
	return store;
}

describe('the ? overlay (#306)', () => {
	it('is a dialog with a heading, the screen’s scopes first, then Everywhere', async () => {
		await open(null, ['reader']);
		const dialog = screen.getByRole('dialog', { name: 'Keyboard shortcuts' });
		expect(within(dialog).getByRole('heading', { level: 2, name: 'Keyboard shortcuts' })).toBeTruthy();
		expect(
			within(dialog)
				.getAllByRole('heading', { level: 3 })
				.map((h) => h.textContent)
		).toEqual(['Reader', 'Everywhere']);
		expect(within(dialog).getByRole('link', { name: 'Change keys' }).getAttribute('href')).toBe(
			'/settings?tab=keyboard'
		);
	});

	it('shows the learner’s own keys, the text-field variant and held keys', async () => {
		await open({ version: 1, keys: { 'reader.bookmark': 'M', 'study.hint': 'K' } }, ['study', 'reader']);
		const bookmark = document.querySelector<HTMLElement>('[data-shortcut="reader.bookmark"]')!;
		expect(within(bookmark).getByText('M')).toBeTruthy();
		const hint = document.querySelector<HTMLElement>('[data-shortcut="study.hint"]')!;
		expect(hint.textContent).toContain('Alt+K in a text field');
		const scan = document.querySelector<HTMLElement>('[data-shortcut="reader.scan"]')!;
		expect(scan.textContent).toContain('Hold Shift');
		const left = document.querySelector<HTMLElement>('[data-shortcut="study.tiles.left"]');
		expect(left).toBeNull();
	});

	it('names arrows for screen readers', async () => {
		await open(null, ['study.tone']);
		const prev = document.querySelector<HTMLElement>('[data-shortcut="study.tone.prev"]')!;
		expect(prev.querySelector('[aria-hidden="true"]')?.textContent).toBe('←');
		expect(prev.querySelector('.sr-only')?.textContent).toBe('Left arrow');
	});

	it('says when a shortcut has no key', async () => {
		await open({ version: 1, keys: { 'reader.reveal': '?' } }, []);
		const help = document.querySelector<HTMLElement>('[data-shortcut="global.help"]')!;
		expect(help.textContent).toContain('No key');
	});
});
