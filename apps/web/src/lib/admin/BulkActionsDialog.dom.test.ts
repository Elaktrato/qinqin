import { testContext, type TestContext } from '$lib/testing/context';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$lib/api/adminUsers', () => ({ previewBulk: vi.fn(), runBulk: vi.fn() }));

import { previewBulk, runBulk } from '$lib/api/adminUsers';
import { ApiError } from '$lib/api/client';
import BulkActionsDialog from './BulkActionsDialog.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const preview = { users: 3, sessions: 4, tokens: 1, tokenOwners: 1, reachableByEmail: 1, includesSelf: true, mail: { configured: true } };

async function setup(mfa: { totp: boolean; passkeys?: number } = { totp: false }, scope: { all: true } | { userIds: number[] } = { all: true }) {
	ctx.app.auth.set({ token: 't', user: { id: 1, username: 'root', admin: true, mfa: { email: false, ...mfa } } as never });
	vi.mocked(previewBulk).mockResolvedValue(preview);
	const onclose = vi.fn();
	render(BulkActionsDialog, { props: { scope, onclose }, context: ctx.context });
	await screen.findByText('This reaches 3 people with 4 active sessions.');
	return { onclose, submit: screen.getByRole('button', { name: 'Apply to 3 people' }) as HTMLButtonElement };
}

describe('BulkActionsDialog', () => {
	it('counts first and says who is reached, the tokens, and that passkeys stay', async () => {
		await setup();
		expect(previewBulk).toHaveBeenCalledWith({ all: true });
		expect(screen.getByRole('dialog', { name: 'Everyone on this server' })).toBeTruthy();
		expect(screen.getByText('They hold 1 access token.')).toBeTruthy();
		expect(screen.getByText(/Passkeys keep working/)).toBeTruthy();
		expect(screen.getByText(/You are included/)).toBeTruthy();
	});

	it('needs an action and the password; a required change ticks sign-out and tokens', async () => {
		const f = await setup();
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(f.submit.disabled).toBe(true);
		await fireEvent.click(screen.getByLabelText('Require a new password at the next sign-in'));
		const signOut = screen.getByLabelText('Sign out on every device') as HTMLInputElement;
		const tokens = screen.getByLabelText('Also revoke access tokens') as HTMLInputElement;
		expect([signOut.checked, signOut.disabled, tokens.checked, tokens.disabled]).toEqual([true, true, true, true]);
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

	it('asks an administrator whose second step is a passkey for a code too', async () => {
		const f = await setup({ totp: false, passkeys: 1 }, { userIds: [2, 3] });
		expect(screen.getByRole('dialog', { name: '2 selected people' })).toBeTruthy();
		await fireEvent.click(screen.getByLabelText('Sign out on every device'));
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(f.submit.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Authenticator or recovery code (yours)'), { target: { value: 'abcd-efgh' } });
		expect(f.submit.disabled).toBe(false);
	});

	it('keeps the dialog open with a fixed sentence on a wrong password', async () => {
		const f = await setup();
		await fireEvent.click(screen.getByLabelText('Sign out on every device'));
		const pw = screen.getByLabelText('Your own password, to confirm') as HTMLInputElement;
		await fireEvent.input(pw, { target: { value: 'pw' } });
		vi.mocked(runBulk).mockRejectedValue(new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'x' })));
		await fireEvent.click(f.submit);
		await screen.findByRole('alert');
		expect(f.onclose).not.toHaveBeenCalled();
		expect(pw.value).toBe('');
	});
});
