// Server admin → Sign-up (AdminSignup board, #367): who can make an account; opening it re-authenticates.
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/adminSettings.ts', () => ({
	getAuthSettings: vi.fn(),
	patchAuthSettings: vi.fn(),
	listInvites: vi.fn(async () => []),
	createInvite: vi.fn(),
	revokeInvite: vi.fn()
}));
vi.mock('#lib/api/registrations.ts', () => ({ listRegistrations: vi.fn(async () => ({ requests: [] })) }));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn(async () => []) }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as api from '#lib/api/adminSettings.ts';
import SignupAdmin from './SignupAdmin.svelte';
import { confirmWithPassword } from './testing/confirm';

const settings = (o: object = {}) => ({
	registration: 'open',
	emailPolicy: 'off',
	mfaEnforced: false,
	emailCodeLogin: false,
	mail: { configured: false },
	...o
});
let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SignupAdmin', () => {
	it('closing down from open needs no password and says so', async () => {
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings() as never);
		vi.mocked(api.patchAuthSettings).mockResolvedValue(settings({ registration: 'invite' }) as never);
		render(SignupAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('radio', { name: /^By invite/ }));
		await waitFor(() => expect(api.patchAuthSettings).toHaveBeenCalledWith({ registration: 'invite' }));
		await waitFor(() => expect(screen.getByText('Registration is now by invite.')).toBeTruthy());
	});

	it('opening registration asks for the password in the confirm sheet', async () => {
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings({ registration: 'closed' }) as never);
		vi.mocked(api.patchAuthSettings).mockResolvedValue(settings() as never);
		render(SignupAdmin, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('radio', { name: /^Open/ }));
		expect(api.patchAuthSettings).not.toHaveBeenCalled();
		await confirmWithPassword('Confirm this change?', 'Confirm', 'pw-pw');
		await waitFor(() =>
			expect(api.patchAuthSettings).toHaveBeenCalledWith({ registration: 'open', currentPassword: 'pw-pw' })
		);
	});
});
