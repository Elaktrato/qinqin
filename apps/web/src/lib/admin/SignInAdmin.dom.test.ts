import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import oidc from '../../../../../docs/contracts/auth/oidc.json';

// Settings, Admin, Sign-in (#337): the callback URL, the list, and the
// administrator's password exactly when the rule asks for it.
vi.mock('#lib/api/oidc.ts', () => ({
	adminListProviders: vi.fn(),
	adminCreateProvider: vi.fn(),
	adminUpdateProvider: vi.fn(),
	adminDeleteProvider: vi.fn()
}));
import { adminListProviders, adminUpdateProvider } from '#lib/api/oidc.ts';
import SignInAdmin from './SignInAdmin.svelte';

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SignInAdmin', () => {
	it('shows the callback URL and the providers, and asks for the password only for a protection change', async () => {
		vi.mocked(adminListProviders).mockResolvedValue(oidc.admin_list.body as never);
		vi.mocked(adminUpdateProvider).mockResolvedValue(oidc.admin_list.body as never);
		render(SignInAdmin, { context: testContext({ user: { admin: true } }).context });
		expect(await screen.findByText('https://qinqin.example.org/api/auth/oidc/callback')).toBeTruthy();
		expect(screen.getByText('Keycloak')).toBeTruthy();
		// One account is linked: it cannot be deleted.
		expect((screen.getByRole('button', { name: 'Delete Keycloak' }) as HTMLButtonElement).disabled).toBe(true);

		await fireEvent.click(screen.getByRole('button', { name: 'Edit Keycloak' }));
		await fireEvent.input(screen.getByLabelText('Button name'), { target: { value: 'Corp SSO' } });
		expect(screen.queryByLabelText('Your own password')).toBeNull();
		await fireEvent.click(screen.getByLabelText('Trust this service’s two-step sign-in'));
		expect(screen.getByLabelText('Your own password')).toBeTruthy();
		await fireEvent.input(screen.getByLabelText('Your own password'), { target: { value: 'pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() =>
			expect(adminUpdateProvider).toHaveBeenCalledWith(1, { name: 'Corp SSO', trustMfa: true, currentPassword: 'pw' })
		);
	});
});
