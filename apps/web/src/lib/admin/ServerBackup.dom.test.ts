import { testContext, testUser, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi, beforeEach } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

vi.mock('#lib/api/backup.ts', () => ({ createServerBackup: vi.fn() }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import * as api from '#lib/api/backup.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import ServerBackup from './ServerBackup.svelte';
import { within } from '@testing-library/svelte';

const initial = { username: 'owner', mfa: { totp: false } };
let ctx: TestContext = testContext({ user: initial as never });
beforeEach(() => {
	ctx = testContext({ user: initial as never });
});
/** The signed-in user, as `me` answered it. */
const me = {
	set: (user: Record<string, unknown>) => ctx.app.auth.set({ token: 'test-token', user: testUser(user as never) })
};

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	me.set({ username: 'owner', mfa: { totp: false } });
});

async function confirmBackup(password = 'pw'): Promise<HTMLElement> {
	await fireEvent.click(screen.getByRole('button', { name: 'Create server backup' }));
	const sheet = await screen.findByRole('dialog', { name: 'Download a server backup?' });
	await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
		target: { value: password }
	});
	await fireEvent.click(within(sheet).getByRole('button', { name: 'Create server backup' }));
	return sheet;
}

describe('ServerBackup', () => {
	it('has one primary; the password is asked in the confirm sheet', async () => {
		render(ServerBackup, { context: ctx.context });
		expect(primaryActions(document.body)).toHaveLength(1);
		expect(screen.queryByLabelText('Your own password, to confirm')).toBeNull();
	});

	it('sends the chosen parts and the proof, then goes to the ticket URL', async () => {
		vi.mocked(api.createServerBackup).mockResolvedValue({
			url: '/api/admin/backup/t',
			expiresInSeconds: 60,
			include: []
		});
		const assign = vi.fn();
		render(ServerBackup, { props: { assign }, context: ctx.context });
		await fireEvent.click(screen.getByRole('switch', { name: /^Audio/ }));
		await confirmBackup();
		await waitFor(() => expect(assign).toHaveBeenCalledWith('/api/admin/backup/t'));
		expect(api.createServerBackup).toHaveBeenCalledWith({
			currentPassword: 'pw',
			include: ['db', 'books', 'packs']
		});
	});

	it('shows the free-space sentence on 507 and the running sentence on 409 in the sheet', async () => {
		render(ServerBackup, { props: { assign: vi.fn() }, context: ctx.context });
		vi.mocked(api.createServerBackup).mockRejectedValueOnce(
			new ApiError(507, JSON.stringify({ error: 'insufficient_storage', message: 'x' }))
		);
		const sheet = await confirmBackup();
		expect((await within(sheet).findByRole('alert')).textContent).toContain('free space');
		vi.mocked(api.createServerBackup).mockRejectedValueOnce(
			new ApiError(409, JSON.stringify({ error: 'backup_running', message: 'x' }))
		);
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Create server backup' }));
		await waitFor(() => expect(within(sheet).getByRole('alert').textContent).toBe('A backup is already running.'));
	});

	it('is off without a part and lists the restore steps', async () => {
		render(ServerBackup, { context: ctx.context });
		for (const name of [/^Database/, /^Books/, /^Packs/, /^Audio/])
			await fireEvent.click(screen.getByRole('switch', { name }));
		expect((screen.getByRole('button', { name: 'Create server backup' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByText(/Stop the container/)).toBeTruthy();
	});
});
