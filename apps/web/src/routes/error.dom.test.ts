// The app's error page (#490, routes/+error.svelte): inside the frame, an error says what happened in plain words
// with Reload and Home, never the error or a stack, and never reloads on its own; a 404 is the not-found state.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

const state = vi.hoisted(() => ({
	page: { status: 500, error: { message: 'Internal Error' }, url: new URL('http://localhost/grammar') }
}));
vi.mock('$app/state', () => state);
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage: vi.fn() }));

import { reloadPage } from '#lib/i18n/reloadPage.ts';
import ErrorPage from './+error.svelte';

afterEach(() => {
	cleanup();
	vi.mocked(reloadPage).mockClear();
	document.title = '';
});

describe('the error page', () => {
	it('an error: plain words, Reload and Home, no status or message, no reload on its own', async () => {
		state.page.status = 500;
		state.page.error = { message: "Cannot read properties of undefined (reading 'best')" };
		const { container } = render(ErrorPage);
		expect(screen.getByRole('heading', { level: 1, name: 'Something went wrong on this page' })).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain('Reload it to try again, or go back to Home.');
		expect(screen.getByRole('link', { name: 'Home' }).getAttribute('href')).toBe('/');
		expect(container.textContent).not.toContain('500');
		expect(container.textContent).not.toContain('Internal Error');
		expect(container.textContent).not.toContain('reading');
		expect(document.title).toBe('Something went wrong on this page · qinqin');
		expect(reloadPage).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Reload' }));
		expect(reloadPage).toHaveBeenCalledTimes(1);
	});

	it('a 404: the not-found state with Home', () => {
		state.page.status = 404;
		state.page.error = { message: 'Not Found' };
		const { container } = render(ErrorPage);
		expect(screen.getByRole('heading', { level: 1, name: 'This isn’t here any more' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Home' }).getAttribute('href')).toBe('/');
		expect(screen.queryByRole('button', { name: 'Reload' })).toBeNull();
		expect(container.textContent).not.toContain('404');
	});
});
