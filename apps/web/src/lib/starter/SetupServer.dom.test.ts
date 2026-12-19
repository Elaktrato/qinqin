import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { ServerLanguages } from '#lib/api/adminSetup.ts';
import { ApiError } from '#lib/api/client.ts';
import SetupServer from './SetupServer.svelte';

const offer: ServerLanguages = {
	state: 'waiting',
	languages: [
		{ code: 'de', packs: 3, bytes: 3_000_000 },
		{ code: 'ja', packs: 10, bytes: 40_000_000 },
		{ code: 'zh', packs: 5, bytes: 20_000_000 }
	],
	meanings: [
		{ code: 'es', languages: ['ja'], packs: 1, bytes: 1_500_000 },
		{ code: 'hr', languages: ['de'], packs: 1, bytes: 1_000_000 }
	],
	progress: null,
	failed: false
};

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

function open(initial: ServerLanguages, deps: Record<string, unknown>) {
	const ondone = vi.fn();
	render(SetupServer, { context: testContext().context, props: { initial, ondone, deps } });
	return ondone;
}

function switchOf(name: string): HTMLElement {
	return screen.getByRole('switch', { name: new RegExp(`^${name}`) });
}

function on(name: string): boolean {
	return switchOf(name).getAttribute('aria-checked') === 'true';
}

describe('Setup: languages on this server', () => {
	it('starts with Chinese and Japanese and offers the meanings of the languages picked', () => {
		open(offer, {});
		expect(on('Chinese')).toBe(true);
		expect(on('Japanese')).toBe(true);
		expect(on('German')).toBe(false);
		expect(switchOf('Spanish')).toBeTruthy();
		expect(screen.queryByRole('switch', { name: /^Croatian/ })).toBeNull();
	});

	it('installs the choice and goes on once the server is done', async () => {
		const install = vi.fn().mockResolvedValue({ ...offer, state: 'running', progress: { done: 0, total: 9 } });
		const get = vi
			.fn()
			.mockResolvedValueOnce({ ...offer, state: 'running', progress: { done: 4, total: 9 } })
			.mockResolvedValueOnce({ ...offer, state: 'done' });
		let release: () => void = () => {};
		const wait = vi.fn(
			() =>
				new Promise<void>((resolve) => {
					release = resolve;
				})
		);
		const ondone = open(offer, { install, get, wait });
		await fireEvent.click(switchOf('Japanese'));
		await fireEvent.click(switchOf('German'));
		await fireEvent.click(screen.getByRole('button', { name: 'Install' }));
		expect(install).toHaveBeenCalledWith(['zh', 'de'], []);
		await waitFor(() => expect(screen.getByText('Pack 0 of 9')).toBeTruthy());
		release();
		await waitFor(() => expect(screen.getByText('Pack 4 of 9')).toBeTruthy());
		release();
		await waitFor(() => expect(ondone).toHaveBeenCalledOnce());
	});

	it('offers the choice again when the install fails', async () => {
		const install = vi.fn().mockResolvedValue({ ...offer, state: 'running', progress: { done: 0, total: 9 } });
		const get = vi.fn().mockResolvedValue({ ...offer, failed: true });
		const ondone = open(offer, { install, get, wait: () => Promise.resolve() });
		await fireEvent.click(screen.getByRole('button', { name: 'Install' }));
		await waitFor(() => expect(screen.getByRole('alert').textContent).toMatch(/stopped partway/));
		expect(screen.getByRole('button', { name: 'Install' })).toBeTruthy();
		expect(ondone).not.toHaveBeenCalled();
	});

	it('says so when opened after an install failed', async () => {
		open({ ...offer, failed: true }, {});
		await waitFor(() => expect(screen.getByRole('alert').textContent).toMatch(/stopped partway/));
		expect(screen.getByRole('button', { name: 'Install' })).toBeTruthy();
	});

	it('follows an install that is already running', async () => {
		const get = vi.fn().mockResolvedValue({ ...offer, state: 'done' });
		const ondone = open({ ...offer, state: 'running', progress: null }, { get, wait: () => Promise.resolve() });
		expect(screen.queryByRole('button', { name: 'Install' })).toBeNull();
		await waitFor(() => expect(ondone).toHaveBeenCalledOnce());
	});

	it('cannot install nothing', async () => {
		open(offer, {});
		await fireEvent.click(switchOf('Chinese'));
		await fireEvent.click(switchOf('Japanese'));
		expect((screen.getByRole('button', { name: 'Install' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByText('Pick at least one language.')).toBeTruthy();
	});
});

describe('Setup: languages on this server, contact lost', () => {
	it('stops asking after ten failed reads in a row and offers a reload', async () => {
		const get = vi.fn().mockRejectedValue(new Error('offline'));
		const ondone = open({ ...offer, state: 'running', progress: null }, { get, wait: () => Promise.resolve() });
		await waitFor(() => expect(screen.getByRole('alert').textContent).toMatch(/Lost contact/));
		expect(get).toHaveBeenCalledTimes(10);
		expect(screen.getByRole('button', { name: 'Reload' })).toBeTruthy();
		expect(ondone).not.toHaveBeenCalled();
	});
});

describe('Setup: languages on this server, another tab', () => {
	it('follows an install another tab started', async () => {
		const busy = new ApiError(409, 'A seed is already running.');
		busy.code = 'seed_running';
		const install = vi.fn().mockRejectedValue(busy);
		const get = vi
			.fn()
			.mockResolvedValueOnce({ ...offer, state: 'running', progress: { done: 2, total: 9 } })
			.mockResolvedValue({ ...offer, state: 'done' });
		const ondone = open(offer, { install, get, wait: () => Promise.resolve() });
		await fireEvent.click(screen.getByRole('button', { name: 'Install' }));
		await waitFor(() => expect(ondone).toHaveBeenCalledOnce());
		expect(screen.queryByRole('alert')).toBeNull();
	});
});
