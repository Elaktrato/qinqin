// Bulk account actions (#316; AdminBulk board, #367): one confirm sheet that counts first, offers the options as
// switches and confirms with the administrator's re-authentication.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/adminUsers.ts', () => ({ previewBulk: vi.fn(), runBulk: vi.fn() }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import { previewBulk, runBulk } from '#lib/api/adminUsers.ts';
import { ApiError } from '#lib/api/client.ts';
import BulkActionsDialog from './BulkActionsDialog.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const preview = {
	users: 3,
	sessions: 4,
	tokens: 1,
	tokenOwners: 1,
	reachableByEmail: 1,
	includesSelf: true,
	mail: { configured: true }
};

async function setup(
	mfa: { totp: boolean; passkeys?: number } = { totp: false },
	scope: { all: true } | { userIds: number[] } = { all: true }
) {
	ctx.app.auth.set({
		token: 't',
		user: { id: 1, username: 'root', admin: true, mfa: { email: false, ...mfa } } as never
	});
	vi.mocked(previewBulk).mockResolvedValue(preview);
	const onclose = vi.fn();
	render(BulkActionsDialog, {
		props: { scope, here: '/settings?tab=admin&section=security', onclose },
		context: ctx.context
	});
	await screen.findByText('This reaches 3 people with 4 active sessions.');
	return { onclose, submit: screen.getByRole('button', { name: 'Apply to 3 people' }) as HTMLButtonElement };
}

describe('BulkActionsDialog', () => {
	it('counts first and says who is reached, the tokens, and that passkeys stay; it is logged', async () => {
		await setup();
		expect(previewBulk).toHaveBeenCalledWith({ all: true });
		const sheet = screen.getByRole('dialog', { name: 'Everyone on this server' });
		expect(within(sheet).getByText('They hold 1 access token.')).toBeTruthy();
		expect(within(sheet).getByText(/Passkeys keep working/)).toBeTruthy();
		expect(within(sheet).getByText(/You are included/)).toBeTruthy();
		expect(within(sheet).getByText('It’s noted in the activity log.')).toBeTruthy();
	});

	it('needs an action and the password; a required change turns sign-out and tokens on', async () => {
		const f = await setup();
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(f.submit.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('switch', { name: /^Require a new password at the next sign-in/ }));
		const signOut = screen.getByRole('switch', { name: 'Sign out on every device' });
		const tokens = screen.getByRole('switch', { name: 'Also revoke access tokens' });
		expect([signOut.getAttribute('aria-checked'), tokens.getAttribute('aria-checked')]).toEqual(['true', 'true']);
		vi.mocked(runBulk).mockResolvedValue({ users: 2, sessions: 4, tokens: 1, skippedSelf: true, emailsQueued: 0 });
		await fireEvent.click(f.submit);
		await waitFor(() => expect(f.onclose).toHaveBeenCalled());
		expect(runBulk).toHaveBeenCalledWith({
			scope: { all: true },
			requirePasswordChange: true,
			signOut: true,
			revokeTokens: true,
			notify: false,
			currentPassword: 'pw'
		});
	});

	it('asks an administrator whose second step is a passkey for a recovery code too', async () => {
		const f = await setup({ totp: false, passkeys: 1 }, { userIds: [2, 3] });
		expect(screen.getByRole('dialog', { name: '2 selected people' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('switch', { name: 'Sign out on every device' }));
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(f.submit.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText(/recovery code/i), { target: { value: 'abcd-efgh' } });
		expect(f.submit.disabled).toBe(false);
	});

	it('keeps the sheet open with a fixed sentence on a wrong password', async () => {
		const f = await setup();
		await fireEvent.click(screen.getByRole('switch', { name: 'Sign out on every device' }));
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		vi.mocked(runBulk).mockRejectedValue(
			new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'x' }))
		);
		await fireEvent.click(f.submit);
		expect((await screen.findByRole('alert')).textContent).not.toContain('x');
		expect(f.onclose).not.toHaveBeenCalled();
	});

	it('Cancel closes without running', async () => {
		const f = await setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
		expect(f.onclose).toHaveBeenCalledWith(null);
		expect(runBulk).not.toHaveBeenCalled();
	});
});
