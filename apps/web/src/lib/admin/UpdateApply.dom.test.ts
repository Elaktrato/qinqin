import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import contract from '../../../../../docs/contracts/updates/apply.json';
import { ApiError } from '#lib/api/client.ts';
import type { ApplyStatus } from '#lib/api/adminUpdate.ts';

vi.mock('#lib/api/adminUpdate.ts', () => ({
	getApplyStatus: vi.fn(),
	applyUpdate: vi.fn(),
	testUpdateProvider: vi.fn(),
	runSeed: vi.fn()
}));
vi.mock('#lib/api/version.ts', () => ({ getVersion: vi.fn() }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import * as api from '#lib/api/adminUpdate.ts';
import * as version from '#lib/api/version.ts';
import UpdateApply from './UpdateApply.svelte';

const base = {
	...(contract.answer as unknown as ApplyStatus),
	seed: { ...contract.answer.seed, due: [] },
	installed: '0.9.0'
};

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

function show(status: ApplyStatus, reload = vi.fn()) {
	vi.mocked(api.getApplyStatus).mockResolvedValue(status);
	render(UpdateApply, {
		props: { reload, intervalMs: 1 },
		context: testContext({ user: { admin: true, mfa: { totp: false } } as never }).context
	});
	return reload;
}

describe('UpdateApply', () => {
	it('manual mode shows the steps with the new image', async () => {
		show({
			...base,
			provider: { kind: 'manual', configured: false, allowPrivate: false },
			blocked: 'no_provider',
			image: {
				ref: 'ghcr.io/elaktrato/qinqin:v0.9.0',
				repo: 'ghcr.io/elaktrato/qinqin',
				tag: 'v0.9.0',
				pinning: 'release'
			}
		});
		expect(await screen.findByText('Updates are applied by hand: the steps are below.')).toBeTruthy();
		expect(screen.getByText(/Set QINQIN_IMAGE to ghcr\.io\/elaktrato\/qinqin:v0\.10\.0 and redeploy/)).toBeTruthy();
		expect(screen.queryByRole('button', { name: /Update to/ })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Test the connection' })).toBeNull();
	});

	it('applies after the confirmation and the password, then reloads when the new version answers', async () => {
		vi.mocked(api.applyUpdate).mockResolvedValue({ attempt: contract.applied.attempt as never, waitSeconds: 600 });
		vi.mocked(version.getVersion)
			.mockRejectedValueOnce(new Error('down'))
			// A signed-out answer names no version (contract 203): still waiting, not "back".
			.mockResolvedValueOnce({ app: 'qinqin' } as never)
			.mockResolvedValue({ version: '0.10.0' } as never);
		const reload = show(base);
		await fireEvent.click(await screen.findByRole('button', { name: 'Update to 0.10.0…' }));
		const submit = screen.getByRole('button', { name: 'Update now' }) as HTMLButtonElement;
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(submit.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('switch', { name: /I have read the release notes/ }));
		expect(submit.disabled).toBe(false);
		expect(screen.queryByRole('switch', { name: /Update without a recent backup/ })).toBeNull();
		await fireEvent.click(submit);
		await waitFor(() => expect(reload).toHaveBeenCalled());
		expect(api.applyUpdate).toHaveBeenCalledWith({
			target: '0.10.0',
			confirm: true,
			currentPassword: 'pw',
			skipBackup: false
		});
	});

	it('offers to skip a missing backup, with a warning, and sends the choice', async () => {
		vi.mocked(api.applyUpdate).mockRejectedValue(
			new ApiError(502, JSON.stringify({ error: 'provider_failed', message: 'x', reason: 'unauthorized' }))
		);
		show({ ...base, backup: { lastAt: null, ageSeconds: null, fresh: false, maxAgeSeconds: 3600 } });
		expect(await screen.findByText(/No server backup with the database is known/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Update to 0.10.0…' }));
		await fireEvent.click(screen.getByRole('switch', { name: /I have read the release notes/ }));
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		const submit = screen.getByRole('button', { name: 'Update now' }) as HTMLButtonElement;
		expect(submit.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('switch', { name: /Update without a recent backup/ }));
		expect(screen.getByText(/no way back/)).toBeTruthy();
		await fireEvent.click(submit);
		expect(
			await screen.findByText('The update was not started: the provider refused the credentials.')
		).toBeTruthy();
		expect(vi.mocked(api.applyUpdate).mock.calls[0][0].skipBackup).toBe(true);
	});

	it('shows the way back after a failed update', async () => {
		show({
			...base,
			attempts: [{ ...base.attempts[0], state: 'timed_out', error: 'timed_out', resultVersion: undefined }]
		});
		expect(await screen.findByText('If the update failed')).toBeTruthy();
		expect(
			screen.getByText('To go back, set QINQIN_IMAGE to ghcr.io/elaktrato/qinqin:v0.8.0 and redeploy.')
		).toBeTruthy();
		expect(screen.getByText(/Then restore the server backup from/)).toBeTruthy();
		expect(screen.getByText(/the new version did not start in time$/)).toBeTruthy();
	});

	it('says that a failed update left maintenance mode on (#380)', async () => {
		show({
			...base,
			attempts: [
				{
					...base.attempts[0],
					state: 'timed_out',
					error: 'timed_out',
					resultVersion: undefined,
					maintenance: 'held'
				}
			]
		});
		expect(await screen.findByRole('alert')).toHaveProperty(
			'textContent',
			'Maintenance mode stays on, so nobody writes to a half-updated server. End it under Maintenance once the server runs as it should.'
		);
	});

	it('keeps saying so after a refused retry held it again (#380 review)', async () => {
		show({
			...base,
			attempts: [
				{
					...base.attempts[0],
					state: 'rejected',
					error: 'unreachable',
					resultVersion: undefined,
					maintenance: 'held'
				}
			]
		});
		expect(await screen.findByText('If the update failed')).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain('Maintenance mode stays on');
	});

	it('tests the provider without updating', async () => {
		vi.mocked(api.testUpdateProvider).mockResolvedValue({ ok: false, reason: 'unreachable' });
		show(base);
		await fireEvent.click(await screen.findByRole('button', { name: 'Test the connection' }));
		expect(await screen.findByText('The test failed: the provider could not be reached.')).toBeTruthy();
		expect(api.applyUpdate).not.toHaveBeenCalled();
	});

	it('runs the seed for the packs that differ', async () => {
		vi.mocked(api.runSeed).mockResolvedValue({ seed: { ...base.seed, running: true } });
		show({ ...base, seed: { ...base.seed, due: ['hsk-mini'] } });
		expect(await screen.findByText('These installed packs differ from the new image: hsk-mini.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Run seed' }));
		expect(api.runSeed).toHaveBeenCalledTimes(1);
	});
});
