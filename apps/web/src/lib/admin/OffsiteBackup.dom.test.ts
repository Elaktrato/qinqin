import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import fixture from '../../../../../docs/contracts/offsite-backup/offsite-backup.json';
import type { OffsiteAnswer } from '#lib/api/adminOffsite.ts';

vi.mock('#lib/api/adminOffsite.ts', () => ({
	getOffsite: vi.fn(),
	putOffsite: vi.fn(),
	newOffsiteKey: vi.fn(),
	runOffsite: vi.fn(),
	testOffsiteRestore: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import * as api from '#lib/api/adminOffsite.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import OffsiteBackup from './OffsiteBackup.svelte';
import { confirmWithPassword } from './testing/confirm';

const answer = () => structuredClone(fixture.answer) as unknown as OffsiteAnswer;
let ctx: TestContext;
beforeEach(() => {
	ctx = testContext({ user: { username: 'owner', admin: true, mfa: { totp: false } } as never });
	vi.mocked(api.getOffsite).mockResolvedValue(answer());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('OffsiteBackup', () => {
	it('shows the status and the key, never a secret, and adds no primary action', async () => {
		render(OffsiteBackup, { context: ctx.context });
		const status = await screen.findByTestId('offsite-status');
		expect(status.textContent).toContain('Last successful backup');
		expect(status.textContent).toContain('Next scheduled backup');
		expect(screen.getByText(/key 0123456789abcdef/)).toBeTruthy();
		expect(screen.getByText('A key or password is stored. It is never shown.')).toBeTruthy();
		expect(document.querySelector<HTMLInputElement>('input[name=secret]')).toBeNull();
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it('saves without the stored secret and with the own password', async () => {
		vi.mocked(api.putOffsite).mockResolvedValue(answer());
		render(OffsiteBackup, { context: ctx.context });
		await screen.findByTestId('offsite-status');
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await confirmWithPassword('Save the off-site backup settings?', 'Save', 'own-pass');
		await waitFor(() => expect(api.putOffsite).toHaveBeenCalled());
		const body = vi.mocked(api.putOffsite).mock.calls[0][0];
		expect(body).not.toHaveProperty('secret');
		expect(body.currentPassword).toBe('own-pass');
		expect(body.s3.bucket).toBe('qinqin-backups');
		expect(await screen.findByText('Saved.')).toBeTruthy();
	});

	it('asks for the secret again when the endpoint changes', async () => {
		render(OffsiteBackup, { context: ctx.context });
		await screen.findByTestId('offsite-status');
		await fireEvent.input(screen.getByLabelText('Endpoint'), {
			target: { value: 'https://elsewhere.example.com' }
		});
		expect(await screen.findByText('The target changed: enter the key or password again.')).toBeTruthy();
		expect(screen.getByLabelText('Secret access key')).toBeTruthy();
	});

	it('refuses a short or different passphrase before sending', async () => {
		render(OffsiteBackup, { context: ctx.context });
		await screen.findByTestId('offsite-status');
		await fireEvent.input(screen.getByLabelText('New passphrase'), { target: { value: 'short' } });
		await fireEvent.input(screen.getByLabelText('Repeat the passphrase'), { target: { value: 'short' } });
		expect(screen.getByText('The passphrase needs at least 12 characters.')).toBeTruthy();
		await fireEvent.input(screen.getByLabelText('New passphrase'), {
			target: { value: 'a long enough passphrase' }
		});
		expect(screen.getByText('The two passphrases differ.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Set passphrase' })).toHaveProperty('disabled', true);
		await fireEvent.input(screen.getByLabelText('Repeat the passphrase'), {
			target: { value: 'a long enough passphrase' }
		});
		vi.mocked(api.newOffsiteKey).mockResolvedValue(answer());
		await fireEvent.click(screen.getByRole('button', { name: 'Set passphrase' }));
		await confirmWithPassword('Make a new backup key?', 'Set passphrase', 'own-pass');
		await waitFor(() =>
			expect(api.newOffsiteKey).toHaveBeenCalledWith({
				passphrase: 'a long enough passphrase',
				currentPassword: 'own-pass'
			})
		);
		expect(await screen.findByText('The new passphrase is set.')).toBeTruthy();
		expect(screen.getByLabelText<HTMLInputElement>('New passphrase').value).toBe('');
	});

	it('starts a restore test and words a missing setup by its reason', async () => {
		vi.mocked(api.testOffsiteRestore).mockResolvedValue({ run: 5 });
		render(OffsiteBackup, { context: ctx.context });
		await screen.findByTestId('offsite-status');
		await fireEvent.input(screen.getByLabelText('Backup passphrase'), { target: { value: 'my passphrase' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Test restore' }));
		await waitFor(() => expect(api.testOffsiteRestore).toHaveBeenCalledWith('my passphrase'));
		expect(await screen.findByText('The restore test has started. This page shows when it is done.')).toBeTruthy();
		vi.mocked(api.runOffsite).mockRejectedValue(
			new ApiError(409, JSON.stringify({ error: 'offsite_not_ready', message: 'x', reason: 'no_key' }))
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Back up now' }));
		expect(
			await screen.findByText('Off-site backups are not set up yet. No backup passphrase is set.')
		).toBeTruthy();
	});

	it('names the field the server refused', async () => {
		vi.mocked(api.putOffsite).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'invalid_offsite_setting', message: 'x', field: 'bucket' }))
		);
		render(OffsiteBackup, { context: ctx.context });
		await screen.findByTestId('offsite-status');
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await confirmWithPassword('Save the off-site backup settings?', 'Save', 'own-pass');
		expect(
			await screen.findByText('Enter the bucket name: 3 to 63 lower-case letters, digits, dots and hyphens.')
		).toBeTruthy();
	});
});
