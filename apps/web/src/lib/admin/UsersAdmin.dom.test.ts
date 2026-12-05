import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { ApiError } from '#lib/api/client.ts';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/adminUsers.ts', () => ({
	listUsers: vi.fn(),
	createUser: vi.fn(),
	patchUser: vi.fn(),
	revokeUserSessions: vi.fn(),
	issueResetLink: vi.fn(),
	revokeResetLink: vi.fn(),
	deletionPreview: vi.fn(),
	deleteUser: vi.fn(),
	resetUserMfa: vi.fn()
}));
vi.mock('#lib/api/account.ts', () => ({ getAuthOptions: vi.fn() }));

import * as adminUsers from '#lib/api/adminUsers.ts';
import { getAuthOptions } from '#lib/api/account.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import UsersAdmin from './UsersAdmin.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const dto = (id: number, o: object = {}) => ({
	id,
	username: `user${id}`,
	email: null,
	emailVerified: false,
	admin: false,
	disabled: false,
	mustChangePassword: false,
	createdAt: 't',
	lastSeenAt: null,
	...o
});

beforeEach(() => {
	ctx.app.auth.set({
		token: 't',
		user: { id: 1, username: 'user1', admin: true, email: null, emailVerified: false, mustChangePassword: false, createdAt: 't' }
	});
	vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2)] as never);
	vi.mocked(getAuthOptions).mockResolvedValue({ emailPolicy: 'off' } as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('UsersAdmin', () => {
	it('the users table is a .ui-table; create has the section primary and Field underlines', async () => {
		render(UsersAdmin, { context: ctx.context });
		const table = await screen.findByRole('table', { name: 'Users' });
		expect(table.className).toContain('ui-table');
		const form = screen.getByRole('button', { name: 'Create user' }).closest('form')!;
		expect(primaryActions(form)).toHaveLength(1);
		expect(screen.getByLabelText('Username').closest('.field')).toBeTruthy();
		expect(screen.getByLabelText('Temporary password').closest('.field')).toBeTruthy();
	});

	it('revokes a pending reset link without asking for a password', async () => {
		vi.mocked(adminUsers.revokeResetLink).mockResolvedValue(undefined as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Revoke reset link' }));
		await waitFor(() => expect(adminUsers.revokeResetLink).toHaveBeenCalledWith(2));
	});

	it('asks for the password before making someone admin', async () => {
		vi.mocked(adminUsers.patchUser).mockResolvedValue(dto(2) as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Make admin' }));
		expect(adminUsers.patchUser).not.toHaveBeenCalled();
		await fireEvent.input(await screen.findByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw-pw-pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		await waitFor(() => expect(adminUsers.patchUser).toHaveBeenCalledWith(2, { admin: true, currentPassword: 'pw-pw-pw-pw' }));
	});

	it('creates a user with a generated password and shows the must-change note', async () => {
		const getRandomValues = vi.spyOn(crypto, 'getRandomValues').mockImplementation(((b: Uint8Array) => {
			b.fill(3); // a source that repeats one byte: 'D', 'd' and '5' at place 3 (it must still end, #316)
			return b;
		}) as never);
		vi.mocked(adminUsers.createUser).mockResolvedValue(dto(3, { username: 'carla', mustChangePassword: true }) as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		await fireEvent.input(screen.getByLabelText('Username'), { target: { value: 'carla' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Generate' }));
		const pw = (screen.getByLabelText('Temporary password') as HTMLInputElement).value;
		expect(pw).toBe('DDD5-dDDD-DDDD-DDDD');
		expect(getRandomValues).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Create user' }));
		await waitFor(() =>
			expect(adminUsers.createUser).toHaveBeenCalledWith({ username: 'carla', password: pw, admin: false })
		);
		expect((await screen.findAllByRole('status')).map((n) => n.textContent).join(' ')).toContain(
			'They must choose a new password when they first sign in.'
		);
		getRandomValues.mockRestore();
	});

	it('shows the reset link once with Copy and forgets it on Close', async () => {
		vi.mocked(adminUsers.issueResetLink).mockResolvedValue({ path: '/reset#t=abc123', expiresAt: '2030-01-01T00:00:00Z' });
		const writeText = vi.fn().mockResolvedValue(undefined);
		Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Reset link' }));
		await fireEvent.input(await screen.findByLabelText(/Your own password, to confirm/), { target: { value: 'my-own-password' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		const link = (await screen.findByLabelText('Reset link address')) as HTMLInputElement;
		expect(adminUsers.issueResetLink).toHaveBeenCalledWith(2, { currentPassword: 'my-own-password' });
		expect(link.value).toBe(`${location.origin}/reset#t=abc123`);
		expect(screen.getByText(/shown once/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Copy' }));
		await waitFor(() => expect(writeText).toHaveBeenCalledWith(`${location.origin}/reset#t=abc123`));
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(screen.queryByLabelText('Reset link address')).toBeNull();
		expect(document.body.textContent).not.toContain('abc123');
	});

	it('disables the last administrator\'s dangerous actions with the reason as text', async () => {
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		expect(screen.getAllByText('The last administrator cannot be removed.').length).toBeGreaterThan(0);
		const row = screen.getByRole('row', { name: /user1/ });
		expect((within(row).getByRole('button', { name: 'Remove admin' }) as HTMLButtonElement).disabled).toBe(true);
		expect(within(row).queryByRole('button', { name: 'Delete' })).toBeNull(); // own row
	});

	it('delete dialog lists the preview counts and enables Delete only for the typed name', async () => {
		vi.mocked(adminUsers.deletionPreview).mockResolvedValue({
			workspaces: 2, studyEvents: 30, keyedRows: 0, books: 1, journalPhotos: 0, aiKeys: 1, sessions: 1, overlays: 0, sentences: 0
		});
		vi.mocked(adminUsers.deleteUser).mockResolvedValue(undefined as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Delete' }));
		const dialog = await screen.findByRole('dialog', { hidden: true });
		await within(dialog).findByText('2 workspaces');
		const del = within(dialog).getByRole('button', { name: 'Delete account' }) as HTMLButtonElement;
		expect(del.disabled).toBe(true);
		await fireEvent.input(within(dialog).getByLabelText(/Type/), { target: { value: 'user' } });
		expect(del.disabled).toBe(true);
		await fireEvent.input(within(dialog).getByLabelText(/Type/), { target: { value: 'user2' } });
		expect(del.disabled).toBe(true); // the administrator's own password is needed too
		await fireEvent.input(within(dialog).getByLabelText('Your own password'), { target: { value: 'my-own-password' } });
		expect(del.disabled).toBe(false);
		await fireEvent.click(del);
		await waitFor(() => expect(adminUsers.deleteUser).toHaveBeenCalledWith(2, 'user2', { currentPassword: 'my-own-password' }));
	});
});

describe('UsersAdmin: reset two-step sign-in', () => {
	const signInAsAdmin = (totp: boolean) =>
		ctx.app.auth.set({
			token: 't',
			user: {
				id: 1, username: 'user1', admin: true, email: null, emailVerified: false, mustChangePassword: false, createdAt: 't',
				mfa: { totp, email: false, recoveryCodesLeft: totp ? 10 : 0 }
			}
		});
	beforeEach(() => {
		vi.mocked(adminUsers.listUsers).mockResolvedValue([
			dto(1, { admin: true, mfa: { totp: true, email: false } }),
			dto(2, { mfa: { totp: true, email: true } }),
			dto(3, { mfa: { totp: false, email: false } })
		] as never);
	});

	async function open(): Promise<HTMLElement> {
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Reset two-step sign-in' }));
		return screen.findByRole('dialog', { hidden: true });
	}

	it('is offered only for another user who has a second step', async () => {
		signInAsAdmin(false);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		expect(within(screen.getByRole('row', { name: /user1/ })).queryByRole('button', { name: 'Reset two-step sign-in', hidden: true })).toBeNull();
		expect(within(screen.getByRole('row', { name: /user3/ })).queryByRole('button', { name: 'Reset two-step sign-in', hidden: true })).toBeNull();
		expect(within(screen.getByRole('row', { name: /user2/ })).getByRole('button', { name: 'Reset two-step sign-in', hidden: true })).toBeTruthy();
	});

	it('says what is removed and revoked, asks for the password and resets', async () => {
		signInAsAdmin(false);
		vi.mocked(adminUsers.resetUserMfa).mockResolvedValue(undefined);
		const dialog = await open();
		const text = dialog.textContent ?? '';
		expect(text).toContain('Reset two-step sign-in for “user2”?');
		expect(text).toContain('authenticator app and all of its recovery codes');
		expect(text).toContain('Sign-in codes by email are turned off');
		expect(text).toContain('personal access tokens are revoked');
		expect(within(dialog).queryByLabelText(/Authenticator or recovery code/)).toBeNull();
		const password = within(dialog).getByLabelText('Your own password') as HTMLInputElement;
		expect(document.activeElement).toBe(password);
		const submit = within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true }) as HTMLButtonElement;
		expect(submit.disabled).toBe(true);
		await fireEvent.input(password, { target: { value: 'my-own-password' } });
		expect(submit.disabled).toBe(false);
		await fireEvent.click(submit);
		await waitFor(() => expect(adminUsers.resetUserMfa).toHaveBeenCalledWith(2, { currentPassword: 'my-own-password' }));
		await waitFor(() => expect(screen.queryByRole('dialog', { hidden: true })).toBeNull());
		expect(screen.getAllByRole('status').map((n) => n.textContent)).toContain('Two-step sign-in of user2 was reset; they were signed out everywhere.');
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Users' })));
		expect(adminUsers.listUsers).toHaveBeenCalledTimes(2);
	});

	it('asks an administrator with an authenticator for the code too', async () => {
		signInAsAdmin(true);
		vi.mocked(adminUsers.resetUserMfa).mockResolvedValue(undefined);
		const dialog = await open();
		const submit = within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true }) as HTMLButtonElement;
		await fireEvent.input(within(dialog).getByLabelText('Your own password'), { target: { value: 'my-own-password' } });
		expect(submit.disabled).toBe(true);
		await fireEvent.input(within(dialog).getByLabelText(/Authenticator or recovery code/), { target: { value: ' 123456 ' } });
		expect(submit.disabled).toBe(false);
		await fireEvent.click(submit);
		await waitFor(() => expect(adminUsers.resetUserMfa).toHaveBeenCalledWith(2, { currentPassword: 'my-own-password', code: '123456' }));
	});

	it('shows a fixed sentence and focuses the field to fix after a refusal', async () => {
		signInAsAdmin(true);
		const dialog = await open();
		const password = within(dialog).getByLabelText('Your own password') as HTMLInputElement;
		const code = within(dialog).getByLabelText(/Authenticator or recovery code/) as HTMLInputElement;
		const submit = within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true });
		await fireEvent.input(password, { target: { value: 'pw-1' } });
		await fireEvent.input(code, { target: { value: '111111' } });
		vi.mocked(adminUsers.resetUserMfa).mockRejectedValueOnce(new ApiError(403, JSON.stringify({ error: 'code_invalid', message: 'server words' })));
		await fireEvent.click(submit);
		expect((await within(dialog).findByRole('alert')).textContent).toBe(
			'That code is not right. Use a current authenticator code or an unused recovery code.'
		);
		await waitFor(() => expect(document.activeElement).toBe(code));
		expect(code.value).toBe('');
		expect(password.value).toBe('pw-1');
		await fireEvent.input(code, { target: { value: '222222' } });
		vi.mocked(adminUsers.resetUserMfa).mockRejectedValueOnce(new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'server words' })));
		await fireEvent.click(submit);
		await waitFor(() => expect(within(dialog).getByRole('alert').textContent).toBe('Your password is wrong.'));
		await waitFor(() => expect(document.activeElement).toBe(password));
		expect(password.value).toBe('');
		expect(dialog.textContent).not.toContain('server words');
		expect(screen.getByRole('dialog', { hidden: true })).toBeTruthy();
	});

	it('Cancel closes without a request and gives focus back to the heading', async () => {
		signInAsAdmin(false);
		const dialog = await open();
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel', hidden: true }));
		await waitFor(() => expect(screen.queryByRole('dialog', { hidden: true })).toBeNull());
		expect(adminUsers.resetUserMfa).not.toHaveBeenCalled();
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Users' })));
	});

	it('reloads the list when the account is gone', async () => {
		signInAsAdmin(false);
		const dialog = await open();
		await fireEvent.input(within(dialog).getByLabelText('Your own password'), { target: { value: 'pw' } });
		vi.mocked(adminUsers.resetUserMfa).mockRejectedValueOnce(new ApiError(404, JSON.stringify({ error: 'not_found', message: 'No such user.' })));
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true }));
		expect((await within(dialog).findByRole('alert')).textContent).toBe('This account does not exist any more.');
		await waitFor(() => expect(adminUsers.listUsers).toHaveBeenCalledTimes(2));
	});
});

describe('UsersAdmin: the code of an administrator with an authenticator', () => {
	beforeEach(() => {
		ctx.app.auth.set({
			token: 't',
			user: {
				id: 1, username: 'user1', admin: true, email: null, emailVerified: false, mustChangePassword: false, createdAt: 't',
				mfa: { totp: true, email: false, recoveryCodesLeft: 10 }
			}
		});
	});
	async function rowAction(name: string): Promise<void> {
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name }));
	}

	it('asks for it before making someone admin', async () => {
		vi.mocked(adminUsers.patchUser).mockResolvedValue(dto(2) as never);
		await rowAction('Make admin');
		const form = screen.getByRole('form', { name: 'Confirm with your password' });
		await fireEvent.input(within(form).getByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw' } });
		const confirm = within(form).getByRole('button', { name: 'Confirm' }) as HTMLButtonElement;
		expect(confirm.disabled).toBe(true);
		const code = within(form).getByLabelText(/Authenticator or recovery code/) as HTMLInputElement;
		expect(code.getAttribute('spellcheck')).toBe('false');
		expect(code.getAttribute('autocapitalize')).toBe('off');
		await fireEvent.input(code, { target: { value: '123456' } });
		await fireEvent.click(confirm);
		await waitFor(() => expect(adminUsers.patchUser).toHaveBeenCalledWith(2, { admin: true, currentPassword: 'pw-pw', code: '123456' }));
	});

	it('keeps the confirmation open on a wrong code, clears and focuses the code field', async () => {
		vi.mocked(adminUsers.patchUser).mockRejectedValueOnce(new ApiError(403, JSON.stringify({ error: 'code_invalid', message: 'server words' })));
		await rowAction('Make admin');
		await fireEvent.input(screen.getByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw' } });
		const code = screen.getByLabelText(/Authenticator or recovery code/) as HTMLInputElement;
		await fireEvent.input(code, { target: { value: '111111' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		expect((await screen.findByRole('alert')).textContent).toBe('That code is not right. Use a current authenticator code or an unused recovery code.');
		const again = screen.getByLabelText(/Authenticator or recovery code/) as HTMLInputElement;
		expect(again.value).toBe('');
		await waitFor(() => expect(document.activeElement).toBe(again));
		expect((screen.getByLabelText(/Your own password, to confirm/) as HTMLInputElement).value).toBe('pw-pw');
	});

	it('asks for it before issuing a reset link', async () => {
		vi.mocked(adminUsers.issueResetLink).mockResolvedValue({ path: '/reset#t=x', expiresAt: '2030-01-01T00:00:00Z' });
		await rowAction('Reset link');
		await fireEvent.input(screen.getByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw' } });
		await fireEvent.input(screen.getByLabelText(/Authenticator or recovery code/), { target: { value: 'ABCD-EFGH-IJKL-MNOP' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		await waitFor(() => expect(adminUsers.issueResetLink).toHaveBeenCalledWith(2, { currentPassword: 'pw-pw', code: 'ABCD-EFGH-IJKL-MNOP' }));
	});

	it('asks for it in the delete dialog', async () => {
		vi.mocked(adminUsers.deletionPreview).mockResolvedValue({
			workspaces: 0, studyEvents: 0, keyedRows: 0, books: 0, journalPhotos: 0, aiKeys: 0, sessions: 0, overlays: 0, sentences: 0
		});
		vi.mocked(adminUsers.deleteUser).mockResolvedValue(undefined as never);
		await rowAction('Delete');
		const dialog = await screen.findByRole('dialog', { hidden: true });
		await fireEvent.input(within(dialog).getByLabelText(/Type/), { target: { value: 'user2' } });
		await fireEvent.input(within(dialog).getByLabelText('Your own password'), { target: { value: 'pw-pw' } });
		const del = within(dialog).getByRole('button', { name: 'Delete account', hidden: true }) as HTMLButtonElement;
		expect(del.disabled).toBe(true);
		await fireEvent.input(within(dialog).getByLabelText(/Authenticator or recovery code/), { target: { value: '654321' } });
		expect(del.disabled).toBe(false);
		await fireEvent.click(del);
		await waitFor(() => expect(adminUsers.deleteUser).toHaveBeenCalledWith(2, 'user2', { currentPassword: 'pw-pw', code: '654321' }));
	});

	it('asks for it when creating an administrator, and not for a plain user', async () => {
		vi.mocked(adminUsers.createUser).mockResolvedValue(dto(3, { username: 'carla' }) as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		expect(screen.queryByLabelText('Your own password, to create an administrator')).toBeNull();
		await fireEvent.input(screen.getByLabelText('Username'), { target: { value: 'carla' } });
		await fireEvent.input(screen.getByLabelText('Temporary password'), { target: { value: 'temp-password-1' } });
		await fireEvent.click(screen.getByLabelText('Administrator'));
		const create = screen.getByRole('button', { name: 'Create user' }) as HTMLButtonElement;
		expect(create.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Your own password, to create an administrator'), { target: { value: 'pw-pw' } });
		expect(create.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText(/Authenticator or recovery code/), { target: { value: '123456' } });
		expect(create.disabled).toBe(false);
		await fireEvent.click(create);
		await waitFor(() =>
			expect(adminUsers.createUser).toHaveBeenCalledWith({
				username: 'carla', password: 'temp-password-1', admin: true, currentPassword: 'pw-pw', code: '123456'
			})
		);
	});
});

describe('UsersAdmin: a stale copy of the signed-in administrator', () => {
	it('shows the code field once the server asks for a code', async () => {
		ctx.app.auth.set({
			token: 't',
			user: { id: 1, username: 'user1', admin: true, email: null, emailVerified: false, mustChangePassword: false, createdAt: 't', mfa: { totp: false, email: false, recoveryCodesLeft: 0 } }
		});
		vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2, { mfa: { totp: true, email: false } })] as never);
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: /user2/ });
		await fireEvent.click(within(row).getByText('Actions for user2'));
		await fireEvent.click(within(row).getByRole('button', { name: 'Reset two-step sign-in' }));
		const dialog = await screen.findByRole('dialog', { hidden: true });
		expect(within(dialog).queryByLabelText(/Authenticator or recovery code/)).toBeNull();
		await fireEvent.input(within(dialog).getByLabelText('Your own password'), { target: { value: 'pw-pw' } });
		vi.mocked(adminUsers.resetUserMfa).mockRejectedValueOnce(new ApiError(403, JSON.stringify({ error: 'code_invalid', message: 'x' })));
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true }));
		const code = (await within(dialog).findByLabelText(/Authenticator or recovery code/)) as HTMLInputElement;
		await waitFor(() => expect(document.activeElement).toBe(code));
		vi.mocked(adminUsers.resetUserMfa).mockResolvedValueOnce(undefined);
		await fireEvent.input(code, { target: { value: '123456' } });
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Reset two-step sign-in', hidden: true }));
		await waitFor(() => expect(adminUsers.resetUserMfa).toHaveBeenLastCalledWith(2, { currentPassword: 'pw-pw', code: '123456' }));
	});
});

describe('UsersAdmin: taking another administrator out of the way', () => {
	beforeEach(() => {
		ctx.app.auth.set({
			token: 't',
			user: { id: 1, username: 'user1', admin: true, email: null, emailVerified: false, mustChangePassword: false, createdAt: 't', mfa: { totp: false, email: false, recoveryCodesLeft: 0 } }
		});
		vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2, { admin: true }), dto(3)] as never);
		vi.mocked(adminUsers.patchUser).mockResolvedValue(dto(2) as never);
	});
	async function act(user: string, name: string): Promise<void> {
		render(UsersAdmin, { context: ctx.context });
		await screen.findByRole('table', { name: 'Users' });
		const row = screen.getByRole('row', { name: new RegExp(user) });
		await fireEvent.click(within(row).getByText(`Actions for ${user}`));
		await fireEvent.click(within(row).getByRole('button', { name }));
	}
	it('asks for the password before demoting another administrator', async () => {
		await act('user2', 'Remove admin');
		expect(adminUsers.patchUser).not.toHaveBeenCalled();
		await fireEvent.input(await screen.findByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		await waitFor(() => expect(adminUsers.patchUser).toHaveBeenCalledWith(2, { admin: false, currentPassword: 'pw-pw' }));
	});
	it('asks for the password before disabling another administrator', async () => {
		await act('user2', 'Disable');
		expect(adminUsers.patchUser).not.toHaveBeenCalled();
		await fireEvent.input(await screen.findByLabelText(/Your own password, to confirm/), { target: { value: 'pw-pw' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm' }));
		await waitFor(() => expect(adminUsers.patchUser).toHaveBeenCalledWith(2, { disabled: true, currentPassword: 'pw-pw' }));
	});
	it('disables a plain user at once', async () => {
		await act('user3', 'Disable');
		await waitFor(() => expect(adminUsers.patchUser).toHaveBeenCalledWith(3, { disabled: true }));
		expect(screen.queryByLabelText(/Your own password, to confirm/)).toBeNull();
	});
});

vi.mock('#lib/api/avatar.ts', () => ({ removeUserAvatar: vi.fn(async () => undefined), avatarObjectUrl: vi.fn(async () => 'blob:pic') }));

describe('UsersAdmin: profile pictures (#189)', () => {
	const pic = '/api/avatars/2/0123456789abcdef0123456789abcdef';

	it('shows each picture beside the name and the letter without one', async () => {
		vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2, { avatarUrl: pic })] as never);
		const { avatarObjectUrl } = await import('#lib/api/avatar.ts');
		render(UsersAdmin, { context: ctx.context });
		const row2 = (await screen.findByRole('rowheader', { name: /user2/ })).closest('tr')!;
		await waitFor(() => expect(row2.querySelector('img')?.getAttribute('src')).toBe('blob:pic'));
		expect(vi.mocked(avatarObjectUrl).mock.calls[0][1]).toBe(`${pic}?size=64`);
		const row1 = screen.getByRole('rowheader', { name: /user1/ });
		expect(row1.querySelector('.avatar')?.textContent).toBe('U');
	});

	it('removes a picture after the confirmation, says so and reloads the list', async () => {
		vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2, { avatarUrl: pic })] as never);
		const { removeUserAvatar } = await import('#lib/api/avatar.ts');
		render(UsersAdmin, { context: ctx.context });
		const row = (await screen.findByRole('rowheader', { name: /user2/ })).closest('tr')!;
		await fireEvent.click(within(row).getByRole('button', { name: 'Remove profile picture' }));
		await fireEvent.click(within(await screen.findByRole('group', { name: 'Remove the profile picture of user2?' })).getByRole('button', { name: 'Remove picture' }));
		await waitFor(() => expect(removeUserAvatar).toHaveBeenCalledWith(2));
		expect(await screen.findByText('The profile picture of user2 was removed.')).toBeTruthy();
		expect(vi.mocked(adminUsers.listUsers).mock.calls.length).toBeGreaterThan(1);
	});
});

describe('UsersAdmin: removing a picture asks first', () => {
	const pic = '/api/avatars/2/0123456789abcdef0123456789abcdef';
	it('confirms before it removes, and Cancel removes nothing', async () => {
		vi.mocked(adminUsers.listUsers).mockResolvedValue([dto(1, { admin: true }), dto(2, { avatarUrl: pic })] as never);
		const { removeUserAvatar } = await import('#lib/api/avatar.ts');
		render(UsersAdmin, { context: ctx.context });
		const row = (await screen.findByRole('rowheader', { name: /user2/ })).closest('tr')!;
		await fireEvent.click(within(row).getByRole('button', { name: 'Remove profile picture' }));
		const ask = await screen.findByRole('group', { name: 'Remove the profile picture of user2?' });
		expect(removeUserAvatar).not.toHaveBeenCalled();
		await fireEvent.click(within(ask).getByRole('button', { name: 'Cancel' }));
		expect(screen.queryByRole('group', { name: 'Remove the profile picture of user2?' })).toBeNull();
		expect(removeUserAvatar).not.toHaveBeenCalled();
		await fireEvent.click(within(row).getByRole('button', { name: 'Remove profile picture' }));
		await fireEvent.click(within(await screen.findByRole('group', { name: 'Remove the profile picture of user2?' })).getByRole('button', { name: 'Remove picture' }));
		await waitFor(() => expect(removeUserAvatar).toHaveBeenCalledWith(2));
	});
});
