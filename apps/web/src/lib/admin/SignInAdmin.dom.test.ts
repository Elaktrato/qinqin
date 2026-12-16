import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import oidc from '../../../../../docs/contracts/auth/oidc.json';

// Server admin → Sign-in providers (#337; AdminSignIn board, #367): the callback URL, the providers as rows, and the
// confirm sheet with the administrator's password exactly when the rule asks for it.
vi.mock('#lib/api/oidc.ts', () => ({
	adminListProviders: vi.fn(),
	adminCreateProvider: vi.fn(),
	adminUpdateProvider: vi.fn(),
	adminDeleteProvider: vi.fn(),
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import { adminCreateProvider, adminListProviders, adminUpdateProvider } from '#lib/api/oidc.ts';
import SignInAdmin from './SignInAdmin.svelte';
import { confirmWithPassword } from './testing/confirm';

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

function show() {
	const ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	render(SignInAdmin, { context: ctx.context });
}

describe('SignInAdmin', () => {
	it('saves a plain change at once and confirms a protection change in the sheet', async () => {
		vi.mocked(adminListProviders).mockResolvedValue(oidc.admin_list.body as never);
		vi.mocked(adminUpdateProvider).mockResolvedValue(oidc.admin_list.body as never);
		show();
		expect(await screen.findByText('https://qinqin.example.org/api/auth/oidc/callback')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: /^Keycloak/ }));
		// One account is linked: it cannot be deleted.
		expect((screen.getByRole('button', { name: 'Delete Keycloak' }) as HTMLButtonElement).disabled).toBe(true);

		await fireEvent.input(screen.getByLabelText('Button name'), { target: { value: 'Corp SSO' } });
		await fireEvent.click(screen.getByRole('switch', { name: /^Trust this service’s two-step sign-in/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(adminUpdateProvider).not.toHaveBeenCalled();
		await confirmWithPassword('Save Keycloak?', 'Save', 'pw');
		await waitFor(() =>
			expect(adminUpdateProvider).toHaveBeenCalledWith(1, {
				name: 'Corp SSO',
				trustMfa: true,
				currentPassword: 'pw'
			})
		);
	});

	it('a rename alone needs no confirmation', async () => {
		vi.mocked(adminListProviders).mockResolvedValue(oidc.admin_list.body as never);
		vi.mocked(adminUpdateProvider).mockResolvedValue(oidc.admin_list.body as never);
		show();
		await fireEvent.click(await screen.findByRole('button', { name: /^Keycloak/ }));
		await fireEvent.input(screen.getByLabelText('Button name'), { target: { value: 'Corp SSO' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(adminUpdateProvider).toHaveBeenCalledWith(1, { name: 'Corp SSO' }));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('adds GitHub without an issuer or group rules (#343)', async () => {
		vi.mocked(adminListProviders).mockResolvedValue(oidc.admin_list.body as never);
		vi.mocked(adminCreateProvider).mockResolvedValue(oidc.admin_create_github.body as never);
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Add a sign-in service' }));
		expect(screen.getByLabelText('Issuer URL')).toBeTruthy();
		expect(screen.getByLabelText('Groups claim')).toBeTruthy();
		await fireEvent.change(screen.getByLabelText('Service'), { target: { value: 'github' } });
		expect(screen.queryByLabelText('Issuer URL')).toBeNull();
		expect(screen.queryByLabelText('Groups claim')).toBeNull();
		expect((screen.getByLabelText('Button name') as HTMLInputElement).value).toBe('GitHub');
		expect(screen.getByText(/read:user user:email are always asked for/)).toBeTruthy();
		expect(screen.getByText(/GitHub has no public clients/)).toBeTruthy();
		expect((screen.getByLabelText('Client secret') as HTMLInputElement).required).toBe(true);
		await fireEvent.input(screen.getByLabelText('Client ID'), { target: { value: 'Ov23liExampleClient' } });
		await fireEvent.input(screen.getByLabelText('Client secret'), { target: { value: 'example-secret' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await confirmWithPassword('Add this provider?', 'Save', 'pw');
		await waitFor(() =>
			expect(adminCreateProvider).toHaveBeenCalledWith(
				expect.objectContaining({
					kind: 'github',
					slug: 'github',
					clientId: 'Ov23liExampleClient',
					currentPassword: 'pw'
				})
			)
		);
		const sent = vi.mocked(adminCreateProvider).mock.calls[0][0];
		expect(sent).not.toHaveProperty('issuer');
		expect(sent).not.toHaveProperty('groupRules');
	});

	it('offers no way to remove the secret of a GitHub provider (#343)', async () => {
		vi.mocked(adminListProviders).mockResolvedValue(oidc.admin_create_github.body as never);
		show();
		await fireEvent.click(await screen.findByRole('button', { name: /^GitHub/ }));
		expect(screen.queryByRole('switch', { name: 'Remove the stored secret' })).toBeNull();
		expect((screen.getByLabelText('Client secret') as HTMLInputElement).required).toBe(false);
	});
});
