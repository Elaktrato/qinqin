// /flashcards/shared/{id} (#142) on the States pattern (#403): a deck that is gone is "not found", a failure offers
// Try again.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/sharedDecks.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/sharedDecks.ts')>();
	return { ...real, getSharedDeck: vi.fn() };
});

import * as api from '#lib/api/sharedDecks.ts';
import SharedDeckDetail from './SharedDeckDetail.svelte';

describe('SharedDeckDetail', () => {
	beforeEach(() => vi.mocked(api.getSharedDeck).mockReset());

	it('a deck that is gone is not found', async () => {
		vi.mocked(api.getSharedDeck).mockRejectedValueOnce(
			new ApiError(404, JSON.stringify({ error: 'not_found', message: 'gone' }))
		);
		render(SharedDeckDetail, { id: 9 });
		expect(await screen.findByRole('heading', { level: 2, name: 'This isn’t here any more' })).toBeTruthy();
		expect(api.getSharedDeck).toHaveBeenCalledWith(9);
	});

	it('a failure is announced and Try again loads again', async () => {
		vi.mocked(api.getSharedDeck)
			.mockRejectedValueOnce(new ApiError(500, 'boom'))
			.mockReturnValueOnce(new Promise(() => {}));
		render(SharedDeckDetail, { id: 9 });
		expect((await screen.findByRole('alert')).textContent).toContain('Couldn’t load this');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect(screen.getByRole('status', { busy: true })).toBeTruthy();
		expect(api.getSharedDeck).toHaveBeenCalledTimes(2);
	});
});
