// Lazy: code loaded on demand, with the States pattern while it loads and when it cannot be fetched.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import Lazy from './Lazy.svelte';

const shown = createRawSnippet((value: () => string) => ({
	render: () => `<p data-testid="content">${value()}</p>`
}));

describe('Lazy', () => {
	it('shows the loading lines until the code has arrived, then the content', async () => {
		let arrive: (v: string) => void = () => {};
		const load = vi.fn(() => new Promise<string>((resolve) => (arrive = resolve)));
		render(Lazy<string>, { load, children: shown });
		expect(screen.getByRole('status').getAttribute('aria-busy')).toBe('true');
		expect(screen.queryByTestId('content')).toBeNull();
		arrive('loaded');
		expect((await screen.findByTestId('content')).textContent).toBe('loaded');
		expect(screen.queryByRole('status')).toBeNull();
		expect(load).toHaveBeenCalledTimes(1);
	});

	it('a chunk that cannot be fetched is the error note with Try again, which loads again', async () => {
		const load = vi
			.fn<() => Promise<string>>()
			.mockRejectedValueOnce(new TypeError('Failed to fetch dynamically imported module'))
			.mockResolvedValueOnce('second try');
		render(Lazy<string>, { load, children: shown });
		expect((await screen.findByRole('alert')).textContent).toContain('Couldn’t load this');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect((await screen.findByTestId('content')).textContent).toBe('second try');
		expect(load).toHaveBeenCalledTimes(2);
	});
});
