// One account's page (#367, AdminUser + AdminConfirm boards): every destructive action goes through the confirm
// sheet, which asks for the administrator's own password for the actions the server re-authenticates (contract 146)
// and says the action is logged; the proof goes with the request.
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { AdminUserDto } from '#lib/api/adminUsers.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/adminUsers.ts', () => ({
	listUsers: vi.fn(),
	patchUser: vi.fn(),
	revokeUserSessions: vi.fn(),
	issueResetLink: vi.fn(),
	revokeResetLink: vi.fn(),
	resetUserMfa: vi.fn(),
	deletionPreview: vi.fn(),
	deleteUser: vi.fn()
}));
vi.mock('#lib/api/avatar.ts', () => ({
	removeUserAvatar: vi.fn(),
	avatarObjectUrl: vi.fn(() => new Promise(() => {}))
}));
vi.mock('#lib/api/groups.ts', () => ({
	adminUserGroups: vi.fn().mockResolvedValue([{ id: 5, name: 'Book club', role: 'member', status: 'active' }]),
	adminGroups: vi.fn().mockResolvedValue([{ id: 5, name: 'Book club' }]),
	adminRemoveMember: vi.fn(),
	adminSetMember: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as users from '#lib/api/adminUsers.ts';
import * as groups from '#lib/api/groups.ts';
import { removeUserAvatar } from '#lib/api/avatar.ts';
import AdminUser from './AdminUser.svelte';

const u = (id: number, o: Partial<AdminUserDto> = {}): AdminUserDto => ({
	id,
	username: `user${id}`,
	email: null,
	emailVerified: false,
	admin: false,
	disabled: false,
	mustChangePassword: false,
	createdAt: '2026-08-01T00:00:00Z',
	lastSeenAt: null,
	mfa: { totp: true, email: false, passkeys: 0 },
	avatarUrl: '/api/avatars/2/abc',
	...o
});

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	vi.mocked(users.listUsers).mockResolvedValue([
		u(1, { username: 'owner', admin: true }),
		u(2, { username: 'jonas' })
	]);
	for (const fn of [
		users.patchUser,
		users.revokeUserSessions,
		users.resetUserMfa,
		users.deleteUser,
		removeUserAvatar,
		groups.adminRemoveMember
	]) {
		vi.mocked(fn).mockResolvedValue({ revoked: 2 } as never);
	}
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function confirmWithPassword(title: string, confirm: string): Promise<HTMLElement> {
	const sheet = await screen.findByRole('dialog', { name: title });
	expect(within(sheet).getByText('It’s noted in the activity log.')).toBeTruthy();
	const button = within(sheet).getByRole('button', { name: confirm }) as HTMLButtonElement;
	expect(button.disabled).toBe(true);
	await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
		target: { value: 'own-pw' }
	});
	await fireEvent.click(button);
	return sheet;
}

describe('AdminUser', () => {
	it('shows who it is and every action the server has', async () => {
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'jonas', level: 1 })).toBeTruthy();
		for (const name of [
			/^Make them choose a new password/,
			/^Make a password reset link/,
			/^Reset two-step sign-in/,
			/^Sign out everywhere/,
			/^Remove profile picture/,
			/^Disable account/
		]) {
			expect(screen.getByRole('button', { name })).toBeTruthy();
		}
		expect(screen.getByRole('button', { name: 'Delete account and data' })).toBeTruthy();
	});

	it.each([
		[
			'Disable account',
			'Disable jonas?',
			'Disable',
			() => expect(users.patchUser).toHaveBeenCalledWith(2, { disabled: true, currentPassword: 'own-pw' })
		],
		[
			'Make them choose a new password',
			'Make jonas choose a new password?',
			'Confirm',
			() =>
				expect(users.patchUser).toHaveBeenCalledWith(2, { mustChangePassword: true, currentPassword: 'own-pw' })
		],
		[
			'Sign out everywhere',
			'Sign jonas out everywhere?',
			'Sign out',
			() => expect(users.revokeUserSessions).toHaveBeenCalledWith(2, { currentPassword: 'own-pw' })
		],
		[
			'Remove profile picture',
			'Remove the profile picture of jonas?',
			'Remove',
			() => expect(removeUserAvatar).toHaveBeenCalledWith(2, { currentPassword: 'own-pw' })
		],
		[
			'Reset two-step sign-in',
			'Reset two-step sign-in for jonas?',
			'Reset',
			() => expect(users.resetUserMfa).toHaveBeenCalledWith(2, { currentPassword: 'own-pw' })
		]
	])('%s re-authenticates through the confirm sheet', async (row, title, confirm, sent) => {
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: new RegExp(`^${row}`) }));
		await confirmWithPassword(title, confirm);
		await waitFor(sent);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});

	it('taking someone out of a group re-authenticates', async () => {
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove from Book club' }));
		await confirmWithPassword('Take jonas out of Book club?', 'Take out');
		await waitFor(() => expect(groups.adminRemoveMember).toHaveBeenCalledWith(5, 2, { currentPassword: 'own-pw' }));
	});

	it('keeps the sheet open on a wrong password, with a fixed sentence', async () => {
		const { ApiError } = await import('#lib/api/client.ts');
		vi.mocked(users.revokeUserSessions).mockRejectedValueOnce(
			new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'server words' }))
		);
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: /^Sign out everywhere/ }));
		const sheet = await confirmWithPassword('Sign jonas out everywhere?', 'Sign out');
		expect(await within(sheet).findByRole('alert')).toHaveProperty('textContent', 'Your password is wrong.');
		expect(screen.getByRole('dialog')).toBeTruthy();
	});

	it('deletes only after the user name is typed and the password given', async () => {
		vi.mocked(users.deletionPreview).mockResolvedValue({
			workspaces: 3,
			studyEvents: 0,
			keyedRows: 0,
			books: 0,
			journalPhotos: 0,
			aiKeys: 0,
			sessions: 1,
			overlays: 0,
			sentences: 0
		});
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Delete account and data' }));
		const sheet = await screen.findByRole('dialog', { name: 'Delete jonas and all their data?' });
		await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
			target: { value: 'own-pw' }
		});
		const del = within(sheet).getByRole('button', { name: 'Delete' }) as HTMLButtonElement;
		expect(del.disabled).toBe(true);
		await fireEvent.input(within(sheet).getByLabelText('Type jonas to confirm'), { target: { value: 'jonas' } });
		expect(del.disabled).toBe(false);
		await fireEvent.click(del);
		await waitFor(() => expect(users.deleteUser).toHaveBeenCalledWith(2, 'jonas', { currentPassword: 'own-pw' }));
	});

	it('enables a disabled account at once (it protects nothing away)', async () => {
		vi.mocked(users.listUsers).mockResolvedValue([
			u(1, { username: 'owner', admin: true }),
			u(2, { username: 'jonas', disabled: true })
		]);
		render(AdminUser, { props: { id: 2 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Enable account' }));
		await waitFor(() => expect(users.patchUser).toHaveBeenCalledWith(2, { disabled: false }));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('the own account has no disable, delete or two-step reset; the last admin says why', async () => {
		render(AdminUser, { props: { id: 1 }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'owner (you)', level: 1 })).toBeTruthy();
		expect(screen.queryByRole('button', { name: /^Disable account/ })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Delete account and data' })).toBeNull();
		expect(screen.queryByRole('button', { name: /^Reset two-step sign-in/ })).toBeNull();
		expect(screen.getByText('The last administrator cannot be removed.')).toBeTruthy();
	});

	it('says so for an account that does not exist', async () => {
		render(AdminUser, { props: { id: 99 }, context: ctx.context });
		expect(await screen.findByText('No such account')).toBeTruthy();
	});
});
