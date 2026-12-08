// Settings → Privacy → Blocked people (#329) on the States pattern (#403): loading, the load error with Try again,
// the empty list, and Unblock down to the empty state.
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/safety.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/safety.ts')>();
	return { ...real, listBlocks: vi.fn(), unblockPerson: vi.fn() };
});

import * as api from '#lib/api/safety.ts';
import BlockedPeople from './BlockedPeople.svelte';

describe('BlockedPeople', () => {
	it('an error offers Try again; unblocking the last person leaves the empty state', async () => {
		vi.mocked(api.listBlocks)
			.mockRejectedValueOnce(new TypeError('Failed to fetch'))
			.mockResolvedValueOnce([{ userId: 7, username: 'mei', blockedAt: '2026-11-30T10:00:00Z' }]);
		vi.mocked(api.unblockPerson).mockResolvedValue(undefined);
		render(BlockedPeople);
		expect(screen.getByRole('status', { busy: true })).toBeTruthy();
		expect((await screen.findByRole('alert')).textContent).toContain('Couldn’t load this');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		const list = await screen.findByRole('list', { name: 'Blocked people' });
		expect(list.textContent).toContain('mei');
		await fireEvent.click(screen.getByRole('button', { name: 'Unblock mei' }));
		expect(await screen.findByRole('heading', { name: "You haven't blocked anyone." })).toBeTruthy();
		await waitFor(() => expect(api.unblockPerson).toHaveBeenCalledWith(7));
	});
});
