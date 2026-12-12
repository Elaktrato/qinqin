// Server admin → Moderation → Shared decks (#367, AdminReview board): the approval switch, the waiting decks, Approve,
// and Decline (taking the deck down) through the confirm sheet with the administrator's re-authentication.
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { SharedDeck } from '#lib/api/sharedDecks.ts';

vi.mock('#lib/api/sharedDecks.ts', () => ({
	sharedDecksAdmin: vi.fn(),
	setRequireApproval: vi.fn(),
	approveSharedDeck: vi.fn(),
	takeDownSharedDeck: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as api from '#lib/api/sharedDecks.ts';
import SharedDeckReview from './SharedDeckReview.svelte';
import { confirmWithPassword } from './testing/confirm';

const queued = { id: 9, name: 'Queued', author: 'ann', version: 1, status: 'pending' } as unknown as SharedDeck;

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	vi.mocked(api.sharedDecksAdmin).mockResolvedValue({ requireApproval: false, pending: [queued] });
	vi.mocked(api.setRequireApproval).mockResolvedValue({ requireApproval: true });
	vi.mocked(api.approveSharedDeck).mockResolvedValue({ deck: queued });
	vi.mocked(api.takeDownSharedDeck).mockResolvedValue(undefined);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SharedDeckReview', () => {
	it('switches approval on and approves a waiting deck', async () => {
		render(SharedDeckReview, { context: ctx.context });
		const queue = await screen.findByRole('list', { name: 'Waiting for approval' });
		await fireEvent.click(within(queue).getByRole('button', { name: 'Approve Queued' }));
		await waitFor(() => expect(api.approveSharedDeck).toHaveBeenCalledWith(9));
		await fireEvent.click(screen.getByRole('switch', { name: 'New and updated decks wait for my approval' }));
		await waitFor(() => expect(api.setRequireApproval).toHaveBeenCalledWith(true));
	});

	it('declining takes the deck down after the re-authenticated confirmation', async () => {
		render(SharedDeckReview, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Decline Queued' }));
		expect(api.takeDownSharedDeck).not.toHaveBeenCalled();
		await confirmWithPassword('Decline Queued?', 'Decline');
		await waitFor(() => expect(api.takeDownSharedDeck).toHaveBeenCalledWith(9, { currentPassword: 'own-pw' }));
	});
});
