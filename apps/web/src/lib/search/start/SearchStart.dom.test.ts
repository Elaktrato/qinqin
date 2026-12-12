// Search opened from the Android widget or an app shortcut (#468): the field gets the focus and the shell raises the
// keyboard; "Add a word" says how a word is added.
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { tick } from 'svelte';
import SearchStart from './SearchStart.svelte';

const win = window as unknown as { Capacitor?: unknown };

function field(): HTMLInputElement {
	document.body.innerHTML = '<form role="search"><input name="q" /></form>';
	return document.querySelector('input') as HTMLInputElement;
}

afterEach(() => {
	cleanup();
	document.body.innerHTML = '';
	delete win.Capacitor;
});

describe('SearchStart', () => {
	it('focuses the search field and asks the shell for the keyboard', async () => {
		const showKeyboard = vi.fn(async () => undefined);
		win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinShell: { showKeyboard } } };
		const input = field();
		render(SearchStart, { props: { url: new URL('http://x/search?start=lookup'), ready: true } });
		await tick();
		expect(document.activeElement).toBe(input);
		expect(showKeyboard).toHaveBeenCalledTimes(1);
		expect(screen.queryByRole('note')).toBeNull();
	});

	it('waits until the field can be used (the workspace is known)', async () => {
		const input = field();
		const view = render(SearchStart, { props: { url: new URL('http://x/search?start=lookup'), ready: false } });
		await tick();
		expect(document.activeElement).not.toBe(input);
		await view.rerender({ url: new URL('http://x/search?start=lookup'), ready: true });
		await tick();
		expect(document.activeElement).toBe(input);
	});

	it('Add a word says how to add the word', async () => {
		field();
		render(SearchStart, { props: { url: new URL('http://x/search?start=add'), ready: true } });
		expect(screen.getByText('Find the word, then add it to a deck from its page.')).toBeTruthy();
	});

	it('a plain search does nothing', async () => {
		const input = field();
		render(SearchStart, { props: { url: new URL('http://x/search?q=a'), ready: true } });
		await tick();
		expect(document.activeElement).not.toBe(input);
		expect(screen.queryByText(/add it to a deck/)).toBeNull();
	});
});
