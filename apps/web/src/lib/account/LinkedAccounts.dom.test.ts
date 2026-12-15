import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// Settings, Account, Linked accounts (#337): an account without a password
// confirms with its linked service (leaving the page), comes back with the
// confirmation and finishes the form it was for.
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi.fn(),
	completeProvider: vi.fn(),
	setFirstPassword: vi.fn(),
	startLink: vi.fn(),
	startProviderConfirm: vi.fn(),
	unlinkAccount: vi.fn()
}));
vi.mock('#lib/native/shell.ts', () => ({ isShell: () => false }));

import { completeProvider, listLinkedAccounts, setFirstPassword, startProviderConfirm } from '#lib/api/oidc.ts';
import { OIDC_FLOW_KEY } from './oidcFlow';
import LinkedAccounts from './LinkedAccounts.svelte';

const link = {
	id: 1,
	providerId: 1,
	slug: 'kc',
	name: 'Keycloak',
	email: 'carol@corp.example',
	createdAt: '2026-12-02T12:00:00Z',
	lastUsedAt: null
};
const passwordless = {
	available: true,
	providers: [{ slug: 'kc', name: 'Keycloak' }],
	links: [link],
	hasPassword: false,
	passkeys: 0
};

function ctx() {
	const c = testContext({ user: { username: 'carol' } });
	c.app.auth.loadMe = vi.fn().mockResolvedValue(undefined);
	return c;
}

beforeEach(() => {
	vi.mocked(listLinkedAccounts).mockResolvedValue(passwordless);
	sessionStorage.clear();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	history.replaceState(null, '', '/');
});

describe('Linked accounts', () => {
	it('keeps the last way to sign in and offers to set a password', async () => {
		render(LinkedAccounts, { context: ctx().context });
		expect(await screen.findByText('Keycloak')).toBeTruthy();
		expect((screen.getByRole('button', { name: 'Unlink Keycloak' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByText(/This is your only way to sign in/)).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Set a password' })).toBeTruthy();
	});

	it('confirms with the linked service for a password, and finishes after the return', async () => {
		const assign = vi.fn();
		const real = window.location;
		vi.spyOn(window, 'location', 'get').mockReturnValue({ ...real, assign } as Location);
		vi.mocked(startProviderConfirm).mockResolvedValue({
			url: 'https://id.example.org/authorize?c',
			binding: 'b-1',
			expiresAt: ''
		});
		render(LinkedAccounts, { context: ctx().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Set a password' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm with Keycloak' }));
		await waitFor(() => expect(assign).toHaveBeenCalledWith('https://id.example.org/authorize?c'));
		expect(JSON.parse(sessionStorage.getItem(OIDC_FLOW_KEY)!)).toEqual({
			binding: 'b-1',
			pending: { kind: 'confirm', then: 'password' }
		});
		vi.restoreAllMocks();
		cleanup();

		// Back from the service.
		history.replaceState(null, '', '/settings?tab=account#oidc=h-1');
		vi.mocked(completeProvider).mockResolvedValue({ status: 'confirmed', confirmation: 'conf-1', expiresAt: '' });
		vi.mocked(setFirstPassword).mockResolvedValue({ status: 'ok' });
		render(LinkedAccounts, { context: ctx().context });
		expect(await screen.findByText('Confirmed with your linked account.')).toBeTruthy();
		// The first password shows the password policy's checklist (#316).
		expect(document.getElementById('linked-password-rules')).not.toBeNull();
		expect(completeProvider).toHaveBeenCalledWith('h-1', 'b-1', true);
		expect(location.hash).toBe('');
		expect(location.search).toBe('?tab=account');
		await fireEvent.input(screen.getByLabelText('New password'), { target: { value: 'A-long-new-pass-1!' } });
		await fireEvent.input(screen.getByLabelText('Repeat the new password'), {
			target: { value: 'A-long-new-pass-1!' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Set password' }));
		await waitFor(() =>
			expect(setFirstPassword).toHaveBeenCalledWith('A-long-new-pass-1!', { providerConfirmation: 'conf-1' })
		);
		expect(await screen.findByText('Your password is set. You can now sign in with it too.')).toBeTruthy();
	});
});
