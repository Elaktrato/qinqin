// A new account (the designer review): after Create account the page shows the way in, the user name and the
// temporary password, with Copy both and a link to the account, instead of opening the account's page at once.
import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/adminUsers.ts', () => ({ createUser: vi.fn() }));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn().mockResolvedValue([]), adminSetMember: vi.fn() }));
vi.mock('#lib/api/account.ts', () => ({ getAuthOptions: vi.fn().mockResolvedValue({ emailPolicy: 'off' }) }));
import { createUser } from '#lib/api/adminUsers.ts';
import AdminUserNew from './AdminUserNew.svelte';

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('AdminUserNew', () => {
	it('shows the user name and the temporary password to hand over, and copies both', async () => {
		vi.mocked(createUser).mockResolvedValue({ id: 9, username: 'tomo' } as never);
		const writeText = vi.fn().mockResolvedValue(undefined);
		Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
		render(AdminUserNew, { context: testContext({ user: { username: 'root', admin: true } as never }).context });
		await fireEvent.input(screen.getByLabelText('User name'), { target: { value: 'tomo' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Generate' }));
		const password = (screen.getByLabelText('Temporary password') as HTMLInputElement).value;
		expect(password.length).toBeGreaterThan(8);
		await fireEvent.click(screen.getByRole('button', { name: 'Create account' }));
		expect(await screen.findByRole('heading', { name: 'Account tomo created' })).toBeTruthy();
		expect(screen.getByText(password)).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Open the account' }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=user&id=9'
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Copy both' }));
		expect(writeText).toHaveBeenCalledWith(`User name: tomo\nTemporary password: ${password}`);
		expect(await screen.findByText('Copied.')).toBeTruthy();
	});
});
