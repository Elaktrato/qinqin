// Server admin → Security (AdminSecurity board, #367): switch rows and an inline choice; a change that lowers a
// protection or signs people out goes through the confirm sheet with the administrator's re-authentication.
import { testContext, testUser, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

vi.mock('#lib/api/adminSettings.ts', () => ({ getAuthSettings: vi.fn(), patchAuthSettings: vi.fn() }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as api from '#lib/api/adminSettings.ts';
import SecurityAdmin from './SecurityAdmin.svelte';

let ctx: TestContext = testContext();
const me = (mfa: object) =>
	ctx.app.auth.set({ token: 't', user: testUser({ id: 1, username: 'owner', admin: true, mfa } as never) });
beforeEach(() => {
	ctx = testContext();
	me({ totp: false });
	vi.mocked(api.getAuthSettings).mockResolvedValue(settings() as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const settings = (o: object = {}) => ({
	registration: 'closed',
	emailPolicy: 'off',
	mfaEnforced: false,
	emailCodeLogin: false,
	mail: { configured: false },
	...o
});
const show = () => render(SecurityAdmin, { context: ctx.context });

describe('SecurityAdmin', () => {
	it('points to the mail settings while mail is missing, and shows the switches when it is set', async () => {
		show();
		expect(await screen.findByText(/Needs email/)).toBeTruthy();
		expect(screen.queryByRole('switch')).toBeNull();
		cleanup();
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings({ mail: { configured: true } }) as never);
		show();
		expect(await screen.findByRole('switch', { name: /^Require two-factor/ })).toBeTruthy();
	});

	it('turns enforcement on at once; tightening needs no password', async () => {
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings({ mail: { configured: true } }) as never);
		vi.mocked(api.patchAuthSettings).mockResolvedValue(
			settings({ mail: { configured: true }, mfaEnforced: true }) as never
		);
		show();
		await fireEvent.click(await screen.findByRole('switch', { name: /^Require two-factor/ }));
		await waitFor(() => expect(api.patchAuthSettings).toHaveBeenCalledWith({ mfaEnforced: true }));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('allowing emailed codes asks for the password and code in the confirm sheet and sends them', async () => {
		me({ totp: true });
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings({ mail: { configured: true } }) as never);
		vi.mocked(api.patchAuthSettings).mockResolvedValue(
			settings({ mail: { configured: true }, emailCodeLogin: true }) as never
		);
		show();
		await fireEvent.click(await screen.findByRole('switch', { name: /^Allow signing in with an emailed code/ }));
		expect(api.patchAuthSettings).not.toHaveBeenCalled();
		const sheet = await screen.findByRole('dialog', { name: 'Confirm this change?' });
		expect(within(sheet).getByText('It’s noted in the activity log.')).toBeTruthy();
		await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
			target: { value: 'pw-pw' }
		});
		await fireEvent.input(within(sheet).getByLabelText(/code/i), { target: { value: '123456' } });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Confirm' }));
		await waitFor(() =>
			expect(api.patchAuthSettings).toHaveBeenCalledWith({
				emailCodeLogin: true,
				currentPassword: 'pw-pw',
				code: '123456'
			})
		);
	});

	it('keeps the sheet on a wrong password; Cancel shows the stored value again', async () => {
		vi.mocked(api.getAuthSettings).mockResolvedValue(settings({ mail: { configured: true } }) as never);
		show();
		await fireEvent.click(await screen.findByRole('switch', { name: /^Allow signing in with an emailed code/ }));
		const sheet = await screen.findByRole('dialog', { name: 'Confirm this change?' });
		await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
			target: { value: 'bad' }
		});
		vi.mocked(api.patchAuthSettings).mockRejectedValueOnce(
			new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'x' }))
		);
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Confirm' }));
		expect((await within(sheet).findByRole('alert')).textContent).toBe('Your password is wrong.');
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Cancel' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(
			screen.getByRole('switch', { name: /^Allow signing in with an emailed code/ }).getAttribute('aria-checked')
		).toBe('false');
	});

	it('links to the activity log', async () => {
		show();
		expect((await screen.findByRole('link', { name: 'Open the activity log' })).getAttribute('href')).toBe(
			'/settings?tab=admin&section=audit'
		);
	});
});
